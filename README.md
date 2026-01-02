# edu-course-service 微服务项目

基于 Go-Micro v4、Consul、PostgreSQL 和 Redis 构建的微服务工程示例。

## 技术栈

- **微服务框架**: Go-Micro v4
- **服务注册与发现**: Consul
- **数据库**: PostgreSQL
- **缓存**: Redis
- **API协议**: gRPC (Protocol Buffers)

## 项目结构

```
edu-course-service/
├── cmd/server/         # 应用程序入口
├── internal/           # 私有应用代码
│   ├── api/grpc/      # gRPC handlers
│   ├── service/        # 业务逻辑层
│   ├── repository/     # 数据访问层
│   │   └── cache/     # Redis缓存
│   ├── model/         # 领域模型
│   └── config/        # 配置管理
│   └── config.go      # 配置加载
├── handler/            # 处理器层（gRPC处理）
│   └── course_handler.go
├── model/              # 数据模型
│   └── course.go
├── proto/              # Protocol Buffers定义
│   └── course.proto
├── repository/         # 数据访问层
│   ├── database.go    # 数据库连接
│   └── course_repository.go
├── service/            # 业务逻辑层
│   └── course_service.go
├── scripts/            # 脚本文件
│   └── gen-proto.sh   # 生成proto代码脚本
├── docker-compose.yml  # Docker Compose配置
├── Makefile           # 构建和运行命令
├── go.mod             # Go模块定义
└── main.go            # 服务入口

```

## 快速开始

### 前置要求

- Go 1.21 或更高版本
- Docker 和 Docker Compose
- Protocol Buffer 编译器 (protoc)

### 安装 Protocol Buffer 编译器

**macOS:**
```bash
brew install protobuf
```

**Linux:**
```bash
# Ubuntu/Debian
sudo apt-get install protobuf-compiler

# CentOS/RHEL
sudo yum install protobuf-compiler
```

**安装 Go 插件:**
```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
go install go-micro.dev/v4/cmd/protoc-gen-micro@latest
```

### 启动依赖服务

使用 Docker Compose 启动 Consul、PostgreSQL 和 Redis:

```bash
make docker-up
# 或
docker-compose up -d
```

这将启动以下服务:
- Consul: http://localhost:8500
- PostgreSQL: localhost:5432
- Redis: localhost:6379

### 配置说明

复制配置文件模板并根据需要修改配置:

```bash
cp config.yml.example config.yml
```

然后编辑 `config.yml` 文件，修改相关配置项。

默认配置:
- 服务端口: 8080
- Consul地址: 127.0.0.1:8500
- PostgreSQL: localhost:5432, 用户名/密码: postgres/postgres, 数据库: edu_course
- Redis: localhost:6379

**注意**: `config.yml` 文件已添加到 `.gitignore`，不会被提交到版本库。生产环境请确保配置文件安全。

### 生成 Protocol Buffer 代码

Proto 代码已迁移到 `edu-course-api` 项目，如需生成请到该项目执行：

```bash
cd ../edu-course-api
make generate-protoc
```

### 安装依赖

```bash
go mod download
```

### 启动服务

完整的启动流程：

#### 1. 首次启动（完整设置）

```bash
# 一键设置（推荐首次使用）
make setup

# 启动依赖服务（Consul、PostgreSQL、Redis）
make docker-up
# 或
docker-compose up -d

# 运行应用服务
make run
# 或
go run ./cmd/server
```

#### 2. 后续启动

如果已经完成初始设置，只需：

```bash
# 启动依赖服务
make docker-up
# 或
docker-compose up -d

# 运行应用服务
make run
# 或
go run ./cmd/server
```

#### 3. 查看服务状态

```bash
# 查看 Docker 服务状态
docker-compose ps

# 查看服务日志
docker-compose logs -f

# 访问 Consul UI 查看服务注册状态
# http://localhost:8500
```

服务将在配置的端口（默认8080）启动，并自动注册到 Consul。

## 使用 Makefile

项目提供了便捷的 Makefile 命令:

- `make setup` - 完整设置（首次使用推荐）
- `make install` - 安装依赖和工具
- `make proto` - 生成 Protocol Buffer 代码
- `make build` - 构建可执行文件
- `make run` - 运行服务
- `make client` - 运行客户端示例
- `make debug` - 使用 delve 调试器启动服务
- `make test` - 运行测试
- `make docker-up` - 启动 Docker 服务
- `make docker-down` - 停止 Docker 服务
- `make clean` - 清理构建文件

## 调试

详细的调试指南请参考 [docs/DEBUG.md](docs/DEBUG.md)

