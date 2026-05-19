# Rdata-Sidecar 架构设计文档

## 1. 项目概述

Rdata-Sidecar 是 RdataStation 的通用能力扩展中心，以独立 Sidecar 进程运行。它利用 Go 语言在特定领域的生态优势（数据库驱动、网络服务、并发管理），为 RdataStation 注入那些 Rust 生态不足或需要进程隔离的系统级能力。

### 1.1 核心价值

- **打破语言壁垒**：让 Rust 核心保持轻量，重量级、系统级的扩展能力统一由 Go Sidecar 承担
- **进程隔离保稳定**：所有外部依赖（JVM、数据库驱动、云服务 SDK）的崩溃都不会影响主程序
- **统一驱动入口**：所有非 Rust 原生的数据库连接（JDBC、Go 原生驱动、异构数据源）都在此统一管理和暴露

### 1.2 设计原则

1. **驱动平等性**：不存在"Rust 原生优先，JDBC 是备胎"，每种驱动都是可选项
2. **用户决定权**：连接时用户选择用哪种驱动，系统不替用户做决定
3. **统一注册表**：所有驱动登记在 Rust 核心的 `driver_registry` 表中
4. **兜底机制**：JDBC 是所有数据库的最后保障，与原生驱动共存

---

## 2. 系统架构

### 2.1 顶层架构图

```
┌─────────────┐     JSON-RPC 2.0     ┌──────────────────┐
│  Rust Core  │ ◄─────────────────► │   Go Sidecar     │
│  (Tauri)    │   HTTP on localhost  │                  │
└─────────────┘                      ├──────────────────┤
                                     │ - JDBC Bridge    │
                                     │ - Native Drivers │
                                     │ - LSP Service    │
                                     │ - Connectors     │
                                     └──────────────────┘
```

### 2.2 Sidecar 内部架构

```
┌─────────────────────────────────────────────────────────────┐
│                    Rdata-Sidecar (Go)                        │
├─────────────────────────────────────────────────────────────┤
│  HTTP Server (JSON-RPC 2.0 over HTTP POST /rpc)             │
├──────────────┬──────────────────┬───────────────────────────┤
│ Connectors   │    JDBC          │      LSP                  │
│ Service      │    Service       │      Service              │
│ (Native)     │    (Bridge)      │      (Future)             │
└──────┬───────┴────────┬─────────┴───────────────────────────┘
       │                │
┌──────▼────────────────▼──────────────────────────────────────┐
│              Driver Manager Layer                             │
│  ┌────────────────┐  ┌──────────────────┐                   │
│  │ Driver Registry│  │ Connection Pool  │                   │
│  └────────┬───────┘  └────────┬─────────┘                   │
└───────────┼───────────────────┼──────────────────────────────┘
            │                   │
┌───────────▼──────────┐ ┌─────▼──────────────────────────────┐
│ Native Go Drivers    │ │ JVM Bridge (Java Process)           │
│ • MySQL (mysql)      │ │  ┌──────────────────────────────┐  │
│ • PostgreSQL (pgx)   │ │  │ JdbcBridgeServer (HTTP)      │  │
│ • SQLite (sqlite3)   │ │  ├──────────────────────────────┤  │
│ • Oracle (go-ora)    │ │  │ Dynamic JAR Loading          │  │
│ • SQL Server (mssql) │ │  │ • Oracle JDBC (ojdbc)        │  │
└──────────────────────┘ │  │ • DB2 JDBC                   │  │
                         │  │ • Any JDBC Driver            │  │
                         │  └──────────────────────────────┘  │
                         └────────────────────────────────────┘
```

---

## 3. 核心模块

### 3.1 驱动管理层 (`internal/drivers/`)

**职责**：统一管理所有数据库驱动，提供注册、查找、连接池管理

**关键组件**：

| 文件 | 职责 |
|------|------|
| `types.go` | 定义核心数据结构（DriverMetadata、ConnectionConfig、QueryResult 等） |
| `manager.go` | DriverManager 和 DatabaseDriver 接口实现 |
| `pool.go` | 连接池管理辅助（基于 database/sql 内置池） |
| `serializer.go` | 结果集序列化工具，统一不同数据库类型到 JSON 的转换 |
| `sync.go` | 与 Rust Core 的同步逻辑，实现 driver.register RPC 调用 |

**DatabaseDriver 接口**：

```go
type DatabaseDriver interface {
    GetMetadata() DriverMetadata
    Connect(ctx context.Context, config ConnectionConfig) (string, error)
    Disconnect(ctx context.Context, connectionID string) error
    ExecuteQuery(ctx context.Context, connectionID string, sql string, params []interface{}) (*QueryResult, error)
    ExecuteUpdate(ctx context.Context, connectionID string, sql string, params []interface{}) (int64, error)
    ListTables(ctx context.Context, connectionID string, schema string) ([]TableInfo, error)
    GetTableSchema(ctx context.Context, connectionID string, tableName string, schema string) ([]ColumnMeta, error)
    TestConnection(ctx context.Context, config ConnectionConfig) error
    Close() error
}
```

