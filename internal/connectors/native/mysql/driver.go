package mysql

import (
	"context"
	"fmt"
	"strings"

	_ "github.com/go-sql-driver/mysql"

	"github.com/rdatastation/rdata-sidecar/internal/drivers"
)

// MySQLDriver MySQL 原生驱动实现
//
// 通过组合BaseDriver复用通用逻辑，仅需实现DSN构建和元数据查询。
type MySQLDriver struct {
	base *drivers.BaseDriver
}

// NewMySQLDriver 创建新的 MySQL 驱动实例
func NewMySQLDriver() *MySQLDriver {
	metadata := drivers.DriverMetadata{
		ID:           "mysql-native",
		Name:         "MySQL (Go Native)",
		DBType:       drivers.DBTypeMySQL,
		DriverType:   drivers.DriverTypeNative,
		Version:      "1.7.1",
		Priority:     100,
		IsBuiltin:    true,
		Capabilities: []string{"query", "metadata", "batch", "transactions"},
		Config: map[string]interface{}{
			"default_port": 3306,
			"supports_ssl": true,
			"charset":      "utf8mb4",
			"parse_time":   true,
			"loc":          "Local",
		},
	}

	return &MySQLDriver{
		base: drivers.NewBaseDriver(metadata, "mysql"),
	}
}

// GetMetadata 返回驱动元数据
func (d *MySQLDriver) GetMetadata() drivers.DriverMetadata {
	return d.base.GetMetadata()
}

// Connect 建立数据库连接
func (d *MySQLDriver) Connect(ctx context.Context, config drivers.ConnectionConfig) (string, error) {
	// MySQL无需pre-connect钩子
	return d.base.Connect(ctx, config, nil)
}

// Disconnect 断开连接
func (d *MySQLDriver) Disconnect(ctx context.Context, connectionID string) error {
	return d.base.Disconnect(ctx, connectionID)
}

// ExecuteQuery 执行查询
func (d *MySQLDriver) ExecuteQuery(ctx context.Context, connectionID string, sqlQuery string, params []interface{}) (*drivers.QueryResult, error) {
	return d.base.ExecuteQuery(ctx, connectionID, sqlQuery, params)
}

// ExecuteUpdate 执行更新/插入/删除
func (d *MySQLDriver) ExecuteUpdate(ctx context.Context, connectionID string, sqlQuery string, params []interface{}) (int64, error) {
	return d.base.ExecuteUpdate(ctx, connectionID, sqlQuery, params)
}

// ListTables 列出所有表
func (d *MySQLDriver) ListTables(ctx context.Context, connectionID string, schema string) ([]drivers.TableInfo, error) {
	db, err := d.base.GetConnStore().Get(connectionID)
	if err != nil {
		return nil, err
	}

	// 如果未指定schema，使用当前数据库
	if schema == "" {
		var currentDB string
		if err := db.QueryRowContext(ctx, "SELECT DATABASE()").Scan(&currentDB); err != nil {
			return nil, fmt.Errorf("获取当前数据库失败: %w", err)
		}
		schema = currentDB
	}

	// 查询表列表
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
func (d *MySQLDriver) GetTableSchema(ctx context.Context, connectionID string, tableName string, schema string) ([]drivers.ColumnMeta, error) {
	db, err := d.base.GetConnStore().Get(connectionID)
	if err != nil {
		return nil, err
	}

	// 如果未指定schema，使用当前数据库
	if schema == "" {
		var currentDB string
		if err := db.QueryRowContext(ctx, "SELECT DATABASE()").Scan(&currentDB); err != nil {
			return nil, fmt.Errorf("获取当前数据库失败: %w", err)
		}
		schema = currentDB
	}

	// 查询列信息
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

// TestConnection 测试连接（不建立持久连接）
func (d *MySQLDriver) TestConnection(ctx context.Context, config drivers.ConnectionConfig) error {
	return d.base.TestConnection(ctx, config)
}

// Close 关闭驱动资源
func (d *MySQLDriver) Close() error {
	return d.base.Close()
}

// buildDSN 构建 MySQL DSN
//
// DSN格式: user:password@tcp(host:port)/database?params
func (d *MySQLDriver) buildDSN(config drivers.ConnectionConfig) string {
	// 如果提供了完整的DSN，直接使用
	if config.DSN != "" {
		return config.DSN
	}

	host := config.Host
	if host == "" {
		host = "localhost"
	}

	port := config.Port
	if port == 0 {
		port = 3306
	}

	// 构建基础DSN
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s", config.Username, config.Password, host, port, config.Database)

	// 添加默认参数
	params := []string{
		"charset=utf8mb4",
		"parseTime=True",
		"loc=Local",
		"timeout=10s",
		"readTimeout=30s",
		"writeTimeout=30s",
	}

	// 添加额外参数
	for k, v := range config.Extra {
		params = append(params, fmt.Sprintf("%s=%v", k, v))
	}

	if len(params) > 0 {
		dsn += "?" + strings.Join(params, "&")
	}

	return dsn
}
