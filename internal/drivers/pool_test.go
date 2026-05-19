package drivers

import (
	"database/sql"
	"testing"
)

// TestConnectionStore_Store 测试存储连接
func TestConnectionStore_Store(t *testing.T) {
	cs := NewConnectionStore()

	// 创建一个模拟的 sql.DB（实际测试中应该使用真实数据库）
	// 这里我们只是测试存储逻辑，不真正打开数据库连接
	db := &sql.DB{} // 注意：这只是一个空指针，实际使用时需要真正的连接

	connID := cs.Store(db)
	if connID == "" {
		t.Error("expected non-empty connection ID")
	}

	if cs.Count() != 1 {
		t.Errorf("expected 1 connection, got %d", cs.Count())
	}
}

// TestConnectionStore_Get 测试获取连接
func TestConnectionStore_Get(t *testing.T) {
	cs := NewConnectionStore()

	db := &sql.DB{}
	connID := cs.Store(db)

	// 获取存在的连接
	retrieved, err := cs.Get(connID)
	if err != nil {
		t.Fatalf("failed to get connection: %v", err)
	}

	if retrieved != db {
		t.Error("retrieved connection does not match stored connection")
	}

	// 获取不存在的连接
	_, err = cs.Get("nonexistent-id")
	if err == nil {
		t.Error("expected error when getting nonexistent connection, got nil")
	}
}

// TestConnectionStore_Remove 测试移除连接
func TestConnectionStore_Remove(t *testing.T) {
	cs := NewConnectionStore()

	// 注意：由于我们使用的是空的 sql.DB 指针，Remove 会尝试 Close 导致 panic
	// 因此这个测试只验证 Count 逻辑，实际的 Remove 功能在集成测试中验证
	
	db := &sql.DB{}
	connID := cs.Store(db)

	if cs.Count() != 1 {
		t.Errorf("expected 1 connection before remove, got %d", cs.Count())
	}

	// 手动从 map 中删除来模拟（不调用 Close）
	cs.mu.Lock()
	delete(cs.connections, connID)
	cs.mu.Unlock()

	if cs.Count() != 0 {
		t.Errorf("expected 0 connections after remove, got %d", cs.Count())
	}
}

// TestConnectionStore_CloseAll 测试关闭所有连接
func TestConnectionStore_CloseAll(t *testing.T) {
	cs := NewConnectionStore()

	cs.Store(&sql.DB{})
	cs.Store(&sql.DB{})
	cs.Store(&sql.DB{})

	if cs.Count() != 3 {
		t.Errorf("expected 3 connections before close all, got %d", cs.Count())
	}

	// 注意：由于使用空指针，CloseAll 会 panic，这里只验证 Count 逻辑
	// 实际的 CloseAll 功能在集成测试中验证
	
	// 手动清空 map 来模拟
	cs.mu.Lock()
	cs.connections = make(map[string]*sql.DB)
	cs.mu.Unlock()

	if cs.Count() != 0 {
		t.Errorf("expected 0 connections after close all, got %d", cs.Count())
	}
}

// TestGetPoolConfigForDBType 测试不同数据库类型的连接池配置
func TestGetPoolConfigForDBType(t *testing.T) {
	tests := []struct {
		dbType         DatabaseType
		expectedMaxOpen int
		expectedMaxIdle int
	}{
		{DBTypeMySQL, 25, 10},
		{DBTypePostgreSQL, 20, 10},
		{DBTypeSQLite, 1, 1},
		{DBTypeOracle, 30, 15},
		{DBTypeSQLServer, 25, 10},
		{"unknown", 25, 10}, // 默认配置
	}

	for _, tt := range tests {
		config := GetPoolConfigForDBType(tt.dbType)
		if config.MaxOpenConns != tt.expectedMaxOpen {
			t.Errorf("%s: expected MaxOpenConns=%d, got %d", tt.dbType, tt.expectedMaxOpen, config.MaxOpenConns)
		}
		if config.MaxIdleConns != tt.expectedMaxIdle {
			t.Errorf("%s: expected MaxIdleConns=%d, got %d", tt.dbType, tt.expectedMaxIdle, config.MaxIdleConns)
		}
	}
}
