#!/bin/bash

echo "Setting up edu-course microservice project..."
echo ""

# 检查protoc是否安装
if ! command -v protoc &> /dev/null; then
    echo "Error: protoc is not installed"
    echo "Please install Protocol Buffer compiler:"
    echo "  macOS: brew install protobuf"
    echo "  Linux: sudo apt-get install protobuf-compiler"
    exit 1
fi

# 安装Go依赖
echo "Installing Go dependencies..."
go mod download

# 安装protoc插件
echo "Installing protoc plugins..."
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
go install go-micro.dev/v4/cmd/protoc-gen-micro@latest

# 生成proto代码
echo "Generating proto files..."
if [ -f "scripts/gen-proto.sh" ]; then
    bash scripts/gen-proto.sh
else
    protoc --go_out=. --go_opt=paths=source_relative \
        --go-grpc_out=. --go-grpc_opt=paths=source_relative \
        --micro_out=. --micro_opt=paths=source_relative \
        proto/course.proto
fi

# 整理依赖
echo "Tidying dependencies..."
go mod tidy

echo ""
echo "Setup completed successfully!"
echo ""
echo "Next steps:"
echo "1. Copy config.yml.example to config.yml and configure if needed"
echo "2. Run 'make docker-up' to start Consul, PostgreSQL, and Redis"
echo "3. Run 'make run' to start the service"
