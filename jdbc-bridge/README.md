# JDBC Bridge Server

JDBC Bridge Server 为 Rdata-Sidecar 提供统一的 JDBC 桥接能力，确保所有数据库都有保底访问方案。

## 📋 架构说明

```
┌──────────────────┐         HTTP/JSON          ┌─────────────────────┐
│  Rdata-Sidecar   │ ◄──────────────────────►   │  JDBC Bridge Server │
│     (Go)         │                            │      (Java 11+)     │
│                  │                            │                     │
│  - NativeDriver  │                            │  - Embedded Jetty   │
│  - JDBCDriver    │                            │  - JDBC Drivers     │
│                  │                            │  - Connection Pool  │
└──────────────────┘                            └─────────────────────┘
```

## 🚀 快速开始

### 1. 编译 Java Bridge Server

```bash
cd jdbc-bridge
mvn clean package
```

生成的 JAR 文件位于: `target/jdbc-bridge-1.0.0.jar`

### 2. 启动 Bridge Server

```bash
java -jar target/jdbc-bridge-1.0.0.jar --port 8765
```

### 3. 在 Go 端使用

```go
import (
    "github.com/rdatastation/rdata-sidecar/internal/connectors"
)

// 创建服务（自动注册所有 JDBC 驱动）
service := connectors.NewServiceWithJDBCBridge(logger, "http://localhost:8765")
```

## 🗄️ 支持的数据库列表

### 国外主流数据库

| 数据库 | Driver Class | 默认端口 | 优先级 |
|--------|-------------|---------|--------|
| MySQL | `com.mysql.cj.jdbc.Driver` | 3306 | P0 |
| PostgreSQL | `org.postgresql.Driver` | 5432 | P0 |
| Oracle | `oracle.jdbc.OracleDriver` | 1521 | P0 |
| SQL Server | `com.microsoft.sqlserver.jdbc.SQLServerDriver` | 1433 | P0 |
| IBM DB2 | `com.ibm.db2.jcc.DB2Driver` | 50000 | P1 |

### 国产数据库（信创/自研）

| 数据库 | Driver Class | 默认端口 | 优先级 |
|--------|-------------|---------|--------|
| TiDB | `com.mysql.cj.jdbc.Driver` | 4000 | P0 |
| OceanBase | `com.mysql.cj.jdbc.Driver` | 2881 | P0 |
| OpenGauss | `org.opengauss.Driver` | 5432 | P1 |
| 达梦 DM8 | `dm.jdbc.driver.DmDriver` | 5236 | P1 |
| 人大金仓 | `com.kingbase8.Driver` | 54321 | P1 |
| GoldenDB | `com.zte.golddb.jdbc.Driver` | 3306 | P1 |
| GaussDB | `org.opengauss.Driver` | 5432 | P1 |
| PolarDB | `org.postgresql.Driver` | 5432 | P1 |
| TDSQL | `com.mysql.cj.jdbc.Driver` | 3306 | P1 |
| GBase | `com.gbase.jdbc.Driver` | 5258 | P2 |

### 分析型数据库

| 数据库 | Driver Class | 默认端口 | 优先级 |
|--------|-------------|---------|--------|
| ClickHouse | `com.clickhouse.jdbc.ClickHouseDriver` | 8123 | P1 |
| Apache Doris | `com.mysql.cj.jdbc.Driver` | 9030 | P2 |
| StarRocks | `com.mysql.cj.jdbc.Driver` | 9030 | P2 |

### 大数据/Hive

| 数据库 | Driver Class | 默认端口 | 优先级 |
|--------|-------------|---------|--------|
| Apache Hive | `org.apache.hive.jdbc.HiveDriver` | 10000 | P2 |

## 📡 API 端点

### 建立连接

```bash
POST http://localhost:8765/api/connect
Content-Type: application/json

{
  "driver_class": "oracle.jdbc.OracleDriver",
  "url": "jdbc:oracle:thin:@localhost:1521:orcl",
  "username": "system",
  "password": "password"
}
```

