# Rdata-Sidecar 代码注释与文档规范

## 1. 核心原则

**所有代码注释和文档必须使用中文**，以确保团队成员能够清晰理解代码意图和业务逻辑。

### 1.1 为什么使用中文注释

- **降低理解成本**：团队成员母语为中文，阅读效率更高
- **业务逻辑表达准确**：数据库相关的业务术语用中文描述更清晰
- **减少歧义**：避免英文注释中的语法错误导致的误解
- **符合项目定位**：RdataStation 是面向中文用户的数据工具

---

## 2. 注释规范

### 2.1 包级别注释

每个包的第一个文件必须包含包级别的文档注释，说明该包的职责和用途。

**示例**：
```go
// Package jdbc 提供 JDBC 桥接功能，用于连接需要 JDBC 驱动的传统数据库
//（如 Oracle、DB2、SQL Server 等）。
//
// 该模块通过 JVM 进程隔离实现 Go 与 Java 的互操作，确保主程序的稳定性。
package jdbc
```

**位置**：必须在 `package` 声明之前

---

### 2.2 公开函数注释

所有公开函数（首字母大写）必须有注释，描述用途、参数和返回值。

**格式**：
```go
// 函数名 简要描述函数功能
//
// 详细描述（可选）：说明函数的行为、边界条件、异常处理等
//
// 参数说明：
//   - ctx: 上下文对象，用于控制超时和取消
//   - params: JSON-RPC 请求参数
//
// 返回值：
//   - interface{}: 查询结果数据
//   - error: 错误信息，成功时返回 nil
func ExecuteQuery(ctx context.Context, params json.RawMessage) (interface{}, error) {
    // ...
}
```

**要点**：
- 第一行以函数名开头，简要说明功能
- 复杂函数需要详细描述
- 参数和返回值要逐一说明
- 如果有 panic 风险，必须注明

---

### 2.3 结构体和方法注释

**结构体注释**：
```go
// ConnectionConfig 表示数据库连接配置
//
// 包含建立数据库连接所需的所有参数，支持多种数据库类型。
// 密码字段在日志输出时会自动脱敏。
type ConnectionConfig struct {
    // Driver 数据库驱动类型（如 "mysql"、"postgres"）
    Driver string `json:"driver"`

    // Host 数据库主机地址
    Host string `json:"host"`

    // Port 数据库端口号
    Port int `json:"port"`

    // Username 用户名
    Username string `json:"username"`

    // Password 密码（日志中会脱敏显示为 ***）
    Password string `json:"password"`

    // Database 数据库名称
    Database string `json:"database"`

    // ExtraParams 额外连接参数（如 SSL 模式、字符集等）
    ExtraParams map[string]string `json:"extra_params,omitempty"`
}
```

**方法注释**：
```go
// Connect 建立数据库连接并返回连接 ID
//
// 该方法会根据配置创建新的数据库连接，并将其注册到连接池中。
// 连接池大小根据数据库类型自动调整（参考 RecommendedPoolConfig 函数）。
//
// 参数：
//   - config: 连接配置，必须包含有效的驱动类型和认证信息
//
// 返回：
//   - string: 连接 ID（UUID 格式），用于后续查询操作
//   - error: 连接失败时返回错误信息
func (d *MySQLDriver) Connect(config ConnectionConfig) (string, error) {
    // ...
}
```

---

### 2.4 接口注释

```go
// DatabaseDriver 定义数据库驱动的通用接口
//
// 所有原生数据库驱动（MySQL、PostgreSQL 等）都必须实现此接口。
// JDBC 桥接模块也通过适配器模式实现此接口，保证调用方的一致性。
//
// 实现注意事项：
//   - 所有方法都是线程安全的
//   - Close() 方法必须释放所有资源
//   - ExecuteQuery 返回的结果集必须正确序列化 NULL 值
type DatabaseDriver interface {
    // GetMetadata 返回驱动元数据
    GetMetadata() DriverMetadata

    // Connect 建立数据库连接
    Connect(config ConnectionConfig) (string, error)

    // Disconnect 断开数据库连接
    Disconnect(connID string) error

    // ExecuteQuery 执行查询语句
    ExecuteQuery(connID string, sql string, args []interface{}) (*QueryResult, error)

    // ExecuteUpdate 执行更新语句
    ExecuteUpdate(connID string, sql string, args []interface{}) (int64, error)

    // ListTables 列出所有表
    ListTables(connID string) ([]string, error)

    // GetTableSchema 获取表结构
    GetTableSchema(connID string, tableName string) ([]ColumnSchema, error)

    // TestConnection 测试连接
    TestConnection(config ConnectionConfig) error

    // Close 关闭驱动并释放资源
    Close() error
}
```

---

### 2.5 行内注释

**用途**：解释复杂逻辑或算法

