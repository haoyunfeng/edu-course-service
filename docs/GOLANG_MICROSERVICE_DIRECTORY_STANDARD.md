# Go 微服务目录规范 - 工业化标准

## 目录结构总览

```
service-name/
├── cmd/                          # 应用程序入口点
│   ├── server/                   # 服务端入口
│   │   └── main.go
│   ├── client/                   # 客户端入口（可选）
│   │   └── main.go
│   └── migration/                # 数据库迁移工具入口（可选）
│       └── main.go
│
├── internal/                     # 私有应用代码（不对外暴露）
│   ├── api/                      # API 层（HTTP/gRPC handlers）
│   │   ├── http/                 # HTTP handlers
│   │   │   ├── handler.go
│   │   │   ├── middleware.go
│   │   │   └── routes.go
│   │   └── grpc/                 # gRPC handlers
│   │       ├── handler.go
│   │       └── interceptor.go
│   │
│   ├── service/                  # 业务逻辑层（核心业务逻辑）
│   │   ├── service.go            # 服务接口定义
│   │   └── impl/                 # 服务实现
│   │       └── service_impl.go
│   │
│   ├── repository/               # 数据访问层（Repository 模式）
│   │   ├── interface.go          # Repository 接口
│   │   ├── postgres/             # PostgreSQL 实现
│   │   │   ├── repository.go
│   │   │   └── migrations/       # 数据库迁移文件
│   │   ├── mysql/                # MySQL 实现（可选）
│   │   └── cache/                # 缓存实现
│   │       └── redis.go
│   │
│   ├── model/                    # 领域模型（Domain Models）
│   │   ├── entity.go             # 实体定义
│   │   └── vo.go                 # 值对象（Value Objects）
│   │
│   ├── config/                   # 配置管理
│   │   ├── config.go
│   │   ├── loader.go
│   │   └── validator.go
│   │
│   ├── middleware/               # 中间件
│   │   ├── auth.go
│   │   ├── logging.go
│   │   ├── recovery.go
│   │   └── tracing.go
│   │
│   ├── pkg/                      # 内部共享包（可被 internal 其他包使用）
│   │   ├── errors/               # 错误定义
│   │   │   └── errors.go
│   │   ├── logger/               # 日志工具
│   │   │   └── logger.go
│   │   ├── validator/            # 验证工具
│   │   └── utils/                # 工具函数
│   │
│   └── server/                   # 服务器初始化
│       ├── http.go
│       ├── grpc.go
│       └── server.go
│
├── pkg/                          # 公共库（可被外部项目导入）
│   ├── client/                   # 客户端 SDK
│   ├── types/                    # 公共类型定义
│   └── errors/                   # 公共错误定义
│
├── api/                          # API 定义（OpenAPI/gRPC proto）
│   ├── proto/                    # gRPC proto 文件
│   │   └── *.proto
│   ├── openapi/                  # OpenAPI/Swagger 定义
│   │   └── swagger.yaml
│   └── grpc/                     # 生成的 gRPC 代码（可选，通常不提交）
│
├── deployments/                  # 部署相关文件
│   ├── docker/
│   │   ├── Dockerfile
│   │   └── Dockerfile.dev
│   ├── kubernetes/
│   │   ├── deployment.yaml
│   │   ├── service.yaml
│   │   └── configmap.yaml
│   └── docker-compose.yml
│
├── scripts/                      # 脚本文件
│   ├── build.sh
│   ├── test.sh
│   ├── migrate.sh
│   └── gen-proto.sh
│
├── test/                         # 测试文件
│   ├── integration/              # 集成测试
│   ├── e2e/                      # 端到端测试
│   └── fixtures/                 # 测试数据
│
├── docs/                         # 文档
│   ├── api/                      # API 文档
│   ├── architecture/             # 架构文档
│   └── deployment/              # 部署文档
│
├── configs/                      # 配置文件模板
│   ├── config.yaml.example
│   ├── config.dev.yaml
│   └── config.prod.yaml
│
├── .github/                      # GitHub Actions（CI/CD）
│   └── workflows/
│       ├── ci.yml
│       └── cd.yml
│
├── .gitignore
├── Makefile                      # 构建脚本
├── go.mod
├── go.sum
├── README.md
└── CHANGELOG.md
```

## 目录详细说明

### 1. cmd/ - 应用程序入口

**职责**: 包含应用程序的入口点（main 函数）

**规范**:
- 每个可执行程序一个子目录
- `main.go` 应该尽可能简洁，只负责初始化
- 不包含业务逻辑，只负责组装和启动

