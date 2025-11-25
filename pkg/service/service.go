package service

import (
	"github.com/meiking/tidb-elaticsearch-service/pkg/es"
)

// SearchService defines the interface for search operations
type SearchService interface {
	Search(index string, req es.SearchRequest) (*es.SearchResponse, error)
}

// CountService defines the interface for count operations
type CountService interface {
	Count(index string, req es.SearchRequest) (*es.CountResponse, error)
}
