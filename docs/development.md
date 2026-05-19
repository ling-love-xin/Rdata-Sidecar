# Rdata-Sidecar 开发指南

## 1. 环境准备

### 1.1 必需工具

| 工具 | 版本要求 | 用途 |
|------|----------|------|
| Go | 1.21+ | 主要开发语言 |
| Make | 3.82+ | 构建自动化 |
| Git | 2.0+ | 版本控制 |
| Docker | 20.10+ | 集成测试（可选） |
| Java JDK | 21+ | JDBC 桥接开发（可选） |
| Maven | 3.8+ | Java 项目构建（可选） |

### 1.2 安装 Go

从 [Go 官网](https://go.dev/dl/) 下载并安装最新稳定版。

验证安装：

```bash
go version
# 输出: go version go1.21.x ...
```

### 1.3 配置 Go 代理（中国大陆用户）

```bash
go env -w GOPROXY=https://goproxy.cn,direct
```

---

## 2. 项目结构

```
rdata-sidecar/
├── main.go                      # 程序入口点
├── go.mod                       # Go 模块定义
├── go.sum                       # 依赖校验文件
├── Makefile                     # 构建脚本
├── README.md                    # 项目说明
├── doc/                         # 文档目录
│   ├── architecture.md          # 架构设计文档
│   ├── api.md                   # API 文档
│   └── development.md           # 开发指南（本文件）
├── internal/                    # 内部模块（私有包）
│   ├── common/                  # 共享工具和基础设施
│   │   ├── constants.go         # 常量定义
│   │   ├── errors.go            # 错误码和错误类型
│   │   ├── logger.go            # 日志器初始化
│   │   ├── rpc.go               # JSON-RPC 数据结构
│   │   └── service.go           # Service 接口定义
│   ├── server/                  # HTTP 服务器和路由
│   │   └── server.go            # HTTP 服务器实现
│   ├── drivers/                 # 驱动管理层
│   │   ├── manager.go           # DriverManager 核心逻辑
│   │   ├── types.go             # 通用数据类型定义
│   │   ├── pool.go              # 连接池管理
│   │   ├── serializer.go        # 结果集序列化工具
│   │   ├── sync.go              # 与 Rust Core 同步逻辑
│   │   ├── manager_test.go      # 单元测试
│   │   └── pool_test.go         # 单元测试
│   ├── connectors/              # 原生连接器服务
│   │   ├── service.go           # RPC 服务入口
│   │   └── native/              # 原生驱动实现
│   │       └── mysql/           # MySQL 驱动
│   │           └── driver.go    # MySQLDriver 实现
│   ├── jdbc/                    # JDBC 桥接服务
│   │   └── service.go           # JDBC 服务实现
│   └── lsp/                     # 语言服务器服务
│       └── service.go           # LSP 服务实现
└── cmd/                         # 子命令入口点（预留）
```

---

## 3. 快速开始

### 3.1 克隆项目

```bash
git clone https://github.com/ling-love-xin/rdata-sidecar.git
cd rdata-sidecar
```

### 3.2 安装依赖

```bash
go mod tidy
```

### 3.3 构建项目

```bash
make build
```

生成的二进制文件位于当前目录：`rdata-sidecar`（Linux/macOS）或 `rdata-sidecar.exe`（Windows）。

### 3.4 运行项目

```bash
# Debug 模式运行
make run

# 或直接运行
./rdata-sidecar --debug
```

启动后，Sidecar 会输出监听的端口号到 stdout：

```
12345
```

### 3.5 健康检查

```bash
curl http://localhost:12345/rpc \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","method":"connectors.list_available","params":{},"id":1}'
```

---

## 4. 开发工作流

### 4.1 添加新的数据库驱动

以添加 PostgreSQL 驱动为例：

#### 步骤 1：创建驱动目录

```bash
mkdir -p internal/connectors/native/postgres
```

#### 步骤 2：实现 DatabaseDriver 接口

创建 `internal/connectors/native/postgres/driver.go`：

```go
package postgres

import (
	"context"
	"database/sql"
	"fmt"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/rdatastation/rdata-sidecar/internal/drivers"
)

type PostgreSQLDriver struct {
	metadata   drivers.DriverMetadata
	connStore  *drivers.ConnectionStore
	poolConfig drivers.PoolConfig
}

func NewPostgreSQLDriver() *PostgreSQLDriver {
	return &PostgreSQLDriver{
		metadata: drivers.DriverMetadata{
			ID:         "postgres-native",
			Name:       "PostgreSQL (Go Native)",
			DBType:     drivers.DBTypePostgreSQL,
			DriverType: drivers.DriverTypeNative,
			Version:    "5.5.0",
			Priority:   100,
			IsBuiltin:  true,
			Capabilities: []string{"query", "metadata", "batch", "transactions"},
			Config: map[string]interface{}{
				"default_port": 5432,
				"supports_ssl": true,
			},
		},
		connStore:  drivers.NewConnectionStore(),
		poolConfig: drivers.GetPoolConfigForDBType(drivers.DBTypePostgreSQL),
	}
}

func (d *PostgreSQLDriver) GetMetadata() drivers.DriverMetadata {
	return d.metadata
}

func (d *PostgreSQLDriver) Connect(ctx context.Context, config drivers.ConnectionConfig) (string, error) {
	// 构建连接字符串
	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		config.Host, config.Port, config.Username, config.Password, config.Database)

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return "", fmt.Errorf("failed to open connection: %w", err)
	}

	drivers.ConfigurePool(db, d.poolConfig)

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return "", fmt.Errorf("failed to ping database: %w", err)
	}

	connID := d.connStore.Store(db)
	return connID, nil
}

// ... 实现其他接口方法 ...

func (d *PostgreSQLDriver) Close() error {
	return d.connStore.CloseAll()
}
```

#### 步骤 3：注册驱动

在 `internal/connectors/service.go` 的 `registerBuiltinDrivers()` 中添加：

```go
import "github.com/rdatastation/rdata-sidecar/internal/connectors/native/postgres"

func (s *Service) registerBuiltinDrivers() {
	// ... 现有驱动 ...
	
	// 注册 PostgreSQL 驱动
	pgDriver := postgres.NewPostgreSQLDriver()
	if err := s.manager.Register(pgDriver); err != nil {
		s.logger.Warn("failed to register PostgreSQL driver", "error", err)
	} else {
		s.logger.Info("PostgreSQL driver registered")
	}
}
```

#### 步骤 4：添加依赖

```bash
go get github.com/jackc/pgx/v5@v5.5.0
go mod tidy
```

#### 步骤 5：编写测试

创建 `internal/connectors/native/postgres/driver_test.go`：

```go
package postgres

import (
	"context"
	"testing"

	"github.com/rdatastation/rdata-sidecar/internal/drivers"
)

func TestPostgreSQLDriver_TestConnection(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	driver := NewPostgreSQLDriver()
	config := drivers.ConnectionConfig{
		Host:     "localhost",
		Port:     5432,
		Database: "testdb",
		Username: "postgres",
		Password: "postgres",
	}

	err := driver.TestConnection(context.Background(), config)
	if err != nil {
		t.Fatalf("connection test failed: %v", err)
	}
}
```

### 4.2 添加新的 RPC 方法

#### 步骤 1：在 Service 中定义处理函数

```go
func (s *Service) handleNewMethod(ctx context.Context, params json.RawMessage) (interface{}, error) {
	// 1. 解析参数
	var req MyRequest
	if err := json.Unmarshal(params, &req); err != nil {
		return nil, common.NewSidecarError(common.InvalidRequest, "invalid parameters", err.Error())
	}

	// 2. 验证参数
	if req.SomeField == "" {
		return nil, common.NewSidecarError(common.InvalidRequest, "some_field is required", nil)
	}

	// 3. 执行业务逻辑
	result, err := s.doSomething(req)
	if err != nil {
		return nil, common.WrapError(err, "operation failed")
	}

	// 4. 返回结果
	return result, nil
}
```

#### 步骤 2：注册路由

在 `RegisterRoutes()` 中添加：

```go
func (s *Service) RegisterRoutes(register func(method string, handler common.HandlerFunc)) {
	// ... 现有路由 ...
	register("connectors.new_method", s.handleNewMethod)
}
```

### 4.3 调试技巧

#### 启用 Debug 日志

```bash
./rdata-sidecar --debug
```

#### 查看 JSON-RPC 请求/响应

Debug 模式下会输出详细的请求和响应日志：

```
{"level":"DEBUG","msg":"RPC request received","method":"connectors.test_connection","params":"{...}"}
{"level":"DEBUG","msg":"RPC response sent","method":"connectors.test_connection","result":"{...}"}
```

#### 使用 Postman 测试

创建 Postman 集合，配置：

- Method: POST
- URL: `http://localhost:{{port}}/rpc`
- Headers: `Content-Type: application/json`
- Body (raw JSON):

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

---

## 5. 测试

### 5.1 运行单元测试

```bash
# 运行所有测试
make test

# 运行特定包的测试
go test -v ./internal/drivers/...

# 运行带覆盖率的测试
go test -cover ./...
```

### 5.2 运行集成测试

首先需要启动测试数据库：

```bash
# 启动 Docker Compose
docker-compose -f docker-compose.test.yml up -d

# 运行集成测试
go test -tags=integration -v ./...

# 停止测试数据库
docker-compose -f docker-compose.test.yml down
```

### 5.3 代码质量检查

```bash
# 运行所有检查（fmt + vet + lint + test）
make check

# 单独运行各项检查
make fmt    # 格式化代码
make vet    # 运行 go vet
make lint   # 运行 golangci-lint
```

---

## 6. 构建和发布

### 6.1 本地构建

```bash
# 构建当前平台
make build

# 查看帮助
make help
```

### 6.2 交叉编译

```bash
# 构建多平台二进制文件
make cross-compile

# 输出目录：dist/
# - rdata-sidecar-linux-amd64
# - rdata-sidecar-linux-arm64
# - rdata-sidecar-darwin-amd64
# - rdata-sidecar-darwin-arm64
# - rdata-sidecar-windows-amd64.exe
```

### 6.3 版本注入

构建时自动注入版本信息：

```bash
make build
# 等价于：
go build -ldflags "-X main.version=$(git describe --tags) -X main.buildTime=$(date -u +%Y-%m-%dT%H:%M:%SZ) -X main.gitCommit=$(git rev-parse HEAD)"
```

---

## 7. 常见问题

### Q1: 如何更改 Sidecar 监听的端口？

端口是随机分配的（通过监听 `localhost:0`），由操作系统决定。Rust Core 通过读取 stdout 获取端口号。

如需固定端口（仅用于开发调试），可以修改 `internal/server/server.go`：

```go
listener, err := net.Listen("tcp", "localhost:8765") // 固定端口
```

### Q2: 如何处理数据库连接超时？

在连接配置中设置超时参数：

```go
config.Extra = map[string]interface{}{
    "timeout": "10s",
    "readTimeout": "30s",
    "writeTimeout": "30s",
}
```

### Q3: 如何添加自定义驱动配置？

修改 `internal/drivers/types.go` 中的 `GetPoolConfigForDBType()` 函数，为新的数据库类型添加配置。

### Q4: JVM 启动失败怎么办？

1. 检查 Java 是否安装：`java -version`
2. 检查 JAVA_HOME 环境变量
3. 查看 Sidecar 日志中的详细错误信息
4. 确保 `java-bridge/` 目录存在且有正确的权限

### Q5: 如何贡献代码？

1. Fork 项目
2. 创建特性分支：`git checkout -b feature/my-feature`
3. 提交更改：`git commit -am 'Add my feature'`
4. 推送分支：`git push origin feature/my-feature`
5. 创建 Pull Request

---

## 8. 参考资料

- [Go 官方文档](https://go.dev/doc/)
- [database/sql 包文档](https://pkg.go.dev/database/sql)
- [JSON-RPC 2.0 规范](https://www.jsonrpc.org/specification)
- [Tauri Sidecar 模式](https://tauri.app/v1/guides/features/sidecar/)
- [Go 最佳实践](https://github.com/golang/go/wiki/CodeReviewComments)

---

## 9. 更新日志

### v0.1.0 (2026-05-13)

- ✅ 实现基础架构（HTTP Server、JSON-RPC）
- ✅ 实现驱动管理层（DriverManager、DatabaseDriver 接口）
- ✅ 实现 MySQL 原生驱动
- ✅ 实现连接池管理
- ✅ 实现结果集序列化
- ✅ 实现 Rust Core 同步逻辑
- ✅ 编写单元测试（覆盖率 > 80%）
- 🚧 PostgreSQL、SQLite、Oracle、SQL Server 驱动待实现
- 🚧 JDBC 桥接层待实现