### 3.2 原生驱动层 (`internal/connectors/native/`)

**职责**：纯 Go 实现的数据库驱动，高性能直连

**已实现驱动**：

| 驱动 | 位置 | 使用的 Go 库 |
|------|------|-------------|
| MySQL | `internal/connectors/native/mysql/` | `github.com/go-sql-driver/mysql` |
| PostgreSQL | `internal/connectors/native/postgres/` | `github.com/jackc/pgx/v5` (待实现) |
| SQLite | `internal/connectors/native/sqlite/` | `github.com/mattn/go-sqlite3` (待实现) |
| Oracle | `internal/connectors/native/oracle/` | `github.com/sijms/go-ora/v2` (待实现) |
| SQL Server | `internal/connectors/native/mssql/` | `github.com/microsoft/go-mssqldb` (待实现) |

### 3.3 JDBC 桥接层 (`internal/jdbc/`)

**职责**：通过独立 Java 进程提供 JDBC 桥接能力

**关键组件**：

| 文件/目录 | 职责 |
|-----------|------|
| `jvm/manager.go` | JVM 进程管理器，负责 Java 桥接的生命周期管理 |
| `jvm/client.go` | HTTP 客户端，与 Java 桥接通信 |
| `discovery.go` | JAR 驱动自动发现和加载 |
| `java-bridge/` | Java 桥接项目（独立 Maven 项目） |

**JVM 管理特性**：

- **按需启动**：首次 JDBC 请求时启动 Java 进程
- **空闲超时**：无请求 5 分钟后自动关闭
- **崩溃重启**：检测到进程退出后自动重启（最多重试 3 次）
- **优雅关闭**：Sidecar 停止时发送 shutdown 信号

### 3.4 服务层 (`internal/connectors/`, `internal/jdbc/`)

**职责**：暴露 RPC 方法，处理来自 Rust Core 的请求

**Connectors 服务 RPC 方法**：

| 方法 | 功能 |
|------|------|
| `connectors.list_available` | 列出可用的原生驱动 |
| `connectors.test_connection` | 测试数据库连接 |
| `connectors.execute_query` | 执行 SQL 查询 |
| `connectors.list_tables` | 列出数据库表 |

**JDBC 服务 RPC 方法**：

| 方法 | 功能 |
|------|------|
| `jdbc.test_connection` | 测试 JDBC 数据库连接 |
| `jdbc.execute_query` | 执行 SQL 查询 |
| `jdbc.list_tables` | 列出数据库表 |
| `jdbc.get_table_schema` | 获取表结构信息 |

---

## 4. 通信协议

### 4.1 JSON-RPC 2.0

**传输层**：HTTP POST，Content-Type: application/json

**端点**：`http://localhost:{port}/rpc`

**请求格式**：

```json
{
  "jsonrpc": "2.0",
  "method": "connectors.test_connection",
  "params": {
    "driver_id": "mysql-native",
    "host": "localhost",
    "port": 3306,
    "database": "testdb",
    "username": "root",
    "password": "secret"
  },
  "id": 1
}
```

**成功响应**：

```json
{
  "jsonrpc": "2.0",
  "result": {
    "success": true
  },
  "id": 1
}
```

**错误响应**：

```json
{
  "jsonrpc": "2.0",
  "error": {
    "code": -32000,
    "message": "connection failed",
    "data": "Access denied for user 'root'@'localhost'"
  },
  "id": 1
}
```

### 4.2 错误码规范

| 错误码范围 | 含义 |
|------------|------|
| -32700 | JSON 解析错误 |
| -32600 | 无效请求 |
| -32601 | 方法未找到 |
| -32603 | 内部错误 |
| -32000 ~ -32019 | JDBC 模块错误 |
| -32020 ~ -32039 | LSP 模块错误 |
| -32040 ~ -32059 | Connectors 模块错误 |

---

## 5. 配置管理

### 5.1 配置优先级

命令行参数 > Rust Core 动态配置 > YAML 配置文件 > 默认值

### 5.2 命令行参数

```bash
./rdata-sidecar \
  --host=localhost \
  --port=0 \
  --core-url=http://localhost:8080/rpc \
  --jdbc-enabled=true \
  --java-path=/usr/bin/java \
  --jvm-heap-size=512 \
  --driver-dir=./java-bridge/drivers \
  --log-level=info
```

### 5.3 环境变量

