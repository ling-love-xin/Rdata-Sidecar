// Package pool 提供数据库连接池管理功能
package pool

import (
	"database/sql"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
)

// PoolConfig 连接池配置
type PoolConfig struct {
	MaxOpenConns    int           `json:"max_open_conns"`     // 最大打开连接数
	MaxIdleConns    int           `json:"max_idle_conns"`     // 最大空闲连接数
	ConnMaxLifetime time.Duration `json:"conn_max_lifetime"`  // 连接最大存活时间
	ConnMaxIdleTime time.Duration `json:"conn_max_idle_time"` // 连接最大空闲时间
}

// DefaultPoolConfig 默认连接池配置
func DefaultPoolConfig() PoolConfig {
	return PoolConfig{
		MaxOpenConns:    25,
		MaxIdleConns:    10,
		ConnMaxLifetime: 5 * time.Minute,
		ConnMaxIdleTime: 2 * time.Minute,
	}
}

// GetPoolConfigForDBType 根据数据库类型获取推荐的连接池配置
func GetPoolConfigForDBType(dbType string) PoolConfig {
	switch dbType {
	// ==================== 关系型数据库 ====================
	case "mysql":
		return PoolConfig{
			MaxOpenConns:    25,
			MaxIdleConns:    10,
			ConnMaxLifetime: 5 * time.Minute,
			ConnMaxIdleTime: 2 * time.Minute,
		}
	case "postgresql":
		return PoolConfig{
			MaxOpenConns:    20,
			MaxIdleConns:    10,
			ConnMaxLifetime: 5 * time.Minute,
			ConnMaxIdleTime: 2 * time.Minute,
		}
	case "sqlite":
		// SQLite 不支持并发写入
		return PoolConfig{
			MaxOpenConns:    1,
			MaxIdleConns:    1,
			ConnMaxLifetime: 10 * time.Minute,
			ConnMaxIdleTime: 5 * time.Minute,
		}
	case "mariadb":
		return PoolConfig{
			MaxOpenConns:    25,
			MaxIdleConns:    10,
			ConnMaxLifetime: 5 * time.Minute,
			ConnMaxIdleTime: 2 * time.Minute,
		}
	case "oracle":
		return PoolConfig{
			MaxOpenConns:    30,
			MaxIdleConns:    15,
			ConnMaxLifetime: 5 * time.Minute,
			ConnMaxIdleTime: 2 * time.Minute,
		}
	case "sqlserver":
		return PoolConfig{
			MaxOpenConns:    25,
			MaxIdleConns:    10,
			ConnMaxLifetime: 5 * time.Minute,
			ConnMaxIdleTime: 2 * time.Minute,
		}
	case "db2":
		return PoolConfig{
			MaxOpenConns:    30,
			MaxIdleConns:    15,
			ConnMaxLifetime: 5 * time.Minute,
			ConnMaxIdleTime: 2 * time.Minute,
		}
	case "firebird":
		return PoolConfig{
			MaxOpenConns:    20,
			MaxIdleConns:    10,
			ConnMaxLifetime: 5 * time.Minute,
			ConnMaxIdleTime: 2 * time.Minute,
		}
	case "informix":
		return PoolConfig{
			MaxOpenConns:    25,
			MaxIdleConns:    10,
			ConnMaxLifetime: 5 * time.Minute,
			ConnMaxIdleTime: 2 * time.Minute,
		}
	case "sybase":
		return PoolConfig{
			MaxOpenConns:    25,
			MaxIdleConns:    10,
			ConnMaxLifetime: 5 * time.Minute,
			ConnMaxIdleTime: 2 * time.Minute,
		}
	case "access":
		// Access 文件数据库，单连接
		return PoolConfig{
			MaxOpenConns:    1,
			MaxIdleConns:    1,
			ConnMaxLifetime: 10 * time.Minute,
			ConnMaxIdleTime: 5 * time.Minute,
		}
	case "h2":
		return PoolConfig{
			MaxOpenConns:    10,
			MaxIdleConns:    5,
			ConnMaxLifetime: 5 * time.Minute,
			ConnMaxIdleTime: 2 * time.Minute,
		}
	case "hsqldb":
		return PoolConfig{
			MaxOpenConns:    10,
			MaxIdleConns:    5,
			ConnMaxLifetime: 5 * time.Minute,
			ConnMaxIdleTime: 2 * time.Minute,
		}
	case "derby":
		return PoolConfig{
			MaxOpenConns:    10,
			MaxIdleConns:    5,
			ConnMaxLifetime: 5 * time.Minute,
			ConnMaxIdleTime: 2 * time.Minute,
		}
	case "hana":
		return PoolConfig{
			MaxOpenConns:    30,
			MaxIdleConns:    15,
			ConnMaxLifetime: 5 * time.Minute,
			ConnMaxIdleTime: 2 * time.Minute,
		}
	case "teradata":
		return PoolConfig{
			MaxOpenConns:    30,
			MaxIdleConns:    15,
			ConnMaxLifetime: 5 * time.Minute,
			ConnMaxIdleTime: 2 * time.Minute,
		}
	case "netezza":
		return PoolConfig{
			MaxOpenConns:    30,
			MaxIdleConns:    15,
			ConnMaxLifetime: 5 * time.Minute,
			ConnMaxIdleTime: 2 * time.Minute,
		}
	case "greenplum":
		return PoolConfig{
			MaxOpenConns:    25,
			MaxIdleConns:    10,
			ConnMaxLifetime: 5 * time.Minute,
			ConnMaxIdleTime: 2 * time.Minute,
		}

	// ==================== NewSQL/分布式数据库 ====================
	case "cockroachdb":
		return PoolConfig{
			MaxOpenConns:    25,
			MaxIdleConns:    10,
			ConnMaxLifetime: 5 * time.Minute,
			ConnMaxIdleTime: 2 * time.Minute,
		}
	case "tidb":
		return PoolConfig{
			MaxOpenConns:    30,
			MaxIdleConns:    15,
			ConnMaxLifetime: 5 * time.Minute,
			ConnMaxIdleTime: 2 * time.Minute,
		}
	case "vitess":
		return PoolConfig{
			MaxOpenConns:    30,
			MaxIdleConns:    15,
			ConnMaxLifetime: 5 * time.Minute,
			ConnMaxIdleTime: 2 * time.Minute,
		}
	case "yugabytedb":
		return PoolConfig{
			MaxOpenConns:    25,
			MaxIdleConns:    10,
			ConnMaxLifetime: 5 * time.Minute,
			ConnMaxIdleTime: 2 * time.Minute,
		}

	// ==================== 云数据库 ====================
	case "aurora-mysql":
		return PoolConfig{
			MaxOpenConns:    30,
			MaxIdleConns:    15,
			ConnMaxLifetime: 5 * time.Minute,
			ConnMaxIdleTime: 2 * time.Minute,
		}
	case "aurora-postgresql":
		return PoolConfig{
			MaxOpenConns:    30,
			MaxIdleConns:    15,
			ConnMaxLifetime: 5 * time.Minute,
			ConnMaxIdleTime: 2 * time.Minute,
		}
	case "cloud-sql-mysql":
		return PoolConfig{
			MaxOpenConns:    25,
			MaxIdleConns:    10,
			ConnMaxLifetime: 5 * time.Minute,
			ConnMaxIdleTime: 2 * time.Minute,
		}
	case "cloud-sql-postgresql":
		return PoolConfig{
			MaxOpenConns:    25,
			MaxIdleConns:    10,
			ConnMaxLifetime: 5 * time.Minute,
			ConnMaxIdleTime: 2 * time.Minute,
		}
	case "cloud-sql-sqlserver":
		return PoolConfig{
			MaxOpenConns:    25,
			MaxIdleConns:    10,
			ConnMaxLifetime: 5 * time.Minute,
			ConnMaxIdleTime: 2 * time.Minute,
		}
	case "azure-sql":
		return PoolConfig{
			MaxOpenConns:    30,
			MaxIdleConns:    15,
			ConnMaxLifetime: 5 * time.Minute,
			ConnMaxIdleTime: 2 * time.Minute,
		}
	case "cosmosdb":
		return PoolConfig{
			MaxOpenConns:    20,
			MaxIdleConns:    10,
			ConnMaxLifetime: 5 * time.Minute,
			ConnMaxIdleTime: 2 * time.Minute,
		}

	// ==================== OLAP/分析型数据库 ====================
	case "clickhouse":
		return PoolConfig{
			MaxOpenConns:    20,
			MaxIdleConns:    10,
			ConnMaxLifetime: 5 * time.Minute,
			ConnMaxIdleTime: 2 * time.Minute,
		}
	case "duckdb":
		// DuckDB 嵌入式分析数据库，单连接
		return PoolConfig{
			MaxOpenConns:    1,
			MaxIdleConns:    1,
			ConnMaxLifetime: 10 * time.Minute,
			ConnMaxIdleTime: 5 * time.Minute,
		}
	case "presto":
		return PoolConfig{
			MaxOpenConns:    20,
			MaxIdleConns:    10,
			ConnMaxLifetime: 5 * time.Minute,
			ConnMaxIdleTime: 2 * time.Minute,
		}
	case "trino":
		return PoolConfig{
			MaxOpenConns:    20,
			MaxIdleConns:    10,
			ConnMaxLifetime: 5 * time.Minute,
			ConnMaxIdleTime: 2 * time.Minute,
		}
	case "druid":
		return PoolConfig{
			MaxOpenConns:    20,
			MaxIdleConns:    10,
			ConnMaxLifetime: 5 * time.Minute,
			ConnMaxIdleTime: 2 * time.Minute,
		}
	case "pinot":
		return PoolConfig{
			MaxOpenConns:    20,
			MaxIdleConns:    10,
			ConnMaxLifetime: 5 * time.Minute,
			ConnMaxIdleTime: 2 * time.Minute,
		}
	case "vertica":
		return PoolConfig{
			MaxOpenConns:    25,
			MaxIdleConns:    10,
			ConnMaxLifetime: 5 * time.Minute,
			ConnMaxIdleTime: 2 * time.Minute,
		}
	case "redshift":
		return PoolConfig{
			MaxOpenConns:    25,
			MaxIdleConns:    10,
			ConnMaxLifetime: 5 * time.Minute,
			ConnMaxIdleTime: 2 * time.Minute,
		}
	case "snowflake":
		return PoolConfig{
			MaxOpenConns:    20,
			MaxIdleConns:    10,
			ConnMaxLifetime: 5 * time.Minute,
			ConnMaxIdleTime: 2 * time.Minute,
		}
	case "bigquery":
		return PoolConfig{
			MaxOpenConns:    15,
			MaxIdleConns:    5,
			ConnMaxLifetime: 5 * time.Minute,
			ConnMaxIdleTime: 2 * time.Minute,
		}

	// ==================== 国产数据库 ====================
	case "gaussdb":
		// 华为 GaussDB - 企业级分布式数据库
		return PoolConfig{
			MaxOpenConns:    30,
			MaxIdleConns:    15,
			ConnMaxLifetime: 5 * time.Minute,
			ConnMaxIdleTime: 2 * time.Minute,
		}
	case "dameng":
		// 达梦数据库 - 国产关系型数据库
		return PoolConfig{
			MaxOpenConns:    25,
			MaxIdleConns:    10,
			ConnMaxLifetime: 5 * time.Minute,
			ConnMaxIdleTime: 2 * time.Minute,
		}
	case "oceanbase":
		// 蚂蚁 OceanBase - 分布式 NewSQL 数据库
		return PoolConfig{
			MaxOpenConns:    30,
			MaxIdleConns:    15,
			ConnMaxLifetime: 5 * time.Minute,
			ConnMaxIdleTime: 2 * time.Minute,
		}
	case "kingbase":
		// 人大金仓 KingbaseES - 国产关系型数据库
		return PoolConfig{
			MaxOpenConns:    25,
			MaxIdleConns:    10,
			ConnMaxLifetime: 5 * time.Minute,
			ConnMaxIdleTime: 2 * time.Minute,
		}
	case "shentong":
		// 神舟通用 ShenTong - 国产关系型数据库
		return PoolConfig{
			MaxOpenConns:    25,
			MaxIdleConns:    10,
			ConnMaxLifetime: 5 * time.Minute,
			ConnMaxIdleTime: 2 * time.Minute,
		}
	case "gbase":
		// 南大通用 GBase - 国产分析型数据库
		return PoolConfig{
			MaxOpenConns:    25,
			MaxIdleConns:    10,
			ConnMaxLifetime: 5 * time.Minute,
			ConnMaxIdleTime: 2 * time.Minute,
		}
	case "polardb":
		// 阿里云 PolarDB - 云原生数据库
		return PoolConfig{
			MaxOpenConns:    30,
			MaxIdleConns:    15,
			ConnMaxLifetime: 5 * time.Minute,
			ConnMaxIdleTime: 2 * time.Minute,
		}
	case "tdsql":
		// 腾讯云 TDSQL - 分布式数据库
		return PoolConfig{
			MaxOpenConns:    30,
			MaxIdleConns:    15,
			ConnMaxLifetime: 5 * time.Minute,
			ConnMaxIdleTime: 2 * time.Minute,
		}

	// ==================== 大数据/Hadoop生态 ====================
	case "hive":
		return PoolConfig{
			MaxOpenConns:    20,
			MaxIdleConns:    10,
			ConnMaxLifetime: 5 * time.Minute,
			ConnMaxIdleTime: 2 * time.Minute,
		}
	case "impala":
		return PoolConfig{
			MaxOpenConns:    20,
			MaxIdleConns:    10,
			ConnMaxLifetime: 5 * time.Minute,
			ConnMaxIdleTime: 2 * time.Minute,
		}
	case "spark":
		return PoolConfig{
			MaxOpenConns:    20,
			MaxIdleConns:    10,
			ConnMaxLifetime: 5 * time.Minute,
			ConnMaxIdleTime: 2 * time.Minute,
		}

	// ==================== 时序数据库 ====================
	case "influxdb":
		return PoolConfig{
			MaxOpenConns:    15,
			MaxIdleConns:    5,
			ConnMaxLifetime: 5 * time.Minute,
			ConnMaxIdleTime: 2 * time.Minute,
		}
	case "timescaledb":
		return PoolConfig{
			MaxOpenConns:    25,
			MaxIdleConns:    10,
			ConnMaxLifetime: 5 * time.Minute,
			ConnMaxIdleTime: 2 * time.Minute,
		}
	case "questdb":
		return PoolConfig{
			MaxOpenConns:    20,
			MaxIdleConns:    10,
			ConnMaxLifetime: 5 * time.Minute,
			ConnMaxIdleTime: 2 * time.Minute,
		}

	// ==================== NoSQL/文档数据库 ====================
	case "mongodb":
		return PoolConfig{
			MaxOpenConns:    20,
			MaxIdleConns:    10,
			ConnMaxLifetime: 5 * time.Minute,
			ConnMaxIdleTime: 2 * time.Minute,
		}
	case "cassandra":
		return PoolConfig{
			MaxOpenConns:    20,
			MaxIdleConns:    10,
			ConnMaxLifetime: 5 * time.Minute,
			ConnMaxIdleTime: 2 * time.Minute,
		}
	case "elasticsearch":
		return PoolConfig{
			MaxOpenConns:    15,
			MaxIdleConns:    5,
			ConnMaxLifetime: 5 * time.Minute,
			ConnMaxIdleTime: 2 * time.Minute,
		}

	// ==================== 内存数据库 ====================
	case "redis":
		return PoolConfig{
			MaxOpenConns:    20,
			MaxIdleConns:    10,
			ConnMaxLifetime: 5 * time.Minute,
			ConnMaxIdleTime: 2 * time.Minute,
		}
	case "memcached":
		return PoolConfig{
			MaxOpenConns:    20,
			MaxIdleConns:    10,
			ConnMaxLifetime: 5 * time.Minute,
			ConnMaxIdleTime: 2 * time.Minute,
		}

	// ==================== 其他数据库 ====================
	default:
		return DefaultPoolConfig()
	}
}

