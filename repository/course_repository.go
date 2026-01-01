package repository

import (
	"database/sql"
	"fmt"
	"log"

	"edu-course/model"
)

// CourseRepository 课程数据访问接口
type CourseRepository interface {
	Create(course *model.Course) error
	GetByID(id int64) (*model.Course, error)
	GetAll() ([]*model.Course, error)
	Update(course *model.Course) error
	Delete(id int64) error
}

type courseRepository struct {
	db *sql.DB
}

// NewCourseRepository 创建课程仓库实例
func NewCourseRepository() CourseRepository {
	return &courseRepository{db: DB}
}

// Create 创建课程
func (r *courseRepository) Create(course *model.Course) error {
	query := `
		INSERT INTO courses (title, content, description, price, type_id, type_code, created_by, updated_by, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
		RETURNING id, created_at, updated_at
	`
	err := r.db.QueryRow(query,
		course.Title,
		course.Content,
		course.Description,
		course.Price,
		course.TypeID,
		course.TypeCode,
		course.CreatedBy,
		course.UpdatedBy,
		course.Status,
	).Scan(&course.ID, &course.CreatedAt, &course.UpdatedAt)
	if err != nil {
		return fmt.Errorf("failed to create course: %w", err)
	}
	return nil
}

// GetByID 根据ID获取课程
func (r *courseRepository) GetByID(id int64) (*model.Course, error) {
	course := &model.Course{}
	query := `
		SELECT id, title, content, description, price, type_id, type_code, created_by, updated_by, status, created_at, updated_at, deleted_at
		FROM courses
		WHERE id = $1
	`
	err := r.db.QueryRow(query, id).Scan(
		&course.ID,
		&course.Title,
		&course.Content,
		&course.Description,
		&course.Price,
		&course.TypeID,
		&course.TypeCode,
		&course.CreatedBy,
		&course.UpdatedBy,
		&course.Status,
		&course.CreatedAt,
		&course.UpdatedAt,
		&course.DeletedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("course not found")
		}
		return nil, fmt.Errorf("failed to get course: %w", err)
	}
	return course, nil
}

// GetAll 获取所有课程
func (r *courseRepository) GetAll() ([]*model.Course, error) {
	query := `
		SELECT id, title, content, description, price, type_id, type_code, created_by, updated_by, status, created_at, updated_at, deleted_at
		FROM courses
		WHERE deleted_at IS NULL
		ORDER BY created_at DESC
	`
	log.Printf("[DEBUG] Repository.GetAll: Executing query")
	rows, err := r.db.Query(query)
	if err != nil {
		log.Printf("[ERROR] Repository.GetAll: Query failed: %v", err)
		return nil, fmt.Errorf("failed to get courses: %w", err)
	}
	defer rows.Close()

	var courses []*model.Course
	count := 0
	for rows.Next() {
		course := &model.Course{}
		err := rows.Scan(
			&course.ID,
			&course.Title,
			&course.Content,
			&course.Description,
			&course.Price,
			&course.TypeID,
			&course.TypeCode,
			&course.CreatedBy,
			&course.UpdatedBy,
			&course.Status,
			&course.CreatedAt,
			&course.UpdatedAt,
			&course.DeletedAt,
		)
		if err != nil {
			log.Printf("[ERROR] Repository.GetAll: Scan failed at row %d: %v", count, err)
			return nil, fmt.Errorf("failed to scan course: %w", err)
		}
		count++
		courses = append(courses, course)
		log.Printf("[DEBUG] Repository.GetAll: Scanned course id=%d, title=%s", course.ID, course.Title)
	}

	if err = rows.Err(); err != nil {
		log.Printf("[ERROR] Repository.GetAll: Rows iteration error: %v", err)
		return nil, fmt.Errorf("failed to iterate courses: %w", err)
	}

	log.Printf("[DEBUG] Repository.GetAll: Found %d courses", len(courses))
	return courses, nil
}

// Update 更新课程
func (r *courseRepository) Update(course *model.Course) error {
	query := `
		UPDATE courses
		SET title = $1, content = $2, description = $3, price = $4, type_id = $5, type_code = $6, updated_by = $7, status = $8
		WHERE id = $9
		RETURNING updated_at
	`
	err := r.db.QueryRow(query,
		course.Title,
		course.Content,
		course.Description,
		course.Price,
		course.TypeID,
		course.TypeCode,
		course.UpdatedBy,
		course.Status,
		course.ID,
	).Scan(&course.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("course not found")
		}
		return fmt.Errorf("failed to update course: %w", err)
	}
	return nil
}

// Delete 软删除课程
func (r *courseRepository) Delete(id int64) error {
	query := `UPDATE courses SET deleted_at = CURRENT_TIMESTAMP WHERE id = $1 AND deleted_at IS NULL`
	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete course: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("course not found")
	}

	return nil
}
