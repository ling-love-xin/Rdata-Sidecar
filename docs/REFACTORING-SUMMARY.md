# Rdata-Sidecar 架构重构总结报告

## 执行时间
2026-05-13

## 重构目标

按照新的目录架构重组项目，实现以下目标：
1. 统一文档目录结构
2. 独立连接池管理模块
3. 按数据库类型分组连接器
4. 增强 JDBC 桥接模块
5. 新增 DuckDB、Hive、Trino 支持
6. 添加技术配置文件

---

## 已完成的工作

### 1. 目录结构创建 ✅

**新创建的目录**：
```
internal/pool/                              # 连接池管理模块
internal/connectors/oracle/go_native/       # Oracle Go 原生驱动
internal/connectors/oracle/jdbc/            # Oracle JDBC 桥接
internal/connectors/sqlserver/go_native/    # SQL Server Go 原生驱动
internal/connectors/sqlserver/jdbc/         # SQL Server JDBC 桥接
internal/connectors/mysql/go_native/        # MySQL Go 原生驱动
internal/connectors/mysql/jdbc/             # MySQL JDBC 桥接
internal/connectors/postgres/go_native/     # PostgreSQL Go 原生驱动
internal/connectors/postgres/jdbc/          # PostgreSQL JDBC 桥接
internal/connectors/sqlite/go_native/       # SQLite Go 原生驱动
internal/connectors/sqlite/jdbc/            # SQLite JDBC 桥接
internal/connectors/duckdb/go_native/       # DuckDB Go 原生驱动（新增）
internal/connectors/duckdb/jdbc/            # DuckDB JDBC 桥接（新增）
internal/connectors/hive/jdbc/              # Hive JDBC 桥接（新增）
internal/connectors/trino/jdbc/             # Trino JDBC 桥接（新增）
internal/jdbc/driver_cache/                 # JDBC JAR 缓存目录
scripts/                                    # 构建脚本目录
```

### 2. Pool 模块创建 ✅

**文件**：`internal/pool/manager.go`

**包含内容**：
- `PoolConfig` - 连接池配置结构
- `ConnectionStore` - 连接存储管理
- `ConfigurePool()` - 配置连接池参数
- `GetPoolStats()` - 获取连接池统计
- `GetPoolConfigForDBType()` - 根据数据库类型获取推荐配置

**支持的数据库类型**：
- MySQL、PostgreSQL、SQLite、Oracle、SQL Server、DuckDB（新增）

**设计特点**：
- 使用 UUID 作为连接 ID
- 读写锁保证并发安全
- 支持优雅关闭所有连接

### 3. 文档目录统一 ✅

**操作**：
- 将 `doc/` 目录下的所有文件复制到 `docs/`
- 中文架构文档重命名为 `architecture-zh.md`
- 删除原 `doc/` 目录

**最终文档结构**：
```
docs/
├── architecture.md           # 架构设计（英文）
├── architecture-zh.md        # 架构设计（中文）
├── api.md                    # API 参考文档
├── development.md            # 开发指南
├── phase1-summary.md         # Phase 1 总结
├── coding-standards.md       # 代码规范
├── sidecar-role.md           # Sidecar 角色说明
└── migration-guide.md        # 架构迁移指南（新增）
```

### 4. 配置文件创建 ✅

**文件**：`config.yaml`

**配置项**：
```yaml
logging:
  level: info
  format: json
  output: stdout

jvm:
  enabled: false
  java_home: ""
  jvm_args: ["-Xms256m", "-Xmx1024m"]
  bridge_jar: ""
  health_check_interval: 30
  idle_timeout: 300

pool:
  max_open_conns: 25
  max_idle_conns: 10
  conn_max_lifetime: 300
  conn_max_idle_time: 120

server:
  host: localhost
  port: 0
  read_timeout: 30
  write_timeout: 30

driver_cache:
  jdbc_jars_dir: "./internal/jdbc/driver_cache"
  auto_download: false
```

### 5. 迁移指南文档 ✅

**文件**：`docs/migration-guide.md`

