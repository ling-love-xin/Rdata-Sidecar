# Rdata-Sidecar 架构重构 - 快速参考

## 📋 已完成的工作清单

### ✅ 基础框架（100% 完成）

- [x] 新目录结构创建
- [x] Pool 模块实现 (`internal/pool/manager.go`)
- [x] 文档目录统一 (`doc/` → `docs/`)
- [x] 配置文件创建 (`config.yaml`)
- [x] 迁移指南编写 (`docs/migration-guide.md`)
- [x] README 更新
- [x] 重构总结报告 (`docs/REFACTORING-SUMMARY.md`)

### ⏳ 待完成的工作（需手动迁移）

- [ ] Connectors 代码迁移（按数据库类型分组）
- [ ] JDBC 模块增强（jvm.go + proxy.go）
- [ ] Main.go 更新
- [ ] 测试文件迁移
- [ ] 旧代码清理

---

## 🗂️ 新目录结构速览

```
rdata-sidecar/
├── config.yaml                    # ✨ 新增：技术配置
├── docs/                          # ✨ 统一文档目录
│   ├── migration-guide.md         # ✨ 迁移指南
│   ├── REFACTORING-SUMMARY.md     # ✨ 重构总结
│   └── ...
├── internal/
│   ├── pool/                      # ✨ 新增：连接池模块
│   │   └── manager.go
│   ├── connectors/                # 🔄 重构：按数据库分组
│   │   ├── mysql/go_native/       # MySQL Go 原生驱动
│   │   ├── mysql/jdbc/            # MySQL JDBC 桥接
│   │   ├── postgres/go_native/
│   │   ├── oracle/go_native/
│   │   ├── sqlserver/go_native/
│   │   ├── sqlite/go_native/
│   │   ├── duckdb/go_native/      # ✨ 新增：DuckDB
│   │   ├── hive/jdbc/             # ✨ 新增：Hive
│   │   └── trino/jdbc/            # ✨ 新增：Trino
│   └── jdbc/                      # 🔄 增强：JDBC 模块
│       ├── jvm.go                 # ✨ 新增：JVM 管理
│       ├── proxy.go               # ✨ 新增：HTTP 代理
│       └── driver_cache/          # ✨ 新增：JAR 缓存
```

---

## 🔑 关键文件位置

| 功能 | 旧位置 | 新位置 | 状态 |
|------|--------|--------|------|
| 连接池管理 | `internal/drivers/pool.go` | `internal/pool/manager.go` | ✅ 已创建 |
| MySQL 驱动 | `internal/connectors/native/mysql/` | `internal/connectors/mysql/go_native/` | ⏳ 待迁移 |
| 架构文档 | `doc/architecture.md` | `docs/architecture-zh.md` | ✅ 已移动 |
| API 文档 | `doc/api.md` | `docs/api.md` | ✅ 已移动 |
| 开发指南 | `doc/development.md` | `docs/development.md` | ✅ 已移动 |

---

## 🚀 快速开始迁移

### Step 1: 创建迁移分支
```bash
git checkout -b feature/new-architecture
```

### Step 2: 试点迁移 MySQL
```bash
# 复制驱动文件
cp internal/connectors/native/mysql/driver.go \
   internal/connectors/mysql/go_native/driver.go

# 更新 import 路径
# 将 "github.com/rdatastation/rdata-sidecar/internal/drivers"
# 改为 "github.com/rdatastation/rdata-sidecar/internal/pool"

# 运行测试
go test ./internal/connectors/mysql/go_native/...
```

### Step 3: 验证构建
```bash
make build
./rdata-sidecar --debug
```

### Step 4: 逐步迁移其他驱动
按照相同模式迁移 PostgreSQL、SQLite、Oracle、SQL Server

---

## 📖 重要文档链接

1. **[迁移指南](migration-guide.md)** - 详细的 7 阶段迁移步骤
2. **[重构总结](REFACTORING-SUMMARY.md)** - 本次重构的完整报告
3. **[架构设计](architecture-zh.md)** - 新架构的设计思路
4. **[API 文档](api.md)** - RPC 接口说明
5. **[开发指南](development.md)** - 本地开发流程

---

## ⚠️ 注意事项

### Import 路径变更

```go
// 旧
import "github.com/rdatastation/rdata-sidecar/internal/drivers"

// 新
import "github.com/rdatastation/rdata-sidecar/internal/pool"
```

### 类型映射

| 旧类型 | 新类型 | 位置 |
|--------|--------|------|
| `drivers.ConnectionStore` | `pool.ConnectionStore` | `internal/pool/manager.go` |
| `drivers.PoolConfig` | `pool.PoolConfig` | `internal/pool/manager.go` |
| `drivers.ConfigurePool` | `pool.ConfigurePool` | `internal/pool/manager.go` |
| `drivers.DriverMetadata` | （保持不变） | `internal/drivers/types.go` |
| `drivers.DatabaseDriver` | （保持不变） | `internal/drivers/types.go` |

### 建议的迁移顺序

1. ✅ Pool 模块（已完成）
2. ⏳ MySQL 驱动（试点）
3. ⏳ 其他驱动（PostgreSQL、SQLite、Oracle、SQL Server）
4. ⏳ JDBC 模块增强
5. ⏳ Service 层更新
6. ⏳ Main.go 更新
7. ⏳ 测试和清理

---

## 🎯 预期收益

### 模块化改进
- ✅ 连接池独立，可被多个模块复用
- ✅ 按数据库分组，便于查找和维护
- ✅ 支持同一数据库的多种实现（Go Native + JDBC）

### 可扩展性提升
- ✅ 新增数据库只需在对应目录下添加驱动
- ✅ JDBC 桥接统一管理，减少重复代码
- ✅ 配置文件集中管理，便于部署

### 开发体验优化
- ✅ 文档统一存放，查找更方便
- ✅ 清晰的目录结构，降低学习成本
- ✅ 迁移指南提供详细步骤

---

## 📞 需要帮助？

如有问题，请查阅：
1. [迁移指南](migration-guide.md) - 常见问题解答
2. [重构总结](REFACTORING-SUMMARY.md) - 风险评估和缓解措施
3. 项目 Issues 或联系开发团队

---

**最后更新**: 2026-05-13
**重构状态**: 基础框架完成 ✅，代码迁移进行中 ⏳
