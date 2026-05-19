package mssql

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	_ "github.com/microsoft/go-mssqldb"

	"github.com/rdatastation/rdata-sidecar/internal/drivers"
)

// MSSQLDriver SQL Server 原生驱动实现
type MSSQLDriver struct {
	metadata   drivers.DriverMetadata
	connStore  *drivers.ConnectionStore
	poolConfig drivers.PoolConfig
}

// NewMSSQLDriver 创建新的 SQL Server 驱动实例
func NewMSSQLDriver() *MSSQLDriver {
	return &MSSQLDriver{
		metadata: drivers.DriverMetadata{
			ID:         "mssql-native",
			Name:       "SQL Server (Go Native)",
			DBType:     drivers.DBTypeSQLServer,
			DriverType: drivers.DriverTypeNative,
			Version:    "1.6.0",
			Priority:   100,
			IsBuiltin:  true,
			Capabilities: []string{"query", "metadata", "batch", "transactions"},
			Config: map[string]interface{}{
				"default_port":      1433,
				"supports_ssl":      true,
				"encrypt":           "optional",
			},
		},
		connStore:  drivers.NewConnectionStore(),
		poolConfig: drivers.GetPoolConfigForDBType(drivers.DBTypeSQLServer),
	}
}

// GetMetadata 返回驱动元数据
func (d *MSSQLDriver) GetMetadata() drivers.DriverMetadata {
	return d.metadata
}

// Connect 建立数据库连接
func (d *MSSQLDriver) Connect(ctx context.Context, config drivers.ConnectionConfig) (string, error) {
	// 构建 DSN
	dsn := d.buildDSN(config)

	// 打开数据库连接
	db, err := sql.Open("sqlserver", dsn)
	if err != nil {
		return "", fmt.Errorf("failed to open connection: %w", err)
	}

	// 配置连接池
	drivers.ConfigurePool(db, d.poolConfig)

	// 测试连接
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return "", fmt.Errorf("failed to ping database: %w", err)
	}

	// 存储连接并返回 ID
	connID := d.connStore.Store(db)
	return connID, nil
}

// Disconnect 断开连接
func (d *MSSQLDriver) Disconnect(ctx context.Context, connectionID string) error {
	return d.connStore.Remove(connectionID)
}

// ExecuteQuery 执行查询
func (d *MSSQLDriver) ExecuteQuery(ctx context.Context, connectionID string, sql_query string, params []interface{}) (*drivers.QueryResult, error) {
	db, err := d.connStore.Get(connectionID)
	if err != nil {
		return nil, err
	}

	rows, err := db.QueryContext(ctx, sql_query, params...)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query: %w", err)
	}
	defer rows.Close()

	return drivers.SerializeRows(rows)
}

// ExecuteUpdate 执行更新/插入/删除
func (d *MSSQLDriver) ExecuteUpdate(ctx context.Context, connectionID string, sql_query string, params []interface{}) (int64, error) {
	db, err := d.connStore.Get(connectionID)
	if err != nil {
		return 0, err
	}

	result, err := db.ExecContext(ctx, sql_query, params...)
	if err != nil {
		return 0, fmt.Errorf("failed to execute update: %w", err)
	}

	return result.RowsAffected()
}

// ListTables 列出所有表
func (d *MSSQLDriver) ListTables(ctx context.Context, connectionID string, schema string) ([]drivers.TableInfo, error) {
	db, err := d.connStore.Get(connectionID)
	if err != nil {
		return nil, err
	}

	// 如果未指定 schema，使用 'dbo'
	if schema == "" {
		schema = "dbo"
	}

	// 查询表列表
	query := `
		SELECT TABLE_NAME 
		FROM INFORMATION_SCHEMA.TABLES 
		WHERE TABLE_SCHEMA = @p1 AND TABLE_TYPE = 'BASE TABLE'
		ORDER BY TABLE_NAME
	`

	rows, err := db.QueryContext(ctx, query, schema)
	if err != nil {
		return nil, fmt.Errorf("failed to list tables: %w", err)
	}
	defer rows.Close()

	var tables []drivers.TableInfo
	for rows.Next() {
		var tableName string
		if err := rows.Scan(&tableName); err != nil {
			return nil, fmt.Errorf("failed to scan table name: %w", err)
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
func (d *MSSQLDriver) GetTableSchema(ctx context.Context, connectionID string, tableName string, schema string) ([]drivers.ColumnMeta, error) {
	db, err := d.connStore.Get(connectionID)
	if err != nil {
		return nil, err
	}

	// 如果未指定 schema，使用 'dbo'
	if schema == "" {
		schema = "dbo"
	}

	// 查询列信息
	query := `
		SELECT COLUMN_NAME, DATA_TYPE, IS_NULLABLE
		FROM INFORMATION_SCHEMA.COLUMNS
		WHERE TABLE_SCHEMA = @p1 AND TABLE_NAME = @p2
		ORDER BY ORDINAL_POSITION
	`

	rows, err := db.QueryContext(ctx, query, schema, tableName)
	if err != nil {
		return nil, fmt.Errorf("failed to get table schema: %w", err)
	}
	defer rows.Close()

	var columns []drivers.ColumnMeta
	for rows.Next() {
		var colName, dataType, isNullable string
		if err := rows.Scan(&colName, &dataType, &isNullable); err != nil {
			return nil, fmt.Errorf("failed to scan column info: %w", err)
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
func (d *MSSQLDriver) TestConnection(ctx context.Context, config drivers.ConnectionConfig) error {
	dsn := d.buildDSN(config)

	db, err := sql.Open("sqlserver", dsn)
	if err != nil {
		return fmt.Errorf("failed to open connection: %w", err)
	}
	defer db.Close()

	// 设置较短的超时
	db.SetConnMaxLifetime(5 * time.Second)

	return db.PingContext(ctx)
}

// Close 关闭驱动资源
func (d *MSSQLDriver) Close() error {
	return d.connStore.CloseAll()
}

// buildDSN 构建 SQL Server DSN
func (d *MSSQLDriver) buildDSN(config drivers.ConnectionConfig) string {
	// 如果提供了完整的 DSN，直接使用
	if config.DSN != "" {
		return config.DSN
	}

	host := config.Host
	if host == "" {
		host = "localhost"
	}

	port := config.Port
	if port == 0 {
		port = 1433
	}

	// 构建 URL 格式: sqlserver://user:pass@host:port/database
	url := fmt.Sprintf("sqlserver://%s:%s@%s:%d", 
		config.Username, config.Password, host, port)

	if config.Database != "" {
		url += "/" + config.Database
	}

	// 添加额外参数
	var params []string
	
	// 加密选项
	encrypt := "optional"
	if val, ok := config.Extra["encrypt"]; ok {
		encrypt = fmt.Sprintf("%v", val)
	}
	params = append(params, "encrypt="+encrypt)

	for k, v := range config.Extra {
		if k == "encrypt" {
			continue // 已处理
		}
		params = append(params, fmt.Sprintf("%s=%v", k, v))
	}

	if len(params) > 0 {
		url += "?" + strings.Join(params, "&")
	}

	return url
}