// ConnectionStore 连接存储，管理所有数据库连接
type ConnectionStore struct {
	connections map[string]*sql.DB
	mu          sync.RWMutex
}

// NewConnectionStore 创建新的连接存储
func NewConnectionStore() *ConnectionStore {
	return &ConnectionStore{
		connections: make(map[string]*sql.DB),
	}
}

// Store 存储一个数据库连接，返回连接 ID
func (cs *ConnectionStore) Store(db *sql.DB) string {
	cs.mu.Lock()
	defer cs.mu.Unlock()

	connID := uuid.New().String()
	cs.connections[connID] = db
	return connID
}

// Get 根据连接 ID 获取数据库连接
func (cs *ConnectionStore) Get(connID string) (*sql.DB, error) {
	cs.mu.RLock()
	defer cs.mu.RUnlock()

	db, exists := cs.connections[connID]
	if !exists {
		return nil, fmt.Errorf("connection '%s' not found", connID)
	}

	return db, nil
}

// Remove 移除并关闭一个连接
func (cs *ConnectionStore) Remove(connID string) error {
	cs.mu.Lock()
	defer cs.mu.Unlock()

	db, exists := cs.connections[connID]
	if !exists {
		return fmt.Errorf("connection '%s' not found", connID)
	}

	delete(cs.connections, connID)
	return db.Close()
}

