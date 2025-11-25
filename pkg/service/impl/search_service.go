package impl

import (
	"errors"
	"log"
	"time"

	"github.com/meiking/tidb-elaticsearch-service/pkg/es"
	"github.com/meiking/tidb-elaticsearch-service/pkg/repository"
	"github.com/meiking/tidb-elaticsearch-service/pkg/service"
	"github.com/meiking/tidb-elaticsearch-service/pkg/service/converter"
)

// SearchServiceImpl is an implementation of the SearchService interface
type SearchServiceImpl struct {
	repo repository.Repository
}

// NewSearchService creates a new instance of SearchServiceImpl
func NewSearchService(repo repository.Repository) service.SearchService {
	return &SearchServiceImpl{
		repo: repo,
	}
}

// Search performs a search operation based on the given request
func (s *SearchServiceImpl) Search(index string, req es.SearchRequest) (*es.SearchResponse, error) {
	if index == "" {
		return nil, errors.New("index (TiDB table name) cannot be empty")
	}

	sql, args, err := converter.ConvertSearchToSQL(index, req)
	log.Printf("Query: %s\n", sql)
	if err != nil {
		return nil, errors.Join(errors.New("conversion from Elasticsearch request to SQL failed"), err)
	}

	_, rows, err := s.repo.Query(sql, args...)
	if err != nil {
		return nil, errors.Join(errors.New("execution of search query failed"), err)
	}

	response := &es.SearchResponse{
		Took: int(time.Since(time.Now()).Milliseconds()),
		Hits: es.HitsWrapper{
			Total: es.TotalHits{Value: len(rows)},
			Hits:  make([]es.Hit, 0, len(rows)),
		},
	}

	for _, row := range rows {
		response.Hits.Hits = append(response.Hits.Hits, es.Hit{
			Source: row,
		})
	}

	return response, nil
}
