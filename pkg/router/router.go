package router

import (
	"github.com/gorilla/mux"
	"github.com/meiking/tidb-elaticsearch-service/pkg/handler"
	"github.com/meiking/tidb-elaticsearch-service/pkg/service"
)

// NewRouter creates a new HTTP router with registered routes
func NewRouter(
	searchService service.SearchService,
	countService service.CountService,
) *mux.Router {
	r := mux.NewRouter()

	r.Handle("/{index}/_search", handler.NewSearchHandler(searchService)).Methods("GET", "POST")
	r.Handle("/{index}/_count", handler.NewCountHandler(countService)).Methods("GET", "POST")

	r.PathPrefix("/").Handler(handler.NewPlaceholderHandler())

	return r
}
