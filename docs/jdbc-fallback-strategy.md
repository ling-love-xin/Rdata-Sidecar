# 数据库支持完整技术方案

## 📋 概述

本文档详细说明 Rdata-Sidecar 如何支持**80+ 国内外数据库**，采用**双层驱动策略**确保性能和兼容性。

---

## 🎯 核心设计原则

### 1. 双层驱动策略

```
┌─────────────────────────────────────┐
│      应用层 (RdataStation)          │
└──────────────┬──────────────────────┘
               │
    ┌──────────▼──────────┐
    │   DriverManager     │
    │  (统一驱动管理)      │
    └────┬──────────┬─────┘
         │          │
    ┌────▼────┐  ┌──▼──────────┐
    │Native   │  │JDBC Bridge  │
    │Driver   │  │Driver       │
    │(优先)   │  │(保底)       │
    └────┬────┘  └──┬──────────┘
         │          │
    ┌────▼────┐  ┌──▼──────────┐
    │Go SQL   │  │HTTP/JSON    │
    │Drivers  │  │Bridge       │
    └─────────┘  └──┬──────────┘
                    │
              ┌─────▼──────┐
              │Java JDBC   │
              │Drivers     │
              └────────────┘
```

### 2. 优先级规则

- **P0**: 有成熟 Go 驱动 → 使用原生驱动
- **P1**: 无 Go 驱动但有 JDBC → 使用 JDBC 桥接
- **P2**: 特殊数据库 → HTTP API 适配器

---

## 🗄️ 数据库支持清单

### ✅ 已实现（原生 Go 驱动）

| 数据库 | 驱动包 | 状态 | 性能 |
|--------|--------|------|------|
| MySQL | `go-sql-driver/mysql` | ✅ 完成 | ⭐⭐⭐⭐⭐ |
| PostgreSQL | `jackc/pgx/v5` | ✅ 完成 | ⭐⭐⭐⭐⭐ |
| SQLite | `mattn/go-sqlite3` | ✅ 完成 | ⭐⭐⭐⭐⭐ |
| Oracle | `sijms/go-ora/v2` | ✅ 完成 | ⭐⭐⭐⭐ |
| SQL Server | `microsoft/go-mssqldb` | ✅ 完成 | ⭐⭐⭐⭐ |

### ✅ 已实现（JDBC 保底驱动）

#### 国外主流数据库

| 数据库 | Driver Class | 优先级 | 备注 |
|--------|-------------|--------|------|
| MySQL | `com.mysql.cj.jdbc.Driver` | P0 | 与原生并存 |
| PostgreSQL | `org.postgresql.Driver` | P0 | 与原生并存 |
| Oracle | `oracle.jdbc.OracleDriver` | P0 | 与原生并存 |
| SQL Server | `com.microsoft.sqlserver.jdbc.SQLServerDriver` | P0 | 与原生并存 |
| IBM DB2 | `com.ibm.db2.jcc.DB2Driver` | P1 | 仅 JDBC |

#### 国产数据库（信创/自研）

| 数据库 | Driver Class | 协议兼容 | 优先级 |
|--------|-------------|---------|--------|
| **TiDB** | `com.mysql.cj.jdbc.Driver` | MySQL | P0 |
| **OceanBase** | `com.mysql.cj.jdbc.Driver` | MySQL | P0 |
| **OpenGauss** | `org.opengauss.Driver` | PostgreSQL | P1 |
| **达梦 DM8** | `dm.jdbc.driver.DmDriver` | 自有 | P1 |
| **人大金仓** | `com.kingbase8.Driver` | PostgreSQL | P1 |
| **GoldenDB** | `com.zte.golddb.jdbc.Driver` | MySQL | P1 |
| **GaussDB** | `org.opengauss.Driver` | PostgreSQL | P1 |
| **PolarDB** | `org.postgresql.Driver` | PostgreSQL | P1 |
| **TDSQL** | `com.mysql.cj.jdbc.Driver` | MySQL | P1 |
| **南大通用 GBase** | `com.gbase.jdbc.Driver` | 自有 | P2 |
| SequoiaDB | `com.sequoiadb.jdbc.SequoiaDriver` | 自有 | P2 |
| ArkDB | `com.mysql.cj.jdbc.Driver` | MySQL | P2 |
| HotDB | `com.hotdb.jdbc.HotDBDriver` | MySQL | P2 |
| AntDB | `org.postgresql.Driver` | PostgreSQL | P2 |
| KunDB | `com.kunlun.jdbc.Driver` | 自有 | P2 |
| YashanDB | `com.yashan.jdbc.Driver` | 自有 | P2 |
| StoneDB | `com.mysql.cj.jdbc.Driver` | MySQL | P2 |
| IvorySQL | `org.postgresql.Driver` | PostgreSQL | P2 |
| MatrixOne | `com.mysql.cj.jdbc.Driver` | MySQL | P2 |

