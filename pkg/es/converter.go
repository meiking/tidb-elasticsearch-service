package es

import (
	"errors"
	"fmt"
	"strings"
)

// ConvertSearchRequestToSQL converts an Elasticsearch search request to TiDB SQL
func ConvertSearchRequestToSQL(index string, req SearchRequest) (string, []interface{}, error) {
	// Base SELECT statement (index = TiDB table name)
	sql := fmt.Sprintf("SELECT * FROM `%s`", index)
	var whereClause string
	var args []interface{}
	var err error

	// Build WHERE clause from the root query (supports term/match/bool)
	if req.Query != nil {
		whereClause, args, err = buildWhereClause(*req.Query)
		if err != nil {
			return "", nil, fmt.Errorf("failed to build WHERE clause: %w", err)
		}
	}

	// Add WHERE clause if conditions exist
	if whereClause != "" {
		sql += " WHERE " + whereClause
	}

	// Add SORT clause (from previous update)
	if len(req.Sort) > 0 {
		sortSQL, err := buildSortClause(req.Sort)
		if err != nil {
			return "", nil, fmt.Errorf("invalid sort: %w", err)
		}
		sql += " " + sortSQL
	}

	// Add LIMIT/OFFSET (default limit: 10)
	sql += buildLimitOffsetClause(req.From, req.Size)

	return sql, args, nil
}

// buildWhereClause recursively converts QueryDSL to a WHERE clause fragment
func buildWhereClause(q QueryDSL) (string, []interface{}, error) {
	// Handle Term queries (exact matches)
	if len(q.Term) > 0 {
		return buildTermClause(q.Term)
	}

	// Handle Match queries (partial matches with LIKE)
	if len(q.Match) > 0 {
		return buildMatchClause(q.Match)
	}

	// Handle Bool queries (nested logic)
	if q.Bool != nil {
		return buildBoolClause(q.Bool)
	}

	// No valid query type
	return "", nil, errors.New("no valid query (supported: term, match, bool)")
}

// buildTermClause converts a term query to SQL (AND conditions)
func buildTermClause(term map[string]TermQuery) (string, []interface{}, error) {
	var clauses []string
	var args []interface{}
	for field, t := range term {
		clauses = append(clauses, fmt.Sprintf("`%s` = ?", field))
		args = append(args, t.Value)
	}
	return strings.Join(clauses, " AND "), args, nil
}

// buildMatchClause converts a match query to SQL (AND conditions with LIKE)
func buildMatchClause(match map[string]MatchQuery) (string, []interface{}, error) {
	var clauses []string
	var args []interface{}
	for field, m := range match {
		clauses = append(clauses, fmt.Sprintf("`%s` LIKE ?", field))
		args = append(args, fmt.Sprintf("%%%s%%", m.Query)) // Wildcards for partial match
	}
	return strings.Join(clauses, " AND "), args, nil
}

// buildBoolClause converts a BoolQuery to SQL (recursive handling of nested clauses)
func buildBoolClause(b *BoolQuery) (string, []interface{}, error) {
	var boolClauses []string
	var allArgs []interface{}

	// 1. Process MUST clauses (AND)
	mustSQL, mustArgs, err := processClauseGroup(b.Must, "AND")
	if err != nil {
		return "", nil, fmt.Errorf("must clause: %w", err)
	}
	if mustSQL != "" {
		boolClauses = append(boolClauses, fmt.Sprintf("(%s)", mustSQL))
		allArgs = append(allArgs, mustArgs...)
	}

	// 2. Process FILTER clauses (AND, same as must for SQL)
	filterSQL, filterArgs, err := processClauseGroup(b.Filter, "AND")
	if err != nil {
		return "", nil, fmt.Errorf("filter clause: %w", err)
	}
	if filterSQL != "" {
		boolClauses = append(boolClauses, fmt.Sprintf("(%s)", filterSQL))
		allArgs = append(allArgs, filterArgs...)
	}

	// 3. Process SHOULD clauses (OR with minimum_should_match)
	shouldSQL, shouldArgs, err := processShouldClause(b.Should, b.MinimumShouldMatch)
	if err != nil {
		return "", nil, fmt.Errorf("should clause: %w", err)
	}
	if shouldSQL != "" {
		boolClauses = append(boolClauses, fmt.Sprintf("(%s)", shouldSQL))
		allArgs = append(allArgs, shouldArgs...)
	}

	// 4. Process MUST_NOT clauses (AND NOT)
	mustNotSQL, mustNotArgs, err := processClauseGroup(b.MustNot, "AND NOT")
	if err != nil {
		return "", nil, fmt.Errorf("must_not clause: %w", err)
	}
	if mustNotSQL != "" {
		boolClauses = append(boolClauses, fmt.Sprintf("NOT (%s)", mustNotSQL))
		allArgs = append(allArgs, mustNotArgs...)
	}

	// Combine all boolean clauses with AND
	if len(boolClauses) == 0 {
		return "", nil, nil // No conditions (match all)
	}
	return strings.Join(boolClauses, " AND "), allArgs, nil
}

