# 调试指南

本文档介绍如何调试 edu-course 微服务项目。

## 1. 日志调试

### 查看服务日志

服务在运行时会输出日志，可以直接在终端查看：

```bash
# 直接运行查看日志
go run main.go

# 或者运行编译后的程序
./bin/edu-course
```

### 添加自定义日志

在代码中添加日志输出：

**在 handler 层添加日志：**
```go
// handler/course_handler.go
func (h *CourseHandler) GetCourse(ctx context.Context, req *proto.GetCourseRequest) (*proto.GetCourseResponse, error) {
    logger.Infof("GetCourse called with id: %d", req.Id)  // 添加日志
    rsp := &proto.GetCourseResponse{}
    course, err := h.courseService.GetCourseByID(req.Id)
    if err != nil {
        logger.Errorf("Failed to get course id=%d: %v", req.Id, err)  // 错误日志
        rsp.Error = err.Error()
        return rsp, err
    }
    logger.Infof("Course found: id=%d, title=%s", course.ID, course.Title)  // 成功日志
    rsp.Course = modelToProto(course)
    return rsp, nil
}
```

**在 service 层添加日志：**
```go
// service/course_service.go
import "log"

func (s *courseService) GetCourseByID(id int64) (*model.Course, error) {
    log.Printf("[DEBUG] GetCourseByID called with id: %d", id)
    
    // 先尝试从缓存获取
    course, err := s.cache.GetByID(id)
    if err == nil && course != nil {
        log.Printf("[DEBUG] Course found in cache: id=%d", id)
        return course, nil
    }
    
    log.Printf("[DEBUG] Course not in cache, querying database: id=%d", id)
    // 从数据库获取
    course, err = s.repo.GetByID(id)
    if err != nil {
        log.Printf("[ERROR] Database query failed: id=%d, error=%v", id, err)
        return nil, err
    }
    
    log.Printf("[DEBUG] Course found in database: id=%d, title=%s", course.ID, course.Title)
    // 写入缓存
    _ = s.cache.SetByID(id, course)
    
    return course, nil
}
```

**在 repository 层添加日志：**
```go
// repository/course_repository.go
import "log"

func (r *courseRepository) GetByID(id int64) (*model.Course, error) {
    log.Printf("[DEBUG] Repository.GetByID called with id: %d", id)
    
    course := &model.Course{}
    query := `SELECT ... FROM courses WHERE id = $1 AND deleted_at IS NULL`
    err := r.db.QueryRow(query, id).Scan(...)
    
    if err != nil {
        log.Printf("[ERROR] Database query error: id=%d, error=%v", id, err)
        if err == sql.ErrNoRows {
            return nil, fmt.Errorf("course not found")
        }
        return nil, fmt.Errorf("failed to get course: %w", err)
    }
    
    log.Printf("[DEBUG] Course retrieved successfully: id=%d, title=%s", course.ID, course.Title)
    return course, nil
}
```

## 2. 使用 IDE 断点调试

### VS Code

1. **安装 Go 扩展**
2. **创建调试配置** (`.vscode/launch.json`):

```json
{
    "version": "0.2.0",
    "configurations": [
        {
            "name": "Launch Server",
            "type": "go",
            "request": "launch",
            "mode": "auto",
            "program": "${workspaceFolder}",
            "env": {
                "CONFIG_FILE": "config.yml"
            },
            "args": [],
            "showLog": true
        },
        {
            "name": "Launch Client",
            "type": "go",
            "request": "launch",
            "mode": "auto",
            "program": "${workspaceFolder}/client",
            "env": {},
            "args": []
        },
        {
            "name": "Attach to Process",
            "type": "go",
            "request": "attach",
            "mode": "local",
            "processId": 0
        }
    ]
}
```

3. **设置断点**：在代码行号左侧点击添加断点
4. **启动调试**：按 `F5` 或点击调试按钮

### GoLand / IntelliJ IDEA

1. **创建运行配置**
   - Run → Edit Configurations
   - 点击 `+` → Go Build
   - 配置：
     - Run kind: Package
     - Package path: edu-course
     - Working directory: 项目根目录

2. **创建调试配置**
   - 同上，但选择 "Debug" 模式

