// Package connectorapi provides database driver interfaces and type definitions
package connectorapi

import (
	"context"
)

// DatabaseDriver 数据库驱动接口
//
// 所有数据库驱动（Go Native 和 JDBC）都必须实现此接口。
// 这种设计确保了驱动的 interchangeable（可互换性），
// 上层服务无需关心底层是原生驱动还是 JDBC 桥接。
type DatabaseDriver interface {
	// GetMetadata 返回驱动元数据
	GetMetadata() DriverMetadata

	// Connect 建立数据库连接，返回连接 ID
	Connect(ctx context.Context, config ConnectionConfig) (string, error)

	// Disconnect 断开指定连接
	Disconnect(ctx context.Context, connectionID string) error

	// ExecuteQuery 执行 SQL 查询
	ExecuteQuery(ctx context.Context, connectionID string, sql string, params []interface{}) (*QueryResult, error)

	// ExecuteUpdate 执行 SQL 更新/插入/删除
	ExecuteUpdate(ctx context.Context, connectionID string, sql string, params []interface{}) (int64, error)

	// ListTables 列出数据库中的表
	ListTables(ctx context.Context, connectionID string, schema string) ([]TableInfo, error)

	// GetTableSchema 获取表结构信息
	GetTableSchema(ctx context.Context, connectionID string, tableName string, schema string) ([]ColumnMeta, error)

	// TestConnection 测试连接（不建立持久连接）
	TestConnection(ctx context.Context, config ConnectionConfig) error

	// Close 关闭驱动资源，释放所有连接
	Close() error
}

// DriverType 驱动类型
type DriverType string

const (
	DriverTypeNative DriverType = "native" // Go 原生驱动
	DriverTypeJDBC   DriverType = "jdbc"   // JDBC 桥接驱动
)

// DatabaseType 数据库类型
type DatabaseType string

const (
	// 关系型数据库 - 主流
	DBTypeMySQL      DatabaseType = "mysql"
	DBTypePostgreSQL DatabaseType = "postgresql"
	DBTypeSQLite     DatabaseType = "sqlite"
	DBTypeOracle     DatabaseType = "oracle"
	DBTypeSQLServer  DatabaseType = "sqlserver"
	DBTypeMariaDB    DatabaseType = "mariadb"
	
	// 关系型数据库 - 企业级
	DBTypeDB2        DatabaseType = "db2"
	DBTypeSybase     DatabaseType = "sybase"
	DBTypeInformix   DatabaseType = "informix"
	DBTypeTeradata   DatabaseType = "teradata"
	
	// NewSQL / 分布式数据库
	DBTypeCockroachDB DatabaseType = "cockroachdb"
	DBTypeTiDB        DatabaseType = "tidb"
	DBTypeYugabyte    DatabaseType = "yugabyte"
	
	// 云数据库
	DBTypeAmazonAurora    DatabaseType = "amazon-aurora"
	DBTypeGoogleCloudSQL  DatabaseType = "google-cloudsql"
	DBTypeAzureSQL        DatabaseType = "azure-sql"
	
	// 分析型数据库 / OLAP
	DBTypeClickHouse   DatabaseType = "clickhouse"
	DBTypeVertica      DatabaseType = "vertica"
	DBTypeGreenplum    DatabaseType = "greenplum"
	DBTypeSnowflake    DatabaseType = "snowflake"
	DBTypeRedshift     DatabaseType = "redshift"
	DBTypeBigQuery     DatabaseType = "bigquery"
	
	// 国产数据库 - 关系型
	DBTypeGaussDB    DatabaseType = "gaussdb"     // 华为 GaussDB
	DBTypeDameng     DatabaseType = "dameng"       // 达梦数据库
	DBTypeOceanBase  DatabaseType = "oceanbase"    // 蚂蚁 OceanBase
	DBTypeKingbase   DatabaseType = "kingbase"     // 人大金仓 KingbaseES
	DBTypeShenTong   DatabaseType = "shentong"     // 神舟通用 ShenTong
	DBTypeGBase      DatabaseType = "gbase"        // 南大通用 GBase
	DBTypePolarDB    DatabaseType = "polardb"      // 阿里云 PolarDB
	DBTypeTDSQL      DatabaseType = "tdsql"        // 腾讯云 TDSQL
	
	// 大数据 / Hadoop 生态
	DBTypeHive       DatabaseType = "hive"
	DBTypeImpala     DatabaseType = "impala"
	DBTypePresto     DatabaseType = "presto"
	DBTypeTrino      DatabaseType = "trino"
	DBTypeSparkSQL   DatabaseType = "sparksql"
	
	// 时序数据库
	DBTypeInfluxDB   DatabaseType = "influxdb"
	DBTypeTimescaleDB DatabaseType = "timescaledb"
	DBTypeOpenTSDB   DatabaseType = "opentsdb"
	
	// 嵌入式 / 轻量级数据库
	DBTypeDuckDB     DatabaseType = "duckdb"
	DBTypeH2         DatabaseType = "h2"
	DBTypeDerby      DatabaseType = "derby"
	DBTypeFirebird   DatabaseType = "firebird"
	
	// NoSQL - 文档型
	DBTypeMongoDB    DatabaseType = "mongodb"
	DBTypeCouchDB    DatabaseType = "couchdb"
	DBTypeCosmosDB   DatabaseType = "cosmosdb"
	
	// NoSQL - 键值型
	DBTypeRedis      DatabaseType = "redis"
	DBTypeMemcached  DatabaseType = "memcached"
	DBTypeDynamoDB   DatabaseType = "dynamodb"
	
	// NoSQL - 列族型
	DBTypeCassandra  DatabaseType = "cassandra"
	DBTypeHBase      DatabaseType = "hbase"
	
	// NoSQL - 图数据库
	DBTypeNeo4j      DatabaseType = "neo4j"
	DBTypeJanusGraph DatabaseType = "janusgraph"
	
	// 搜索引擎
	DBTypeElasticsearch DatabaseType = "elasticsearch"
	DBTypeSolr          DatabaseType = "solr"
	
	// 其他特殊数据库
	DBTypeSAP_HANA   DatabaseType = "sap-hana"
	DBTypeMaxDB      DatabaseType = "maxdb"
	DBTypeAltibase   DatabaseType = "altibase"
)

