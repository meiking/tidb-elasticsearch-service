# TiDB Elasticsearch Service

A Go service that provides Elasticsearch-compatible REST API endpoints for TiDB. It translates Elasticsearch queries to TiDB SQL and returns Elasticsearch-style responses.

## Features

- Supports Elasticsearch's `/{index}/_search` and `/{index}/_count` endpoints
- Configurable TiDB connection pool
- Easy to deploy and run

## Project Structure
```
tidb-elaticsearch-service/
├── cmd/
│   └── server/
│       └── main.go                # Entry point (dependency injection, service startup)
├── pkg/
│   ├── config/                    # Configuration parsing (unchanged)
│   ├── handler/                   # HTTP handlers (input/output only)
│   │   ├── search_handler.go      # Search endpoint handler
│   │   ├── count_handler.go       # Count endpoint handler
│   │   └── placeholder_handler.go # Placeholder for unimplemented endpoints
│   ├── router/                    # Route registration (adjusted to depend on service interfaces)
│   ├── tidb/                      # TiDB client (unchanged, provides DB connection)
│   ├── es/                        # ES data structures (unchanged)
│   ├── repository/                # Data access layer (encapsulates TiDB queries)
│   │   └── repository.go          # Repository interface and TiDB implementation
│   └── service/                   # Business service layer
│       ├── service.go             # SearchService/CountService interface definitions
│       ├── impl/                  # Service implementations
│       │   ├── search_service.go  # Search service implementation
│       │   └── count_service.go   # Count service implementation
│       └── converter/             # ES → SQL conversion logic
│           └── sql_converter.go   # Original es.Convert logic migrated here
├── samples/                       # Sample clients (unchanged)
├── Makefile                       # Build scripts (unchanged)
├── go.mod                         # Dependency management (added repository-related)
└── README.md                      # Documentation (added layering explanation)
```

## Prerequisites

- Go 1.21+
- TiDB server (local or remote)
- Git

## Installation

### 1. Clone the repository

```bash
git clone https://github.com/meiking/tidb-elaticsearch-service.git
cd tidb-elaticsearch-service