3. **设置断点**：在代码行号左侧点击

4. **启动调试**：点击调试按钮或按 `Shift+F9`

## 3. 命令行调试工具

### 使用 delve (dlv)

**安装 delve:**
```bash
go install github.com/go-delve/delve/cmd/dlv@latest
```

**启动服务并附加调试器:**
```bash
# 启动服务（在后台）
go run main.go &

# 获取进程ID
ps aux | grep "go run main.go"

# 附加调试器
dlv attach <PID>

# 或直接启动调试
dlv debug main.go
```

**常用 delve 命令:**
```
(dlv) break handler/course_handler.go:55    # 设置断点
(dlv) continue                               # 继续执行
(dlv) next                                   # 下一行
(dlv) step                                   # 进入函数
(dlv) print req.Id                          # 打印变量
(dlv) locals                                # 查看局部变量
(dlv) stack                                 # 查看调用栈
(dlv) goroutines                            # 查看所有 goroutines
```

## 4. 数据库调试

### 直接查询数据库

```bash
# 连接数据库（根据 config.yml 配置）
psql -h 47.113.220.106 -U jidi -d jidi

# 查看所有课程
SELECT id, title, deleted_at FROM courses ORDER BY id;

# 查看特定课程
SELECT * FROM courses WHERE id = 1;

# 查看课程类型
SELECT * FROM course_types;

# 查看最近创建的课程
SELECT id, title, created_at FROM courses WHERE deleted_at IS NULL ORDER BY created_at DESC LIMIT 10;
```

### 在代码中添加 SQL 日志

修改数据库连接以显示 SQL 查询：

```go
// repository/database.go
import "log"

func InitDB() error {
    // ... 现有代码 ...
    
    // 启用 SQL 日志（可选，使用第三方库如 go-sql-driver/mysql 的 logger）
    // 或者使用 log 包装 QueryRow
    
    return nil
}

// 在 GetByID 中添加查询日志
func (r *courseRepository) GetByID(id int64) (*model.Course, error) {
    log.Printf("[SQL] Executing: SELECT ... FROM courses WHERE id = %d", id)
    // ... 查询代码 ...
}
```

## 5. Redis 调试

### 使用 redis-cli

```bash
# 连接 Redis（根据 config.yml 配置）
redis-cli -h 47.113.220.106 -p 6379 -a redis_N2MbB5

# 查看所有课程相关的 key
KEYS course:*

# 查看特定课程的缓存
GET course:id:1

# 查看列表缓存
GET course:list

# 清除所有课程缓存
DEL course:id:1
DEL course:list

# 或清除所有 course:* 缓存
EVAL "return redis.call('del', unpack(redis.call('keys', 'course:*')))" 0
```

### 在代码中添加 Redis 日志

```go
// cache/redis.go
func Get(key string) (string, error) {
    log.Printf("[Redis] GET key: %s", key)
    result, err := RedisClient.Get(ctx, key).Result()
    if err != nil {
        log.Printf("[Redis] GET failed: key=%s, error=%v", key, err)
    } else {
        log.Printf("[Redis] GET success: key=%s, value_length=%d", key, len(result))
    }
    return result, err
}
```

## 6. gRPC 调试

### 使用 grpcurl 查看请求/响应

```bash
# 启用详细输出
grpcurl -v -plaintext -d '{"id": 1}' localhost:8081 course.CourseService/GetCourse

# 查看所有服务和方法
grpcurl -plaintext localhost:8081 list
grpcurl -plaintext localhost:8081 list course.CourseService

# 查看方法描述
grpcurl -plaintext localhost:8081 describe course.CourseService.GetCourse
```

### 使用 gRPC 拦截器添加日志

可以添加 gRPC 拦截器来记录所有请求：

```go
// main.go
import (
    "go-micro.dev/v4/interceptor"
)

func unaryLoggingInterceptor(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
    log.Printf("[gRPC] Method: %s, Request: %+v", info.FullMethod, req)
    resp, err := handler(ctx, req)
    if err != nil {
        log.Printf("[gRPC] Method: %s, Error: %v", info.FullMethod, err)
    } else {
        log.Printf("[gRPC] Method: %s, Response: %+v", info.FullMethod, resp)
    }
    return resp, err
}

// 在 main 函数中注册拦截器
grpcSrv := grpc.NewServer(
    grpc.UnaryInterceptor(unaryLoggingInterceptor),
)
```

