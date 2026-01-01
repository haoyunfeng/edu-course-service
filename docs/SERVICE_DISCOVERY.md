# Consul 服务发现指南

本文档介绍如何通过 Consul 进行服务发现，并使用 proto 定义调用微服务。

## 目录

1. [服务注册](#服务注册)
2. [服务发现方式](#服务发现方式)
3. [客户端示例](#客户端示例)
4. [查看服务状态](#查看服务状态)

## 服务注册

服务在启动时会自动注册到 Consul。服务注册的配置在 `main.go` 中：

```go
// 创建Consul注册中心
consulRegistry := consulReg.NewRegistry(
    registry.Addrs(cfg.Consul.Address),
)

// 创建微服务
srv := micro.NewService(
    micro.Server(grpcServer.NewServer(grpcServer.Server(grpcSrv))),
    micro.Name(cfg.Service.Name),           // 服务名称: edu-course
    micro.Version(cfg.Service.Version),     // 服务版本: 1.0.0
    micro.Address(fmt.Sprintf(":%d", cfg.Service.Port)),  // 服务地址: :8081
    micro.Registry(consulRegistry),         // 注册到 Consul
)
```

## 服务发现方式

### 方式一：直接使用 Consul API + gRPC 客户端（推荐）

使用 Consul 注册中心获取服务地址，然后直接连接 gRPC 服务。

**优点：**
- 简单直接
- 性能好
- 可以使用标准的 gRPC 客户端

**示例代码：** `client/discovery/main.go`

### 方式二：使用 go-micro 客户端

使用 go-micro 的客户端封装，自动处理服务发现。

**优点：**
- 集成度高
- 自动负载均衡
- 支持更多微服务特性

**示例代码：** `client/micro_client.go`

## 客户端示例

### 方式一：直接服务发现 + gRPC（推荐）

#### 代码示例

```go
package main

import (
    "context"
    "fmt"
    "log"
    "strings"
    
    "edu-course/proto"
    consulReg "github.com/go-micro/plugins/v4/registry/consul"
    "go-micro.dev/v4/registry"
    "google.golang.org/grpc"
    "google.golang.org/grpc/credentials/insecure"
)

func main() {
    // 创建 Consul 注册中心
    consulRegistry := consulReg.NewRegistry(
        registry.Addrs("47.113.220.106:8500"),
    )
    
    // 从 Consul 发现服务
    services, err := consulRegistry.GetService("edu-course")
    if err != nil {
        log.Fatalf("服务发现失败: %v", err)
    }
    
    if len(services) == 0 {
        log.Fatalf("未找到服务")
    }
    
    // 选择第一个服务实例
    node := services[0].Nodes[0]
    // Node.Address 通常包含完整地址（host:port），如果没有端口，从 Id 解析或使用默认端口
    address := node.Address
    if address == "" || !strings.Contains(address, ":") {
        // 如果 Address 为空或不包含端口，从 Id 解析（Id 通常是 "hostname:port" 格式）
        if strings.Contains(node.Id, ":") {
            address = node.Id
        } else {
            address = fmt.Sprintf("%s:8081", address) // 使用默认端口
        }
    }
    
    // 连接到 gRPC 服务
    conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
    if err != nil {
        log.Fatalf("连接失败: %v", err)
    }
    defer conn.Close()
    
    // 创建客户端并调用
    client := proto.NewCourseServiceClient(conn)
    ctx := context.Background()
    
    resp, err := client.GetAllCourses(ctx, &proto.GetAllCoursesRequest{})
    if err != nil {
        log.Fatal(err)
    }
    
    fmt.Printf("找到 %d 门课程\n", len(resp.Courses))
}
```

#### 运行

```bash
go run client/discovery/main.go
```

### 方式二：使用 go-micro 客户端

#### 代码示例

```go
package main

import (
    "context"
    "edu-course/proto"
    consulReg "github.com/go-micro/plugins/v4/registry/consul"
    grpcClient "github.com/go-micro/plugins/v4/client/grpc"
    "go-micro.dev/v4"
    "go-micro.dev/v4/registry"
)

func main() {
    // 创建微服务客户端
    service := micro.NewService(
        micro.Client(grpcClient.NewClient()),
        micro.Registry(consulReg.NewRegistry(registry.Addrs("47.113.220.106:8500"))),
    )
    service.Init()
    
    // 创建客户端（通过服务名称）
    client := proto.NewCourseServiceClient("edu-course", service.Client())
    
    // 调用服务
    resp, err := client.GetAllCourses(context.Background(), &proto.GetAllCoursesRequest{})
    if err != nil {
        log.Fatal(err)
    }
}
```

#### 运行

```bash
go run client/micro_client.go
```

## 查看服务状态

### 1. 使用 Consul Web UI

访问 Consul Web 界面：
```
http://47.113.220.106:8500/ui
```

在 Services 页面可以看到 `edu-course` 服务及其健康状态。

### 2. 使用 Consul CLI

```bash
# 查看所有服务
consul catalog services

# 查看特定服务的详细信息
consul catalog service edu-course

# 查看服务的健康检查
consul health service edu-course
```

### 3. 使用 Consul API

```bash
# 获取服务列表
curl http://47.113.220.106:8500/v1/catalog/services

# 获取特定服务的信息
curl http://47.113.220.106:8500/v1/catalog/service/edu-course

# 获取健康的服务实例
curl http://47.113.220.106:8500/v1/health/service/edu-course?passing=true
```

### 4. 使用代码查询

```go
// 查询服务列表
services, err := consulRegistry.ListServices()
if err != nil {
    log.Fatal(err)
}
for _, service := range services {
    fmt.Println(service.Name)
}

// 查询特定服务的所有实例
services, err := consulRegistry.GetService("edu-course")
if err != nil {
    log.Fatal(err)
}
for _, service := range services {
    for _, node := range service.Nodes {
        address := node.Address
        if address == "" || !strings.Contains(address, ":") {
            if strings.Contains(node.Id, ":") {
                address = node.Id
            }
        }
        fmt.Printf("Service: %s, Address: %s, ID: %s\n", 
            service.Name, address, node.Id)
    }
}
```

## Proto 定义

服务使用 Protocol Buffers 定义接口。proto 文件位于 `proto/course.proto`：

```protobuf
syntax = "proto3";

package course;

option go_package = "edu-course/proto";

// 课程服务
service CourseService {
  rpc CreateCourse(CreateCourseRequest) returns (CreateCourseResponse);
  rpc GetCourse(GetCourseRequest) returns (GetCourseResponse);
  rpc GetAllCourses(GetAllCoursesRequest) returns (GetAllCoursesResponse);
  rpc UpdateCourse(UpdateCourseRequest) returns (UpdateCourseResponse);
  rpc DeleteCourse(DeleteCourseRequest) returns (DeleteCourseResponse);
}

// ... 消息定义
```

生成的 Go 代码会自动包含客户端接口：

```go
type CourseServiceClient interface {
    CreateCourse(ctx context.Context, in *CreateCourseRequest, opts ...grpc.CallOption) (*CreateCourseResponse, error)
    GetCourse(ctx context.Context, in *GetCourseRequest, opts ...grpc.CallOption) (*GetCourseResponse, error)
    GetAllCourses(ctx context.Context, in *GetAllCoursesRequest, opts ...grpc.CallOption) (*GetAllCoursesResponse, error)
    UpdateCourse(ctx context.Context, in *UpdateCourseRequest, opts ...grpc.CallOption) (*UpdateCourseResponse, error)
    DeleteCourse(ctx context.Context, in *DeleteCourseRequest, opts ...grpc.CallOption) (*DeleteCourseResponse, error)
}
```

## 服务发现流程

```
1. 客户端启动
   ↓
2. 连接 Consul（47.113.220.106:8500）
   ↓
3. 查询服务 "edu-course"
   ↓
4. Consul 返回服务实例列表（地址、端口、健康状态等）
   ↓
5. 选择健康的服务实例
   ↓
6. 连接到 gRPC 服务（例如：127.0.0.1:8081）
   ↓
7. 使用 proto 生成的客户端调用服务
   ↓
8. 发送 gRPC 请求
   ↓
9. 接收响应
```

## 负载均衡

如果有多个服务实例，可以选择：

1. **轮询（Round Robin）** - 依次选择每个实例
2. **随机（Random）** - 随机选择实例
3. **最少连接（Least Connections）** - 选择连接数最少的实例
4. **健康优先** - 只选择健康的实例

示例（轮询）：
```go
services, err := consulRegistry.GetService("edu-course")
if err != nil {
    log.Fatal(err)
}

// 轮询选择实例
index := 0
node := services[0].Nodes[index%len(services[0].Nodes)]
address := node.Address
if address == "" || !strings.Contains(address, ":") {
    if strings.Contains(node.Id, ":") {
        address = node.Id
    } else {
        address = fmt.Sprintf("%s:8081", address)
    }
}
```

## 错误处理

### 服务未找到

```go
services, err := consulRegistry.GetService("edu-course")
if err != nil {
    log.Fatalf("服务发现失败: %v", err)
}

if len(services) == 0 {
    log.Fatalf("未找到服务: edu-course")
}
```

### 服务不可用

```go
// 检查节点健康状态
for _, node := range services[0].Nodes {
    // 可以根据 node.Metadata 中的健康信息过滤
    if node.Address != "" {
        // 使用这个节点
    }
}
```

### 连接失败

```go
conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
if err != nil {
    // 可以尝试下一个节点
    log.Printf("连接失败，尝试下一个节点: %v", err)
    continue
}
```

## 最佳实践

1. **缓存服务地址** - 避免频繁查询 Consul
2. **健康检查** - 只使用健康的服务实例
3. **重试机制** - 连接失败时重试其他实例
4. **超时设置** - 为服务发现和调用设置合理的超时
5. **监控日志** - 记录服务发现和调用的日志

## 常见问题

### Q: 为什么找不到服务？

A: 检查以下几点：
1. 服务是否已启动并注册到 Consul
2. Consul 地址是否正确
3. 服务名称是否匹配（区分大小写）
4. 网络是否可达

### Q: 如何查看服务是否注册成功？

A: 
```bash
# 使用 Consul CLI
consul catalog service edu-course

# 或使用 API
curl http://47.113.220.106:8500/v1/catalog/service/edu-course
```

### Q: 如何处理服务下线？

A: Consul 会自动检测服务健康状态。客户端应该：
1. 定期刷新服务列表
2. 使用健康的实例
3. 实现重试和故障转移

### Q: 可以在多个环境使用吗？

A: 可以，通过不同的 Consul 地址或服务标签来区分环境：
```go
consulRegistry := consulReg.NewRegistry(
    registry.Addrs("consul-dev:8500"),
    // 或使用标签过滤
    // registry.Selector(selector.NewSelector(selector.SetStrategy(selector.RoundRobin))),
)
```
