# Proto 代码迁移说明

## ✅ 迁移完成

Proto 代码生成已从 `edu-course` 项目迁移到 `edu-course-api` 项目。

## 迁移内容

### 1. Proto 文件位置

**之前**:
```
edu-course/api/proto/course.proto
```

**现在**:
```
edu-course-api/proto/course.proto
```

### 2. 生成的代码位置

**之前**:
```
edu-course/api/proto/
├── course.pb.go
└── course_grpc.pb.go
```

**现在**:
```
edu-course-api/course/
├── course.pb.go
└── course_grpc.pb.go
```

### 3. 导入路径变更

**之前**:
```go
import "edu-course/api/proto"
```

**现在**:
```go
import coursepb "github.com/haoyunfeng/edu-course-api/course"
```

## 使用方法

### 生成 Proto 代码

在 `edu-course-api` 项目中执行：

```bash
cd /Users/haoyunfeng/project/jidi/edu-course-api
make generate-protoc
```

### 在代码中使用

```go
import coursepb "github.com/haoyunfeng/edu-course-api/course"

// 使用
client := coursepb.NewCourseServiceClient(conn)
req := &coursepb.CreateCourseRequest{...}
```

## 已更新的文件

### edu-course 项目

- ✅ `internal/api/grpc/course_handler.go` - 导入路径已更新
- ✅ `internal/api/grpc/course_service_adapter.go` - 导入路径已更新
- ✅ `client/discovery/main.go` - 导入路径已更新
- ✅ `client/client_example.go` - 导入路径已更新
- ✅ `go.mod` - 添加了 `edu-course-api` 依赖
- ✅ `api/proto/` - 目录已删除

### edu-course-api 项目

- ✅ `proto/course.proto` - Proto 定义文件
- ✅ `course/` - 生成的 Go 代码

## 依赖配置

在 `edu-course/go.mod` 中已配置：

```go
require (
    github.com/haoyunfeng/edu-course-api v1.0.1
)

replace github.com/haoyunfeng/edu-course-api => ../edu-course-api
```

## 注意事项

1. **Proto 代码生成**: 现在需要在 `edu-course-api` 项目中执行
2. **版本管理**: Proto 代码版本由 `edu-course-api` 项目管理
3. **依赖更新**: 更新 proto 定义后，需要：
   - 在 `edu-course-api` 中重新生成代码
   - 在 `edu-course-api` 中提交并打标签
   - 在 `edu-course` 中更新依赖版本

## 验证

### 检查导入路径

```bash
cd /Users/haoyunfeng/project/jidi/edu-course
grep -r "edu-course/api/proto" .  # 应该没有结果
grep -r "edu-course-api/course" .  # 应该找到引用
```

### 编译验证

```bash
cd /Users/haoyunfeng/project/jidi/edu-course
go build ./cmd/server
```

## 完成时间

2025-01-03

---

✅ **Proto 代码已成功迁移到 edu-course-api 项目！**