**示例**:
```go
// cmd/server/main.go
package main

import (
    "log"
    "edu-course/internal/server"
    "edu-course/internal/config"
)

func main() {
    cfg := config.Load()
    srv := server.New(cfg)
    if err := srv.Run(); err != nil {
        log.Fatalf("Failed to start server: %v", err)
    }
}
```

### 2. internal/ - 私有应用代码

**职责**: 包含应用程序的私有代码，外部项目无法导入

**重要**: 这是 Go 1.4+ 引入的特性，确保代码封装性

#### 2.1 internal/api/ - API 层

**职责**: 处理外部请求（HTTP/gRPC）

**分层**:
- `handler.go`: 请求处理函数
- `middleware.go`: 中间件
- `routes.go`: 路由注册

**规范**:
- Handler 应该很薄，只负责参数解析、调用 Service、返回响应
- 不包含业务逻辑
- 使用 DTO（Data Transfer Object）进行数据传输

#### 2.2 internal/service/ - 业务逻辑层

**职责**: 核心业务逻辑实现

**规范**:
- 定义 Service 接口
- 实现放在 `impl/` 子目录
- Service 调用 Repository，不直接操作数据库
- 可以调用其他 Service（注意循环依赖）

**示例**:
```go
// internal/service/course_service.go
package service

type CourseService interface {
    CreateCourse(ctx context.Context, req *CreateCourseRequest) (*Course, error)
    GetCourse(ctx context.Context, id int64) (*Course, error)
}

// internal/service/impl/course_service_impl.go
package impl

type courseService struct {
    repo repository.CourseRepository
}

func NewCourseService(repo repository.CourseRepository) service.CourseService {
    return &courseService{repo: repo}
}
```

#### 2.3 internal/repository/ - 数据访问层

**职责**: 数据持久化，封装数据库操作

**规范**:
- 使用 Repository 模式
- 定义接口，实现放在子目录（如 `postgres/`, `mysql/`）
- 一个实体一个 Repository
- 不包含业务逻辑，只负责 CRUD 操作

**示例**:
```go
// internal/repository/interface.go
package repository

type CourseRepository interface {
    Create(ctx context.Context, course *model.Course) error
    GetByID(ctx context.Context, id int64) (*model.Course, error)
    Update(ctx context.Context, course *model.Course) error
    Delete(ctx context.Context, id int64) error
}

// internal/repository/postgres/course_repository.go
package postgres

type courseRepository struct {
    db *sql.DB
}

func NewCourseRepository(db *sql.DB) repository.CourseRepository {
    return &courseRepository{db: db}
}
```

#### 2.4 internal/model/ - 领域模型

**职责**: 定义领域实体和值对象

**规范**:
- 实体（Entity）: 有唯一标识的对象
- 值对象（Value Object）: 没有唯一标识的对象
- 使用 `entity.go` 定义实体
- 使用 `vo.go` 定义值对象

#### 2.5 internal/config/ - 配置管理

**职责**: 统一管理配置

**规范**:
- 支持多种配置源（文件、环境变量、命令行参数）
- 配置验证
- 类型安全

#### 2.6 internal/middleware/ - 中间件

**职责**: 横切关注点（日志、认证、限流等）

**规范**:
- 按功能分类（auth、logging、tracing）
- 可复用、可组合

#### 2.7 internal/pkg/ - 内部共享包

**职责**: 内部使用的工具包

**规范**:
- 只被 `internal/` 其他包使用
- 不对外暴露
- 按功能分类（errors、logger、validator）

### 3. pkg/ - 公共库

**职责**: 可被外部项目导入的公共代码

**规范**:
- 谨慎使用，只有真正需要对外暴露的代码才放这里
- 保持 API 稳定，避免频繁变更
- 通常包含：客户端 SDK、公共类型、公共错误

### 4. api/ - API 定义

**职责**: API 契约定义

**规范**:
- Proto 文件放在 `api/proto/`
- 生成的代码通常不提交（在 `.gitignore` 中）
- 版本管理：`api/proto/v1/`, `api/proto/v2/`

### 5. deployments/ - 部署文件

**职责**: 部署相关配置

**规范**:
- Docker 相关：`deployments/docker/`
- Kubernetes 相关：`deployments/kubernetes/`
- 环境特定配置使用不同文件

### 6. test/ - 测试

**规范**:
- 单元测试：与源文件同目录，`*_test.go`
- 集成测试：`test/integration/`
- E2E 测试：`test/e2e/`
- 测试数据：`test/fixtures/`

