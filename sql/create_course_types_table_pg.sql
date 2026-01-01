-- 创建课程类型表（PostgreSQL 版本）
CREATE TABLE IF NOT EXISTS course_types (
    id SERIAL PRIMARY KEY,
    code VARCHAR(50) NOT NULL UNIQUE,
    name VARCHAR(100) NOT NULL,
    description TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    status SMALLINT DEFAULT 1
);

-- 创建索引
CREATE INDEX IF NOT EXISTS idx_course_types_code ON course_types(code);
CREATE INDEX IF NOT EXISTS idx_course_types_status ON course_types(status);

-- 添加表注释
COMMENT ON TABLE course_types IS '课程类型表';
COMMENT ON COLUMN course_types.id IS '类型ID';
COMMENT ON COLUMN course_types.code IS '类型代码';
COMMENT ON COLUMN course_types.name IS '类型名称';
COMMENT ON COLUMN course_types.description IS '类型描述';
COMMENT ON COLUMN course_types.created_at IS '创建时间';
COMMENT ON COLUMN course_types.updated_at IS '修改时间';
COMMENT ON COLUMN course_types.status IS '状态：1-启用，0-禁用';

-- 插入默认类型数据
INSERT INTO course_types (code, name, description, status) VALUES
    ('VIDEO', '视频课程', '视频形式的教学课程', 1),
    ('LIVE', '直播课程', '实时直播的教学课程', 1),
    ('TEXT', '图文课程', '图文形式的教学课程', 1)
ON CONFLICT (code) DO NOTHING;
