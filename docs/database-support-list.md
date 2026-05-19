# Rdata-Sidecar 数据库支持清单

本文档列出了 Rdata-Sidecar 计划支持的所有数据库类型及其驱动实现状态。

**总计：57 种数据库（含8种国产数据库）**

---

## 📊 统计概览

| 类别 | 数量 | Go Native | JDBC Only | Both |
|------|------|-----------|-----------|------|
| 关系型数据库 - 主流 | 6 | 4 | 0 | 2 |
| 关系型数据库 - 企业级 | 4 | 0 | 4 | 0 |
| **国产数据库** | **8** | **6** | **2** | **2** |
| NewSQL / 分布式 | 3 | 3 | 0 | 0 |
| 云数据库 | 3 | 3 | 0 | 0 |
| 分析型 / OLAP | 6 | 3 | 3 | 0 |
| 大数据 / Hadoop | 5 | 0 | 5 | 0 |
| 时序数据库 | 3 | 2 | 1 | 0 |
| 嵌入式 / 轻量级 | 4 | 1 | 3 | 0 |
| NoSQL - 文档型 | 3 | 2 | 1 | 0 |
| NoSQL - 键值型 | 3 | 3 | 0 | 0 |
| NoSQL - 列族型 | 2 | 1 | 1 | 0 |
| NoSQL - 图数据库 | 2 | 1 | 1 | 0 |
| 搜索引擎 | 2 | 1 | 1 | 0 |
| 其他特殊数据库 | 3 | 0 | 3 | 0 |
| **总计** | **57** | **30** | **27** | **6** |

---

## 🗄️ 关系型数据库 - 主流 (6种)

| 数据库 | 驱动 ID | Go Native | JDBC | 优先级 | 推荐 Go 库 |
|--------|---------|-----------|------|--------|-----------|
| MySQL | `mysql-native` / `mysql-jdbc` | ✅ | ✅ | P0 | `go-sql-driver/mysql` |
| PostgreSQL | `postgres-native` / `postgres-jdbc` | ✅ | ✅ | P0 | `jackc/pgx/v5` |
| SQLite | `sqlite-native` | ✅ | ❌ | P0 | `mattn/go-sqlite3` |
| Oracle | `oracle-native` / `oracle-jdbc` | ✅ | ✅ | P1 | `sijms/go-ora/v2` |
| SQL Server | `mssql-native` / `mssql-jdbc` | ✅ | ✅ | P1 | `microsoft/go-mssqldb` |
| MariaDB | `mariadb-native` / `mariadb-jdbc` | ✅ | ✅ | P1 | `go-sql-driver/mysql` |

---

## 🏢 关系型数据库 - 企业级 (4种)

| 数据库 | 驱动 ID | Go Native | JDBC | 优先级 | 说明 |
|--------|---------|-----------|------|--------|------|
| IBM DB2 | `db2-jdbc` | ❌ | ✅ | P2 | 仅 JDBC |
| SAP Sybase | `sybase-jdbc` | ❌ | ✅ | P2 | 仅 JDBC |
| IBM Informix | `informix-jdbc` | ❌ | ✅ | P2 | 仅 JDBC |
| Teradata | `teradata-jdbc` | ❌ | ✅ | P2 | 仅 JDBC |

---

## 🇨🇳 国产数据库 (8种)

| 数据库 | 驱动 ID | Go Native | JDBC | 优先级 | 推荐 Go 库/说明 |
|--------|---------|-----------|------|--------|----------------|
| 华为 GaussDB | `gaussdb-native` / `gaussdb-jdbc` | ✅ | ✅ | P1 | 兼容 PostgreSQL，可用 `lib/pq` |
| 达梦 DM | `dameng-native` / `dameng-jdbc` | ✅ | ✅ | P1 | 需专用驱动，JDBC 为主 |
| 蚂蚁 OceanBase | `oceanbase-native` | ✅ | ❌ | P1 | 兼容 MySQL，可用 `go-sql-driver/mysql` |
| 人大金仓 KingbaseES | `kingbase-native` / `kingbase-jdbc` | ✅ | ✅ | P1 | 基于 PostgreSQL，可用 `lib/pq` |
| 神舟通用 ShenTong | `shentong-native` | ✅ | ❌ | P2 | 国产关系型数据库 |
| 南大通用 GBase | `gbase-native` | ✅ | ❌ | P2 | 国产分析型数据库 |
| 阿里云 PolarDB | `polardb-native` | ✅ | ❌ | P1 | 云原生，兼容 MySQL/PostgreSQL |
| 腾讯云 TDSQL | `tdsql-native` | ✅ | ❌ | P1 | 分布式，兼容 MySQL/PostgreSQL |