## 命名规范

### 包命名

1. **小写字母**，简短有意义
2. **单数形式**（`handler` 而非 `handlers`）
3. **避免缩写**（除非广泛认知，如 `api`、`db`）
4. **避免通用名称**（`util`、`common`、`helper`）

### 文件命名

1. **小写字母 + 下划线**（`user_service.go`）
2. **或小写字母 + 驼峰**（`userService.go`，团队统一即可）
3. **测试文件**: `*_test.go`
4. **示例文件**: `*_example.go`

### 目录命名

1. **小写字母**
2. **单数形式**
3. **简短明确**

## 依赖关系规则

```
cmd/
  └──> internal/server
        └──> internal/api
              └──> internal/service
                    └──> internal/repository
                          └──> internal/model
```

**原则**:
- 外层依赖内层，内层不依赖外层
- `internal/api` 依赖 `internal/service`
- `internal/service` 依赖 `internal/repository`
- `internal/repository` 依赖 `internal/model`
- 避免循环依赖

## 分层架构

```
┌─────────────────────────────────────┐
│         API Layer (HTTP/gRPC)       │  ← 处理请求/响应
├─────────────────────────────────────┤
│      Service Layer (Business)       │  ← 业务逻辑
├─────────────────────────────────────┤
│   Repository Layer (Data Access)    │  ← 数据访问
├─────────────────────────────────────┤
│      Model Layer (Domain)           │  ← 领域模型
└─────────────────────────────────────┘
```

## 最佳实践

### 1. 使用 internal/ 保护私有代码

```go
// ✅ 正确：外部无法导入
package internal

// ❌ 错误：暴露了内部实现
package service
```

### 2. 接口定义在调用方

```go
// ✅ 正确：Service 定义接口，Repository 实现
// internal/service/course_service.go
type CourseRepository interface {
    GetByID(id int64) (*Course, error)
}

// internal/repository/postgres/course_repository.go
type courseRepository struct {}
func (r *courseRepository) GetByID(id int64) (*Course, error) {}
```

### 3. 依赖注入

```go
// ✅ 正确：通过构造函数注入依赖
func NewCourseService(repo CourseRepository, cache Cache) *CourseService {
    return &CourseService{
        repo: repo,
        cache: cache,
    }
}
```

### 4. 错误处理

```go
// internal/pkg/errors/errors.go
var (
    ErrNotFound = errors.New("resource not found")
    ErrInvalidInput = errors.New("invalid input")
)

// 使用
if err != nil {
    return nil, fmt.Errorf("failed to get course: %w", errors.ErrNotFound)
}
```

### 5. 配置管理

```go
// internal/config/config.go
type Config struct {
    Server   ServerConfig   `yaml:"server"`
    Database DatabaseConfig `yaml:"database"`
    Redis    RedisConfig   `yaml:"redis"`
}

func Load() (*Config, error) {
    // 从文件、环境变量加载
}
```

## 与当前项目对比

### 当前项目结构

```
edu-course/
├── main.go                    # ✅ 入口点
├── handler/                   # ⚠️ 建议改为 internal/api/
├── service/                   # ⚠️ 建议改为 internal/service/
├── repository/                # ⚠️ 建议改为 internal/repository/
├── model/                     # ⚠️ 建议改为 internal/model/
├── config/                    # ⚠️ 建议改为 internal/config/
├── cache/                     # ⚠️ 建议合并到 internal/repository/cache/
└── proto/                     # ⚠️ 建议改为 api/proto/
```

### 建议改进

1. **引入 `internal/` 目录**: 保护内部代码不被外部导入
2. **引入 `cmd/` 目录**: 如果未来有多个入口点
3. **分离 API 层**: `handler/` → `internal/api/http/` 和 `internal/api/grpc/`
4. **统一配置**: 配置文件放在 `configs/` 目录
5. **部署文件**: 创建 `deployments/` 目录

## 参考标准

- [Standard Go Project Layout](https://github.com/golang-standards/project-layout)
- [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)
- [Effective Go](https://go.dev/doc/effective_go)
- [Go 项目结构最佳实践](https://github.com/golang-standards/project-layout)

## 总结

遵循这些规范可以带来：

1. **可维护性**: 清晰的目录结构便于理解和维护
2. **可扩展性**: 易于添加新功能
3. **可测试性**: 清晰的依赖关系便于单元测试
4. **团队协作**: 统一的规范减少沟通成本
5. **代码质量**: 强制性的分层和依赖管理提高代码质量
