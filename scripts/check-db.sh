#!/bin/bash

# 数据库检查脚本
# 用于排查 GetAllCourses 返回空的问题

echo "=== 数据库连接检查 ==="

# 从 config.yml 读取配置（简单解析）
DB_HOST=$(grep "host:" config.yml | awk '{print $2}')
DB_PORT=$(grep "port:" config.yml | head -2 | tail -1 | awk '{print $2}')
DB_USER=$(grep "user:" config.yml | awk '{print $2}')
DB_PASSWORD=$(grep "password:" config.yml | awk '{print $2}')
DB_NAME=$(grep "database:" config.yml | awk '{print $2}')

echo "Database: $DB_HOST:$DB_PORT/$DB_NAME"
echo "User: $DB_USER"
echo ""

echo "=== 检查 courses 表是否存在 ==="
PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -c "\d courses" 2>&1

echo ""
echo "=== 查询所有课程（包括已删除） ==="
PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -c "SELECT id, title, deleted_at FROM courses ORDER BY id;" 2>&1

echo ""
echo "=== 查询未删除的课程（deleted_at IS NULL） ==="
PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -c "SELECT id, title, deleted_at FROM courses WHERE deleted_at IS NULL ORDER BY id;" 2>&1

echo ""
echo "=== 统计信息 ==="
PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -c "SELECT COUNT(*) as total, COUNT(CASE WHEN deleted_at IS NULL THEN 1 END) as active FROM courses;" 2>&1

echo ""
echo "=== 检查表结构 ==="
PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -c "SELECT column_name, data_type, is_nullable FROM information_schema.columns WHERE table_name = 'courses' ORDER BY ordinal_position;" 2>&1
