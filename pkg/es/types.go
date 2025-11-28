package es

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"
)

// SearchRequest represents Elasticsearch-style search request, including TiDB credentials and dbname
type SearchRequest struct {
	Query          *QueryDSL  `json:"query,omitempty"`
	Sort           []SortItem `json:"sort,omitempty"`
	From           int        `json:"from,omitempty"`
	Size           int        `json:"size,omitempty"`
	Username       string     `json:"username"`        // TiDB username (from client request)
	Password       string     `json:"password"`        // TiDB password (from client request)
	ProjectRouting string     `json:"project_routing"` // TiDB database name (replaces config dbname)
}

func (s *SearchRequest) String() string {
	data, _ := json.Marshal(s)
	return string(data)
}

// QueryDSL represents the query part of an Elasticsearch request
type QueryDSL struct {
	Match map[string]MatchQuery `json:"match,omitempty"`
	Term  map[string]TermQuery  `json:"term,omitempty"`
	Bool  *BoolQuery            `json:"bool,omitempty"`
	Range map[string]RangeQuery `json:"range,omitempty"` // New: Range query
}

// RangeQuery represents an Elasticsearch range query (e.g., {"age": {"gte": 18, "lte": 30}})
type RangeQuery struct {
	Gte interface{} `json:"gte,omitempty"` // Greater than or equal to
	Gt  interface{} `json:"gt,omitempty"`  // Greater than
	Lte interface{} `json:"lte,omitempty"` // Less than or equal to
	Lt  interface{} `json:"lt,omitempty"`  // Less than
}

// BoolQuery represents an Elasticsearch boolean query
type BoolQuery struct {
	Must               []QueryDSL `json:"must,omitempty"`                 // AND conditions
	Should             []QueryDSL `json:"should,omitempty"`               // OR conditions (with min match)
	MustNot            []QueryDSL `json:"must_not,omitempty"`             // NOT conditions
	Filter             []QueryDSL `json:"filter,omitempty"`               // AND conditions (no scoring)
	MinimumShouldMatch int        `json:"minimum_should_match,omitempty"` // Min should clauses to match (default: 1)
}

// UnmarshalJSON handles both simple ("field": "query") and standard ("field": {"query": "query"}) formats
func (m *BoolQuery) UnmarshalJSON(data []byte) error {
	// Case 1: Simple format (direct string value)
	var simpleQuery struct {
		Must               []QueryDSL  `json:"must,omitempty"`
		Should             []QueryDSL  `json:"should,omitempty"`
		MustNot            []QueryDSL  `json:"must_not,omitempty"`
		Filter             []QueryDSL  `json:"filter,omitempty"`
		MinimumShouldMatch interface{} `json:"minimum_should_match,omitempty"`
	}
	if err := json.Unmarshal(data, &simpleQuery); err != nil {
		return errors.Join(errors.New("can not Unmarshal to BoolQuery:"+string(data)), err)
	}

	m.Must = simpleQuery.Must
	m.Should = simpleQuery.Should
	m.MustNot = simpleQuery.MustNot
	m.Filter = simpleQuery.Filter
	m.MinimumShouldMatch = 1

	// Handle MinimumShouldMatch which can be string or int
	if simpleQuery.MinimumShouldMatch == nil {
		return nil
	}

	if minStr, ok := simpleQuery.MinimumShouldMatch.(string); ok {
		num, err := strconv.ParseInt(minStr, 10, 64)
		if err != nil {
			return nil
		}
		m.MinimumShouldMatch = int(num)
	}

	if minInt, ok := simpleQuery.MinimumShouldMatch.(float64); ok {
		m.MinimumShouldMatch = int(minInt)
	}

	return nil
}

// MatchQuery represents an Elasticsearch match query
type MatchQuery struct {
	Query interface{} `json:"query"`
}

