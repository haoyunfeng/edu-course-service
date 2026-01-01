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

# 生成proto代码
proto:
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		--micro_out=. --micro_opt=paths=source_relative \
		proto/course.proto

# 构建
build:
	go build -o bin/edu-course main.go

# 运行
run:
	go run main.go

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
