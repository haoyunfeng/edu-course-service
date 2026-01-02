.PHONY: setup proto install build run docker-up docker-down clean

# 完整设置（推荐首次使用）
setup:
	@bash scripts/setup.sh

# 安装依赖
install:
	go mod download
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	go install go-micro.dev/v4/cmd/protoc-gen-micro@latest

# 生成proto代码（已迁移到 edu-course-api 项目）
# 如需生成 proto 代码，请到 ../edu-course-api 目录执行: make generate-protoc
proto:
	@echo "Proto 代码生成已迁移到 edu-course-api 项目"
	@echo "请执行: cd ../edu-course-api && make generate-protoc"

# 构建
build:
	go build -o bin/edu-course ./cmd/server

# 运行
run:
	go run ./cmd/server

# 启动docker服务
docker-up:
	docker-compose up -d

# 停止docker服务
docker-down:
	docker-compose down

# 运行客户端示例
client:
	go run client/client_example.go

# 运行服务发现客户端示例
client-discovery:
	go run client/discovery/main.go

# 调试服务器（使用 delve）
debug:
	@bash scripts/debug-server.sh

# 运行测试
test:
	go test -v ./...

# 清理
clean:
	rm -rf bin/
	go clean
