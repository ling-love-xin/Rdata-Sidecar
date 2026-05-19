// Package go_native provides OceanBase native Go driver implementation
package go_native

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"github.com/rdatastation/rdata-sidecar/internal/drivers"
	"github.com/rdatastation/rdata-sidecar/internal/pool"
)

// OceanBaseDriver OceanBase 原生驱动实现
type OceanBaseDriver struct {
	metadata  drivers.DriverMetadata
	connStore *drivers.ConnectionStore
}

// NewOceanBaseDriver 创建新的 OceanBase 驱动实例
func NewOceanBaseDriver() *OceanBaseDriver {
	metadata := drivers.DriverMetadata{
		ID:           "oceanbase-native",
		Name:         "OceanBase (Go Native)",
		DBType:       drivers.DBTypeOceanBase,
		DriverType:   drivers.DriverTypeNative,
		Version:      "1.0.0",
		Priority:     95,
		IsBuiltin:    true,
		Capabilities: []string{"query", "metadata", "batch", "transactions"},
		Config: map[string]interface{}{
			"default_port":        2881,
			"supports_ssl":        true,
			"charset":             "utf8mb4",
			"parse_time":          true,
			"loc":                 "Local",
			"compatibility":       "MySQL 5.7/8.0",
			"distributed_support": true,
		},
	}

	return &OceanBaseDriver{
		metadata:  metadata,
		connStore: drivers.NewConnectionStore(),
	}
}

// buildDSN 构建 OceanBase DSN
func (d *OceanBaseDriver) buildDSN(config drivers.ConnectionConfig) string {
	if config.DSN != "" {
		return config.DSN
	}

	host := config.Host
	if host == "" {
		host = "localhost"
	}

	port := config.Port
	if port == 0 {
		port = 2881
	}

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s", config.Username, config.Password, host, port, config.Database)

	params := []string{
		"charset=utf8mb4",
		"parseTime=True",
		"loc=Local",
		"timeout=10s",
		"readTimeout=30s",
		"writeTimeout=30s",
	}

	if len(params) > 0 {
		dsn += "?" + strings.Join(params, "&")
	}

	return dsn
}

// GetMetadata 返回驱动元数据
func (d *OceanBaseDriver) GetMetadata() drivers.DriverMetadata {
	return d.metadata
}

// Connect 建立数据库连接
func (d *OceanBaseDriver) Connect(ctx context.Context, config drivers.ConnectionConfig) (string, error) {
	dsn := d.buildDSN(config)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return "", drivers.WrapDriverError(err, "打开连接")
	}

	poolConfig := pool.GetPoolConfigForDBType(string(drivers.DBTypeOceanBase))
	pool.ConfigurePool(db, poolConfig)

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return "", drivers.WrapDriverError(err, "测试连接")
	}

	connID := d.connStore.Store(db)
	return connID, nil
}

// Disconnect 断开连接
func (d *OceanBaseDriver) Disconnect(ctx context.Context, connectionID string) error {
	return d.connStore.Remove(connectionID)
}

// ExecuteQuery 执行查询
func (d *OceanBaseDriver) ExecuteQuery(ctx context.Context, connectionID string, sqlQuery string, params []interface{}) (*drivers.QueryResult, error) {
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
func (d *OceanBaseDriver) ExecuteUpdate(ctx context.Context, connectionID string, sqlQuery string, params []interface{}) (int64, error) {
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
func (d *OceanBaseDriver) ListTables(ctx context.Context, connectionID string, schema string) ([]drivers.TableInfo, error) {
	db, err := d.connStore.Get(connectionID)
	if err != nil {
		return nil, err
	}

	if schema == "" {
		var currentDB string
		if err := db.QueryRowContext(ctx, "SELECT DATABASE()").Scan(&currentDB); err != nil {
			return nil, fmt.Errorf("获取当前数据库失败: %w", err)
		}
		schema = currentDB
	}

	query := `
		SELECT TABLE_NAME
		FROM INFORMATION_SCHEMA.TABLES
		WHERE TABLE_SCHEMA = ? AND TABLE_TYPE = 'BASE TABLE'
		ORDER BY TABLE_NAME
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
func (d *OceanBaseDriver) GetTableSchema(ctx context.Context, connectionID string, tableName string, schema string) ([]drivers.ColumnMeta, error) {
	db, err := d.connStore.Get(connectionID)
	if err != nil {
		return nil, err
	}

	if schema == "" {
		var currentDB string
		if err := db.QueryRowContext(ctx, "SELECT DATABASE()").Scan(&currentDB); err != nil {
			return nil, fmt.Errorf("获取当前数据库失败: %w", err)
		}
		schema = currentDB
	}

	query := `
		SELECT COLUMN_NAME, DATA_TYPE, IS_NULLABLE
		FROM INFORMATION_SCHEMA.COLUMNS
		WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ?
		ORDER BY ORDINAL_POSITION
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
func (d *OceanBaseDriver) TestConnection(ctx context.Context, config drivers.ConnectionConfig) error {
	dsn := d.buildDSN(config)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return drivers.WrapDriverError(err, "打开连接")
	}
	defer db.Close()

	db.SetConnMaxLifetime(5 * time.Second)

	return db.PingContext(ctx)
}

// Close 关闭驱动资源
func (d *OceanBaseDriver) Close() error {
	return d.connStore.CloseAll()
}