// processClauseGroup converts a slice of QueryDSL to a joined SQL fragment
func processClauseGroup(group []QueryDSL, joiner string) (string, []interface{}, error) {
	var clauses []string
	var args []interface{}
	for _, q := range group {
		subSQL, subArgs, err := buildWhereClause(q)
		if err != nil {
			return "", nil, err
		}
		if subSQL != "" {
			clauses = append(clauses, subSQL)
			args = append(args, subArgs...)
		}
	}
	if len(clauses) == 0 {
		return "", nil, nil
	}
	return strings.Join(clauses, fmt.Sprintf(" %s ", joiner)), args, nil
}

// processShouldClause handles should clauses with minimum_should_match
func processShouldClause(should []QueryDSL, minShould int) (string, []interface{}, error) {
	if len(should) == 0 {
		return "", nil, nil
	}

	// Default minimum_should_match to 1 if not specified
	if minShould <= 0 {
		minShould = 1
	}

	// Get all should sub-clauses
	var subClauses []string
	var allArgs []interface{}
	for _, q := range should {
		subSQL, subArgs, err := buildWhereClause(q)
		if err != nil {
			return "", nil, err
		}
		if subSQL != "" {
			subClauses = append(subClauses, subSQL)
			allArgs = append(allArgs, subArgs...)
		}
	}

	// Handle minimum_should_match
	switch {
	case minShould == 1:
		// Simple OR: (a OR b OR c)
		return strings.Join(subClauses, " OR "), allArgs, nil
	case minShould > 1 && minShould <= len(subClauses):
		// Generate combinations: (a AND b) OR (a AND c) OR (b AND c)
		combinations := generateCombinations(subClauses, minShould)
		return strings.Join(combinations, " OR "), allArgs, nil
	default:
		// Invalid minShould (exceeds number of clauses)
		return "", nil, fmt.Errorf("minimum_should_match=%d exceeds number of should clauses (%d)", minShould, len(subClauses))
	}
}

// generateCombinations generates all combinations of k elements from a slice
func generateCombinations(items []string, k int) []string {
	var result []string
	var combine func(start int, path []string)
	combine = func(start int, path []string) {
		if len(path) == k {
			result = append(result, fmt.Sprintf("(%s)", strings.Join(path, " AND ")))
			return
		}
		for i := start; i < len(items); i++ {
			combine(i+1, append(path, items[i]))
		}
	}
	combine(0, []string{})
	return result
}

// buildSortClause converts SortItems to an ORDER BY clause
func buildSortClause(sort []SortItem) (string, error) {
	if len(sort) == 0 {
		return "", nil
	}
	var clauses []string
	for _, s := range sort {
		order := strings.ToLower(s.Order)
		if order != "asc" && order != "desc" {
			return "", errors.New("sort order must be 'asc' or 'desc'")
		}
		clauses = append(clauses, fmt.Sprintf("`%s` %s", s.Field, order))
	}
	return "ORDER BY " + strings.Join(clauses, ", "), nil
}

// buildLimitOffsetClause converts from/size to LIMIT/OFFSET
func buildLimitOffsetClause(from, size int) string {
	limit := 10 // Default limit
	if size > 0 {
		limit = size
	}
	offset := ""
	if from > 0 {
		offset = fmt.Sprintf(" OFFSET %d", from)
	}
	return fmt.Sprintf(" LIMIT %d%s", limit, offset)
}