// UnmarshalJSON handles both simple ("field": "query") and standard ("field": {"query": "query"}) formats
func (m *MatchQuery) UnmarshalJSON(data []byte) error {
	// Case 1: Simple format (direct string value)
	var simpleQuery interface{}
	if err := json.Unmarshal(data, &simpleQuery); err == nil {
		m.Query = simpleQuery
		return nil
	}

	// Case 2: Standard format (object with "query" field)
	var standardQuery MatchQuery
	if err := json.Unmarshal(data, &standardQuery); err != nil {
		return errors.Join(errors.New("invalid match query format"), err)
	}
	m.Query = standardQuery.Query
	return nil
}

// TermQuery represents an Elasticsearch term query
type TermQuery struct {
	Value interface{} `json:"value"`
}

// UnmarshalJSON handles both simple ("field": "value") and standard ("field": {"value": "value"}) formats
func (t *TermQuery) UnmarshalJSON(data []byte) error {
	var simpleValue interface{}
	if err := json.Unmarshal(data, &simpleValue); err == nil {
		t.Value = simpleValue
	}

	if mapVal, ok := simpleValue.(map[string]interface{}); ok {
		if val, exists := mapVal["value"]; exists {
			t.Value = val
		}
	}

	return nil
}

// SortItem represents a single sort condition (parses both formats)
type SortItem struct {
	Field string              `json:"field"` // Field name (extracted during unmarshalling)
	Order string              `json:"order"` // Sort direction ("asc" or "desc")
	Items map[string]SortItem `json:"items"` // For parsing complex sort formats
}

// UnmarshalJSON customizes parsing for Elasticsearch sort formats
func (s *SortItem) UnmarshalJSON(data []byte) error {
	// Case 1: Simple format (string field name, default order "desc")
	var field string
	if err := json.Unmarshal(data, &field); err == nil {
		s.Field = strings.ToLower(field)
		s.Order = "desc"
		return nil
	}

	// Case 2: Standard format (object with field name as key and order as value)
	var item map[string]string
	if err := json.Unmarshal(data, &item); err == nil {
		if len(item) != 1 {
			return errors.New("invalid sort item format(case2): " + string(data))
		}
		for field, order := range item {
			if order != "asc" && order != "desc" {
				return errors.New("sort order must be 'asc' or 'desc'")
			}
			s.Field = strings.ToLower(field)
			s.Order = strings.ToLower(order)
		}
		return nil
	}

	// Case 3: Standard format {"key" : {"order": "asc"/"desc"}}
	var itemsMap map[string]SortItem
	if err := json.Unmarshal(data, &itemsMap); err == nil {
		for _, orderStruct := range itemsMap {
			if orderStruct.Order != "asc" && orderStruct.Order != "desc" {
				return errors.New("sort order must be 'asc' or 'desc'")
			}
		}

		s.Items = itemsMap
		return nil
	}

	return errors.New("invalid sort item format: " + string(data))
}

// SearchResponse represents an Elasticsearch search response
type SearchResponse struct {
	Took     int         `json:"took"`
	Hits     HitsWrapper `json:"hits"`
	TimedOut bool        `json:"timed_out"`
	Shards   ShardsInfo  `json:"_shards"`
}

func (s *SearchResponse) String() string {
	data, _ := json.Marshal(s)
	return string(data)
}

type ShardsInfo struct {
	Total      int `json:"total"`
	Successful int `json:"successful"`
	Skipped    int `json:"skipped"`
	Failed     int `json:"failed"`
}

// HitsWrapper contains the hits from the search response
type HitsWrapper struct {
	Total    TotalHits `json:"total"`
	MaxScore float64   `json:"max_score"`
	Hits     []Hit     `json:"hits"`
}

// TotalHits represents the total number of hits
type TotalHits struct {
	Value    int64  `json:"value"`
	Relation string `json:"relation"`
}

// Hit represents a single search result
type Hit struct {
	Index     string                 `json:"_index"`
	Type      string                 `json:"_type"`
	ID        string                 `json:"_id"`
	Score     float64                `json:"_score"`
	Source    map[string]interface{} `json:"_source"`
	InnerHits map[string]interface{} `json:"inner_hits,omitempty"`
}

// CountResponse represents count response
type CountResponse struct {
	Count int64 `json:"count"` // Total matching documents
	Took  int   `json:"took"`  // Time taken in milliseconds
}
