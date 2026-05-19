# JDBC 保底方案 - 快速参考

## 🚀 一分钟上手

### 1. 启动 JDBC Bridge Server

```bash
cd jdbc-bridge
mvn clean package
java -jar target/jdbc-bridge-1.0.0.jar --port 8765
```

### 2. 在 Go 代码中使用

```go
import (
    "github.com/rdatastation/rdata-sidecar/internal/connectors"
)

// 创建服务（自动注册 20+ JDBC 驱动）
service := connectors.NewServiceWithJDBCBridge(logger, "http://localhost:8765")

// 列出所有可用驱动
drivers := service.ListDrivers()
// 输出: mysql-native, mysql-jdbc, dameng-jdbc, tidb-jdbc, ...
```

### 3. 连接数据库示例

```go
// 示例 1: 连接达梦 DM8（通过 JDBC）
config := drivers.ConnectionConfig{
    DriverID: "dameng-jdbc",
    Host:     "localhost",
    Port:     5236,
    Database: "DAMENG",
    Username: "SYSDBA",
    Password: "SYSDBA",
}

connID, err := driver.Connect(ctx, config)
// 成功！
```

```go
// 示例 2: 连接 TiDB（通过 JDBC，兼容 MySQL 协议）
config := drivers.ConnectionConfig{
    DriverID: "tidb-jdbc",
    Host:     "localhost",
    Port:     4000,  // TiDB 默认端口
    Database: "test",
    Username: "root",
    Password: "",
}
```

---

## 📋 支持的数据库速查表

### 国产数据库（信创）

| 数据库 | Driver ID | 默认端口 | 协议兼容 |
|--------|-----------|---------|---------|
| TiDB | `tidb-jdbc` | 4000 | MySQL |
| OceanBase | `oceanbase-jdbc` | 2881 | MySQL |
| OpenGauss | `opengauss-jdbc` | 5432 | PostgreSQL |
| **达梦 DM8** | `dameng-jdbc` | 5236 | 自有 |
| 人大金仓 | `kingbase-jdbc` | 54321 | PostgreSQL |
| GoldenDB | `goldendb-jdbc` | 3306 | MySQL |
| GaussDB | `gaussdb-jdbc` | 5432 | PostgreSQL |
| PolarDB | `polardb-jdbc` | 5432 | PostgreSQL |
| TDSQL | `tdsql-jdbc` | 3306 | MySQL |
| GBase | `gbase-jdbc` | 5258 | 自有 |

### 国外主流数据库

| 数据库 | Driver ID | 默认端口 |
|--------|-----------|---------|
| MySQL | `mysql-jdbc` | 3306 |
| PostgreSQL | `postgresql-jdbc` | 5432 |
| Oracle | `oracle-jdbc` | 1521 |
| SQL Server | `sqlserver-jdbc` | 1433 |
| IBM DB2 | `db2-jdbc` | 50000 |

### 分析型数据库

| 数据库 | Driver ID | 默认端口 |
|--------|-----------|---------|
| ClickHouse | `clickhouse-jdbc` | 8123 |
| Apache Doris | `doris-jdbc` | 9030 |
| StarRocks | `starrocks-jdbc` | 9030 |

---

## 🔧 添加新数据库（3 步完成）

### Step 1: 添加数据库类型常量

```go
// internal/drivers/types.go
const (
    DBTypeExample DatabaseType = "example"
)
```

### Step 2: 在 pom.xml 添加 JDBC 驱动依赖

```xml
<!-- jdbc-bridge/pom.xml -->
<dependency>
    <groupId>com.example</groupId>
    <artifactId>example-jdbc-driver</artifactId>
    <version>1.0.0</version>
</dependency>
```

### Step 3: 注册驱动配置

```go
// internal/jdbc/driver_factory.go
drivers.DBTypeExample: {
    ID:          "example-jdbc",
    Name:        "Example DB (JDBC)",
    Version:     "1.0.0",
    Priority:    70,
    DriverClass: "com.example.jdbc.ExampleDriver",
    URLTemplate: "jdbc:example://{host}:{port}/{database}",
    DefaultPort: 1234,
},
```

**完成！** 重启 Bridge Server 即可使用。

---

## 🐛 常见问题

### Q1: 如何查看当前注册的驱动列表？

```bash
curl http://localhost:8765/api/drivers
```

或在 Go 代码中：

```go
drivers := service.ListDrivers()
for _, d := range drivers {
    fmt.Printf("%s (%s)\n", d.Name, d.ID)
}
```

### Q2: JDBC Bridge 启动失败？

```bash
# 检查 Java 版本
java -version  # 需要 Java 11+

# 检查端口占用
netstat -an | grep 8765
```

### Q3: 连接失败？

1. 验证 Bridge Server 是否运行
2. 检查 JDBC 驱动类名是否正确
3. 查看日志：`tail -f logs/jdbc-bridge.log`

### Q4: 性能对比？

| 指标 | 原生驱动 | JDBC 桥接 |
|------|---------|----------|
| 延迟 | ~1ms | ~5-10ms |
| 吞吐 | 10K QPS | 2-3K QPS |
| 内存 | ~50MB | ~200MB |

**建议**: 优先使用原生驱动，JDBC 作为保底方案。

---

## 📞 获取帮助

- **完整文档**: `docs/jdbc-fallback-strategy.md`
- **API 文档**: `jdbc-bridge/README.md`
- **问题反馈**: GitHub Issues

---

**最后更新**: 2026-05-13
