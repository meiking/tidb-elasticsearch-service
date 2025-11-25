package impl

import (
	"errors"

	"github.com/meiking/tidb-elaticsearch-service/pkg/es"
	"github.com/meiking/tidb-elaticsearch-service/pkg/repository"
	"github.com/meiking/tidb-elaticsearch-service/pkg/service"
	"github.com/meiking/tidb-elaticsearch-service/pkg/service/converter"
)

// CountServiceImpl is an implementation of the CountService interface
type CountServiceImpl struct {
	repo repository.Repository
}

// NewCountService creates a new instance of CountServiceImpl
func NewCountService(repo repository.Repository) service.CountService {
	return &CountServiceImpl{
		repo: repo,
	}
}

// Count performs a count operation based on the given request
func (s *CountServiceImpl) Count(index string, req es.SearchRequest) (*es.CountResponse, error) {
	if index == "" {
		return nil, errors.New("index (TiDB table name) cannot be empty")
	}

	sql, args, err := converter.ConvertCountToSQL(index, req)
	if err != nil {
		return nil, errors.Join(errors.New("conversion from Elasticsearch request to SQL failed"), err)
	}

	count, err := s.repo.Count(sql, args...)
	if err != nil {
		return nil, errors.Join(errors.New("execution of count query failed"), err)
	}

	return &es.CountResponse{
		Count: int(count),
	}, nil
}
