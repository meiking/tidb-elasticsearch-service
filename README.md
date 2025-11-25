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
│   ├── config/                    # Configuration parsing
│   ├── handler/                   # HTTP handlers
│   │   ├── search_handler.go      # Search endpoint handler
│   │   ├── count_handler.go       # Count endpoint handler
│   │   └── placeholder_handler.go # Placeholder for unimplemented endpoints
│   ├── router/                    # Route registration
│   ├── tidb/                      # TiDB client
│   ├── es/                        # ES data structures
│   ├── repository/                # Data access layer
│   │   └── repository.go          # Repository interface and TiDB implementation
│   └── service/                   # Business service layer
│       ├── service.go             # SearchService/CountService interface definitions
│       ├── impl/                  # Service implementations
│       │   ├── search_service.go  # Search service implementation
│       │   └── count_service.go   # Count service implementation
│       └── converter/             # ES → SQL conversion logic
│           └── sql_converter.go   # Original es.Convert logic migrated here
├── samples/                       # Sample clients
├── Makefile                       # Build scripts
├── go.mod                         # Dependency management
└── README.md                      # Documentation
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