### 快速调试方法

**1. 查看日志：**
```bash
go run main.go  # 直接查看终端输出
```

**2. 使用 IDE 断点调试：**
- VS Code: 按 F5 启动调试（需要创建 `.vscode/launch.json`）
- GoLand: 创建运行配置并启动调试

**3. 使用 delve 命令行调试：**
```bash
make debug
# 或
dlv debug ./cmd/server
```

**4. 数据库调试：**
```bash
psql -h 47.113.220.106 -U jidi -d jidi
SELECT * FROM courses WHERE id = 1;
```

**5. Redis 调试：**
```bash
redis-cli -h 47.113.220.106 -p 6379 -a redis_N2MbB5
KEYS course:*
GET course:id:1
```

## API 接口

服务提供以下 gRPC 接口:

- `CreateCourse` - 创建课程
- `GetCourse` - 根据ID获取课程
- `GetAllCourses` - 获取所有课程列表
- `UpdateCourse` - 更新课程信息
- `DeleteCourse` - 删除课程（软删除）

详细的 API 调用指南请参考 [docs/API_USAGE.md](docs/API_USAGE.md)

Consul 服务发现和调用指南请参考 [docs/SERVICE_DISCOVERY.md](docs/SERVICE_DISCOVERY.md)

技术原理详解请参考 [docs/GO_MICRO_PRINCIPLES.md](docs/GO_MICRO_PRINCIPLES.md)

Proto 文件共享给调用方指南请参考 [docs/PROTO_SHARING.md](docs/PROTO_SHARING.md)

### 快速测试示例

**使用 grpcurl (推荐用于测试):**

```bash
# 安装 grpcurl
brew install grpcurl  # macOS
# 或下载: https://github.com/fullstorydev/grpcurl/releases

# 创建课程
grpcurl -plaintext -d '{
  "title": "Go语言微服务实战",
  "content": "课程内容",
  "description": "课程描述",
  "price": 199.00,
  "type_id": 1,
  "type_code": "VIDEO",
  "created_by": "admin",
  "updated_by": "admin",
  "status": 1
}' localhost:8081 course.CourseService/CreateCourse

# 获取所有课程
grpcurl -plaintext localhost:8081 course.CourseService/GetAllCourses

# 获取课程
grpcurl -plaintext -d '{"id": 1}' localhost:8081 course.CourseService/GetCourse
```

**使用 Go 客户端:**

参考 `client/client_example.go` 文件，运行:
```bash
go run client/client_example.go
```

## 特性

- ✅ 微服务架构 (Go-Micro v4)
- ✅ 服务注册与发现 (Consul)
- ✅ 数据库持久化 (PostgreSQL)
- ✅ 缓存层 (Redis)
- ✅ Protocol Buffers / gRPC
- ✅ 优雅关闭
- ✅ 配置管理
- ✅ Docker Compose 支持

## 开发说明

### 添加新的服务方法

1. 在 `edu-course-api/api/proto/course.proto` 中定义新的 RPC 方法
2. 在 `edu-course-api` 项目中运行 `make generate-protoc` 生成代码
3. 在 `internal/service/` 中实现业务逻辑
4. 在 `internal/api/grpc/` 中实现 gRPC 处理器
5. 在 `internal/repository/` 中实现数据访问（如需要）

### 数据库迁移

当前项目在启动时会自动创建表结构。生产环境建议使用专业的数据库迁移工具（如 golang-migrate）。

### 缓存策略

- 单个课程缓存: 1小时
- 课程列表缓存: 30分钟
- 更新/删除操作会自动清除相关缓存

## 服务管理命令

### 启动服务

```bash
# 启动所有依赖服务（Consul、PostgreSQL、Redis）
make docker-up
# 或
docker-compose up -d

# 启动应用服务
make run
# 或
go run main.go
```

### 停止服务

```bash
# 停止应用服务（在运行服务的终端中）
Ctrl+C

# 停止所有 Docker 服务
make docker-down
# 或
docker-compose down

# 停止并删除数据卷（谨慎使用）
docker-compose down -v
```

### 查看服务状态

```bash
# 查看 Docker 服务状态
docker-compose ps

# 查看服务日志
docker-compose logs -f [service_name]  # service_name: consul, postgres, redis

# 查看所有服务日志
docker-compose logs -f

# 访问 Consul UI 查看服务注册状态
# 浏览器打开: http://localhost:8500
```

### 重启服务

```bash
# 重启所有 Docker 服务
docker-compose restart

# 重启指定服务
docker-compose restart [service_name]
```

## 许可证

MIT