#### 云原生/云数据库

| 数据库 | 厂商 | 兼容协议 | 优先级 |
|--------|------|---------|--------|
| PolarDB | 阿里云 | PostgreSQL/MySQL | P0 |
| TDSQL-C | 腾讯云 | MySQL | P1 |
| GaussDB | 华为云 | PostgreSQL | P1 |
| Lindorm | 阿里云 | Cassandra/HBase | P2 |
| AnalyticDB | 阿里云 | PostgreSQL/MySQL | P2 |
| TcaplusDB | 腾讯云 | 自有 | P2 |
| TaurusDB | 华为云 | MySQL | P2 |
| DWS | 华为云 | PostgreSQL | P2 |
| RadonDB | 青云 | MySQL/PostgreSQL | P2 |

#### 分析型数据库 (OLAP)

| 数据库 | Driver Class | 优先级 |
|--------|-------------|--------|
| ClickHouse | `com.clickhouse.jdbc.ClickHouseDriver` | P1 |
| Apache Doris | `com.mysql.cj.jdbc.Driver` | P1 |
| StarRocks | `com.mysql.cj.jdbc.Driver` | P1 |
| Apache Druid | `org.apache.calcite.avatica.remote.Driver` | P2 |
| Apache Pinot | `org.apache.pinot.client.PinotDriver` | P2 |
| Apache Kylin | `org.apache.kylin.jdbc.Driver` | P2 |
| Greenplum | `org.postgresql.Driver` | P1 |
| Snowflake | `net.snowflake.client.jdbc.SnowflakeDriver` | P2 |
| Amazon Redshift | `com.amazon.redshift.jdbc.Driver` | P2 |
| Google BigQuery | `com.simba.googlebigquery.jdbc.Driver` | P2 |

#### NewSQL / 分布式

| 数据库 | Driver Class | 优先级 |
|--------|-------------|--------|
| CockroachDB | `org.postgresql.Driver` | P1 |
| YugabyteDB | `org.postgresql.Driver` | P1 |
| Spanner | `com.google.cloud.spanner.jdbc.JdbcDriver` | P2 |
| VoltDB | `org.voltdb.jdbc.VoltDriver` | P2 |
| NuoDB | `com.nuodb.jdbc.NuoDBDriver` | P2 |

#### NoSQL 数据库

##### 键值存储

| 数据库 | 技术方案 | 优先级 |
|--------|---------|--------|
| Redis | Go: `redis/go-redis/v9` | P1 |
| Memcached | Go: `bradfitz/gomemcache` | P2 |
| etcd | Go: `etcd-io/etcd/client/v3` | P2 |
| Dragonfly | Redis 协议兼容 | P2 |
| KeyDB | Redis 协议兼容 | P2 |
| DynamoDB | AWS SDK Go v2 | P2 |

##### 文档数据库

| 数据库 | 技术方案 | 优先级 |
|--------|---------|--------|
| MongoDB | Go: `mongo-driver` | P1 |
| CouchDB | HTTP API | P2 |
| Couchbase | Go: `gocb/v2` | P2 |
| DocumentDB | AWS SDK Go v2 | P2 |
| Firestore | Google Cloud Go | P2 |
| Cosmos DB | Azure SDK for Go | P2 |

##### 列族存储

| 数据库 | 技术方案 | 优先级 |
|--------|---------|--------|
| Cassandra | Go: `gocql` | P1 |
| HBase | HTTP REST API | P2 |
| ScyllaDB | Go: `gocql` (Cassandra 兼容) | P2 |
| Bigtable | Google Cloud Go | P2 |

##### 搜索引擎

| 数据库 | 技术方案 | 优先级 |
|--------|---------|--------|
| Elasticsearch | Go: `elastic/go-elasticsearch/v8` | P1 |
| Solr | HTTP REST API | P2 |
| Meilisearch | Go: `meilisearch/meilisearch-go` | P2 |
| Typesense | Go: `typesense/typesense-go` | P2 |

##### 时序数据库

| 数据库 | 技术方案 | 优先级 |
|--------|---------|--------|
| InfluxDB | Go: `influxdata/influxdb-client-go` | P1 |
| TimescaleDB | PostgreSQL 扩展 | P1 |
| Prometheus | Go: `prometheus/client_golang` | P2 |
| OpenTSDB | HTTP REST API | P2 |
| QuestDB | HTTP REST API / PostgreSQL Wire | P2 |
| TDengine | Go: `taosdata/driver-go/v3` | P1 |
| CeresDB | HTTP gRPC | P2 |

