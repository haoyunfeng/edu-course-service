# 课程服务 API 调用指南

本文档介绍如何调用课程 CRUD 服务的各种方式。

## 服务信息

- **服务名称**: `edu-course`
- **服务版本**: `1.0.0`
- **默认端口**: `8081` (可在 config.yml 中配置)
- **协议**: gRPC
- **注册中心**: Consul

## 调用方式

### 1. 使用 Go 客户端

#### 安装依赖

```bash
go mod download
```

#### 客户端示例代码

参考 `client/client_example.go` 文件，其中包含完整的 CRUD 操作示例。

#### 运行客户端示例

```bash
# 确保服务已启动
go run main.go

# 在另一个终端运行客户端
go run client/client_example.go
```

#### 基本使用

```go
package main

import (
    "context"
    "log"
    "time"
    
    "edu-course/proto"
    "google.golang.org/grpc"
    "google.golang.org/grpc/credentials/insecure"
)

func main() {
    // 连接服务器
    conn, err := grpc.Dial("localhost:8081", grpc.WithTransportCredentials(insecure.NewCredentials()))
    if err != nil {
        log.Fatalf("连接失败: %v", err)
    }
    defer conn.Close()
    
    // 创建客户端
    client := proto.NewCourseServiceClient(conn)
    ctx := context.Background()
    
    // 创建课程
    resp, err := client.CreateCourse(ctx, &proto.CreateCourseRequest{
        Title:       "课程标题",
        Content:     "课程内容",
        Description: "课程描述",
        Price:       199.00,
        TypeId:      1,
        TypeCode:    "VIDEO",
        CreatedBy:   "admin",
        UpdatedBy:   "admin",
        Status:      1,
    })
    if err != nil {
        log.Fatal(err)
    }
    log.Printf("创建成功: %+v", resp.Course)
}
```

### 2. 使用 grpcurl 命令行工具

#### 安装 grpcurl

**macOS:**
```bash
brew install grpcurl
```

**Linux:**
```bash
# 下载预编译二进制文件
wget https://github.com/fullstorydev/grpcurl/releases/download/v1.8.9/grpcurl_1.8.9_linux_x86_64.tar.gz
tar -xzf grpcurl_1.8.9_linux_x86_64.tar.gz
sudo mv grpcurl /usr/local/bin/
```

#### 使用示例

**列出所有服务:**
```bash
grpcurl -plaintext localhost:8081 list
```

**列出服务的方法:**
```bash
grpcurl -plaintext localhost:8081 list course.CourseService
```

**创建课程:**
```bash
grpcurl -plaintext -d '{
  "title": "Go语言微服务实战",
  "content": "课程内容...",
  "description": "课程描述",
  "price": 199.00,
  "type_id": 1,
  "type_code": "VIDEO",
  "created_by": "admin",
  "updated_by": "admin",
  "status": 1
}' localhost:8081 course.CourseService/CreateCourse
```

**获取课程:**
```bash
grpcurl -plaintext -d '{"id": 1}' localhost:8081 course.CourseService/GetCourse
```

**获取所有课程:**
```bash
grpcurl -plaintext localhost:8081 course.CourseService/GetAllCourses
```

**更新课程:**
```bash
grpcurl -plaintext -d '{
  "id": 1,
  "title": "更新后的标题",
  "content": "更新后的内容",
  "description": "更新后的描述",
  "price": 299.00,
  "type_id": 1,
  "type_code": "VIDEO",
  "updated_by": "admin",
  "status": 1
}' localhost:8081 course.CourseService/UpdateCourse
```

**删除课程（软删除）:**
```bash
grpcurl -plaintext -d '{"id": 1}' localhost:8081 course.CourseService/DeleteCourse
```

### 3. 使用 Postman 或 BloomRPC

#### Postman

1. 导入 proto 文件: `File -> Import -> 选择 proto/course.proto`
2. 配置服务器地址: `localhost:8081`
3. 选择方法并填写请求参数
4. 发送请求

#### BloomRPC

