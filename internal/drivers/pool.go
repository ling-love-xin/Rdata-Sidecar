package drivers

import (
	"database/sql"
	"fmt"
	"sync"

	"github.com/google/uuid"
)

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
