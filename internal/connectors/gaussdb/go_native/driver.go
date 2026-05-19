// Package go_native provides GaussDB native Go driver implementation
package go_native

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/rdatastation/rdata-sidecar/internal/drivers"
	"github.com/rdatastation/rdata-sidecar/internal/pool"
)

// GaussDBDriver GaussDB 原生驱动实现
// GaussDB 兼容 PostgreSQL 协议，因此可以使用 pgx 库连接
type GaussDBDriver struct {
	metadata  drivers.DriverMetadata
	connStore *drivers.ConnectionStore
}

// NewGaussDBDriver 创建新的 GaussDB 驱动实例
func NewGaussDBDriver() *GaussDBDriver {
	metadata := drivers.DriverMetadata{
		ID:           "gaussdb-native",
		Name:         "GaussDB (Go Native)",
		DBType:       drivers.DBTypeGaussDB,
		DriverType:   drivers.DriverTypeNative,
		Version:      "1.0.0",
		Priority:     95,
		IsBuiltin:    true,
		Capabilities: []string{"query", "metadata", "batch", "transactions", "arrays", "jsonb"},
		Config: map[string]interface{}{
			"default_port":        5432,
			"supports_ssl":        true,
			"ssl_mode":            "prefer",
			"compatibility":       "PostgreSQL 9.6+",
			"distributed_support": true,
			"vendor":              "Huawei",
		},
	}

	return &GaussDBDriver{
		metadata:  metadata,
		connStore: drivers.NewConnectionStore(),
	}
}

// buildDSN 构建 GaussDB DSN
func (d *GaussDBDriver) buildDSN(config drivers.ConnectionConfig) string {
	if config.DSN != "" {
		return config.DSN
	}

	host := config.Host
	if host == "" {
		host = "localhost"
	}

	port := config.Port
	if port == 0 {
		port = 5432 // GaussDB 默认端口与 PostgreSQL 相同
	}

	// 构建 PostgreSQL 风格的 DSN
	var parts []string
	parts = append(parts, fmt.Sprintf("host=%s", host))
	parts = append(parts, fmt.Sprintf("port=%d", port))

	if config.Database != "" {
		parts = append(parts, fmt.Sprintf("dbname=%s", config.Database))
	}
	if config.Username != "" {
		parts = append(parts, fmt.Sprintf("user=%s", config.Username))
	}
	if config.Password != "" {
		parts = append(parts, fmt.Sprintf("password=%s", config.Password))
	}

	// 添加默认参数
	parts = append(parts, "sslmode=prefer")
	parts = append(parts, "connect_timeout=10")

	return strings.Join(parts, " ")
}

// GetMetadata 返回驱动元数据
func (d *GaussDBDriver) GetMetadata() drivers.DriverMetadata {
	return d.metadata
}

// Connect 建立数据库连接
func (d *GaussDBDriver) Connect(ctx context.Context, config drivers.ConnectionConfig) (string, error) {
	dsn := d.buildDSN(config)

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return "", drivers.WrapDriverError(err, "打开连接")
	}

	poolConfig := pool.GetPoolConfigForDBType(string(drivers.DBTypeGaussDB))
	pool.ConfigurePool(db, poolConfig)

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return "", drivers.WrapDriverError(err, "测试连接")
	}

	connID := d.connStore.Store(db)
	return connID, nil
}

// Disconnect 断开连接
func (d *GaussDBDriver) Disconnect(ctx context.Context, connectionID string) error {
	return d.connStore.Remove(connectionID)
}

// ExecuteQuery 执行查询
func (d *GaussDBDriver) ExecuteQuery(ctx context.Context, connectionID string, sqlQuery string, params []interface{}) (*drivers.QueryResult, error) {
	db, err := d.connStore.Get(connectionID)
	if err != nil {
		return nil, err
	}

	rows, err := db.QueryContext(ctx, sqlQuery, params...)
	if err != nil {
		return nil, drivers.WrapDriverError(err, "执行查询")
	}
	defer rows.Close()

	result, err := drivers.SerializeRows(rows)
	if err != nil {
		return nil, drivers.WrapDriverError(err, "序列化结果")
	}

	return result, nil
}

// ExecuteUpdate 执行更新/插入/删除
func (d *GaussDBDriver) ExecuteUpdate(ctx context.Context, connectionID string, sqlQuery string, params []interface{}) (int64, error) {
	db, err := d.connStore.Get(connectionID)
	if err != nil {
		return 0, drivers.WrapDriverError(err, "获取连接")
	}

	result, err := db.ExecContext(ctx, sqlQuery, params...)
	if err != nil {
		return 0, drivers.WrapDriverError(err, "执行更新")
	}

	return result.RowsAffected()
}

// ListTables 列出所有表
func (d *GaussDBDriver) ListTables(ctx context.Context, connectionID string, schema string) ([]drivers.TableInfo, error) {
	db, err := d.connStore.Get(connectionID)
	if err != nil {
		return nil, err
	}

	if schema == "" {
		schema = "public"
	}

	query := `
		SELECT table_name
		FROM information_schema.tables
		WHERE table_schema = $1 AND table_type = 'BASE TABLE'
		ORDER BY table_name
	`

	rows, err := db.QueryContext(ctx, query, schema)
	if err != nil {
		return nil, drivers.WrapDriverError(err, "列出表")
	}
	defer rows.Close()

	var tables []drivers.TableInfo
	for rows.Next() {
		var tableName string
		if err := rows.Scan(&tableName); err != nil {
			return nil, fmt.Errorf("扫描表名失败: %w", err)
		}
		tables = append(tables, drivers.TableInfo{
			Name:   tableName,
			Schema: schema,
		})
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tables, nil
}

// GetTableSchema 获取表结构
func (d *GaussDBDriver) GetTableSchema(ctx context.Context, connectionID string, tableName string, schema string) ([]drivers.ColumnMeta, error) {
	db, err := d.connStore.Get(connectionID)
	if err != nil {
		return nil, err
	}

	if schema == "" {
		schema = "public"
	}

	query := `
		SELECT column_name, data_type, is_nullable
		FROM information_schema.columns
		WHERE table_schema = $1 AND table_name = $2
		ORDER BY ordinal_position
	`

	rows, err := db.QueryContext(ctx, query, schema, tableName)
	if err != nil {
		return nil, drivers.WrapDriverError(err, "获取表结构")
	}
	defer rows.Close()

	var columns []drivers.ColumnMeta
	for rows.Next() {
		var colName, dataType, isNullable string
		if err := rows.Scan(&colName, &dataType, &isNullable); err != nil {
			return nil, fmt.Errorf("扫描列信息失败: %w", err)
		}
		columns = append(columns, drivers.ColumnMeta{
			Name:     colName,
			Type:     dataType,
			Nullable: isNullable == "YES",
		})
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return columns, nil
}

// TestConnection 测试连接
func (d *GaussDBDriver) TestConnection(ctx context.Context, config drivers.ConnectionConfig) error {
	dsn := d.buildDSN(config)

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return drivers.WrapDriverError(err, "打开连接")
	}
	defer db.Close()

	db.SetConnMaxLifetime(5 * time.Second)

	return db.PingContext(ctx)
}

// Close 关闭驱动资源
func (d *GaussDBDriver) Close() error {
	return d.connStore.CloseAll()
}