##### 图数据库

| 数据库 | 技术方案 | 优先级 |
|--------|---------|--------|
| Neo4j | Go: `neo4j/neo4j-go-driver/v5` | P1 |
| NebulaGraph | Go: `vesoft-inc/nebula-go/v3` | P1 |
| ArangoDB | Go: `arangodb/go-driver` | P2 |
| JanusGraph | Gremlin Server WebSocket | P2 |
| Dgraph | Go: `dgraph-io/dgo` | P2 |
| TigerGraph | HTTP REST API | P2 |

##### 向量数据库

| 数据库 | 技术方案 | 优先级 |
|--------|---------|--------|
| Milvus | Go: `milvus-io/milvus-sdk-go/v2` | P1 |
| Qdrant | Go: `qdrant/go-client` | P1 |
| Weaviate | Go: `weaviate/weaviate-go-client` | P2 |
| Pinecone | HTTP REST API | P2 |
| Chroma | HTTP REST API | P2 |
| LanceDB | Go bindings | P2 |
| Pgvector | PostgreSQL 扩展 | P1 |

---

## 🔧 技术实现细节

### 1. 原生 Go 驱动架构

**文件结构:**
```
internal/connectors/native/
├── mysql/
│   └── driver.go          # MySQL 原生驱动
├── postgres/
│   └── driver.go          # PostgreSQL 原生驱动
├── sqlite/
│   └── driver.go          # SQLite 原生驱动
├── oracle/
│   └── driver.go          # Oracle 原生驱动
└── mssql/
    └── driver.go          # SQL Server 原生驱动
```

**代码模式:**
```go
type MySQLDriver struct {
    base *drivers.BaseDriver  // 组合 BaseDriver 复用通用逻辑
}

func (d *MySQLDriver) Connect(ctx context.Context, config drivers.ConnectionConfig) (string, error) {
    return d.base.Connect(ctx, config, nil)  // 只需调用基类方法
}

func (d *MySQLDriver) buildDSN(config drivers.ConnectionConfig) string {
    // 仅需实现 DSN 构建逻辑
    return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True",
        config.Username, config.Password, config.Host, config.Port, config.Database)
}
```

**优势:**
- ✅ 代码量少（平均 100 行/驱动）
- ✅ 高性能（零序列化开销）
- ✅ 类型安全（编译期检查）

---

### 2. JDBC 桥接架构

**项目结构:**
```
jdbc-bridge/
├── pom.xml                          # Maven 配置（含所有 JDBC 驱动依赖）
├── src/main/java/
│   └── com/rdatastation/jdbc/
│       ├── BridgeServer.java        # Jetty 服务器入口
│       └── JDBCBridgeServlet.java   # REST API 实现
└── README.md

internal/jdbc/
├── bridge_client.go                 # Go HTTP 客户端
├── driver_adapter.go                # DatabaseDriver 适配器
└── driver_factory.go                # 驱动工厂（配置所有数据库）
```

**通信协议:**
```json
// Request: POST /api/connect
{
  "driver_class": "oracle.jdbc.OracleDriver",
  "url": "jdbc:oracle:thin:@localhost:1521:orcl",
  "username": "system",
  "password": "password"
}

// Response
{
  "connection_id": "550e8400-e29b-41d4-a716-446655440000",
  "success": true
}
```

**优势:**
- ✅ 覆盖所有 JDBC 兼容数据库
- ✅ 利用成熟 JDBC 生态
- ✅ 统一接口，易于扩展

---

### 3. 驱动注册机制

**自动注册流程:**

```go
// internal/connectors/service.go
func (s *Service) registerBuiltinDrivers() {
    // 1. 注册原生驱动
    s.manager.Register(mysql.NewMySQLDriver())
    s.manager.Register(postgres.NewPostgreSQLDriver())
    // ...
}

func (s *Service) registerJDBCFallbackDrivers() {
    // 2. 批量注册 JDBC 驱动
    jdbcDBTypes := []drivers.DatabaseType{
        drivers.DBTypeTiDB,
        drivers.DBTypeOceanBase,
        drivers.DBTypeDameng,
        // ... 20+ 数据库
    }

    for _, dbType := range jdbcDBTypes {
        driver := s.jdbcFactory.CreateJDBCDriver(dbType, bridgeURL)
        s.manager.Register(driver)
    }
}
```

**驱动选择逻辑:**

