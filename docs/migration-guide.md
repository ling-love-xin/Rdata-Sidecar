# Rdata-Sidecar 架构迁移指南

## 概述

本文档说明了如何从当前架构迁移到新的模块化架构。新架构采用按数据库类型分组的连接器设计，并增强了 JDBC 桥接模块。

---

## 架构变更概览

### 主要变化

1. **文档目录统一**
   - 旧：`doc/` + `docs/`
   - 新：统一为 `docs/`

2. **连接池独立**
   - 旧：`internal/drivers/pool.go`
   - 新：`internal/pool/manager.go`

3. **Connectors 重构**
   - 旧：`internal/connectors/native/{mysql,postgres,...}/driver.go`
   - 新：`internal/connectors/{dbtype}/{go_native,jdbc}/driver.go`

4. **JDBC 增强**
   - 新增：`internal/jdbc/jvm.go` - JVM 生命周期管理
   - 新增：`internal/jdbc/proxy.go` - HTTP 代理通信

5. **Drivers 模块移除**
   - 原 `internal/drivers/` 中的功能分散到：
     - `internal/pool/` - 连接池管理
     - `internal/connectors/` - 驱动实现

6. **新增数据库支持**
   - DuckDB、Hive、Trino

7. **配置文件**
   - 新增：`config.yaml`

---

## 迁移步骤

### 阶段 1：准备阶段

#### 1.1 备份当前代码
```bash
git checkout -b migration/new-architecture
```

#### 1.2 创建新目录结构
```bash
mkdir -p internal/pool
mkdir -p internal/connectors/{oracle,sqlserver,mysql,postgres,sqlite,duckdb,hive,trino}/{go_native,jdbc}
mkdir -p internal/jdbc/driver_cache
mkdir -p docs
mkdir -p scripts
```

#### 1.3 合并文档目录
```bash
cp doc/*.md docs/
mv doc/architecture.md docs/architecture-zh.md  # 保留中文版本
rm -rf doc/
```

### 阶段 2：核心模块迁移

#### 2.1 创建 pool 模块

将 `internal/drivers/pool.go` 和 `internal/drivers/types.go` 中的连接池相关代码迁移到 `internal/pool/manager.go`：

```go
// internal/pool/manager.go
package pool

import (
    "database/sql"
    "sync"
    "time"
    "github.com/google/uuid"
)

// PoolConfig, ConnectionStore, ConfigurePool, GetPoolStats 等
```

**关键点**：
- 保持 `ConnectionStore` 接口不变
- 添加更多数据库类型的配置（DuckDB）
- 更新 import 路径

#### 2.2 迁移 common 模块

`internal/common/` 保持不变，但需要添加新的错误码（如果需要）。

### 阶段 3：Connectors 重构

#### 3.1 迁移 MySQL 驱动示例

**旧位置**：`internal/connectors/native/mysql/driver.go`
**新位置**：`internal/connectors/mysql/go_native/driver.go`

**修改要点**：

```go
// 旧 import
import "github.com/rdatastation/rdata-sidecar/internal/drivers"

// 新 import
import (
    "github.com/rdatastation/rdata-sidecar/internal/pool"
    "github.com/rdatastation/rdata-sidecar/internal/common"
)
```

**结构调整**：
- 将 `BaseDriver` 的功能内联到每个驱动，或创建新的基础类
- 使用 `pool.ConnectionStore` 替代 `drivers.ConnectionStore`
- 使用 `pool.ConfigurePool` 替代 `drivers.ConfigurePool`

#### 3.2 创建 JDBC 桥接驱动

对于每个数据库类型，创建 JDBC 版本的驱动：

```go
// internal/connectors/mysql/jdbc/driver.go
package jdbc

import (
    "context"
    "github.com/rdatastation/rdata-sidecar/internal/jdbc"
)

// MySQLJDBCDriver 通过 JDBC 桥接实现的 MySQL 驱动
type MySQLJDBCDriver struct {
    jdbcProxy *jdbc.Proxy
}

func NewMySQLJDBCDriver() *MySQLJDBCDriver {
    return &MySQLJDBCDriver{
        jdbcProxy: jdbc.GetProxy(),
    }
}

// 实现 DatabaseDriver 接口...
```

### 阶段 4：JDBC 模块增强

#### 4.1 创建 jvm.go

```go
// internal/jdbc/jvm.go
package jdbc

import (
    "os/exec"
    "time"
)

// JVMManager 管理 Java 虚拟机进程的生命周期
type JVMManager struct {
    cmd        *exec.Cmd
    healthChan chan bool
    // ...
}

func NewJVMManager(config JVMConfig) *JVMManager {
    // 启动 Java 桥接进程
    // 设置健康检查
    // 实现空闲回收
}
```

#### 4.2 创建 proxy.go

```go
// internal/jdbc/proxy.go
package jdbc

import (
    "bytes"
    "encoding/json"
    "net/http"
)

// Proxy 与 Java 桥接进程的 HTTP 通信代理
type Proxy struct {
    baseURL string
    client  *http.Client
}

func (p *Proxy) ExecuteQuery(query Request) (*Response, error) {
    // 发送 HTTP 请求到 Java 桥接服务
    // 解析响应
}
```

### 阶段 5：更新 Service 层

#### 5.1 更新 connectors/service.go

```go
// 旧结构
import "github.com/rdatastation/rdata-sidecar/internal/drivers"

type Service struct {
    manager *drivers.DriverManager
}

// 新结构
import (
    "github.com/rdatastation/rdata-sidecar/internal/connectors/mysql/go_native"
    "github.com/rdatastation/rdata-sidecar/internal/connectors/mysql/jdbc"
    // ...
)

type Service struct {
    drivers map[string]DatabaseDriver  // 简化的驱动注册表
}
```

