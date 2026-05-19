package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	_ "github.com/mattn/go-sqlite3"

	"github.com/rdatastation/rdata-sidecar/internal/common"
	"github.com/rdatastation/rdata-sidecar/internal/drivers"
)

// SQLiteDriver SQLite 原生驱动实现
type SQLiteDriver struct {
	metadata   drivers.DriverMetadata
	connStore  *drivers.ConnectionStore
	poolConfig drivers.PoolConfig
}

// NewSQLiteDriver 创建新的 SQLite 驱动实例
func NewSQLiteDriver() *SQLiteDriver {
	return &SQLiteDriver{
		metadata: drivers.DriverMetadata{
			ID:           "sqlite-native",
			Name:         "SQLite (Go Native)",
			DBType:       drivers.DBTypeSQLite,
			DriverType:   drivers.DriverTypeNative,
			Version:      "1.14.19",
			Priority:     100,
			IsBuiltin:    true,
			Capabilities: []string{"query", "metadata", "transactions", "file-based"},
			Config: map[string]interface{}{
				"supports_in_memory": true,
				"journal_mode":       "WAL",
			},
		},
		connStore:  drivers.NewConnectionStore(),
		poolConfig: drivers.GetPoolConfigForDBType(drivers.DBTypeSQLite),
	}
}

// validateTableName 验证表名格式，防止SQL注入
func validateTableName(name string) error {
	if name == "" {
		return common.NewSidecarError(common.InvalidRequest, "表名不能为空", nil)
	}
	if len(name) > 64 {
		return common.NewSidecarError(common.InvalidRequest, "表名过长", nil)
	}
	// 只允许字母、数字、下划线、连字符和点
	if !regexp.MustCompile(`^[a-zA-Z0-9_][a-zA-Z0-9_\-\.]*$`).MatchString(name) {
		return common.NewSidecarError(common.InvalidRequest, fmt.Sprintf("无效的表名格式: %s", name), nil)
	}
	return nil
}

// validateFilePath 验证文件路径，防止路径遍历攻击
func validateFilePath(path string) error {
	if path == "" || path == ":memory:" {
		return nil // 空路径或内存数据库无需验证
	}

	// 拒绝绝对路径（除了相对当前目录）
	if filepath.IsAbs(path) {
		return common.NewSidecarError(common.InvalidRequest, "出于安全考虑，不允许绝对路径", nil)
	}

	// 清理路径并检查遍历
	cleaned := filepath.Clean(path)
	if strings.HasPrefix(cleaned, "..") {
		return common.NewSidecarError(common.InvalidRequest, "检测到路径遍历", nil)
	}

	// 限制文件扩展名
	ext := strings.ToLower(filepath.Ext(path))
	allowedExts := map[string]bool{
		".db": true, ".sqlite": true, ".sqlite3": true, "": true,
	}
	if !allowedExts[ext] {
		return common.NewSidecarError(common.InvalidRequest, fmt.Sprintf("不支持的文件扩展名: %s", ext), nil)
	}

	return nil
}

// GetMetadata 返回驱动元数据
func (d *SQLiteDriver) GetMetadata() drivers.DriverMetadata {
	return d.metadata
}

// Connect 建立数据库连接
func (d *SQLiteDriver) Connect(ctx context.Context, config drivers.ConnectionConfig) (string, error) {
	// 构建 DSN (文件路径或 :memory:)
	dsn, err := d.buildDSN(config)
	if err != nil {
		return "", err
	}

	// 验证文件路径防止路径遍历
	if err := validateFilePath(dsn); err != nil {
		return "", err
	}

	// 确保目录存在（如果不是内存数据库）
	if dsn != ":memory:" && !strings.HasPrefix(dsn, "?") && !strings.HasPrefix(dsn, "file:") {
		dir := filepath.Dir(dsn)
		if err := os.MkdirAll(dir, 0755); err != nil {
			return "", fmt.Errorf("failed to create directory: %w", err)
		}
	}

	// 打开数据库连接
	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return "", fmt.Errorf("failed to open connection: %w", err)
	}

	// 配置连接池（SQLite 通常只使用 1 个连接）
	drivers.ConfigurePool(db, d.poolConfig)

	// 启用 WAL 模式以提高并发性能
	if _, err := db.ExecContext(ctx, "PRAGMA journal_mode=WAL"); err != nil {
		db.Close()
		return "", fmt.Errorf("failed to set WAL mode: %w", err)
	}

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
func (d *SQLiteDriver) Disconnect(ctx context.Context, connectionID string) error {
	return d.connStore.Remove(connectionID)
}