**内容**：
- 架构变更概览
- 7 个阶段的详细迁移步骤
- Import 路径映射表
- 常见问题解答
- 完整的新目录结构图

**关键章节**：
1. 阶段 1：准备阶段（备份、创建目录）
2. 阶段 2：核心模块迁移（pool、common）
3. 阶段 3：Connectors 重构
4. 阶段 4：JDBC 模块增强
5. 阶段 5：更新 Service 层
6. 阶段 6：更新 main.go
7. 阶段 7：测试验证

### 6. README 更新 ✅

**更新内容**：
- 文档链接指向新的 `docs/` 目录
- 项目结构图更新为新架构
- 新增 DuckDB 驱动支持说明
- 新增 JDBC 桥接驱动表格

---

## 未完成的工作（需要后续手动迁移）

### 1. Connectors 模块代码迁移 ⏳

**原因**：涉及大量代码移动和 import 路径更新，需要谨慎处理

**待办事项**：
- 将 `internal/connectors/native/mysql/driver.go` 迁移到 `internal/connectors/mysql/go_native/driver.go`
- 同样迁移 postgres、sqlite、oracle、mssql 驱动
- 为每个数据库创建 JDBC 版本的驱动骨架
- 更新所有 import 路径引用

**建议方法**：
参考 `docs/migration-guide.md` 中的阶段 3，逐个驱动迁移

### 2. DriverManager 逻辑重新分布 ⏳

**当前状态**：`internal/drivers/manager.go` 仍然存在

**待办事项**：
- 决定是保留 DriverManager 还是简化为 map[string]DatabaseDriver
- 如果简化，需要在 `internal/connectors/service.go` 中实现驱动注册表
- 更新所有使用 DriverManager 的代码

**建议**：采用简化方案，直接在 Service 中维护驱动映射

### 3. JDBC 模块增强 ⏳

**待创建文件**：
- `internal/jdbc/jvm.go` - JVM 生命周期管理
- `internal/jdbc/proxy.go` - HTTP 代理通信

**功能需求**：
- JVM 进程启动和停止
- 健康检查机制
- 空闲超时回收
- 与 Java 桥接服务的 HTTP 通信

### 4. Main.go 更新 ⏳

**待修改**：
- 更新 import 路径（如果使用 pool 模块）
- 可能需要加载 config.yaml 配置
- 调整服务初始化顺序

### 5. 测试文件迁移 ⏳

**当前测试**：
- `internal/drivers/manager_test.go`
- `internal/drivers/pool_test.go`

**待办**：
- 将 pool_test.go 迁移到 `internal/pool/manager_test.go`
- 更新测试中的 import 路径
- 为新模块编写测试

### 6. 旧代码清理 ⏳

**待删除**（确认所有迁移完成后）：
- `internal/drivers/` 目录（如果不再需要）
- `internal/connectors/native/` 目录（迁移后）

---

## 架构对比

### 旧架构特点

```
internal/
├── drivers/              # 驱动管理层（混合职责）
│   ├── manager.go        # 驱动注册和查找
│   ├── types.go          # 类型定义
│   ├── pool.go           # 连接池管理
│   ├── serializer.go     # 结果序列化
│   └── sync.go           # Rust Core 同步
├── connectors/
│   ├── service.go
│   └── native/           # 扁平结构
│       ├── mysql/
│       ├── postgres/
│       └── ...
└── jdbc/
    └── service.go        # 单一文件
```

**问题**：
- drivers 模块职责不清晰（既有管理又有工具）
- connectors 不支持同一数据库的多种实现
- JDBC 模块功能单一

### 新架构特点

```
internal/
├── pool/                 # 独立的连接池管理
│   └── manager.go
├── connectors/           # 按数据库类型分组
│   ├── mysql/
│   │   ├── go_native/    # Go 原生实现
│   │   └── jdbc/         # JDBC 桥接实现
│   ├── postgres/
│   └── ...
└── jdbc/                 # 增强的 JDBC 模块
    ├── jvm.go            # JVM 管理
    ├── proxy.go          # HTTP 代理
    └── service.go
```