#### 5.2 注册新驱动

```go
func (s *Service) registerBuiltinDrivers() {
    // Go Native 驱动
    s.registerDriver("mysql-native", mysql_native.NewMySQLDriver())
    s.registerDriver("postgres-native", postgres_native.NewPostgreSQLDriver())

    // JDBC 驱动（如果启用）
    if config.JVM.Enabled {
        s.registerDriver("mysql-jdbc", mysql_jdbc.NewMySQLJDBCDriver())
    }

    // 新增数据库
    s.registerDriver("duckdb-native", duckdb_native.NewDuckDBDriver())
}
```

### 阶段 6：更新 main.go

```go
// 更新 import 路径
import (
    // 旧
    // "github.com/rdatastation/rdata-sidecar/internal/drivers"

    // 新
    "github.com/rdatastation/rdata-sidecar/internal/pool"
)
```

### 阶段 7：测试验证

```bash
# 运行所有测试
make test

# 运行特定模块测试
go test ./internal/pool/...
go test ./internal/connectors/mysql/go_native/...

# 构建并运行
make build
./rdata-sidecar --debug
```

---

## Import 路径映射表

| 旧路径 | 新路径 | 说明 |
|--------|--------|------|
| `internal/drivers.ConnectionStore` | `internal/pool.ConnectionStore` | 连接池管理 |
| `internal/drivers.PoolConfig` | `internal/pool.PoolConfig` | 连接池配置 |
| `internal/drivers.ConfigurePool` | `internal/pool.ConfigurePool` | 配置函数 |
| `internal/drivers.DriverMetadata` | （保留在 types.go） | 元数据定义 |
| `internal/drivers.DatabaseDriver` | （保留在 types.go） | 驱动接口 |
| `internal/connectors/native/mysql` | `internal/connectors/mysql/go_native` | MySQL 原生驱动 |
| `internal/jdbc/service.go` | `internal/jdbc/service.go` + `jvm.go` + `proxy.go` | JDBC 模块拆分 |

---

## 常见问题

### Q1: 为什么要重构？

**A**: 新架构提供了更好的模块化：
- 按数据库类型分组，便于查找和维护
- 支持同一数据库的多种实现（Go Native + JDBC）
- 连接池独立，可被多个模块复用

### Q2: 重构会影响现有功能吗？

**A**: 如果按照本指南逐步迁移，并进行充分测试，不会影响现有功能。建议：
- 每完成一个阶段就运行测试
- 保持向后兼容的 API
- 使用 Git 分支进行隔离

### Q3: 是否需要一次性完成所有迁移？

**A**: 不需要。可以：
1. 先迁移 pool 模块（影响最小）
2. 然后迁移一个驱动作为试点（如 MySQL）
3. 验证无误后再迁移其他驱动
4. 最后清理旧代码

### Q4: DriverManager 如何处理？

**A**: 有两种选择：
1. **简化方案**：直接在 Service 中维护 `map[string]DatabaseDriver`
2. **保留方案**：将 `DriverManager` 移到 `internal/connectors/manager.go`

推荐简化方案，因为驱动数量固定，不需要复杂的动态注册。

---

## 附录：完整的新目录结构

```
rdata-sidecar/
├── main.go
├── go.mod / go.sum
├── Makefile
├── README.md
├── config.yaml
│
├── docs/
│   ├── architecture.md
│   ├── architecture-zh.md
│   ├── api.md
│   ├── development.md
│   ├── migration-guide.md      # 本文档
│   ├── phase1-summary.md
│   ├── coding-standards.md
│   └── sidecar-role.md
│
├── internal/
│   ├── common/
│   │   ├── errors.go
│   │   ├── logger.go
│   │   ├── rpc.go
│   │   └── service.go
│   │
│   ├── server/
│   │   └── server.go
│   │
│   ├── pool/
│   │   └── manager.go
│   │
│   ├── jdbc/
│   │   ├── jvm.go
│   │   ├── proxy.go
│   │   ├── service.go
│   │   └── driver_cache/
│   │
│   ├── connectors/
│   │   ├── oracle/
│   │   │   ├── go_native/driver.go
│   │   │   └── jdbc/driver.go
│   │   ├── sqlserver/
│   │   │   ├── go_native/driver.go
│   │   │   └── jdbc/driver.go
│   │   ├── mysql/
│   │   │   ├── go_native/driver.go
│   │   │   └── jdbc/driver.go
│   │   ├── postgres/
│   │   │   ├── go_native/driver.go
│   │   │   └── jdbc/driver.go
│   │   ├── sqlite/
│   │   │   ├── go_native/driver.go
│   │   │   └── jdbc/driver.go
│   │   ├── duckdb/
│   │   │   ├── go_native/driver.go
│   │   │   └── jdbc/driver.go
│   │   ├── hive/
│   │   │   └── jdbc/driver.go
│   │   └── trino/
│   │       └── jdbc/driver.go
│   │
│   └── lsp/
│       └── service.go
│
└── scripts/
    └── build.sh
```

---

## 下一步行动

1. **阅读本指南**，理解新架构的设计思路
2. **创建迁移分支**，开始渐进式迁移
3. **优先迁移 pool 模块**，验证可行性
4. **选择一个驱动试点**（推荐 MySQL）
5. **编写单元测试**，确保功能正确性
6. **逐步迁移其他模块**
7. **清理旧代码**，删除 `internal/drivers/`

如有问题，请参考项目文档或联系开发团队。
