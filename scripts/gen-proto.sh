#!/bin/bash

# 生成proto代码脚本

echo "Generating proto files..."

# 确保proto目录存在
mkdir -p api/proto

# 生成Go代码
protoc --go_out=. --go_opt=paths=source_relative \
    --go-grpc_out=. --go-grpc_opt=paths=source_relative \
    --micro_out=. --micro_opt=paths=source_relative \
    api/proto/course.proto

echo "Proto files generated successfully!"