响应:
```json
{
  "connection_id": "uuid-string",
  "success": true
}
```

### 执行查询

```bash
POST http://localhost:8765/api/query
Content-Type: application/json

{
  "connection_id": "uuid-string",
  "sql": "SELECT * FROM users WHERE id = ?",
  "params": [1]
}
```

响应:
```json
{
  "columns": [
    {"name": "id", "type": "NUMBER", "nullable": false},
    {"name": "name", "type": "VARCHAR2", "nullable": true}
  ],
  "rows": [[1, "Alice"], [2, "Bob"]],
  "count": 2
}
```

### 断开连接

```bash
POST http://localhost:8765/api/disconnect
Content-Type: application/json

{
  "connection_id": "uuid-string"
}
```

## 🔧 添加新的 JDBC 驱动

### 方法 1: 在 pom.xml 中添加依赖

```xml
<dependency>
    <groupId>com.example</groupId>
    <artifactId>example-jdbc-driver</artifactId>
    <version>1.0.0</version>
</dependency>
```

### 方法 2: 在 driver_factory.go 中注册

```go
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

## 🏆 双层驱动策略

Rdata-Sidecar 采用**双层驱动策略**确保最佳性能和兼容性：

### 第一层：原生 Go 驱动（优先使用）
- ✅ 高性能、低延迟
- ✅ 零 JVM 依赖
- ✅ 适用于：MySQL, PostgreSQL, SQLite, Oracle, SQL Server

### 第二层：JDBC 桥接驱动（保底方案）
- ✅ 覆盖所有数据库
- ✅ 利用成熟 JDBC 生态
- ✅ 适用于：国产数据库、老旧数据库、特殊数据库

### 驱动选择逻辑

```go
// 优先使用原生驱动
if nativeDriver := getNativeDriver(dbType); nativeDriver != nil {
    return nativeDriver
}

// 降级到 JDBC 驱动
if jdbcDriver := getJDBCDriver(dbType); jdbcDriver != nil {
    return jdbcDriver
}

return nil, errors.New("unsupported database type")
```

## 📊 性能对比

| 指标 | 原生 Go 驱动 | JDBC 桥接 |
|------|------------|----------|
| 查询延迟 | ~1ms | ~5-10ms |
| 吞吐量 | 10K QPS | 2-3K QPS |
| 内存占用 | ~50MB | ~200MB (含 JVM) |
| 启动时间 | <1s | ~5s (JVM 启动) |
| 兼容性 | 依赖 Go 驱动 | 100% JDBC 兼容 |

## 🔍 故障排查

### Bridge Server 无法启动

```bash
# 检查 Java 版本
java -version  # 需要 Java 11+

# 检查端口占用
netstat -an | grep 8765
```

### 连接失败

1. 检查 Bridge Server 是否运行
2. 验证 JDBC 驱动类名是否正确
3. 查看 Bridge Server 日志

```bash
tail -f logs/jdbc-bridge.log
```

### 驱动加载失败

确保在 `pom.xml` 中添加了对应的 JDBC 驱动依赖，并重新编译：

```bash
mvn clean package
```

## 📝 开发指南

### 项目结构

```
jdbc-bridge/
├── pom.xml                          # Maven 配置
├── src/main/java/
│   └── com/rdatastation/jdbc/
│       ├── BridgeServer.java        # 主入口
│       └── JDBCBridgeServlet.java   # REST API 实现
└── README.md
```

### 本地开发

```bash
# 编译
mvn compile

# 运行
mvn exec:java -Dexec.mainClass="com.rdatastation.jdbc.BridgeServer"
```

## 🤝 贡献指南

欢迎提交新的 JDBC 驱动支持！请遵循以下步骤：

1. 在 `pom.xml` 中添加驱动依赖
2. 在 `internal/drivers/types.go` 中添加数据库类型常量
3. 在 `internal/jdbc/driver_factory.go` 中注册配置
4. 更新本文档的支持列表

## 📄 许可证

MIT License
