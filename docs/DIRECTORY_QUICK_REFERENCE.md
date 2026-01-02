# Go 微服务目录结构快速参考

## 核心目录速查表

| 目录 | 用途 | 是否对外暴露 | 示例 |
|------|------|------------|------|
| `cmd/` | 应用程序入口点 | ✅ | `cmd/server/main.go` |
| `internal/` | 私有应用代码 | ❌ | `internal/service/` |
| `pkg/` | 公共库代码 | ✅ | `pkg/client/` |
| `api/` | API 定义文件 | ✅ | `api/proto/` |
| `configs/` | 配置文件模板 | ✅ | `configs/config.yaml` |
| `deployments/` | 部署配置 | ✅ | `deployments/docker/` |
| `test/` | 测试文件 | ✅ | `test/integration/` |
| `docs/` | 文档 | ✅ | `docs/README.md` |

## 标准目录树（精简版）

```
service-name/
├── cmd/server/main.go          # 入口点
├── internal/
│   ├── api/http/               # HTTP handlers
│   ├── api/grpc/               # gRPC handlers
│   ├── service/                # 业务逻辑
│   ├── repository/             # 数据访问
│   ├── model/                  # 领域模型
│   ├── config/                 # 配置管理
│   └── pkg/                    # 内部工具
├── api/proto/                  # Proto 文件
├── configs/                    # 配置文件
└── deployments/                # 部署文件
```

## 依赖关系图

```
cmd/server
    ↓
internal/server
    ↓
internal/api
    ↓
internal/service
    ↓
internal/repository
    ↓
internal/model
```

**原则**: 外层依赖内层，内层不依赖外层

## 命名规范速查

### 包命名
- ✅ `service`, `handler`, `repository`
- ❌ `services`, `handlers`, `utils`

### 文件命名
- ✅ `user_service.go`, `course_handler.go`
- ❌ `UserService.go`, `course-handler.go`

### 目录命名
- ✅ `internal/service/`, `api/proto/`
- ❌ `internal/services/`, `api/protos/`

## 快速决策树

### 代码应该放在哪里？

```
代码是否可被外部项目导入？
├─ 是 → pkg/
└─ 否 → internal/
    │
    代码类型？
    ├─ 入口点 → cmd/
    ├─ API 处理 → internal/api/
    ├─ 业务逻辑 → internal/service/
    ├─ 数据访问 → internal/repository/
    ├─ 领域模型 → internal/model/
    ├─ 配置 → internal/config/
    └─ 工具函数 → internal/pkg/
```

### 文件应该放在哪里？

```
文件类型？
├─ main.go → cmd/server/
├─ *_test.go → 与源文件同目录
├─ *.proto → api/proto/
├─ *.yaml → configs/
├─ Dockerfile → deployments/docker/
└─ *.md → docs/
```

## 常见场景

### 场景 1: 添加新的 HTTP 端点

```
1. 在 internal/api/http/ 添加 handler
2. 在 internal/service/ 添加业务逻辑
3. 在 internal/repository/ 添加数据访问（如需要）
4. 在 internal/api/http/routes.go 注册路由
```

### 场景 2: 添加新的数据库表

```
1. 在 internal/model/ 定义实体
2. 在 internal/repository/ 定义接口
3. 在 internal/repository/postgres/ 实现
4. 在 api/proto/ 更新 proto（如需要）
```

### 场景 3: 添加新的中间件

```
1. 在 internal/middleware/ 创建文件
2. 在 internal/api/http/ 注册中间件
```

### 场景 4: 添加新的配置项

```
1. 在 internal/config/config.go 添加字段
2. 在 configs/config.yaml.example 添加示例
3. 在 internal/config/loader.go 添加加载逻辑
```

## 检查清单

### 新建服务时

- [ ] 创建 `cmd/server/main.go`
- [ ] 创建 `internal/` 目录结构
- [ ] 创建 `api/proto/` 目录（如使用 gRPC）
- [ ] 创建 `configs/` 目录
- [ ] 创建 `deployments/` 目录（如需要）
- [ ] 创建 `README.md`

### 代码审查时

- [ ] 代码是否放在正确的目录？
- [ ] 导入路径是否正确？
- [ ] 是否遵循依赖关系规则？
- [ ] 命名是否符合规范？
- [ ] 是否有适当的测试？

## 反模式警告

### ❌ 不要这样做

```
service/
├── handlers/          # 应该是 internal/api/
├── services/          # 应该是 internal/service/
├── utils/             # 应该是 internal/pkg/utils/
└── common/            # 避免通用名称
```

### ✅ 应该这样做

```
internal/
├── api/http/          # HTTP handlers
├── service/           # 业务逻辑
└── pkg/utils/         # 工具函数
```

## 工具推荐

### 目录结构检查

```bash
# 检查导入路径
go list -f '{{.ImportPath}}' ./...

# 检查未使用的导入
goimports -w .

# 格式化代码
gofmt -w .
```

### 依赖关系检查

```bash
# 检查循环依赖
go list -json ./... | jq '.Deps'

# 可视化依赖
go list -f '{{.ImportPath}} -> {{join .Imports " "}}' ./...
```

## 参考资源

- [完整规范文档](./GOLANG_MICROSERVICE_DIRECTORY_STANDARD.md)
- [迁移指南](./DIRECTORY_MIGRATION_GUIDE.md)
- [Standard Go Project Layout](https://github.com/golang-standards/project-layout)