// ExecuteQuery 执行查询
func (d *SQLiteDriver) ExecuteQuery(ctx context.Context, connectionID string, sql_query string, params []interface{}) (*drivers.QueryResult, error) {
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
func (d *SQLiteDriver) ExecuteUpdate(ctx context.Context, connectionID string, sql_query string, params []interface{}) (int64, error) {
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
func (d *SQLiteDriver) ListTables(ctx context.Context, connectionID string, schema string) ([]drivers.TableInfo, error) {
	db, err := d.connStore.Get(connectionID)
	if err != nil {
		return nil, err
	}

	// SQLite 使用 sqlite_master 表查询表信息
	query := `
		SELECT name 
		FROM sqlite_master 
		WHERE type='table' AND name NOT LIKE 'sqlite_%'
		ORDER BY name
	`

	rows, err := db.QueryContext(ctx, query)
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
			Schema: "main",
		})
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tables, nil
}

// GetTableSchema 获取表结构
func (d *SQLiteDriver) GetTableSchema(ctx context.Context, connectionID string, tableName string, schema string) ([]drivers.ColumnMeta, error) {
	// 验证表名防止SQL注入
	if err := validateTableName(tableName); err != nil {
		return nil, err
	}

	db, err := d.connStore.Get(connectionID)
	if err != nil {
		return nil, err
	}

	// 使用反引号包裹表名，并使用PRAGMA table_info获取列信息
	query := fmt.Sprintf("PRAGMA table_info(`%s`)", tableName)

	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get table schema: %w", err)
	}
	defer rows.Close()

	var columns []drivers.ColumnMeta
	for rows.Next() {
		var cid int
		var colName, dataType string
		var notNull int
		var defaultValue sql.NullString
		var primaryKey int

		if err := rows.Scan(&cid, &colName, &dataType, &notNull, &defaultValue, &primaryKey); err != nil {
			return nil, fmt.Errorf("failed to scan column info: %w", err)
		}

		columns = append(columns, drivers.ColumnMeta{
			Name:     colName,
			Type:     dataType,
			Nullable: notNull == 0,
		})
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return columns, nil
}

// TestConnection 测试连接（不建立持久连接）
func (d *SQLiteDriver) TestConnection(ctx context.Context, config drivers.ConnectionConfig) error {
	dsn, err := d.buildDSN(config)
	if err != nil {
		return err
	}

	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return fmt.Errorf("failed to open connection: %w", err)
	}
	defer db.Close()

	return db.PingContext(ctx)
}

// Close 关闭驱动资源
func (d *SQLiteDriver) Close() error {
	return d.connStore.CloseAll()
}

// buildDSN 构建 SQLite DSN
func (d *SQLiteDriver) buildDSN(config drivers.ConnectionConfig) (string, error) {
	// 如果提供了完整的 DSN，直接使用
	if config.DSN != "" {
		// 验证file://协议的路径
		if strings.HasPrefix(config.DSN, "file://") {
			path := strings.TrimPrefix(config.DSN, "file://")
			// 提取查询参数前的路径部分
			if idx := strings.Index(path, "?"); idx != -1 {
				path = path[:idx]
			}
			if err := validateFilePath(path); err != nil {
				return "", err
			}
		}
		return config.DSN, nil
	}

	// 如果指定了 Database 作为文件名
	if config.Database != "" {
		if err := validateFilePath(config.Database); err != nil {
			return "", err
		}
		return config.Database, nil
	}

	// 默认使用内存数据库
	return ":memory:", nil
}
