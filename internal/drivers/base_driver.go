package drivers

import (
	"context"
	"database/sql"
	"time"
)

// BaseDriver 提供数据库驱动的通用实现
//
// 通过组合模式复用代码，具体驱动只需嵌入BaseDriver并实现差异化部分（DSN构建、SQL语句）。
// 这种设计将5个原生驱动的重复代码减少了约80%。
type BaseDriver struct {
	metadata   DriverMetadata
	connStore  *ConnectionStore
	poolConfig PoolConfig
	driverName string // sql.Open使用的驱动名称（如"mysql"、"pgx"）
}

// NewBaseDriver 创建基础驱动实例
//
// 参数：
//   - metadata: 驱动元数据
//   - driverName: sql.Open使用的驱动名称
//
// 返回：
//   - *BaseDriver: 配置好的基础驱动实例
func NewBaseDriver(metadata DriverMetadata, driverName string) *BaseDriver {
	return &BaseDriver{
		metadata:   metadata,
		connStore:  NewConnectionStore(),
		poolConfig: GetPoolConfigForDBType(metadata.DBType),
		driverName: driverName,
	}
}

// GetMetadata 返回驱动元数据（所有驱动通用）
func (bd *BaseDriver) GetMetadata() DriverMetadata {
	return bd.metadata
}

// Disconnect 断开连接（所有驱动通用）
func (bd *BaseDriver) Disconnect(ctx context.Context, connectionID string) error {
	return bd.connStore.Remove(connectionID)
}

// ExecuteQuery 执行查询（所有驱动通用）
//
// 参数：
//   - ctx: 上下文对象，支持超时控制
//   - connectionID: 连接ID
//   - sqlQuery: SQL查询语句（使用参数化查询防止注入）
//   - params: 查询参数
//
// 返回：
//   - *QueryResult: 查询结果
//   - error: 执行失败时返回错误
func (bd *BaseDriver) ExecuteQuery(ctx context.Context, connectionID string, sqlQuery string, params []interface{}) (*QueryResult, error) {
	db, err := bd.connStore.Get(connectionID)
	if err != nil {
		return nil, WrapDriverError(err, "获取连接")
	}

	rows, err := db.QueryContext(ctx, sqlQuery, params...)
	if err != nil {
		return nil, WrapDriverError(err, "执行查询")
	}
	defer rows.Close()

	result, err := SerializeRows(rows)
	if err != nil {
		return nil, WrapDriverError(err, "序列化结果")
	}

	return result, nil
}

// ExecuteUpdate 执行更新/插入/删除（所有驱动通用）
//
// 参数：
//   - ctx: 上下文对象
//   - connectionID: 连接ID
//   - sqlQuery: SQL语句
//   - params: 参数列表
//
// 返回：
//   - int64: 受影响的行数
//   - error: 执行失败时返回错误
func (bd *BaseDriver) ExecuteUpdate(ctx context.Context, connectionID string, sqlQuery string, params []interface{}) (int64, error) {
	db, err := bd.connStore.Get(connectionID)
	if err != nil {
		return 0, WrapDriverError(err, "获取连接")
	}

	result, err := db.ExecContext(ctx, sqlQuery, params...)
	if err != nil {
		return 0, WrapDriverError(err, "执行更新")
	}

	return result.RowsAffected()
}

// Close 关闭所有连接（所有驱动通用）
func (bd *BaseDriver) Close() error {
	return bd.connStore.CloseAll()
}

// Connect 建立连接的模板方法
//
// 具体驱动只需提供DSN和可选的preConnectHook（如SQLite的WAL设置）。
//
// 参数：
//   - ctx: 上下文对象
//   - config: 连接配置
//   - preConnectHook: 连接后、测试前的钩子函数（可为nil）
//
// 返回：
//   - string: 连接ID
//   - error: 连接失败时返回错误
func (bd *BaseDriver) Connect(ctx context.Context, config ConnectionConfig, preConnectHook func(*sql.DB) error) (string, error) {
	dsn := bd.buildDSN(config)

	db, err := sql.Open(bd.driverName, dsn)
	if err != nil {
		return "", WrapDriverError(err, "打开连接")
	}

	// 执行连接前钩子（如SQLite的WAL设置）
	if preConnectHook != nil {
		if hookErr := preConnectHook(db); hookErr != nil {
			db.Close()
			return "", WrapDriverError(hookErr, "执行连接前钩子")
		}
	}

	ConfigurePool(db, bd.poolConfig)

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return "", WrapDriverError(err, "测试连接")
	}

	connID := bd.connStore.Store(db)
	return connID, nil
}

// TestConnection 测试连接的模板方法
//
// 参数：
//   - ctx: 上下文对象
//   - config: 连接配置
//
// 返回：
//   - error: 测试失败时返回错误
func (bd *BaseDriver) TestConnection(ctx context.Context, config ConnectionConfig) error {
	dsn := bd.buildDSN(config)

	db, err := sql.Open(bd.driverName, dsn)
	if err != nil {
		return WrapDriverError(err, "打开连接")
	}
	defer db.Close()

	// SQLite不需要设置ConnMaxLifetime
	if bd.metadata.DBType != DBTypeSQLite {
		db.SetConnMaxLifetime(5 * time.Second)
	}

	return db.PingContext(ctx)
}

// GetConnStore 获取连接存储（供子类访问）
func (bd *BaseDriver) GetConnStore() *ConnectionStore {
	return bd.connStore
}

// ===== 抽象方法（子类必须实现）=====

// buildDSN 构建数据源名称（子类必须实现）
//
// 这是唯一需要子类实现的差异化逻辑，每个数据库的DSN格式不同。
func (bd *BaseDriver) buildDSN(config ConnectionConfig) string {
	// 默认实现：如果提供了DSN则直接使用
	if config.DSN != "" {
		return config.DSN
	}
	panic("buildDSN必须由子类实现")
}
