# Rdata-Sidecar Architecture Documentation

## 1. Project Overview

Rdata-Sidecar is a capability extension layer for RdataStation, providing process-isolated services that the main application cannot or prefers not to integrate directly. It operates as an independent Go binary managed by the Tauri Sidecar mechanism.

### 1.1 Core Objectives

1. **JVM Isolation**: Encapsulate Java Virtual Machine complexity for JDBC-based database connections (Oracle, DB2, etc.) without polluting the main Rust application
2. **Crash Containment**: Process-level isolation ensures Sidecar crashes do not affect the stability of RdataStation's core
3. **Hot Update Capability**: Independent binary allows updating connectors and services without reinstalling the main application
4. **Performance Optimization**: Offload heavy computations (LSP, JDBC bridge) to separate processes, preventing UI thread blocking

### 1.2 Positioning in Tech Stack

```
┌──────────────────────────────────────────────────────┐
│                  RdataStation Main                    │
│  ┌─────────────┐     JSON-RPC     ┌────────────────┐ │
│  │  Rust Core  │ ◄─────────────► │  Go Sidecar    │ │
│  │  (Tauri)    │   localhost:N    │                │ │
│  └─────────────┘                  ├────────────────┤ │
│                                   │ • JDBC Bridge  │ │
│                                   │ • LSP Service  │ │
│                                   │ • Connectors   │ │
│                                   └────────────────┘ │
└──────────────────────────────────────────────────────┘
```

---

## 2. Architecture Design

### 2.1 Four-Layer Microkernel Alignment

Rdata-Sidecar aligns with RdataStation's four-layer microkernel architecture:

| Layer | RdataStation Core | Rdata-Sidecar |
|-------|-------------------|---------------|
| **Presentation** | Vue 3 UI components | N/A (headless service) |
| **View** | IVM five-layer architecture | N/A |
| **Core** | Rust DBI, SmartPool, Arrow transport | Go HTTP server, JSON-RPC router |
| **Data** | SQLite (metadata) + DuckDB (analytics) | JDBC drivers, native Go DB drivers |

### 2.2 Module Structure

```
rdata-sidecar/
├── main.go                      # Entry point: lifecycle management
├── internal/
│   ├── server/                  # HTTP server + JSON-RPC routing
│   │   └── server.go            # Request dispatch, error handling
│   ├── jdbc/                    # JDBC bridge module
│   │   └── service.go           # JVM integration (placeholder for Go-Java bridge)
│   ├── lsp/                     # Language Server Protocol module
│   │   └── service.go           # SQL formatting, validation, completion
│   ├── connectors/              # Native Go database drivers
│   │   └── service.go           # MySQL, PostgreSQL, SQLite connectors
│   └── common/                  # Shared utilities
│       ├── errors.go            # Error codes, SidecarError type
│       ├── rpc.go               # JSON-RPC request/response types
│       ├── logger.go            # Structured JSON logging
│       ├── constants.go         # Shared constants
│       └── service.go           # Service interface definition
└── cmd/                         # Subcommand entry points (future)
```

### 2.3 Service Interface Contract

All modules implement the `common.Service` interface:

```go
type Service interface {
    Name() string          // Module identifier for logging
    Start() error          // Initialization logic
    Stop() error           // Graceful shutdown
    RegisterRoutes(func(method string, handler HandlerFunc))  // RPC registration
}
```

This contract ensures:
- **Uniform lifecycle management**: Main program starts/stops all modules consistently
- **Loose coupling**: Modules register their own RPC handlers without server knowledge
- **Extensibility**: New modules can be added by implementing this interface

---

## 3. Communication Protocol

### 3.1 JSON-RPC 2.0 over HTTP

**Request Format:**
```json
{
  "jsonrpc": "2.0",
  "method": "module.action",
  "params": {...},
  "id": 1
}
```

**Success Response:**
```json
{
  "jsonrpc": "2.0",
  "result": {...},
  "id": 1
}
```

**Error Response:**
```json
{
  "jsonrpc": "2.0",
  "error": {
    "code": -32600,
    "message": "Error description",
    "data": "Optional details"
  },
  "id": 1
}
```

