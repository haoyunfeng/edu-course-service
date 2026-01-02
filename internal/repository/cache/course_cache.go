package cache

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/haoyunfeng/edu-course-service/internal/model"
)

// CourseCache 课程缓存辅助结构
type CourseCache struct{}

// NewCourseCache 创建课程缓存实例
func NewCourseCache() *CourseCache {
	return &CourseCache{}
}

// GetByID 根据ID获取缓存
func (c *CourseCache) GetByID(id int64) (*model.Course, error) {
	key := fmt.Sprintf("course:id:%d", id)
	data, err := Get(key)
	if err != nil {
		return nil, err
	}

	var course model.Course
	if err := json.Unmarshal([]byte(data), &course); err != nil {
		return nil, err
	}
	return &course, nil
}

// SetByID 设置ID缓存
func (c *CourseCache) SetByID(id int64, course *model.Course) error {
	key := fmt.Sprintf("course:id:%d", id)
	data, err := json.Marshal(course)
	if err != nil {
		return err
	}
	return Set(key, string(data), time.Hour)
}

// GetList 获取列表缓存
func (c *CourseCache) GetList() ([]*model.Course, error) {
	key := "course:list"
	data, err := Get(key)
	if err != nil {
		return nil, err
	}

	var courses []*model.Course
	if err := json.Unmarshal([]byte(data), &courses); err != nil {
		return nil, err
	}
	return courses, nil
}

// SetList 设置列表缓存
func (c *CourseCache) SetList(courses []*model.Course) error {
	key := "course:list"
	data, err := json.Marshal(courses)
	if err != nil {
		return err
	}
	return Set(key, string(data), 30*time.Minute)
}

// ClearByID 清除ID缓存
func (c *CourseCache) ClearByID(id int64) {
	key := fmt.Sprintf("course:id:%d", id)
	_ = Delete(key)
}

// ClearListCache 清除列表缓存
func (c *CourseCache) ClearListCache() {
	_ = Delete("course:list")
}