// CloseAll 关闭所有连接
func (cs *ConnectionStore) CloseAll() error {
	cs.mu.Lock()
	defer cs.mu.Unlock()

	var lastErr error
	for connID, db := range cs.connections {
		if err := db.Close(); err != nil {
			lastErr = err
		}
		delete(cs.connections, connID)
	}

	return lastErr
}

// Count 获取当前活跃连接数
func (cs *ConnectionStore) Count() int {
	cs.mu.RLock()
	defer cs.mu.RUnlock()

	return len(cs.connections)
}

// ConfigurePool 配置连接池参数
func ConfigurePool(db *sql.DB, config PoolConfig) {
	db.SetMaxOpenConns(config.MaxOpenConns)
	db.SetMaxIdleConns(config.MaxIdleConns)
	db.SetConnMaxLifetime(config.ConnMaxLifetime)
	db.SetConnMaxIdleTime(config.ConnMaxIdleTime)
}

// GetPoolStats 获取连接池统计信息
func GetPoolStats(db *sql.DB) map[string]interface{} {
	stats := db.Stats()

	return map[string]interface{}{
		"max_open_connections": stats.MaxOpenConnections,
		"open_connections":     stats.OpenConnections,
		"in_use":               stats.InUse,
		"idle":                 stats.Idle,
		"wait_count":           stats.WaitCount,
		"wait_duration":        stats.WaitDuration.String(),
		"max_idle_closed":      stats.MaxIdleClosed,
		"max_lifetime_closed":  stats.MaxLifetimeClosed,
	}
}