### 3.2 Port Discovery Mechanism

1. Rust Core executes: `./rdata-sidecar`
2. Go Sidecar listens on `localhost:0` (random available port)
3. Go Sidecar outputs port number to stdout: `5268\n`
4. Rust Core reads stdout, parses port number
5. Rust Core establishes HTTP connection to `http://localhost:5268/rpc`

### 3.3 Error Code Allocation

| Range | Module | Description |
|-------|--------|-------------|
| -32700 | Standard | Parse error |
| -32600 | Standard | Invalid request |
| -32601 | Standard | Method not found |
| -32603 | Standard | Internal error |
| -32000 to -32019 | JDBC | Connection, query, initialization errors |
| -32020 to -32039 | LSP | Format, parse, completion errors |
| -32040 to -32059 | Connectors | Connector not found, connection, query errors |

---

## 4. Module Relationships

### 4.1 Dependency Graph

```
                    ┌──────────────┐
                    │   main.go    │
                    │  (orchestrator)│
                    └──────┬───────┘
                           │ creates
              ┌────────────┼────────────┐
              ▼            ▼            ▼
        ┌──────────┐ ┌──────────┐ ┌──────────┐
        │  jdbc/   │ │  lsp/    │ │connectors│
        │ Service  │ │ Service  │ │ Service  │
        └──────────┘ └──────────┘ └──────────┘
              │            │            │
              └────────────┼────────────┘
                           │ registers routes
                           ▼
                    ┌──────────────┐
                    │  server/     │
                    │  HTTP Router │
                    └──────────────┘
                           │
                           ▼
                    ┌──────────────┐
                    │   common/    │
                    │  (shared)    │
                    └──────────────┘
```

### 4.2 Module Responsibilities

#### 4.2.1 JDBC Module (`internal/jdbc/`)

**Purpose**: Bridge to Java-based JDBC drivers for traditional enterprise databases

**RPC Methods**:
- `jdbc.test_connection`: Validate database connectivity
- `jdbc.execute_query`: Execute parameterized SQL queries
- `jdbc.list_tables`: Enumerate database tables
- `jdbc.get_table_schema`: Retrieve column metadata

**Technical Challenges**:
- Go cannot directly call Java; requires JNI or subprocess communication
- JVM startup overhead (~2-5 seconds) necessitates connection pooling
- Driver JAR files must be downloaded and managed independently

