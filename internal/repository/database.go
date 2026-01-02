package repository

import (
	"database/sql"
	"fmt"
	"log"

	"github.com/haoyunfeng/edu-course-service/internal/config"

	_ "github.com/lib/pq"
)

var DB *sql.DB

// InitDB 初始化数据库连接
func InitDB() error {
	cfg := config.AppConfig
	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.PostgreSQL.Host,
		cfg.PostgreSQL.Port,
		cfg.PostgreSQL.User,
		cfg.PostgreSQL.Password,
		cfg.PostgreSQL.Database,
		cfg.PostgreSQL.SSLMode,
	)

	var err error
	DB, err = sql.Open("postgres", dsn)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}

	if err = DB.Ping(); err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}

	// 设置连接池参数
	DB.SetMaxOpenConns(25)
	DB.SetMaxIdleConns(5)

	log.Println("PostgreSQL connected successfully")

	// 初始化表结构
	if err := initTables(); err != nil {
		return err
	}

	return nil
}

// initTables 初始化数据库表
func initTables() error {
	// 先创建 course_types 表
	courseTypesSQL := `
	CREATE TABLE IF NOT EXISTS course_types (
		id SERIAL PRIMARY KEY,
		code VARCHAR(50) NOT NULL UNIQUE,
		name VARCHAR(100) NOT NULL,
		description TEXT,
		created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
		status SMALLINT DEFAULT 1
	);

	CREATE INDEX IF NOT EXISTS idx_course_types_code ON course_types(code);
	CREATE INDEX IF NOT EXISTS idx_course_types_status ON course_types(status);

	INSERT INTO course_types (code, name, description, status) VALUES
		('VIDEO', '视频课程', '视频形式的教学课程', 1),
		('LIVE', '直播课程', '实时直播的教学课程', 1),
		('TEXT', '图文课程', '图文形式的教学课程', 1)
	ON CONFLICT (code) DO NOTHING;
	`

	if _, err := DB.Exec(courseTypesSQL); err != nil {
		return fmt.Errorf("failed to create course_types table: %w", err)
	}

	// 创建 courses 表（使用SQL文件中的完整结构）
	coursesSQL := `
	CREATE TABLE IF NOT EXISTS courses (
		id BIGSERIAL PRIMARY KEY,
		title VARCHAR(255) NOT NULL,
		content TEXT,
		description TEXT,
		price DECIMAL(10, 2) NOT NULL DEFAULT 0.00,
		type_id INTEGER NOT NULL,
		type_code VARCHAR(50) NOT NULL,
		created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
		created_by VARCHAR(100),
		updated_by VARCHAR(100),
		status SMALLINT DEFAULT 1,
		deleted_at TIMESTAMP NULL,
		CONSTRAINT fk_courses_type FOREIGN KEY (type_id) REFERENCES course_types(id)
	);

	CREATE INDEX IF NOT EXISTS idx_courses_type_id ON courses(type_id);
	CREATE INDEX IF NOT EXISTS idx_courses_type_code ON courses(type_code);
	CREATE INDEX IF NOT EXISTS idx_courses_status ON courses(status);
	CREATE INDEX IF NOT EXISTS idx_courses_created_at ON courses(created_at);
	CREATE INDEX IF NOT EXISTS idx_courses_deleted_at ON courses(deleted_at);
	`

	if _, err := DB.Exec(coursesSQL); err != nil {
		return fmt.Errorf("failed to create courses table: %w", err)
	}

	// 创建更新时间自动更新触发器函数
	triggerFuncSQL := `
	CREATE OR REPLACE FUNCTION update_courses_updated_at()
	RETURNS TRIGGER AS $$
	BEGIN
		NEW.updated_at = CURRENT_TIMESTAMP;
		RETURN NEW;
	END;
	$$ LANGUAGE plpgsql;
	`

	if _, err := DB.Exec(triggerFuncSQL); err != nil {
		return fmt.Errorf("failed to create trigger function: %w", err)
	}

	// 创建触发器
	triggerSQL := `
	DROP TRIGGER IF EXISTS trigger_update_courses_updated_at ON courses;
	CREATE TRIGGER trigger_update_courses_updated_at
		BEFORE UPDATE ON courses
		FOR EACH ROW
		EXECUTE FUNCTION update_courses_updated_at();
	`

	if _, err := DB.Exec(triggerSQL); err != nil {
		return fmt.Errorf("failed to create trigger: %w", err)
	}

	log.Println("Database tables initialized successfully")
	return nil
}

// CloseDB 关闭数据库连接
func CloseDB() error {
	if DB != nil {
		return DB.Close()
	}
	return nil
}
