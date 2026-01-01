# Proto 文件共享给调用方指南

本文档说明如何将 proto 文件及其生成的 Go 代码提供给其他服务作为客户端使用。

## 目录

1. [共享方式概述](#共享方式概述)
2. [方式一：独立的 Go 模块（推荐）](#方式一独立的-go-模块推荐)
3. [方式二：Git Submodule](#方式二git-submodule)
4. [方式三：发布到私有仓库](#方式三发布到私有仓库)
5. [方式四：直接复制 proto 文件](#方式四直接复制-proto-文件)
6. [最佳实践](#最佳实践)

---

## 共享方式概述

在微服务架构中，服务提供方需要将 proto 定义分享给调用方，常见方式：

| 方式 | 优点 | 缺点 | 适用场景 |
|------|------|------|----------|
| 独立 Go 模块 | 版本管理清晰、易于维护 | 需要单独维护模块 | **推荐**：生产环境 |
| Git Submodule | 代码统一管理 | 更新需要手动操作 | 小团队、内部服务 |
| 私有仓库 | 统一管理、权限控制 | 需要搭建仓库服务 | 企业级项目 |
| 直接复制 | 简单快速 | 难以同步更新 | 开发测试阶段 |

---

## 方式一：独立的 Go 模块（推荐）

### 1. 创建独立的 proto 包项目

**项目结构：**
```
edu-course-proto/
├── proto/
│   ├── course.proto
│   ├── course.pb.go
│   └── course_grpc.pb.go
├── go.mod
├── README.md
└── .gitignore
```

### 2. 初始化 Go 模块

```bash
# 创建新目录
mkdir -p edu-course-proto
cd edu-course-proto

# 初始化 Go 模块
go mod init github.com/your-org/edu-course-proto

# 复制 proto 文件
cp -r ../edu-course/proto/* proto/

# 生成代码（如果还没有）
cd proto
protoc --go_out=. --go-grpc_out=. course.proto
```

### 3. go.mod 文件

```go
module github.com/your-org/edu-course-proto

go 1.24.0

require (
    google.golang.org/grpc v1.78.0
    google.golang.org/protobuf v1.36.10
)
```

### 4. 使用方式

**在调用方服务中引用：**

```go
// 调用方的 go.mod
module client-service

require (
    github.com/your-org/edu-course-proto v1.0.0
)
```

**调用方代码：**

```go
package main

import (
    "context"
    "edu-course-proto/proto"  // 使用共享的 proto 包
    
    "google.golang.org/grpc"
)

func main() {
    conn, _ := grpc.NewClient("localhost:8081", ...)
    client := proto.NewCourseServiceClient(conn)  // 直接使用
    
    resp, _ := client.GetAllCourses(ctx, &proto.GetAllCoursesRequest{})
}
```

### 5. 版本管理

```bash
# 打标签
git tag v1.0.0
git push origin v1.0.0

# 调用方使用指定版本
go get github.com/your-org/edu-course-proto@v1.0.0
```

---

## 方式二：Git Submodule

### 1. 在主项目中添加 submodule

```bash
# 在调用方项目中
git submodule add https://github.com/your-org/edu-course-proto.git proto-deps/edu-course-proto

# 初始化 submodule
git submodule update --init --recursive
```

### 2. 使用本地路径导入

**调用方的 go.mod：**

```go
module client-service

require (
    edu-course/proto-deps/edu-course-proto/proto v0.0.0
)

replace edu-course/proto-deps/edu-course-proto/proto => ./proto-deps/edu-course-proto/proto
```

**或者使用相对路径：**

```go
import "proto-deps/edu-course-proto/proto"
```

### 3. 更新 submodule

```bash
# 更新到最新版本
git submodule update --remote proto-deps/edu-course-proto

# 提交更新
git add proto-deps/edu-course-proto
git commit -m "Update proto submodule"
```

---

## 方式三：发布到私有仓库

### 1. 使用 Go 私有模块

**设置 GOPRIVATE：**

```bash
# 在调用方项目中
export GOPRIVATE=github.com/your-org/*

# 或配置 .gitconfig
git config --global url."git@github.com:your-org/".insteadOf "https://github.com/your-org/"
```

### 2. 使用私有 Go Proxy（可选）

```bash
# 设置 GOPROXY
export GOPROXY=https://goproxy.io,direct
export GOSUMDB=sum.golang.org
```

### 3. 引用方式

```go
// go.mod
module client-service

require (
    github.com/your-org/edu-course-proto v1.0.0
)
```

```go
import "github.com/your-org/edu-course-proto/proto"
```

---

## 方式四：直接复制 proto 文件

### 1. 复制 proto 文件

```bash
# 在调用方项目中
mkdir -p proto
cp -r ../edu-course/proto/*.proto proto/

# 生成代码
cd proto
protoc --go_out=. --go-grpc_out=. course.proto
```

### 2. 本地导入

```go
import "your-project/proto"
```

**缺点：**
- 需要手动同步更新
- 容易版本不一致
- 不适合生产环境

---

## 最佳实践

### 1. 推荐的项目结构

#### 方式 A：独立的 proto 仓库（推荐）

```
edu-course-proto/
├── proto/
│   ├── course/
│   │   ├── course.proto
│   │   ├── course.pb.go
│   │   └── course_grpc.pb.go
│   └── common/
│       └── common.proto
├── go.mod
├── Makefile
└── README.md
```

#### 方式 B：Monorepo 中的共享包

```
monorepo/
├── services/
│   ├── edu-course/       # 服务提供方
│   │   └── proto/
│   └── user-service/     # 调用方
│       └── ...
└── pkg/
    └── proto/            # 共享的 proto 包
        └── course/
```

### 2. 版本管理策略

#### Semantic Versioning

```bash
# v1.0.0 - 初始版本
# v1.1.0 - 新增方法（向后兼容）
# v2.0.0 - 破坏性变更
```

#### Proto 文件版本控制

```protobuf
// course.proto
syntax = "proto3";

package course.v1;  // 使用版本号

option go_package = "github.com/your-org/edu-course-proto/proto/course/v1";

service CourseService {
  rpc GetAllCourses(GetAllCoursesRequest) returns (GetAllCoursesResponse);
}
```

### 3. 自动化流程

#### Makefile 示例

```makefile
# proto 仓库的 Makefile
.PHONY: proto build tag release

proto:
	protoc --go_out=. --go-grpc_out=. proto/*.proto

build: proto
	go build ./...

tag:
	git tag v$(VERSION)
	git push origin v$(VERSION)

release: build tag
	echo "Released v$(VERSION)"
```

#### CI/CD 自动化

```yaml
# .github/workflows/release.yml
name: Release Proto

on:
  push:
    tags:
      - 'v*'

jobs:
  release:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v2
      - name: Generate Proto
        run: make proto
      - name: Build
        run: go build ./...
      - name: Push Tag
        run: git push origin ${{ github.ref }}
```

### 4. 文档规范

#### README.md 模板

```markdown
# edu-course-proto

课程服务的 Protocol Buffers 定义。

## 安装

```bash
go get github.com/your-org/edu-course-proto@latest
```

## 使用

```go
import "github.com/your-org/edu-course-proto/proto"

conn, _ := grpc.NewClient("localhost:8081", ...)
client := proto.NewCourseServiceClient(conn)
resp, _ := client.GetAllCourses(ctx, &proto.GetAllCoursesRequest{})
```

## 版本

- v1.0.0 - 初始版本
```

### 5. 更新流程

#### 提供方更新流程

1. **修改 proto 文件**
   ```bash
   # 在 edu-course-proto 项目中
   vim proto/course.proto
   ```

2. **重新生成代码**
   ```bash
   make proto
   ```

3. **测试**
   ```bash
   go test ./...
   ```

4. **提交并打标签**
   ```bash
   git add .
   git commit -m "Add new method"
   git tag v1.1.0
   git push origin main --tags
   ```

#### 调用方更新流程

1. **更新依赖**
   ```bash
   go get -u github.com/your-org/edu-course-proto@v1.1.0
   go mod tidy
   ```

2. **更新代码（如果需要）**
   ```go
   // 使用新的方法
   client.NewMethod(ctx, req)
   ```

3. **测试**
   ```bash
   go test ./...
   ```

---

## 实际示例

### 示例 1：创建独立的 proto 包

```bash
# 1. 创建新项目
mkdir edu-course-proto
cd edu-course-proto
go mod init github.com/your-org/edu-course-proto

# 2. 创建目录结构
mkdir -p proto/course
cp ../edu-course/proto/*.proto proto/course/

# 3. 生成代码
cd proto/course
protoc --go_out=. --go-grpc_out=. \
    --go_opt=paths=source_relative \
    --go-grpc_opt=paths=source_relative \
    course.proto

# 4. 修改 go_package（如果需要）
# 在 course.proto 中：
# option go_package = "github.com/your-org/edu-course-proto/proto/course";

# 5. 提交到 Git
git init
git add .
git commit -m "Initial commit"
git remote add origin https://github.com/your-org/edu-course-proto.git
git push -u origin main

# 6. 打标签
git tag v1.0.0
git push origin v1.0.0
```

### 示例 2：调用方使用

```bash
# 在调用方项目中
cd client-service

# 添加依赖
go get github.com/your-org/edu-course-proto@v1.0.0

# 使用
```

```go
package main

import (
    "context"
    "log"
    
    "github.com/your-org/edu-course-proto/proto/course"
    "google.golang.org/grpc"
    "google.golang.org/grpc/credentials/insecure"
)

func main() {
    conn, err := grpc.NewClient("localhost:8081", grpc.WithTransportCredentials(insecure.NewCredentials()))
    if err != nil {
        log.Fatal(err)
    }
    defer conn.Close()
    
    client := course.NewCourseServiceClient(conn)
    resp, err := client.GetAllCourses(context.Background(), &course.GetAllCoursesRequest{})
    if err != nil {
        log.Fatal(err)
    }
    
    log.Printf("Courses: %+v", resp.Courses)
}
```

---

## 注意事项

### 1. 向后兼容

- **添加新字段**：使用新的字段编号，旧字段不要删除
- **添加新方法**：可以添加，不影响现有调用
- **删除字段/方法**：需要升级主版本号（v2.0.0）

### 2. 导入路径

确保 `go_package` 选项设置正确：

```protobuf
option go_package = "github.com/your-org/edu-course-proto/proto";
```

### 3. 依赖管理

在 proto 包的 `go.mod` 中只包含必要的依赖：

```go
require (
    google.golang.org/grpc v1.78.0
    google.golang.org/protobuf v1.36.10
)
```

### 4. 代码生成

**建议在 CI/CD 中验证生成的代码是否最新：**

```bash
# 检查生成的代码是否与 proto 文件同步
make proto
git diff --exit-code
```

---

## 总结

**推荐方式：独立的 Go 模块**

✅ **优点：**
- 版本管理清晰
- 易于维护和更新
- 支持语义化版本
- 适合生产环境

📝 **步骤：**
1. 创建独立的 proto 仓库
2. 初始化 Go 模块
3. 生成并提交代码
4. 打标签发布版本
5. 调用方通过 `go get` 使用

这种方式最适合微服务架构，可以清晰地管理接口版本，方便多个服务引用和更新。