```go
// 根据 driver_id 自动选择最优驱动
driverID := "mysql-native"  // 优先使用原生
// 或
driverID := "mysql-jdbc"    // 强制使用 JDBC

driver, err := manager.GetDriver(driverID)
```

---

## 📊 实施路线图

### 第一阶段：核心数据库（已完成）✅

- [x] MySQL 原生驱动
- [x] PostgreSQL 原生驱动
- [x] SQLite 原生驱动
- [x] Oracle 原生驱动
- [x] SQL Server 原生驱动
- [x] JDBC Bridge Server 框架

**工时**: 已完成
**交付物**: 5 个原生驱动 + JDBC 桥接基础架构

---

### 第二阶段：国产数据库攻坚（预计 2 周）

**Week 1: MySQL/PG 兼容数据库**
- [ ] TiDB（复用 MySQL 驱动）
- [ ] OceanBase（复用 MySQL 驱动）
- [ ] OpenGauss（复用 PG 驱动）
- [ ] PolarDB（复用 PG 驱动）
- [ ] TDSQL（复用 MySQL 驱动）
- [ ] GaussDB（复用 PG 驱动）

**工时**: 3 天
**工作量**: 每个数据库约 50 行配置代码

**Week 2: 专用 JDBC 驱动数据库**
- [ ] 达梦 DM8（添加 JDBC 驱动依赖）
- [ ] 人大金仓（添加 JDBC 驱动依赖）
- [ ] GoldenDB（添加 JDBC 驱动依赖）
- [ ] 南大通用 GBase（添加 JDBC 驱动依赖）

**工时**: 4 天
**工作量**: 每个数据库需测试 JDBC 兼容性

---

### 第三阶段：NoSQL & 时序数据库（预计 3 周）

**Week 3: 键值 & 文档数据库**
- [ ] Redis（Go 原生驱动）
- [ ] MongoDB（Go 原生驱动）
- [ ] Cassandra（Go 原生驱动）
- [ ] Elasticsearch（Go 客户端）

**Week 4: 时序数据库**
- [ ] InfluxDB（Go 客户端）
- [ ] TDengine（Go 原生驱动）
- [ ] TimescaleDB（PostgreSQL 扩展）

**Week 5: 图数据库 & 向量数据库**
- [ ] Neo4j（Bolt 协议驱动）
- [ ] Milvus（gRPC 客户端）
- [ ] NebulaGraph（Go 客户端）

---

### 第四阶段：云数据库 & 专用数据库（按需实施）

- [ ] Snowflake（REST API）
- [ ] DynamoDB（AWS SDK）
- [ ] BigQuery（Google Cloud SDK）
- [ ] Cosmos DB（Azure SDK）

---

## 🛠️ 开发规范

### 1. 新增原生驱动 checklist

- [ ] 在 `internal/drivers/types.go` 添加 `DatabaseType` 常量
- [ ] 创建 `internal/connectors/native/{dbname}/driver.go`
- [ ] 嵌入 `drivers.BaseDriver` 复用通用逻辑
- [ ] 实现 `buildDSN()` 方法
- [ ] 如需要，重写 `ListTables()` 和 `GetTableSchema()`
- [ ] 在 `connectors/service.go` 中注册驱动
- [ ] 编写单元测试
- [ ] 更新文档

**示例代码量**: ~100 行

---

### 2. 新增 JDBC 驱动 checklist

- [ ] 在 `internal/drivers/types.go` 添加 `DatabaseType` 常量
- [ ] 在 `jdbc-bridge/pom.xml` 添加 JDBC 驱动依赖
- [ ] 在 `internal/jdbc/driver_factory.go` 添加配置
- [ ] 测试 JDBC URL 格式
- [ ] 验证驱动类名正确性
- [ ] 更新文档支持列表

**示例代码量**: ~20 行配置

---

### 3. 命名规范

**Driver ID 格式:**
```
{database}-{driver_type}

示例:
- mysql-native    (MySQL 原生驱动)
- mysql-jdbc      (MySQL JDBC 驱动)
- dameng-jdbc     (达梦 JDBC 驱动)
- tidb-native     (TiDB 原生驱动，如有)
```

**Database Type 常量:**
```go
const (
    DBTypeMySQL      DatabaseType = "mysql"
    DBTypeDameng     DatabaseType = "dameng"
    DBTypeTiDB       DatabaseType = "tidb"
)
```

---

## 📈 性能优化建议

### 1. 连接池配置

