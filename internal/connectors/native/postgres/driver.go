package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/rdatastation/rdata-sidecar/internal/drivers"
)

// PostgreSQLDriver PostgreSQL 原生驱动实现
type PostgreSQLDriver struct {
	metadata   drivers.DriverMetadata
	connStore  *drivers.ConnectionStore
	poolConfig drivers.PoolConfig
}

// NewPostgreSQLDriver 创建新的 PostgreSQL 驱动实例
func NewPostgreSQLDriver() *PostgreSQLDriver {
	return &PostgreSQLDriver{
		metadata: drivers.DriverMetadata{
			ID:         "postgres-native",
			Name:       "PostgreSQL (Go Native)",
			DBType:     drivers.DBTypePostgreSQL,
			DriverType: drivers.DriverTypeNative,
			Version:    "5.5.0",
			Priority:   100,
			IsBuiltin:  true,
			Capabilities: []string{"query", "metadata", "batch", "transactions", "arrays", "jsonb"},
			Config: map[string]interface{}{
				"default_port":      5432,
				"supports_ssl":      true,
				"ssl_mode":          "prefer",
			},
		},
		connStore:  drivers.NewConnectionStore(),
		poolConfig: drivers.GetPoolConfigForDBType(drivers.DBTypePostgreSQL),
	}
}

// GetMetadata 返回驱动元数据
func (d *PostgreSQLDriver) GetMetadata() drivers.DriverMetadata {
	return d.metadata
}

// Connect 建立数据库连接
func (d *PostgreSQLDriver) Connect(ctx context.Context, config drivers.ConnectionConfig) (string, error) {
	// 构建连接字符串
	dsn := d.buildDSN(config)

	// 打开数据库连接
	db, err := sql.Open("pgx", dsn)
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
func (d *PostgreSQLDriver) Disconnect(ctx context.Context, connectionID string) error {
	return d.connStore.Remove(connectionID)
}

// ExecuteQuery 执行查询
func (d *PostgreSQLDriver) ExecuteQuery(ctx context.Context, connectionID string, sql_query string, params []interface{}) (*drivers.QueryResult, error) {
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
func (d *PostgreSQLDriver) ExecuteUpdate(ctx context.Context, connectionID string, sql_query string, params []interface{}) (int64, error) {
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
func (d *PostgreSQLDriver) ListTables(ctx context.Context, connectionID string, schema string) ([]drivers.TableInfo, error) {
	db, err := d.connStore.Get(connectionID)
	if err != nil {
		return nil, err
	}

	// 如果未指定 schema，使用 'public'
	if schema == "" {
		schema = "public"
	}

	// 查询表列表
	query := `
		SELECT table_name 
		FROM information_schema.tables 
		WHERE table_schema = $1 AND table_type = 'BASE TABLE'
		ORDER BY table_name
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
func (d *PostgreSQLDriver) GetTableSchema(ctx context.Context, connectionID string, tableName string, schema string) ([]drivers.ColumnMeta, error) {
	db, err := d.connStore.Get(connectionID)
	if err != nil {
		return nil, err
	}

	// 如果未指定 schema，使用 'public'
	if schema == "" {
		schema = "public"
	}

	// 查询列信息
	query := `
		SELECT column_name, data_type, is_nullable
		FROM information_schema.columns
		WHERE table_schema = $1 AND table_name = $2
		ORDER BY ordinal_position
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
func (d *PostgreSQLDriver) TestConnection(ctx context.Context, config drivers.ConnectionConfig) error {
	dsn := d.buildDSN(config)

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return fmt.Errorf("failed to open connection: %w", err)
	}
	defer db.Close()

	// 设置较短的超时
	db.SetConnMaxLifetime(5 * time.Second)

	return db.PingContext(ctx)
}

// Close 关闭驱动资源
func (d *PostgreSQLDriver) Close() error {
	return d.connStore.CloseAll()
}

// buildDSN 构建 PostgreSQL DSN
func (d *PostgreSQLDriver) buildDSN(config drivers.ConnectionConfig) string {
	// 如果提供了完整的 DSN，直接使用
	if config.DSN != "" {
		return config.DSN
	}

	// 构建参数列表
	var params []string

	host := config.Host
	if host == "" {
		host = "localhost"
	}
	params = append(params, fmt.Sprintf("host=%s", host))

	port := config.Port
	if port == 0 {
		port = 5432
	}
	params = append(params, fmt.Sprintf("port=%d", port))

	if config.Database != "" {
		params = append(params, fmt.Sprintf("dbname=%s", config.Database))
	}

	if config.Username != "" {
		params = append(params, fmt.Sprintf("user=%s", config.Username))
	}

	if config.Password != "" {
		params = append(params, fmt.Sprintf("password=%s", config.Password))
	}

	// SSL 模式
	sslMode := "prefer"
	if val, ok := config.Extra["sslmode"]; ok {
		sslMode = fmt.Sprintf("%v", val)
	}
	params = append(params, fmt.Sprintf("sslmode=%s", sslMode))

	// 添加额外参数
	for k, v := range config.Extra {
		if k == "sslmode" {
			continue // 已处理
		}
		params = append(params, fmt.Sprintf("%s=%v", k, v))
	}

	return strings.Join(params, " ")
}
