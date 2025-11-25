package converter

import (
	"errors"
	"fmt"
	"strings"

	"github.com/meiking/tidb-elaticsearch-service/pkg/es"
)

// ConvertSearchToSQL converts an Elasticsearch search request to TiDB SQL
func ConvertSearchToSQL(index string, req es.SearchRequest) (sql string, args []interface{}, err error) {
	sql = fmt.Sprintf("SELECT * FROM `%s`", index)
	var whereClause string

	if req.Query != nil {
		whereClause, args, err = buildWhereClause(*req.Query)
		if err != nil {
			return "", nil, errors.Join(errors.New("failed to build the WHERE clause"), err)
		}
	}

	if whereClause != "" {
		sql += " WHERE " + whereClause
	}

	if len(req.Sort) > 0 {
		sortClause, err := buildSortClause(req.Sort)
		if err != nil {
			return "", nil, errors.Join(errors.New("failed to build the sort clause"), err)
		}
		sql += " " + sortClause
	}

	sql += buildLimitOffsetClause(req.From, req.Size)

	return sql, args, nil
}

// ConvertCountToSQL converts an Elasticsearch count request to TiDB SQL
func ConvertCountToSQL(index string, req es.SearchRequest) (sql string, args []interface{}, err error) {
	sql = fmt.Sprintf("SELECT COUNT(*) FROM `%s`", index)
	var whereClause string

	if req.Query != nil {
		whereClause, args, err = buildWhereClause(*req.Query)
		if err != nil {
			return "", nil, errors.Join(errors.New("failed to build the WHERE clause"), err)
		}
	}

	if whereClause != "" {
		sql += " WHERE " + whereClause
	}

	return sql, args, nil
}

// buildWhereClause recursively converts QueryDSL to a WHERE clause fragment
func buildWhereClause(q es.QueryDSL) (string, []interface{}, error) {
	// 1. Handle Term queries
	if len(q.Term) > 0 {
		return buildTermClause(q.Term)
	}

	// 2. Handle Match queries
	if len(q.Match) > 0 {
		return buildMatchClause(q.Match)
	}

	// 3. Handle Bool queries
	if q.Bool != nil {
		return buildBoolClause(q.Bool)
	}

	// 4. Handle Range queries (new)
	if len(q.Range) > 0 {
		return buildRangeClause(q.Range)
	}

	return "", nil, errors.New("no valid query type (support term, match, bool, range)")
}

// buildRangeClause converts a RangeQuery to SQL conditions
func buildRangeClause(rangeMap map[string]es.RangeQuery) (string, []interface{}, error) {
	var fieldClauses []string // Clauses for each range field (e.g., "(`age` >= ? AND `age` < ?)")
	var allArgs []interface{} // All parameters for the range conditions

	// Iterate over each field in the Range query (e.g., "age", "created_at")
	for field, rangeCond := range rangeMap {
		var opClauses []string      // Conditions for a single field (e.g., "`age` >= ?", "`age` < ?")
		var fieldArgs []interface{} // Parameters for the current field

		safeField := sanitizeFieldName(field)
		// Add conditions based on range operators
		if rangeCond.Gte != nil {
			opClauses = append(opClauses, fmt.Sprintf("`%s` >= ?", safeField))
			fieldArgs = append(fieldArgs, rangeCond.Gte)
		}
		if rangeCond.Gt != nil {
			opClauses = append(opClauses, fmt.Sprintf("`%s` > ?", safeField))
			fieldArgs = append(fieldArgs, rangeCond.Gt)
		}
		if rangeCond.Lte != nil {
			opClauses = append(opClauses, fmt.Sprintf("`%s` <= ?", safeField))
			fieldArgs = append(fieldArgs, rangeCond.Lte)
		}
		if rangeCond.Lt != nil {
			opClauses = append(opClauses, fmt.Sprintf("`%s` < ?", safeField))
			fieldArgs = append(fieldArgs, rangeCond.Lt)
		}

		// Validate: At least one operator is required for the field
		if len(opClauses) == 0 {
			return "", nil, fmt.Errorf("range query for field `%s` has no valid operators (gte/gt/lte/lt)", field)
		}

		// Combine operators for the field with AND (e.g., "`age` >= ? AND `age` < ?")
		fieldClause := fmt.Sprintf("(%s)", strings.Join(opClauses, " AND "))
		fieldClauses = append(fieldClauses, fieldClause)
		allArgs = append(allArgs, fieldArgs...)
	}

	// Validate: At least one field is required in the Range query
	if len(fieldClauses) == 0 {
		return "", nil, errors.New("range query has no valid fields")
	}

	// Combine all field clauses with AND (e.g., "(`age` >= ? AND `age` < ?) AND (`created_at` >= ?)")
	return strings.Join(fieldClauses, " AND "), allArgs, nil
}

