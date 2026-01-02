# 服务自动注册机制

## 概述

本项目实现了 gRPC 服务的自动注册机制，**不需要手动在代码中注册每个 handler**。只需实现 `ServiceRegistrar` 接口并在 `init` 函数中注册即可。

## 工作原理

1. **注册表模式**：使用全局服务注册表收集所有服务
2. **自动注册**：每个服务在 `init` 函数中自动注册到全局注册表
3. **统一注册**：`RegisterServices` 函数自动遍历注册表并注册所有服务到 gRPC 服务器

## 使用方式

### 1. 实现 ServiceRegistrar 接口

创建一个适配器实现 `ServiceRegistrar` 接口：

```go
package handler

import (
    "edu-course/proto"
    "google.golang.org/grpc"
)

type courseServiceAdapter struct{}

var courseServiceAdapterInstance = &courseServiceAdapter{}

// Register 实现 ServiceRegistrar 接口
func (a *courseServiceAdapter) Register(server *grpc.Server) error {
    courseHandler := NewCourseHandler()
    proto.RegisterCourseServiceServer(server, courseHandler)
    return nil
}

// Name 返回服务名称
func (a *courseServiceAdapter) Name() string {
    return "CourseService"
}

// init 函数中自动注册
func init() {
    RegisterService(courseServiceAdapterInstance)
}
```

### 2. 在 main.go 中自动注册所有服务

```go
// 创建gRPC服务器实例
grpcSrv := grpc.NewServer()

// 自动注册所有服务（无需手动注册每个handler）
if err := handler.RegisterServicesWithDefaults(grpcSrv); err != nil {
    log.Fatalf("Failed to register services: %v", err)
}
```

## 添加新服务

添加新服务只需 3 步：

### 步骤 1: 创建 Handler（如果还没有）

```go
// handler/user_handler.go
package handler

type UserHandler struct {
    // ...
}
```

### 步骤 2: 创建服务适配器并自动注册

```go
// handler/user_service_adapter.go
package handler

import (
    "edu-course/proto"
    "google.golang.org/grpc"
)

type userServiceAdapter struct{}

var userServiceAdapterInstance = &userServiceAdapter{}

func (a *userServiceAdapter) Register(server *grpc.Server) error {
    userHandler := NewUserHandler()
    proto.RegisterUserServiceServer(server, userHandler)
    return nil
}

func (a *userServiceAdapter) Name() string {
    return "UserService"
}

func init() {
    // 自动注册，无需修改其他代码
    RegisterService(userServiceAdapterInstance)
}
```

### 步骤 3: 完成！

无需修改 `main.go` 或 `register.go`，新服务会自动注册！

## 优势

1. **零配置**：添加新服务无需修改注册代码
2. **自动发现**：所有服务自动注册到 gRPC 服务器
3. **解耦合**：服务定义和注册逻辑分离
4. **易扩展**：支持任意数量的服务
5. **类型安全**：编译时检查，避免运行时错误

## 实现细节

### ServiceRegistrar 接口

```go
type ServiceRegistrar interface {
    Register(server *grpc.Server) error
    Name() string
}
```

### 全局注册表

使用线程安全的全局注册表存储所有服务：

```go
type serviceRegistry struct {
    mu       sync.RWMutex
    services []ServiceRegistrar
}
```

### 注册流程

```
┌─────────────────┐
│  Handler 文件   │
│  (init函数)     │
└────────┬────────┘
         │
         │ RegisterService()
         ▼
┌─────────────────┐
│  全局注册表     │
│  (serviceRegistry)
└────────┬────────┘
         │
         │ RegisterServices()
         ▼
┌─────────────────┐
│  gRPC Server    │
│  (grpc.Server)  │
└─────────────────┘
```

## 示例：当前项目结构

```
handler/
├── register.go              # 注册机制（核心代码）
├── course_handler.go        # 课程处理器
└── course_service_adapter.go # 课程服务适配器（自动注册）

main.go                      # 只需调用 RegisterServicesWithDefaults()
```

## 注意事项

1. **导入顺序**：确保 handler 包被导入，以便 `init` 函数执行
2. **服务名称**：建议使用有意义的服务名称（用于日志）
3. **错误处理**：`Register` 方法应返回错误，便于调试

## 与手动注册对比

### 手动注册（旧方式）

```go
// 需要为每个服务手动注册
grpcSrv := grpc.NewServer()
courseHandler := handler.NewCourseHandler()
proto.RegisterCourseServiceServer(grpcSrv, courseHandler)

// 添加新服务需要修改此处
userHandler := handler.NewUserHandler()
proto.RegisterUserServiceServer(grpcSrv, userHandler)
```

**缺点**：
- 需要手动修改注册代码
- 容易遗漏新服务
- 代码分散，难以维护

### 自动注册（新方式）

```go
// 一行代码注册所有服务
grpcSrv := grpc.NewServer()
handler.RegisterServicesWithDefaults(grpcSrv)
```

**优点**：
- 无需修改注册代码
- 自动发现所有服务
- 集中管理，易于维护

## 总结

通过自动注册机制，**添加新服务时不需要修改任何注册代码**，只需：
1. 创建 handler
2. 创建适配器并在 `init` 中注册
3. 完成！

系统会自动发现并注册所有服务。