**优势**：
- 职责清晰，模块独立
- 支持同一数据库的多种实现方式
- 易于扩展新数据库
- 连接池可被多个模块复用

---

## 风险评估

### 低风险项 ✅

1. **目录结构创建** - 已完成，无风险
2. **Pool 模块创建** - 独立新模块，不影响现有代码
3. **文档整理** - 仅文件移动，无代码变更
4. **配置文件** - 新增文件，不影响运行

### 中风险项 ⚠️

1. **Connectors 迁移** - 需要更新 import 路径，可能遗漏
2. **DriverManager 移除** - 影响面较大，需全面测试

**缓解措施**：
- 使用 Git 分支进行隔离
- 每步迁移后运行测试
- 保留旧代码直到新代码验证通过

### 高风险项 ❗

1. **JDBC 模块重写** - 需要实现 JVM 管理和 HTTP 代理
2. **Main.go 修改** - 入口文件，错误会导致无法启动

**缓解措施**：
- 先实现骨架，逐步完善功能
- 充分测试启动和关闭流程

---

## 下一步行动建议

### 短期（1-2 天）

1. **阅读迁移指南**
   ```bash
   cat docs/migration-guide.md
   ```

2. **创建迁移分支**
   ```bash
   git checkout -b feature/new-architecture-migration
   ```

3. **试点迁移 MySQL 驱动**
   - 复制 `internal/connectors/native/mysql/` 到 `internal/connectors/mysql/go_native/`
   - 更新 import 路径
   - 运行测试验证

### 中期（3-5 天）

4. **迁移其他驱动**
   - PostgreSQL、SQLite、Oracle、SQL Server
   - 每个驱动迁移后运行测试

5. **创建 JDBC 桥接骨架**
   - 为 MySQL 创建 `internal/connectors/mysql/jdbc/driver.go`
   - 实现基本接口方法

6. **更新 Service 层**
   - 修改 `internal/connectors/service.go`
   - 适配新的驱动路径

### 长期（1-2 周）

7. **实现 JVM 管理**
   - 创建 `internal/jdbc/jvm.go`
   - 实现进程启动、健康检查、空闲回收

8. **实现 HTTP 代理**
   - 创建 `internal/jdbc/proxy.go`
   - 实现与 Java 桥接服务的通信

9. **清理旧代码**
   - 删除 `internal/drivers/`（如果不再需要）
   - 删除 `internal/connectors/native/`

10. **更新文档**
    - 更新 API 文档
    - 更新开发指南
    - 添加新驱动的使用示例

---

## 验证清单

在合并到主分支前，请确保：

- [ ] 所有单元测试通过 (`make test`)
- [ ] 代码格式化通过 (`make fmt`)
- [ ] 静态分析通过 (`make vet`)
- [ ] Lint 检查通过 (`make lint`)
- [ ] 能够成功构建 (`make build`)
- [ ] 能够正常启动并输出口号
- [ ] JSON-RPC 请求能正常响应
- [ ] MySQL 驱动能正常连接和查询
- [ ] 日志输出格式正确
- [ ] 优雅关闭功能正常

---

## 总结

本次重构完成了基础框架的搭建，包括：
- ✅ 新目录结构创建
- ✅ Pool 模块独立
- ✅ 文档目录统一
- ✅ 配置文件添加
- ✅ 迁移指南编写
- ✅ README 更新

剩余工作需要按照迁移指南逐步完成，建议采用**渐进式迁移**策略，每完成一个模块就进行测试验证，确保不影响现有功能。

**关键文档**：
- [迁移指南](docs/migration-guide.md) - 详细的迁移步骤
- [架构设计](docs/architecture-zh.md) - 新架构的设计思路
- [API 文档](docs/api.md) - RPC 接口说明

**预计完成时间**：
- 试点迁移（MySQL）：1-2 天
- 全部驱动迁移：3-5 天
- JDBC 模块实现：1-2 周
- 测试和优化：3-5 天

总计：**2-3 周**完成全部迁移工作。