// buildTermClause builds the SQL fragment for term queries
func buildTermClause(term map[string]es.TermQuery) (string, []interface{}, error) {
	var clauses []string
	var args []interface{}
	for field, t := range term {
		clauses = append(clauses, fmt.Sprintf("`%s` = ?", sanitizeFieldName(field)))
		args = append(args, t.Value)
	}
	return strings.Join(clauses, " AND "), args, nil
}

// buildMatchClause builds the SQL fragment for match queries
func buildMatchClause(match map[string]es.MatchQuery) (string, []interface{}, error) {
	var clauses []string
	var args []interface{}
	for field, m := range match {
		clauses = append(clauses, fmt.Sprintf("`%s` LIKE ?", sanitizeFieldName(field)))
		args = append(args, fmt.Sprintf("%%%s%%", m.Query))
	}
	return strings.Join(clauses, " AND "), args, nil
}

// buildBoolClause builds the SQL fragment for boolean queries
func buildBoolClause(b *es.BoolQuery) (string, []interface{}, error) {
	var boolClauses []string
	var allArgs []interface{}

	mustSQL, mustArgs, err := processClauseGroup(b.Must, "AND")
	if err != nil {
		return "", nil, errors.Join(errors.New("error processing the must clause"), err)
	}
	if mustSQL != "" {
		boolClauses = append(boolClauses, fmt.Sprintf("(%s)", mustSQL))
		allArgs = append(allArgs, mustArgs...)
	}

	filterSQL, filterArgs, err := processClauseGroup(b.Filter, "AND")
	if err != nil {
		return "", nil, errors.Join(errors.New("error processing the filter clause"), err)
	}
	if filterSQL != "" {
		boolClauses = append(boolClauses, fmt.Sprintf("(%s)", filterSQL))
		allArgs = append(allArgs, filterArgs...)
	}

	shouldSQL, shouldArgs, err := processShouldClause(b.Should, b.MinimumShouldMatch)
	if err != nil {
		return "", nil, errors.Join(errors.New("error processing the should clause"), err)
	}
	if shouldSQL != "" {
		boolClauses = append(boolClauses, fmt.Sprintf("(%s)", shouldSQL))
		allArgs = append(allArgs, shouldArgs...)
	}

	mustNotSQL, mustNotArgs, err := processClauseGroup(b.MustNot, "AND")
	if err != nil {
		return "", nil, errors.Join(errors.New("error processing the must_not clause"), err)
	}
	if mustNotSQL != "" {
		boolClauses = append(boolClauses, fmt.Sprintf("NOT (%s)", mustNotSQL))
		allArgs = append(allArgs, mustNotArgs...)
	}

	if len(boolClauses) == 0 {
		return "", nil, nil
	}

	return strings.Join(boolClauses, " AND "), allArgs, nil
}

// processClauseGroup processes a group of clauses and joins them with the specified joiner
func processClauseGroup(group []es.QueryDSL, joiner string) (string, []interface{}, error) {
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

// processShouldClause processes the should clauses and handles the minimum_should_match parameter
func processShouldClause(should []es.QueryDSL, minShould int) (string, []interface{}, error) {
	if len(should) == 0 {
		return "", nil, nil
	}

	if minShould <= 0 {
		minShould = 1
	}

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

	switch {
	case minShould == 1:
		return strings.Join(subClauses, " OR "), allArgs, nil
	case minShould > 1 && minShould <= len(subClauses):
		combinations := generateCombinations(subClauses, minShould)
		return strings.Join(combinations, " OR "), allArgs, nil
	default:
		return "", nil, fmt.Errorf("minimum_should_match=%d exceeds the number of should clauses (%d)", minShould, len(subClauses))
	}
}

// generateCombinations generates all combinations of k elements from the given items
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

// buildSortClause builds the ORDER BY clause for the SQL query
func buildSortClause(sort []es.SortItem) (string, error) {
	if len(sort) == 0 {
		return "", nil
	}
	var clauses []string
	for _, s := range sort {
		for field, item := range s.Items {
			clauses = append(clauses, fmt.Sprintf("`%s` %s", sanitizeFieldName(field), item.Order))
		}

		if s.Field == "" || s.Order == "" {
			continue
		}
		order := strings.ToLower(s.Order)
		clauses = append(clauses, fmt.Sprintf("`%s` %s", sanitizeFieldName(s.Field), order))
	}
	return "ORDER BY " + strings.Join(clauses, ", "), nil
}

// buildLimitOffsetClause builds the LIMIT and OFFSET clauses for the SQL query
func buildLimitOffsetClause(from, size int) string {
	limit := 10
	if size > 0 {
		limit = size
	}
	offset := ""
	if from > 0 {
		offset = fmt.Sprintf(" OFFSET %d", from)
	}
	return fmt.Sprintf(" LIMIT %d%s", limit, offset)
}

var forbiddenChars = map[rune]bool{
	'`':  true,
	'/':  true,
	'\\': true,
	';':  true,
	'\'': true,
	'"':  true,
}

func sanitizeFieldName(field string) string {
	return strings.Map(func(r rune) rune {
		if forbiddenChars[r] {
			return -1
		}
		return r
	}, field)
}
