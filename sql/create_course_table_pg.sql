-- 创建课程表（PostgreSQL 版本，无 COMMENT 语法）
-- 注意：需要先创建 course_types 表
CREATE TABLE IF NOT EXISTS courses (
    id BIGSERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    content TEXT,
    description TEXT,
    price DECIMAL(10, 2) NOT NULL DEFAULT 0.00,
    type_id INTEGER NOT NULL,
    type_code VARCHAR(50) NOT NULL, -- 冗余字段，方便查询
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_by VARCHAR(100),
    updated_by VARCHAR(100),
    status SMALLINT DEFAULT 1,
    deleted_at TIMESTAMP NULL,
    CONSTRAINT fk_courses_type FOREIGN KEY (type_id) REFERENCES course_types(id)
);

-- 创建索引
CREATE INDEX IF NOT EXISTS idx_courses_type_id ON courses(type_id);
CREATE INDEX IF NOT EXISTS idx_courses_type_code ON courses(type_code);
CREATE INDEX IF NOT EXISTS idx_courses_status ON courses(status);
CREATE INDEX IF NOT EXISTS idx_courses_created_at ON courses(created_at);
CREATE INDEX IF NOT EXISTS idx_courses_deleted_at ON courses(deleted_at);

-- 创建更新时间自动更新触发器函数
CREATE OR REPLACE FUNCTION update_courses_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- 创建触发器
DROP TRIGGER IF EXISTS trigger_update_courses_updated_at ON courses;
CREATE TRIGGER trigger_update_courses_updated_at
    BEFORE UPDATE ON courses
    FOR EACH ROW
    EXECUTE FUNCTION update_courses_updated_at();

-- 添加表注释（PostgreSQL 使用 COMMENT ON）
COMMENT ON TABLE courses IS '课程表';
COMMENT ON COLUMN courses.id IS '课程ID';
COMMENT ON COLUMN courses.title IS '课程标题';
COMMENT ON COLUMN courses.content IS '课程内容';
COMMENT ON COLUMN courses.description IS '课程简介';
COMMENT ON COLUMN courses.price IS '课程价格';
COMMENT ON COLUMN courses.type_id IS '课程类型ID（外键关联course_types表）';
COMMENT ON COLUMN courses.type_code IS '课程类型代码（冗余字段，方便查询）';
COMMENT ON COLUMN courses.created_at IS '创建时间';
COMMENT ON COLUMN courses.updated_at IS '修改时间';
COMMENT ON COLUMN courses.created_by IS '创建人';
COMMENT ON COLUMN courses.updated_by IS '修改人';
COMMENT ON COLUMN courses.status IS '状态：1-启用，0-禁用';
COMMENT ON COLUMN courses.deleted_at IS '删除时间（软删除）';

