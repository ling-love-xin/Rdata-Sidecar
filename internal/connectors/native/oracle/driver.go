package oracle

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	_ "github.com/sijms/go-ora/v2"

	"github.com/rdatastation/rdata-sidecar/internal/drivers"
)

// OracleDriver Oracle 原生驱动实现
type OracleDriver struct {
	metadata   drivers.DriverMetadata
	connStore  *drivers.ConnectionStore
	poolConfig drivers.PoolConfig
}

// NewOracleDriver 创建新的 Oracle 驱动实例
func NewOracleDriver() *OracleDriver {
	return &OracleDriver{
		metadata: drivers.DriverMetadata{
			ID:         "oracle-native",
			Name:       "Oracle (Go Native)",
			DBType:     drivers.DBTypeOracle,
			DriverType: drivers.DriverTypeNative,
			Version:    "2.8.0",
			Priority:   90, // 略低于 JDBC，因为 go-ora 仍在完善中
			IsBuiltin:  true,
			Capabilities: []string{"query", "metadata", "batch", "transactions"},
			Config: map[string]interface{}{
				"default_port":      1521,
				"supports_ssl":      false,
				"trace_file":        "trace.log",
			},
		},
		connStore:  drivers.NewConnectionStore(),
		poolConfig: drivers.GetPoolConfigForDBType(drivers.DBTypeOracle),
	}
}

// GetMetadata 返回驱动元数据
func (d *OracleDriver) GetMetadata() drivers.DriverMetadata {
	return d.metadata
}

// Connect 建立数据库连接
func (d *OracleDriver) Connect(ctx context.Context, config drivers.ConnectionConfig) (string, error) {
	// 构建 DSN
	dsn := d.buildDSN(config)

	// 打开数据库连接
	db, err := sql.Open("oracle", dsn)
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
func (d *OracleDriver) Disconnect(ctx context.Context, connectionID string) error {
	return d.connStore.Remove(connectionID)
}

// ExecuteQuery 执行查询
func (d *OracleDriver) ExecuteQuery(ctx context.Context, connectionID string, sql_query string, params []interface{}) (*drivers.QueryResult, error) {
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
func (d *OracleDriver) ExecuteUpdate(ctx context.Context, connectionID string, sql_query string, params []interface{}) (int64, error) {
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
func (d *OracleDriver) ListTables(ctx context.Context, connectionID string, schema string) ([]drivers.TableInfo, error) {
	db, err := d.connStore.Get(connectionID)
	if err != nil {
		return nil, err
	}

	// 如果未指定 schema，使用当前用户
	if schema == "" {
		var currentUser string
		if err := db.QueryRowContext(ctx, "SELECT USER FROM DUAL").Scan(&currentUser); err != nil {
			return nil, fmt.Errorf("failed to get current user: %w", err)
		}
		schema = currentUser
	}

	// 查询表列表
	query := `
		SELECT TABLE_NAME 
		FROM ALL_TABLES 
		WHERE OWNER = :1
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
func (d *OracleDriver) GetTableSchema(ctx context.Context, connectionID string, tableName string, schema string) ([]drivers.ColumnMeta, error) {
	db, err := d.connStore.Get(connectionID)
	if err != nil {
		return nil, err
	}

	// 如果未指定 schema，使用当前用户
	if schema == "" {
		var currentUser string
		if err := db.QueryRowContext(ctx, "SELECT USER FROM DUAL").Scan(&currentUser); err != nil {
			return nil, fmt.Errorf("failed to get current user: %w", err)
		}
		schema = currentUser
	}

	// 查询列信息
	query := `
		SELECT COLUMN_NAME, DATA_TYPE, NULLABLE
		FROM ALL_TAB_COLUMNS
		WHERE OWNER = :1 AND TABLE_NAME = :2
		ORDER BY COLUMN_ID
	`

	rows, err := db.QueryContext(ctx, query, schema, tableName)
	if err != nil {
		return nil, fmt.Errorf("failed to get table schema: %w", err)
	}
	defer rows.Close()

	var columns []drivers.ColumnMeta
	for rows.Next() {
		var colName, dataType, nullable string
		if err := rows.Scan(&colName, &dataType, &nullable); err != nil {
			return nil, fmt.Errorf("failed to scan column info: %w", err)
		}
		columns = append(columns, drivers.ColumnMeta{
			Name:     colName,
			Type:     dataType,
			Nullable: nullable == "Y",
		})
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return columns, nil
}

// TestConnection 测试连接（不建立持久连接）
func (d *OracleDriver) TestConnection(ctx context.Context, config drivers.ConnectionConfig) error {
	dsn := d.buildDSN(config)

	db, err := sql.Open("oracle", dsn)
	if err != nil {
		return fmt.Errorf("failed to open connection: %w", err)
	}
	defer db.Close()

	// 设置较短的超时
	db.SetConnMaxLifetime(5 * time.Second)

	return db.PingContext(ctx)
}

// Close 关闭驱动资源
func (d *OracleDriver) Close() error {
	return d.connStore.CloseAll()
}

// buildDSN 构建 Oracle DSN
func (d *OracleDriver) buildDSN(config drivers.ConnectionConfig) string {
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
		port = 1521
	}

	// 支持 Service Name 或 SID
	service := config.Database
	if service == "" {
		service = "ORCL"
	}

	// 构建 URL 格式: oracle://user:pass@server/service
	url := fmt.Sprintf("oracle://%s:%s@%s:%d/%s", 
		config.Username, config.Password, host, port, service)

	// 添加额外参数
	var params []string
	for k, v := range config.Extra {
		params = append(params, fmt.Sprintf("%s=%v", k, v))
	}

	if len(params) > 0 {
		url += "?" + strings.Join(params, "&")
	}

	return url
}