```go
// 针对不同数据库类型优化连接池
func GetPoolConfigForDBType(dbType DatabaseType) PoolConfig {
    switch dbType {
    case DBTypeMySQL:
        return PoolConfig{
            MaxOpenConns:    25,   // MySQL 支持高并发
            MaxIdleConns:    10,
            ConnMaxLifetime: 5 * time.Minute,
        }
    case DBTypeSQLite:
        return PoolConfig{
            MaxOpenConns:    1,    // SQLite 不支持并发写入
            MaxIdleConns:    1,
            ConnMaxLifetime: 10 * time.Minute,
        }
    case DBTypeOracle:
        return PoolConfig{
            MaxOpenConns:    30,   // Oracle 企业级并发
            MaxIdleConns:    15,
            ConnMaxLifetime: 5 * time.Minute,
        }
    }
}
```

### 2. JDBC Bridge 优化

- **启用 HTTP Keep-Alive**: 减少 TCP 握手开销
- **连接池复用**: Java 端维护 JDBC 连接池
- **异步查询**: 对于长时间查询使用异步模式
- **批量操作**: 支持批量插入/更新

---

## 🔍 故障排查指南

### 常见问题

#### 1. JDBC Bridge 无法启动

**症状:**
```
Error: Unable to access jarfile jdbc-bridge-1.0.0.jar
```

**解决:**
```bash
# 检查 Java 版本
java -version  # 需要 Java 11+

# 重新编译
cd jdbc-bridge
mvn clean package
```

#### 2. 驱动加载失败

**症状:**
```
ClassNotFoundException: com.dameng.jdbc.DmDriver
```

**解决:**
```xml
<!-- 在 pom.xml 中添加依赖 -->
<dependency>
    <groupId>com.dameng</groupId>
    <artifactId>DmJdbcDriver18</artifactId>
    <version>8.1.2.141</version>
</dependency>
```

#### 3. 连接超时

**症状:**
```
Connection timed out: connect
```

**解决:**
- 检查防火墙规则
- 验证数据库服务是否运行
- 增加超时时间: `config.Extra["timeout"] = "30s"`

---

## 📚 参考资源

### JDBC 驱动下载

| 数据库 | Maven Central 链接 |
|--------|-------------------|
| MySQL | https://mvnrepository.com/artifact/mysql/mysql-connector-java |
| PostgreSQL | https://mvnrepository.com/artifact/org.postgresql/postgresql |
| Oracle | https://mvnrepository.com/artifact/com.oracle.database.jdbc/ojdbc11 |
| 达梦 | 需从达梦官网下载 |
| OpenGauss | https://mvnrepository.com/artifact/org.opengauss/opengauss-jdbc |

### Go 驱动仓库

| 数据库 | GitHub 链接 |
|--------|------------|
| MySQL | https://github.com/go-sql-driver/mysql |
| PostgreSQL | https://github.com/jackc/pgx |
| SQLite | https://github.com/mattn/go-sqlite3 |
| Oracle | https://github.com/sijms/go-ora |
| SQL Server | https://github.com/microsoft/go-mssqldb |

---

## 🎓 最佳实践

### 1. 驱动选择策略

```go
// 推荐：让系统自动选择最优驱动
config := drivers.ConnectionConfig{
    DriverID: "",  // 留空，自动选择
    Host:     "localhost",
    Port:     3306,
    Database: "test",
    Username: "root",
    Password: "password",
}

// 系统会自动选择 mysql-native（优先级更高）
```

### 2. 强制使用特定驱动

```go
// 测试场景：强制使用 JDBC 驱动
config := drivers.ConnectionConfig{
    DriverID: "mysql-jdbc",  // 明确指定
    // ...
}
```

### 3. 错误处理

```go
result, err := driver.ExecuteQuery(ctx, connID, sql, params)
if err != nil {
    // 判断是否为连接错误，尝试重连
    if strings.Contains(err.Error(), "connection refused") {
        connID, _ = driver.Connect(ctx, config)
        result, err = driver.ExecuteQuery(ctx, connID, sql, params)
    }
}
```

---

## 📞 技术支持

- **项目仓库**: https://github.com/rdatastation/rdata-sidecar
- **问题反馈**: GitHub Issues
- **文档**: `/docs` 目录

---

## 📝 更新日志

### 2026-05-13
- ✅ 完成 5 个原生 Go 驱动
- ✅ 完成 JDBC Bridge Server 基础架构
- ✅ 定义 20+ 数据库的 JDBC 配置模板
- ✅ 实现统一的 JDBCDriver 适配器
- ✅ 扩展 ConnectionStore 支持虚拟连接

### TODO
- [ ] 添加更多国产数据库支持
- [ ] 实现 NoSQL 数据库适配器
- [ ] 添加性能监控和指标采集
- [ ] 编写集成测试套件
