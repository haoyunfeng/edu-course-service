# GetAllCourses 返回空数据排查指南

## 快速排查步骤

### 1. 运行数据库检查脚本

```bash
./scripts/check-db.sh
```

这个脚本会：
- 检查表是否存在
- 查看所有课程（包括已删除）
- 查看未删除的课程
- 显示统计信息
- 检查表结构

### 2. 手动检查数据库

```bash
# 连接数据库
psql -h 47.113.220.106 -U jidi -d jidi

# 查看所有课程
SELECT id, title, deleted_at FROM courses;

# 查看未删除的课程（这是查询条件）
SELECT id, title, deleted_at FROM courses WHERE deleted_at IS NULL;

# 如果上面的查询返回空，但第一条有数据，说明所有课程都被软删除了
```

### 3. 查看服务日志

启动服务并查看详细日志：

```bash
go run main.go
```

然后在另一个终端调用：
```bash
grpcurl -plaintext localhost:8081 course.CourseService/GetAllCourses
```

查看服务日志输出，应该会看到：
```
[DEBUG] Repository.GetAll: Executing query
[DEBUG] Repository.GetAll: Found X courses
```

### 4. 可能的原因

#### 原因1: 所有课程都被软删除（deleted_at 不为 NULL）

**检查：**
```sql
SELECT id, title, deleted_at FROM courses;
```

如果所有记录的 `deleted_at` 都不为 NULL，查询会返回空。

**解决：** 恢复数据或创建新课程：
```sql
-- 恢复所有课程
UPDATE courses SET deleted_at = NULL WHERE deleted_at IS NOT NULL;

-- 或创建新课程
INSERT INTO courses (title, content, description, price, type_id, type_code, created_by, updated_by, status)
VALUES ('测试课程', '内容', '描述', 99.00, 1, 'VIDEO', 'admin', 'admin', 1);
```

#### 原因2: 表结构不匹配

检查表的列是否与代码中的 SELECT 语句匹配：

```sql
SELECT column_name, data_type 
FROM information_schema.columns 
WHERE table_name = 'courses' 
ORDER BY ordinal_position;
```

代码中查询的字段：
- id, title, content, description, price
- type_id, type_code
- created_by, updated_by, status
- created_at, updated_at, deleted_at

如果表结构不同，需要迁移或修改代码。

#### 原因3: 连接到了错误的数据库

检查 `config.yml` 中的数据库配置：
```yaml
postgresql:
  host: 47.113.220.106
  database: jidi  # 确认这是正确的数据库名
```

#### 原因4: 缓存中有空列表

清除 Redis 缓存：
```bash
redis-cli -h 47.113.220.106 -p 6379 -a redis_N2MbB5
DEL course:list
KEYS course:*
```

### 5. 临时禁用软删除过滤（仅用于调试）

如果需要查看所有课程（包括已删除），可以临时修改代码：

```go
// repository/course_repository.go
func (r *courseRepository) GetAll() ([]*model.Course, error) {
	query := `
		SELECT id, title, content, description, price, type_id, type_code, created_by, updated_by, status, created_at, updated_at, deleted_at
		FROM courses
		-- WHERE deleted_at IS NULL  -- 临时注释掉
		ORDER BY created_at DESC
	`
	// ... 其余代码
}
```

**注意：** 这只是用于调试，不要提交这个修改。

### 6. 添加测试数据

如果数据库确实没有未删除的课程，可以创建测试数据：

```sql
-- 确保有课程类型数据
INSERT INTO course_types (code, name, description, status) VALUES
    ('VIDEO', '视频课程', '视频形式的教学课程', 1),
    ('LIVE', '直播课程', '实时直播的教学课程', 1),
    ('TEXT', '图文课程', '图文形式的教学课程', 1)
ON CONFLICT (code) DO NOTHING;

-- 创建测试课程
INSERT INTO courses (title, content, description, price, type_id, type_code, created_by, updated_by, status)
VALUES 
    ('测试课程1', '这是课程内容1', '课程描述1', 99.00, 1, 'VIDEO', 'admin', 'admin', 1),
    ('测试课程2', '这是课程内容2', '课程描述2', 199.00, 1, 'VIDEO', 'admin', 'admin', 1);
```

### 7. 检查错误信息

查看 grpcurl 的详细输出：

```bash
grpcurl -v -plaintext localhost:8081 course.CourseService/GetAllCourses
```

如果响应中有 `error` 字段，查看错误信息。

## 调试日志说明

代码中已添加了详细的调试日志：

- `[DEBUG] Repository.GetAll: Executing query` - 开始执行查询
- `[DEBUG] Repository.GetAll: Scanned course id=X` - 扫描到每条记录
- `[DEBUG] Repository.GetAll: Found X courses` - 找到的总数
- `[ERROR] Repository.GetAll: Query failed` - 查询失败
- `[ERROR] Repository.GetAll: Scan failed` - 扫描失败

查看服务日志即可看到这些信息。