**说明：**
- **GaussDB**: 华为企业级分布式数据库，提供 openGauss 开源版本，Go 连接可使用 PostgreSQL 兼容驱动
- **达梦 DM**: 武汉达梦数据库，国内领先的自主可控数据库产品，广泛应用于政府、金融等领域
- **OceanBase**: 蚂蚁集团自主研发的分布式关系数据库，支持 HTAP 场景
- **KingbaseES**: 人大金仓企业级关系数据库，基于 PostgreSQL 深度开发
- **ShenTong**: 天津神舟通用数据库，面向企业应用
- **GBase**: 南大通用数据库，包括 GBase 8a（分析型）和 GBase 8t（事务型）
- **PolarDB**: 阿里云自研云原生数据库，计算存储分离架构
- **TDSQL**: 腾讯云分布式数据库，金融级高可用

---

## 🔀 NewSQL / 分布式数据库 (3种)

| 数据库 | 驱动 ID | Go Native | JDBC | 优先级 | 推荐 Go 库 |
|--------|---------|-----------|------|--------|-----------|
| CockroachDB | `cockroachdb-native` | ✅ | ❌ | P1 | `lib/pq` 或 `pgx` |
| TiDB | `tidb-native` | ✅ | ❌ | P1 | `go-sql-driver/mysql` |
| YugabyteDB | `yugabyte-native` | ✅ | ❌ | P2 | `lib/pq` 或 `pgx` |

---

## ☁️ 云数据库 (3种)

| 数据库 | 驱动 ID | Go Native | JDBC | 优先级 | 说明 |
|--------|---------|-----------|------|--------|------|
| Amazon Aurora | `amazon-aurora-native` | ✅ | ❌ | P1 | 兼容 MySQL/PostgreSQL |
| Google Cloud SQL | `google-cloudsql-native` | ✅ | ❌ | P1 | 兼容 MySQL/PostgreSQL |
| Azure SQL | `azure-sql-native` | ✅ | ❌ | P1 | 基于 SQL Server |

---

## 📈 分析型数据库 / OLAP (6种)

| 数据库 | 驱动 ID | Go Native | JDBC | 优先级 | 推荐 Go 库 |
|--------|---------|-----------|------|--------|-----------|
| ClickHouse | `clickhouse-native` | ✅ | ❌ | P1 | `ClickHouse/clickhouse-go/v2` |
| Vertica | `vertica-jdbc` | ❌ | ✅ | P2 | 仅 JDBC |
| Greenplum | `greenplum-native` | ✅ | ❌ | P2 | `lib/pq` |
| Snowflake | `snowflake-jdbc` | ❌ | ✅ | P1 | 官方提供 Go SDK |
| Amazon Redshift | `redshift-native` | ✅ | ❌ | P1 | `lib/pq` |
| Google BigQuery | `bigquery-jdbc` | ❌ | ✅ | P1 | 官方 Go SDK |

---

## 🐘 大数据 / Hadoop 生态 (5种)

| 数据库 | 驱动 ID | Go Native | JDBC | 优先级 | 说明 |
|--------|---------|-----------|------|--------|------|
| Apache Hive | `hive-jdbc` | ❌ | ✅ | P1 | 仅 JDBC |
| Apache Impala | `impala-jdbc` | ❌ | ✅ | P2 | 仅 JDBC |
| Presto | `presto-jdbc` | ❌ | ✅ | P1 | 有 Go 客户端可选 |
| Trino | `trino-jdbc` | ❌ | ✅ | P1 | Presto 分支 |
| Spark SQL | `sparksql-jdbc` | ❌ | ✅ | P2 | 仅 JDBC |

---

## ⏱️ 时序数据库 (3种)

| 数据库 | 驱动 ID | Go Native | JDBC | 优先级 | 推荐 Go 库 |
|--------|---------|-----------|------|--------|-----------|
| InfluxDB | `influxdb-native` | ✅ | ❌ | P1 | `influxdata/influxdb-client-go` |
| TimescaleDB | `timescaledb-native` | ✅ | ❌ | P1 | `jackc/pgx/v5` |
| OpenTSDB | `opentsdb-jdbc` | ❌ | ✅ | P2 | 仅 JDBC |

---

## 💾 嵌入式 / 轻量级数据库 (4种)

| 数据库 | 驱动 ID | Go Native | JDBC | 优先级 | 推荐 Go 库 |
|--------|---------|-----------|------|--------|-----------|
| DuckDB | `duckdb-native` | ✅ | ❌ | P1 | `marcelocfferreira/go-duckdb` |
| H2 | `h2-jdbc` | ❌ | ✅ | P2 | 仅 JDBC |
| Apache Derby | `derby-jdbc` | ❌ | ✅ | P2 | 仅 JDBC |
| Firebird | `firebird-jdbc` | ❌ | ✅ | P2 | 有 Go 驱动可选 |

---

## 📄 NoSQL - 文档型 (3种)

| 数据库 | 驱动 ID | Go Native | JDBC | 优先级 | 推荐 Go 库 |
|--------|---------|-----------|------|--------|-----------|
| MongoDB | `mongodb-native` | ✅ | ❌ | P0 | `mongodb/mongo-go-driver` |
| CouchDB | `couchdb-native` | ✅ | ❌ | P2 | `go-kivik/kivik/v4` |
| Azure Cosmos DB | `cosmosdb-jdbc` | ❌ | ✅ | P2 | 仅 JDBC |