## 7. 环境变量调试

### 使用环境变量控制日志级别

```go
// config/config.go
type Config struct {
    // ... 现有字段 ...
    LogLevel string `yaml:"log_level"` // debug, info, warn, error
}

// 在代码中使用
func init() {
    // ... 现有代码 ...
    logLevel := getEnv("LOG_LEVEL", "info")
    // 根据 logLevel 设置日志级别
}
```

## 8. 性能调试

### 添加执行时间统计

```go
// service/course_service.go
import "time"

func (s *courseService) GetCourseByID(id int64) (*model.Course, error) {
    start := time.Now()
    defer func() {
        log.Printf("[PERF] GetCourseByID(id=%d) took %v", id, time.Since(start))
    }()
    
    // ... 现有代码 ...
}
```

## 9. 常见调试场景

### 场景1：查询不到课程

```bash
# 1. 查看数据库中的课程
psql -h 47.113.220.106 -U jidi -d jidi -c "SELECT id, title, deleted_at FROM courses;"

# 2. 查看 Redis 缓存
redis-cli -h 47.113.220.106 -p 6379 -a redis_N2MbB5 GET course:id:1

# 3. 添加日志，查看实际查询的ID
# 在 repository/course_repository.go 的 GetByID 中添加
log.Printf("Querying course with id: %d", id)
```

### 场景2：缓存不生效

```bash
# 1. 查看 Redis 连接
redis-cli -h 47.113.220.106 -p 6379 -a redis_N2MbB5 PING

# 2. 查看缓存 key
redis-cli -h 47.113.220.106 -p 6379 -a redis_N2MbB5 KEYS course:*

# 3. 清除缓存后测试
redis-cli -h 47.113.220.106 -p 6379 -a redis_N2MbB5 DEL course:id:1
```

### 场景3：数据库连接问题

```go
// repository/database.go
func InitDB() error {
    // ... 现有代码 ...
    
    // 添加连接测试
    log.Printf("Testing database connection...")
    if err = DB.Ping(); err != nil {
        log.Printf("Database ping failed: %v", err)
        return fmt.Errorf("failed to ping database: %w", err)
    }
    log.Printf("Database connection successful")
    
    // 测试查询
    var version string
    err = DB.QueryRow("SELECT version()").Scan(&version)
    if err == nil {
        log.Printf("PostgreSQL version: %s", version)
    }
    
    return nil
}
```

## 10. 使用 pprof 进行性能分析

```go
// main.go
import (
    _ "net/http/pprof"
    "net/http"
)

func main() {
    // 启动 pprof 服务器（仅用于开发环境）
    go func() {
        log.Println("Starting pprof server on :6060")
        log.Println(http.ListenAndServe("localhost:6060", nil))
    }()
    
    // ... 现有代码 ...
}
```

然后访问：
- http://localhost:6060/debug/pprof/
- http://localhost:6060/debug/pprof/goroutine
- http://localhost:6060/debug/pprof/heap

使用 go tool 分析：
```bash
go tool pprof http://localhost:6060/debug/pprof/profile
```

## 11. 单元测试调试

创建测试文件进行调试：

```go
// repository/course_repository_test.go
package repository

import (
    "testing"
    "edu-course/model"
)

func TestGetByID(t *testing.T) {
    // 初始化数据库连接
    // 执行测试
    course, err := NewCourseRepository().GetByID(1)
    if err != nil {
        t.Logf("Error: %v", err)
    } else {
        t.Logf("Course: %+v", course)
    }
}
```

运行测试：
```bash
go test -v ./repository -run TestGetByID
```

## 快速调试检查清单

- [ ] 服务是否正常启动？
- [ ] 数据库连接是否正常？
- [ ] Redis 连接是否正常？
- [ ] 日志中有无错误信息？
- [ ] 数据库中是否有数据？
- [ ] 使用的ID是否正确？
- [ ] 课程是否被软删除？
- [ ] 缓存是否正常工作？
