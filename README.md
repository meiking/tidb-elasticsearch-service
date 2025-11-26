# TiDB-ES Compatible Service
A lightweight service that provides Elasticsearch-style search/count APIs for TiDB, supporting multi-user connection pooling.

## Core Features
1. **ES-Compatible APIs**: Support `_search` and `_count` endpoints with ES-style query DSL.
2. **Multi-User Connection Pool**: Cache TiDB connections per `username+password+dbname` (via SHA256+salt).
3. **Traceable Logging**: Unique `trace-id` for each request (passed in context, logged in all stages).
