package converter

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/meiking/tidb-elasticsearch-service/pkg/es"
	"github.com/meiking/tidb-elasticsearch-service/pkg/middleware"
	"github.com/meiking/tidb-elasticsearch-service/pkg/utils"
)

// ConvertSearchToSQL converts an Elasticsearch search request to TiDB SQL
func ConvertSearchToSQL(ctx context.Context, index string, useIndex *string, req es.SearchRequest) (sql string, args []interface{}, err error) {
	traceID := middleware.GetTraceID(ctx)
	sql = fmt.Sprintf("SELECT * FROM `%s`", index)
	if useIndex != nil && *useIndex != "" {
		sql = fmt.Sprintf("%s USE INDEX(`%s`)", sql, *useIndex)
	}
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
	log.Printf("[TRACE-ID: %s] Successfully generated search SQL | Data SQL: %s | Args: %v", traceID, sql, utils.JsonString(args))

	return sql, args, nil
}

// ConvertCountToSQL converts an Elasticsearch count request to TiDB SQL
func ConvertCountToSQL(ctx context.Context, index string, useIndex *string, req es.SearchRequest) (sql string, args []interface{}, err error) {
	traceID := middleware.GetTraceID(ctx)
	sql = fmt.Sprintf("SELECT COUNT(*) FROM `%s`", index)
	if useIndex != nil && *useIndex != "" {
		sql = fmt.Sprintf("%s USE INDEX(`%s`)", sql, *useIndex)
	}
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
	log.Printf("[TRACE-ID: %s] Successfully generated count SQL | SQL: %s | Args: %v", traceID, sql, utils.JsonString(args))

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

// ConvertRowsToSearchResponse converts sql.Rows to ES-style SearchResponse
// totalCount: Total hits (from COUNT SQL execution)
// took: Time elapsed in milliseconds (from service layer)
func ConvertRowsToSearchResponse(ctx context.Context, rows *sql.Rows, totalCount int64, took int) (*es.SearchResponse, error) {
	traceID := middleware.GetTraceID(ctx)

	defer rows.Close()

	// Get column names from rows
	columns, err := rows.Columns()
	if err != nil {
		return nil, errors.Join(errors.New("failed to get column names from rows"), err)
	}

	// Prepare hit list
	var hits []es.Hit

	// Create a slice to hold values for each row (interface{} for dynamic types)
	values := make([]interface{}, len(columns))
	valuePtrs := make([]interface{}, len(columns))
	for i := range values {
		valuePtrs[i] = &values[i]
	}

	// Iterate over rows
	for rows.Next() {
		// Scan row values into valuePtrs
		if err := rows.Scan(valuePtrs...); err != nil {
			return nil, errors.Join(errors.New("failed to scan row data"), err)
		}

		// Map column names to values
		source := make(map[string]interface{})
		for i, col := range columns {
			val := values[i]
			// Handle NULL values (convert sql.Null* types to native types)
			source[col] = normalizeSQLValue(val)
		}

		// Add to hits
		hits = append(hits, es.Hit{Source: source})
	}

	// Check for row iteration errors
	if err := rows.Err(); err != nil {
		return nil, errors.Join(errors.New("error iterating over rows"), err)
	}

	// Build final response
	response := &es.SearchResponse{
		Took: took,
		Hits: es.HitsWrapper{
			Total: es.TotalHits{
				Value:    totalCount,
				Relation: "eq", // "eq" means "equal to" (ES-compatible)
			},
			Hits: hits,
		},
	}

	log.Printf("[TRACE-ID: %s] Successfully converted %d rows to response hits", traceID, len(hits))

	return response, nil
}

// normalizeSQLValue converts sql.Null* types to native Go types (handles NULL)
func normalizeSQLValue(val interface{}) interface{} {
	switch v := val.(type) {
	case *sql.NullString:
		if v.Valid {
			return v.String
		}
		return nil
	case *sql.NullInt64:
		if v.Valid {
			return v.Int64
		}
		return nil
	case *sql.NullFloat64:
		if v.Valid {
			return v.Float64
		}
		return nil
	case *sql.NullBool:
		if v.Valid {
			return v.Bool
		}
		return nil
	case *sql.NullTime:
		if v.Valid {
			return v.Time.Format(time.RFC3339) // Standardize time format (ES-compatible)
		}
		return nil
	default:
		// For native types (string, int64, float64, etc.), return as-is
		return val
	}
}