---

## 🔑 NoSQL - 键值型 (3种)

| 数据库 | 驱动 ID | Go Native | JDBC | 优先级 | 推荐 Go 库 |
|--------|---------|-----------|------|--------|-----------|
| Redis | `redis-native` | ✅ | ❌ | P0 | `redis/go-redis/v9` |
| Memcached | `memcached-native` | ✅ | ❌ | P2 | `bradfitz/gomemcache` |
| Amazon DynamoDB | `dynamodb-native` | ✅ | ❌ | P1 | AWS SDK Go v2 |

---

## 📊 NoSQL - 列族型 (2种)

| 数据库 | 驱动 ID | Go Native | JDBC | 优先级 | 推荐 Go 库 |
|--------|---------|-----------|------|--------|-----------|
| Apache Cassandra | `cassandra-native` | ✅ | ❌ | P1 | `gocql/gocql` |
| Apache HBase | `hbase-jdbc` | ❌ | ✅ | P2 | 仅 JDBC |

---

## 🕸️ NoSQL - 图数据库 (2种)

| 数据库 | 驱动 ID | Go Native | JDBC | 优先级 | 推荐 Go 库 |
|--------|---------|-----------|------|--------|-----------|
| Neo4j | `neo4j-native` | ✅ | ❌ | P1 | `neo4j/neo4j-go-driver/v5` |
| JanusGraph | `janusgraph-jdbc` | ❌ | ✅ | P2 | 仅 JDBC |

---

## 🔍 搜索引擎 (2种)

| 数据库 | 驱动 ID | Go Native | JDBC | 优先级 | 推荐 Go 库 |
|--------|---------|-----------|------|--------|-----------|
| Elasticsearch | `elasticsearch-native` | ✅ | ❌ | P0 | `elastic/go-elasticsearch/v8` |
| Apache Solr | `solr-jdbc` | ❌ | ✅ | P2 | 仅 JDBC |

---

## 🔧 其他特殊数据库 (3种)

| 数据库 | 驱动 ID | Go Native | JDBC | 优先级 | 说明 |
|--------|---------|-----------|------|--------|------|
| SAP HANA | `sap-hana-jdbc` | ❌ | ✅ | P2 | 仅 JDBC |
| SAP MaxDB | `maxdb-jdbc` | ❌ | ✅ | P3 | 仅 JDBC |
| Altibase | `altibase-jdbc` | ❌ | ✅ | P3 | 仅 JDBC |

---

## 📋 驱动实现状态图例

| 符号 | 含义 |
|------|------|
| ✅ | 已实现 / 计划支持 |
| ❌ | 不支持 |
| P0 | 最高优先级（核心数据库） |
| P1 | 高优先级（常用数据库） |
| P2 | 中优先级（企业数据库） |
| P3 | 低优先级（特殊数据库） |

---

## 🚀 实施路线图

### Phase 1: 核心数据库 (已完成)
- [x] MySQL (Go Native)
- [ ] PostgreSQL (Go Native)
- [ ] SQLite (Go Native)
- [ ] MongoDB (Go Native)
- [ ] Redis (Go Native)
- [ ] Elasticsearch (Go Native)

### Phase 2: 常用数据库 (进行中)
- [ ] Oracle (Go Native + JDBC)
- [ ] SQL Server (Go Native + JDBC)
- [ ] MariaDB (Go Native + JDBC)
- [ ] ClickHouse (Go Native)
- [ ] InfluxDB (Go Native)
- [ ] DuckDB (Go Native)

### Phase 3: 企业数据库
- [ ] DB2 (JDBC)
- [ ] Sybase (JDBC)
- [ ] Teradata (JDBC)
- [ ] SAP HANA (JDBC)
- [ ] Snowflake (JDBC)
- [ ] BigQuery (JDBC)

### Phase 4: 大数据生态
- [ ] Hive (JDBC)
- [ ] Presto/Trino (JDBC)
- [ ] Spark SQL (JDBC)
- [ ] Cassandra (Go Native)
- [ ] HBase (JDBC)

### Phase 5: 特殊场景
- [ ] Neo4j (Go Native)
- [ ] DynamoDB (Go Native)
- [ ] Cosmos DB (JDBC)
- [ ] TimescaleDB (Go Native)
- [ ] CockroachDB (Go Native)

---

## 📝 添加新数据库的步骤

1. **在 `internal/connectorapi/types.go` 中添加 DatabaseType 常量**
2. **创建目录结构** `internal/connectors/{db_name}/{go_native,jdbc}/`
3. **实现驱动** 遵循 `DatabaseDriver` 接口
4. **注册驱动** 在 `connectorsvc/service.go` 中注册
5. **编写测试** 创建单元测试和集成测试
6. **更新文档** 更新本清单和 API 文档

---

**最后更新**: 2026-05-13  
**数据库总数**: 49 种  
**已实现**: 1 种 (MySQL Go Native)  
**进行中**: 0 种  
**待实现**: 48 种
