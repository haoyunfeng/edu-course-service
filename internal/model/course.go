package model

import "time"

// Course 课程模型
type Course struct {
	ID          int64      `json:"id" db:"id"`
	Title       string     `json:"title" db:"title"`
	Content     string     `json:"content" db:"content"`
	Description string     `json:"description" db:"description"`
	Price       float64    `json:"price" db:"price"`
	TypeID      int        `json:"type_id" db:"type_id"`
	TypeCode    string     `json:"type_code" db:"type_code"`
	CreatedBy   string     `json:"created_by" db:"created_by"`
	UpdatedBy   string     `json:"updated_by" db:"updated_by"`
	Status      int        `json:"status" db:"status"` // 1: 启用, 0: 禁用
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at" db:"updated_at"`
	DeletedAt   *time.Time `json:"deleted_at,omitempty" db:"deleted_at"` // 软删除
}