**示例**：
```go
// 构建 DSN 连接字符串
// MySQL DSN 格式: username:password@tcp(host:port)/database?param=value
dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
    config.Username,
    config.Password,
    config.Host,
    config.Port,
    config.Database,
)

// 应用推荐连接池配置
// MySQL 适合较高的并发连接数
db.SetMaxOpenConns(25)              // 最大打开连接数
db.SetMaxIdleConns(10)              // 最大空闲连接数
db.SetConnMaxLifetime(5 * time.Minute) // 连接最大生命周期
```

**注意**：
- 不要在每行代码后都加注释
- 只注释"为什么这样做"，而不是"做了什么"
- 复杂的业务逻辑必须注释

---

### 2.6 TODO 注释

**格式**：
```go
// TODO(zhangsan): 实现 JDBC 驱动自动下载功能
// 预计工作量：2天
// 依赖：需要 Maven Central API 访问权限
```

**要点**：
- 注明责任人（可选）
- 说明预计工作量
- 列出依赖条件
- 定期清理已完成的 TODO

---

## 3. 文档规范

### 3.1 README 文档

根目录 README.md 必须包含：
- 项目简介和定位
- 快速开始指南
- 架构概述图
- 主要功能列表
- 技术栈说明
- 贡献指南链接

### 3.2 API 文档

doc/api.md 必须包含：
- 所有 RPC 方法清单
- 请求/响应格式示例
- 错误码说明
- cURL、JavaScript、Python 调用示例
- 版本变更记录

### 3.3 架构文档

doc/architecture.md 必须包含：
- 系统架构图
- 模块职责说明
- 数据流图
- 技术选型理由
- 性能指标

---

## 4. 常见错误示例

### ❌ 错误：英文注释
```go
// Connect to database
func Connect(db string) error {
    // open connection
    conn, err := sql.Open("mysql", db)
    if err != nil {
        return err
    }
    return nil
}
```

### ✅ 正确：中文注释
```go
// Connect 建立数据库连接
//
// 参数：
//   - db: 数据库 DSN 连接字符串
//
// 返回：
//   - error: 连接失败时返回错误信息
func Connect(db string) error {
    // 打开数据库连接
    conn, err := sql.Open("mysql", db)
    if err != nil {
        return fmt.Errorf("无法连接数据库: %w", err)
    }
    defer conn.Close()
    return nil
}
```

---

### ❌ 错误：无意义的注释
```go
// 设置变量 x 为 1
x := 1

// 循环 10 次
for i := 0; i < 10; i++ {
    // 打印 i
    fmt.Println(i)
}
```

### ✅ 正确：有意义的注释
```go
// 初始化重试计数器
maxRetries := 3

// 指数退避重试：最多尝试 3 次，每次等待时间翻倍
for attempt := 0; attempt < maxRetries; attempt++ {
    if err := connectToDatabase(); err == nil {
        break
    }
    // 等待时间：1s, 2s, 4s
    time.Sleep(time.Duration(1<<uint(attempt)) * time.Second)
}
```

---

## 5. 检查清单

提交代码前，确认：

- [ ] 所有公开函数都有中文注释
- [ ] 复杂逻辑有行内注释说明"为什么"
- [ ] 结构体字段有注释（如果含义不明确）
- [ ] 没有硬编码的密码或密钥
- [ ] 错误消息使用中文（或中英混合，技术术语可用英文）
- [ ] TODO 注释注明了责任人和预计完成时间
- [ ] 新增的 API 方法已更新 doc/api.md

---

## 6. 工具和自动化

### 6.1 强制检查

在 CI/CD 流程中添加：
```bash
# 检查是否有英文注释（允许技术术语）
golangci-lint run --enable=godot

# 检查注释覆盖率
go doc -all ./... | grep -c "^[A-Z]"
```

### 6.2 推荐工具

- **golangci-lint**: 代码质量检查
- **godoc**: 生成中文 API 文档
- **markdownlint**: 检查 Markdown 文档格式

---

## 7. 例外情况

以下情况可以使用英文：

1. **技术术语**：JSON-RPC、HTTP、SQL、UUID 等
2. **变量名和函数名**：遵循 Go 命名规范（英文）
3. **错误码**：标准错误码（如 -32600）保持数字
4. **第三方库引用**：引用外部库时使用其官方名称

**示例**：
```go
// ExecuteQuery 执行 SQL 查询并返回 QueryResult
//
// 该方法使用 parameterized query 防止 SQL 注入
// 返回的 QueryResult 包含 columns、rows 和 metadata
func ExecuteQuery(sql string) (*QueryResult, error) {
    // 使用 prepared statement
    stmt, err := db.PrepareContext(ctx, sql)
    if err != nil {
        return nil, fmt.Errorf("准备 SQL 语句失败: %w", err)
    }
    // ...
}
```

---

## 8. 总结

**核心原则**：
- 注释用中文，代码用英文
- 注释解释"为什么"，代码展示"做什么"
- 保持注释与代码同步更新
- 宁可多注释，不要少注释

**目标**：
让任何新加入的团队成员能够在 30 分钟内理解任意模块的代码逻辑。