1. 安装 BloomRPC (GUI 工具)
2. 导入 proto 文件: `proto/course.proto`
3. 设置服务器地址: `localhost:8081`
4. 选择方法并填写参数
5. 点击发送

## API 接口详情

### CreateCourse - 创建课程

**请求:**
```json
{
  "title": "课程标题",
  "content": "课程内容",
  "description": "课程描述",
  "price": 199.00,
  "type_id": 1,
  "type_code": "VIDEO",
  "created_by": "admin",
  "updated_by": "admin",
  "status": 1
}
```

**响应:**
```json
{
  "course": {
    "id": 1,
    "title": "课程标题",
    "content": "课程内容",
    "description": "课程描述",
    "price": 199.00,
    "type_id": 1,
    "type_code": "VIDEO",
    "created_by": "admin",
    "updated_by": "admin",
    "status": 1,
    "created_at": 1704067200,
    "updated_at": 1704067200,
    "deleted_at": 0
  },
  "error": ""
}
```

### GetCourse - 获取课程

**请求:**
```json
{
  "id": 1
}
```

**响应:**
```json
{
  "course": {
    "id": 1,
    "title": "课程标题",
    ...
  },
  "error": ""
}
```

### GetAllCourses - 获取所有课程

**请求:**
```json
{}
```

**响应:**
```json
{
  "courses": [
    {
      "id": 1,
      "title": "课程1",
      ...
    },
    {
      "id": 2,
      "title": "课程2",
      ...
    }
  ],
  "error": ""
}
```

### UpdateCourse - 更新课程

**请求:**
```json
{
  "id": 1,
  "title": "更新后的标题",
  "content": "更新后的内容",
  "description": "更新后的描述",
  "price": 299.00,
  "type_id": 1,
  "type_code": "VIDEO",
  "updated_by": "admin",
  "status": 1
}
```

**响应:**
```json
{
  "course": {
    "id": 1,
    "title": "更新后的标题",
    ...
  },
  "error": ""
}
```

### DeleteCourse - 删除课程（软删除）

**请求:**
```json
{
  "id": 1
}
```

**响应:**
```json
{
  "success": true,
  "error": ""
}
```

## 课程类型

默认的课程类型（course_types 表）:

- `VIDEO` (type_id: 1) - 视频课程
- `LIVE` (type_id: 2) - 直播课程
- `TEXT` (type_id: 3) - 图文课程

## 状态值

- `1` - 启用
- `0` - 禁用

## 注意事项

1. **软删除**: DeleteCourse 是软删除，不会真正删除数据库记录，只是设置 `deleted_at` 字段
2. **GetAllCourses**: 只返回未删除的课程（`deleted_at IS NULL`）
3. **GetCourse**: 只能获取未删除的课程
4. **字段验证**: 
   - `type_id` 必须是有效的 course_types 表中的 ID
   - `type_code` 应与 `type_id` 对应
   - `price` 必须 >= 0

## 通过 Consul 服务发现调用

如果使用服务发现，可以通过 Consul 查询服务地址:

```go
import (
    "github.com/hashicorp/consul/api"
)

// 查询服务
config := api.DefaultConfig()
config.Address = "localhost:8500"
client, _ := api.NewClient(config)

entries, _, _ := client.Health().Service("edu-course", "", true, nil)
if len(entries) > 0 {
    service := entries[0].Service
    address := fmt.Sprintf("%s:%d", service.Address, service.Port)
    // 使用 address 连接
}
```

## 错误处理

所有接口的响应都包含 `error` 字段，如果操作失败，`error` 字段会包含错误信息:

```json
{
  "course": null,
  "error": "course not found"
}
```

在 Go 客户端中，应该同时检查 `err` 和 `resp.Error`:

```go
resp, err := client.GetCourse(ctx, &proto.GetCourseRequest{Id: 1})
if err != nil {
    // gRPC 通信错误
    log.Fatal(err)
}
if resp.Error != "" {
    // 业务逻辑错误
    log.Printf("业务错误: %s", resp.Error)
}
```
