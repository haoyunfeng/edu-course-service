# 目录结构迁移指南

本文档提供从当前项目结构迁移到工业标准目录结构的步骤和建议。

## 当前结构 vs 标准结构对比

### 当前结构

```
edu-course/
├── main.go
├── handler/
├── service/
├── repository/
├── model/
├── config/
├── cache/
└── proto/
```

### 标准结构

```
edu-course/
├── cmd/
│   └── server/
│       └── main.go
├── internal/
│   ├── api/
│   │   ├── http/
│   │   └── grpc/
│   ├── service/
│   ├── repository/
│   ├── model/
│   ├── config/
│   └── pkg/
├── api/
│   └── proto/
└── configs/
```

## 迁移步骤

### 阶段 1: 创建新目录结构（不破坏现有代码）

1. **创建新目录**
```bash
mkdir -p cmd/server
mkdir -p internal/api/http
mkdir -p internal/api/grpc
mkdir -p internal/service
mkdir -p internal/repository
mkdir -p internal/model
mkdir -p internal/config
mkdir -p internal/pkg
mkdir -p api/proto
mkdir -p configs
```

2. **移动 main.go**
```bash
mv main.go cmd/server/main.go
```

3. **移动 proto 文件**
```bash
mv proto/* api/proto/
```

4. **移动配置文件**
```bash
mv config.yml configs/config.yaml.example
mv config.yml.example configs/config.yaml.example
```

### 阶段 2: 重构代码（逐步迁移）

#### 步骤 1: 移动 handler 到 internal/api

```bash
# HTTP handlers
mv handler/*.go internal/api/http/

# gRPC handlers (如果有)
# 需要检查 handler 中的 gRPC 相关代码
```

**修改导入路径**:
```go
// 旧
import "edu-course/handler"

// 新
import "edu-course/internal/api/http"
```

#### 步骤 2: 移动 service 到 internal/service

```bash
mv service/*.go internal/service/
```

**修改导入路径**:
```go
// 旧
import "edu-course/service"

// 新
import "edu-course/internal/service"
```

#### 步骤 3: 移动 repository 到 internal/repository

```bash
mv repository/*.go internal/repository/
```

**合并 cache 到 repository**:
```bash
mv cache/*.go internal/repository/cache/
```

#### 步骤 4: 移动 model 到 internal/model

```bash
mv model/*.go internal/model/
```

#### 步骤 5: 移动 config 到 internal/config

```bash
mv config/*.go internal/config/
```

### 阶段 3: 更新导入路径

使用 `gofmt` 和查找替换工具批量更新：

```bash
# 查找所有需要更新的文件
find . -name "*.go" -type f | xargs grep -l "edu-course/handler"
find . -name "*.go" -type f | xargs grep -l "edu-course/service"
find . -name "*.go" -type f | xargs grep -l "edu-course/repository"
find . -name "*.go" -type f | xargs grep -l "edu-course/model"
find . -name "*.go" -type f | xargs grep -l "edu-course/config"
find . -name "*.go" -type f | xargs grep -l "edu-course/cache"
find . -name "*.go" -type f | xargs grep -l "edu-course/proto"
```

### 阶段 4: 更新 go.mod

确保 `go.mod` 中的模块路径正确：

```go
module edu-course

go 1.24.0
```

### 阶段 5: 测试和验证

```bash
# 运行测试
go test ./...

# 构建项目
go build ./cmd/server

# 检查导入
go mod tidy
```

## 渐进式迁移策略

如果项目正在运行，可以采用渐进式迁移：

### 方案 A: 并行运行（推荐）

1. 保持旧结构不变
2. 在新目录中创建新代码
3. 逐步迁移功能模块
4. 迁移完成后删除旧目录

### 方案 B: 一次性迁移

1. 创建新分支
2. 执行完整迁移
3. 充分测试
4. 合并到主分支

## 迁移检查清单

- [ ] 创建新目录结构
- [ ] 移动 main.go 到 cmd/server/
- [ ] 移动 proto 文件到 api/proto/
- [ ] 移动配置文件到 configs/
- [ ] 移动 handler 到 internal/api/http/
- [ ] 移动 service 到 internal/service/
- [ ] 移动 repository 到 internal/repository/
- [ ] 合并 cache 到 internal/repository/cache/
- [ ] 移动 model 到 internal/model/
- [ ] 移动 config 到 internal/config/
- [ ] 更新所有导入路径
- [ ] 运行 go mod tidy
- [ ] 运行所有测试
- [ ] 构建项目验证
- [ ] 更新文档

## 常见问题

### Q: 迁移会影响现有功能吗？

A: 如果正确更新了所有导入路径，功能不会受影响。建议先在测试环境验证。

### Q: 需要更新 CI/CD 配置吗？

A: 如果构建路径改变（main.go 位置），需要更新构建脚本。

### Q: 如何确保不遗漏导入路径？

A: 使用 `go build ./...` 和 `go test ./...` 检查，编译器会报告所有导入错误。

### Q: 迁移后如何保持代码一致性？

A: 
1. 使用代码审查确保新代码遵循规范
2. 使用 linter（如 golangci-lint）检查
3. 定期重构旧代码

## 自动化迁移脚本示例

```bash
#!/bin/bash
# migrate.sh - 自动化迁移脚本（谨慎使用，建议先备份）

set -e

echo "开始迁移..."

# 创建目录
mkdir -p cmd/server
mkdir -p internal/{api/{http,grpc},service,repository,model,config,pkg}
mkdir -p api/proto
mkdir -p configs

# 移动文件
[ -f main.go ] && mv main.go cmd/server/main.go
[ -d proto ] && mv proto/* api/proto/ && rmdir proto
[ -f config.yml ] && mv config.yml configs/config.yaml.example

# 移动代码目录（需要手动检查）
# mv handler/* internal/api/http/ 2>/dev/null || true
# mv service/* internal/service/ 2>/dev/null || true
# ...

echo "迁移完成！请检查并更新导入路径。"
```

## 注意事项

1. **备份代码**: 迁移前创建备份或新分支
2. **逐步迁移**: 不要一次性移动所有文件
3. **测试验证**: 每步迁移后都要测试
4. **更新文档**: 更新 README 和 API 文档
5. **团队沟通**: 确保团队成员了解变更