**Future Implementation**:
- Integrate [go-jni](https://github.com/timob/go-jni) or spawn Java subprocess
- Implement connection pool with idle timeout
- Lazy-load JDBC drivers on first use

#### 4.2.2 LSP Module (`internal/lsp/`)

**Purpose**: Provide SQL language intelligence features

**RPC Methods**:
- `lsp.format_sql`: Format SQL with configurable dialect and style
- `lsp.validate_sql`: Syntax validation and error detection
- `lsp.get_completions`: Context-aware code completion

**Technical Approach**:
- Use existing Go SQL parsers (e.g., [xwb1989/sqlparser](https://github.com/xwb1989/sqlparser))
- Support multiple dialects: MySQL, PostgreSQL, Oracle, SQL Server
- Cache schema metadata for intelligent completion

**Future Implementation**:
- Integrate SQL formatter library
- Build AST-based validator
- Implement completion engine with schema awareness

#### 4.2.3 Connectors Module (`internal/connectors/`)

**Purpose**: High-performance native Go database drivers as JDBC alternative

**RPC Methods**:
- `connectors.list_available`: List supported database types
- `connectors.test_connection`: Test native driver connectivity
- `connectors.execute_query`: Execute queries with parameterized statements
- `connectors.list_tables`: Enumerate tables via native driver

**Supported Drivers** (future):
- MySQL: [go-sql-driver/mysql](https://github.com/go-sql-driver/mysql)
- PostgreSQL: [lib/pq](https://github.com/lib/pq)
- SQLite: [modernc.org/sqlite](https://modernc.org/sqlite)
- DuckDB: [duckdb/duckdb-go](https://github.com/duckdb/duckdb-go)

**Advantages over JDBC**:
- No JVM dependency
- Lower memory footprint
- Faster startup and query execution
- Simpler deployment (single binary)

---

## 5. Data Flow

### 5.1 Request Lifecycle

```
1. Rust Core
   └─► POST http://localhost:{port}/rpc
       Body: {"jsonrpc":"2.0","method":"jdbc.test_connection","params":{...},"id":1}

2. Go Sidecar (server/server.go)
   ├─► Decode JSON-RPC request
   ├─► Validate jsonrpc version == "2.0"
   ├─► Lookup handler by method name
   ├─► Execute handler(ctx, params)
   └─► Encode response

3. Module Handler (e.g., jdbc/service.go)
   ├─► Unmarshal params to typed struct
   ├─► Validate business logic
   ├─► Execute operation (e.g., JDBC connection test)
   └─► Return result or SidecarError

4. Rust Core
   └─► Parse JSON-RPC response
       ├─► If success: update UI with result
       └─► If error: display error message
```

### 5.2 Logging Flow

```
Go Sidecar
  └─► slog.NewJSONHandler(os.Stdout)
      └─► JSON log line to stdout
          Example: {"time":"2026-05-13T09:41:43Z","level":"INFO","msg":"server starting","source":"go-sidecar","port":5268}

Tauri Sidecar
  └─► Captures stdout stream
      └─► Forwards to Rust logging system
          └─► Optional: write to log file, display in dev console
```

---

## 6. Security Considerations

### 6.1 Network Isolation

- **Binding**: Only listen on `localhost` (127.0.0.1), never expose to external network
- **Port Randomization**: Use port `0` to avoid predictable port conflicts
- **No Authentication**: Trust model assumes only Rust Core can connect (same machine, same user)

### 6.2 Input Validation

- **All RPC parameters are untrusted**: Validate types, ranges, and formats before processing
- **SQL Injection Prevention**: Use parameterized queries exclusively; never concatenate user input into SQL strings
- **Path Traversal Prevention**: Sanitize file paths in connector configurations

### 6.3 Sensitive Data Handling

- **Password Redaction**: Never log passwords or full connection strings
- **Log Sanitization**: Replace sensitive fields with `***` before logging
- **Memory Safety**: Clear password buffers after use (Go garbage collection makes this challenging; document as known limitation)

---

## 7. Performance Optimization

### 7.1 Connection Pooling

**JDBC Module**:
- Maintain pool of active JDBC connections
- Configurable max pool size and idle timeout
- Pre-warm connections for frequently used databases

**Connectors Module**:
- Leverage Go's `database/sql` connection pool
- Tune `SetMaxOpenConns`, `SetMaxIdleConns`, `SetConnMaxLifetime`

### 7.2 Lazy Loading

- Download JDBC drivers on first use, not at startup
- Defer LSP parser initialization until first format/validate request
- Cache schema metadata to avoid repeated database queries

### 7.3 Asynchronous Operations

- Run long-running operations (large queries, driver downloads) in goroutines
- Return task IDs for polling-based progress tracking (future enhancement)
- Use context cancellation for timeout handling

---

## 8. Extension Mechanisms

### 8.1 Adding New Modules

1. Create package under `internal/<module_name>/`
2. Implement `common.Service` interface:
   ```go
   type Service struct {
       logger *slog.Logger
   }

   func (s *Service) Name() string { return "<module_name>" }
   func (s *Service) Start() error { /* init */ return nil }
   func (s *Service) Stop() error { /* cleanup */ return nil }
   func (s *Service) RegisterRoutes(register func(string, common.HandlerFunc)) {
       register("<module_name>.action", s.handleAction)
   }
   ```
3. Initialize and register in `main.go`:
   ```go
   moduleService := <module_name>.NewService(logger)
   moduleService.Start()
   moduleService.RegisterRoutes(srv.RegisterHandler)
   ```

### 8.2 Dynamic Connector Registration

Future enhancement: Load connector plugins from configuration file

```yaml
# config/connectors.yaml
connectors:
  - name: oracle
    type: jdbc
    driver_class: oracle.jdbc.OracleDriver
    jar_path: /path/to/ojdbc8.jar
  - name: mysql
    type: native
    driver: mysql
    import: github.com/go-sql-driver/mysql
```

Sidecar reads config at startup and dynamically registers available connectors.

---

## 9. Testing Strategy

### 9.1 Unit Tests

- **Coverage Target**: 80%+ for core modules (jdbc, lsp, connectors)
- **Mock Dependencies**: Use interfaces for database connections, enabling mock implementations
- **Test Naming**: `Test<Function><Scenario>` (e.g., `TestOracleConnect_InvalidCredentials`)

### 9.2 Integration Tests

- **Location**: `internal/test/` directory
- **Execution**: `go test -tags=integration ./internal/test/...`
- **Requirements**: Real database instances (use Docker containers for CI/CD)
- **Scope**: End-to-end RPC request → database operation → response validation

### 9.3 Performance Tests

- **Benchmark Connection Pool**: Measure throughput and latency under concurrent load
- **Benchmark Query Execution**: Compare JDBC vs native connector performance
- **Memory Profiling**: Detect leaks in long-running Sidecar processes

---

## 10. Deployment Model

### 10.1 Binary Distribution

- **Single Executable**: `go build` produces standalone binary
- **No Runtime Dependencies**: Except JVM for JDBC module (downloaded on-demand)
- **Cross-Compilation**: Build for Linux, macOS, Windows via `GOOS/GOARCH` flags

### 10.2 Version Management

- **Semantic Versioning**: `v{major}.{minor}.{patch}`
- **Git Tags**: Release tags trigger GitHub Actions build pipeline
- **Version Negotiation**: Sidecar outputs version on startup; Rust Core checks compatibility

### 10.3 Update Strategy

- **Independent Updates**: Sidecar binary can be replaced without reinstalling RdataStation
- **Backward Compatibility**: Maintain API compatibility within major versions
- **Deprecation Policy**: Announce breaking changes one minor version in advance

---

## 11. Monitoring and Observability

### 11.1 Structured Logging

All logs use JSON format with standard fields:

```json
{
  "time": "2026-05-13T09:41:43.0773128+08:00",
  "level": "INFO",
  "msg": "received RPC request",
  "source": "go-sidecar",
  "component": "jdbc",
  "method": "jdbc.test_connection",
  "id": 1
}
```

### 11.2 Metrics (Future)

Expose metrics endpoint for monitoring:

- Request count per method
- Error rate per module
- Connection pool utilization
- Query latency percentiles (p50, p95, p99)

### 11.3 Health Checks

Implement `/health` endpoint:

```json
{
  "status": "healthy",
  "modules": {
    "jdbc": "running",
    "lsp": "running",
    "connectors": "running"
  },
  "uptime_seconds": 3600
}
```

---

## 12. Known Limitations and Future Work

### 12.1 Current Limitations

1. **No Streaming Responses**: Large result sets loaded entirely into memory
2. **No WebSocket Support**: Cannot push real-time updates to Rust Core
3. **JDBC Bridge Not Implemented**: Placeholder only; requires Go-Java integration
4. **No Authentication**: Assumes trusted local communication only

### 12.2 Planned Enhancements

1. **Streaming API**: Support chunked responses for large queries
2. **WebSocket Endpoint**: Enable server-push notifications (e.g., query completion)
3. **JDBC Integration**: Implement actual Go-JNI or subprocess-based JDBC bridge
4. **Plugin System**: Dynamically load connector plugins from shared libraries
5. **Metrics Export**: Prometheus-compatible metrics endpoint
6. **Distributed Tracing**: OpenTelemetry integration for cross-service tracing

---

## 13. References

- [RdataStation Architecture](https://github.com/ling-love-xin/RdataStation/blob/master/docs/architecture/overview.md)
- [JSON-RPC 2.0 Specification](https://www.jsonrpc.org/specification)
- [Tauri Sidecar Documentation](https://tauri.app/v1/guides/features/sidecar/)
- [Go Database/SQL Package](https://pkg.go.dev/database/sql)
