# 故障排除指南

## "course not found" 错误

### 原因

当调用 `GetCourse` 或 `UpdateCourse` 时出现 "course not found" 错误，通常是因为：

1. **课程ID不存在** - 数据库中不存在该ID的课程
2. **课程已被软删除** - 课程已被删除（`deleted_at` 不为 NULL）
3. **ID输入错误** - 使用了错误的课程ID

### 解决方法

#### 1. 先查询所有课程，确认存在的ID

```bash
# 使用 grpcurl
grpcurl -plaintext localhost:8081 course.CourseService/GetAllCourses

# 或使用 Go 客户端
go run client/client_example.go
```

#### 2. 检查数据库中是否有该课程

```sql
-- 查看所有课程（包括已删除的）
SELECT id, title, deleted_at FROM courses ORDER BY id;

-- 查看未删除的课程
SELECT id, title FROM courses WHERE deleted_at IS NULL ORDER BY id;

-- 查看特定ID的课程（包括已删除的）
SELECT id, title, deleted_at FROM courses WHERE id = 1;
```

#### 3. 使用正确的ID重试

根据 GetAllCourses 返回的结果，使用存在的课程ID进行查询。

#### 4. 如果需要查询已删除的课程

当前的实现会过滤掉已软删除的课程。如果需要查询已删除的课程，需要修改 `repository/course_repository.go` 中的查询条件。

### 调试步骤

1. **确认服务已启动并连接数据库**
   ```bash
   # 检查服务日志
   # 确认数据库连接成功
   ```

2. **先创建课程，获取ID**
   ```bash
   grpcurl -plaintext -d '{
     "title": "测试课程",
     "content": "内容",
     "description": "描述",
     "price": 99.00,
     "type_id": 1,
     "type_code": "VIDEO",
     "created_by": "admin",
     "updated_by": "admin",
     "status": 1
   }' localhost:8081 course.CourseService/CreateCourse
   ```

3. **使用返回的ID查询课程**
   ```bash
   # 使用上一步返回的ID
   grpcurl -plaintext -d '{"id": 1}' localhost:8081 course.CourseService/GetCourse
   ```

### 常见问题

#### Q: 为什么创建后查询不到？

A: 检查以下几点：
- 确认创建操作返回了正确的ID
- 确认使用的是创建时返回的ID
- 检查数据库连接是否正常
- 查看服务日志是否有错误

#### Q: 课程明明存在，为什么查询不到？

A: 可能是课程已被软删除。检查 `deleted_at` 字段：
```sql
SELECT id, title, deleted_at FROM courses WHERE id = <your_id>;
```
如果 `deleted_at` 不为 NULL，说明课程已被删除。

#### Q: 如何恢复已删除的课程？

A: 需要直接操作数据库：
```sql
UPDATE courses SET deleted_at = NULL WHERE id = <your_id>;
```

### 日志查看

查看服务日志可以帮助定位问题：

```bash
# 如果使用 systemd 或类似服务管理器
journalctl -u edu-course -f

# 或者查看应用日志
# 服务启动时会输出日志
```

### 验证数据库连接

```bash
# 使用 psql 连接数据库（根据 config.yml 配置）
psql -h 47.113.220.106 -U jidi -d jidi

# 然后执行查询
SELECT COUNT(*) FROM courses;
SELECT id, title, deleted_at FROM courses LIMIT 10;
```