// DriverMetadata 驱动元数据
type DriverMetadata struct {
	ID           string                 `json:"id"`             // 唯一标识，如 "mysql-native", "oracle-jdbc"
	Name         string                 `json:"name"`           // 显示名称
	DBType       DatabaseType           `json:"db_type"`        // 数据库类型
	DriverType   DriverType             `json:"driver_type"`    // 驱动类型
	Version      string                 `json:"version"`        // 驱动版本
	Priority     int                    `json:"priority"`       // 优先级（数值越大优先级越高）
	IsBuiltin    bool                   `json:"is_builtin"`     // 是否内置
	Capabilities []string               `json:"capabilities"`   // 能力列表
	Config       map[string]interface{} `json:"driver_config"`  // 驱动特定配置
}

// ConnectionConfig 连接配置
type ConnectionConfig struct {
	DriverID string                 `json:"driver_id"`   // 使用的驱动 ID
	Host     string                 `json:"host,omitempty"`
	Port     int                    `json:"port,omitempty"`
	Database string                 `json:"database,omitempty"`
	Username string                 `json:"username,omitempty"`
	Password string                 `json:"password,omitempty"` // 敏感信息
	DSN      string                 `json:"dsn,omitempty"`      // 完整连接字符串（优先使用）
	Extra    map[string]interface{} `json:"extra,omitempty"`    // 额外参数
}

// QueryResult 查询结果（统一格式）
type QueryResult struct {
	Columns []ColumnMeta    `json:"columns"`
	Rows    [][]interface{} `json:"rows"`
	Count   int             `json:"count"`
}

// ColumnMeta 列元数据
type ColumnMeta struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Nullable bool   `json:"nullable"`
}

// TableInfo 表信息
type TableInfo struct {
	Name    string       `json:"name"`
	Schema  string       `json:"schema,omitempty"`
	Columns []ColumnMeta `json:"columns"`
}