| 变量名 | 说明 | 默认值 |
|--------|------|--------|
| `RDATA_CORE_RPC_URL` | Rust Core RPC 地址 | `http://localhost:8080/rpc` |
| `DB_PASSWORD` | 数据库密码（可选） | - |
| `JAVA_HOME` | Java 安装路径 | - |

---

## 6. 安全约束

### 6.1 网络曝光

服务仅监听 `127.0.0.1` 地址，严格禁止对外暴露。

### 6.2 输入验证

所有 RPC 请求的 params 在调用前必须校验，不信任主进程的输入。

### 6.3 隐私保护

日志中绝不允许输出明文密码或含认证凭据的连接字符串。

### 6.4 故障隔离

子模块（如某个驱动）的崩溃不应导致 Sidecar 全局瘫痪。

---

## 7. 开发路线图

### Phase 1: 基础架构搭建 ✅

- [x] 创建 `internal/drivers/` 模块
- [x] 实现 DriverManager 和 DatabaseDriver 接口
- [x] 实现 MySQL 原生驱动
- [x] 重构 Connectors 服务
- [x] 编写单元测试

### Phase 2: 扩展原生驱动（进行中）

- [ ] 实现 PostgreSQL 驱动
- [ ] 实现 SQLite 驱动
- [ ] 实现 Oracle 驱动（go-ora）
- [ ] 实现 SQL Server 驱动
- [ ] 完善结果序列化

### Phase 3: JVM 桥接层

- [ ] 创建 Java 桥接项目
- [ ] 实现 JVM 进程管理
- [ ] 实现 JAR 驱动发现
- [ ] 重构 JDBC 服务

### Phase 4: Driver Registry 同步

- [ ] 实现 Rust Core 客户端
- [ ] 集成到启动流程
- [ ] 处理冲突和版本管理
- [ ] 添加配置支持

### Phase 5: 优化和完善

- [ ] 性能优化
- [ ] 错误处理增强
- [ ] 安全性加固
- [ ] 文档和示例
- [ ] CI/CD 集成

---

## 8. 技术选型

| 类别 | 技术 | 原则 |
|------|------|------|
| 语言 | Go 1.21+ | 版本稳定，标准库强大 |
| HTTP & JSON | 标准库 net/http, encoding/json | 零外部依赖，性能足够 |
| JVM 管理 | 标准库 os/exec | 原生支持，稳定可靠 |
| 结构化日志 | log/slog (JSON Handler) | Go 1.21+ 官方标准库 |
| MySQL 驱动 | github.com/go-sql-driver/mysql | 社区活跃，经过验证 |
| PostgreSQL 驱动 | github.com/jackc/pgx/v5 | 性能优于 lib/pq |
| SQLite 驱动 | github.com/mattn/go-sqlite3 | 最成熟的 SQLite Go 驱动 |
| Oracle 驱动 | github.com/sijms/go-ora/v2 | 纯 Go，无需 Oracle Client |
| SQL Server 驱动 | github.com/microsoft/go-mssqldb | 微软官方维护 |

---

## 9. 测试策略

### 9.1 单元测试

使用 Mock 隔离外部依赖，覆盖率目标 > 80%。

### 9.2 集成测试

使用 Docker Compose 启动真实数据库进行测试：

```yaml
version: '3.8'
services:
  mysql:
    image: mysql:8.0
    environment:
      MYSQL_ROOT_PASSWORD: root
      MYSQL_DATABASE: testdb
    ports:
      - "3306:3306"
  
  postgres:
    image: postgres:15
    environment:
      POSTGRES_PASSWORD: postgres
      POSTGRES_DB: testdb
    ports:
      - "5432:5432"
```

### 9.3 端到端测试

测试完整的 RPC 调用链路，从 Rust Core 到数据库再到响应。

---

## 10. 附录

### 10.1 目录结构

```
rdata-sidecar/
├── main.go                      # 程序入口
├── go.mod                       # Go 模块定义
├── Makefile                     # 构建脚本
├── README.md                    # 项目说明
├── doc/                         # 文档目录
│   ├── architecture.md          # 架构设计文档
│   ├── api.md                   # API 文档
│   └── development.md           # 开发指南
├── internal/                    # 内部模块
│   ├── common/                  # 共享工具
│   ├── server/                  # HTTP 服务器
│   ├── drivers/                 # 驱动管理层
│   ├── connectors/              # 原生连接器
│   │   └── native/              # 原生驱动实现
│   │       └── mysql/           # MySQL 驱动
│   ├── jdbc/                    # JDBC 桥接
│   └── lsp/                     # 语言服务器
└── java-bridge/                 # Java 桥接项目（待创建）
```

### 10.2 参考资料

- [JSON-RPC 2.0 Specification](https://www.jsonrpc.org/specification)
- [Go database/sql Documentation](https://pkg.go.dev/database/sql)
- [Tauri Sidecar Pattern](https://tauri.app/v1/guides/features/sidecar/)
