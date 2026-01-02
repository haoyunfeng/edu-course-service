package service

import (
	"log"

	"github.com/haoyunfeng/edu-course-service/internal/repository/cache"
	"github.com/haoyunfeng/edu-course-service/internal/model"
	"github.com/haoyunfeng/edu-course-service/internal/repository"
)

// CourseService 课程服务接口
type CourseService interface {
	CreateCourse(course *model.Course) error
	GetCourseByID(id int64) (*model.Course, error)
	GetAllCourses() ([]*model.Course, error)
	UpdateCourse(course *model.Course) error
	DeleteCourse(id int64) error
}

type courseService struct {
	repo  repository.CourseRepository
	cache *cache.CourseCache
}

// NewCourseService 创建课程服务实例
func NewCourseService() CourseService {
	return &courseService{
		repo:  repository.NewCourseRepository(),
		cache: cache.NewCourseCache(),
	}
}

// CreateCourse 创建课程
func (s *courseService) CreateCourse(course *model.Course) error {
	if course.Status == 0 {
		course.Status = 1 // 默认上架
	}

	err := s.repo.Create(course)
	if err != nil {
		return err
	}

	// 清除列表缓存
	s.cache.ClearListCache()
	return nil
}

// GetCourseByID 根据ID获取课程（带缓存）
func (s *courseService) GetCourseByID(id int64) (*model.Course, error) {
	// 先尝试从缓存获取
	course, err := s.cache.GetByID(id)
	if err == nil && course != nil {
		return course, nil
	}

	// 从数据库获取
	course, err = s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	// 写入缓存
	_ = s.cache.SetByID(id, course)

	return course, nil
}

// GetAllCourses 获取所有课程（带缓存）
func (s *courseService) GetAllCourses() ([]*model.Course, error) {
	log.Printf("[DEBUG] Service.GetAllCourses: Called")

	// 先尝试从缓存获取
	courses, err := s.cache.GetList()
	if err == nil && courses != nil {
		log.Printf("[DEBUG] Service.GetAllCourses: Found %d courses in cache", len(courses))
		return courses, nil
	}
	log.Printf("[DEBUG] Service.GetAllCourses: Cache miss, querying database")

	// 从数据库获取
	courses, err = s.repo.GetAll()
	if err != nil {
		log.Printf("[ERROR] Service.GetAllCourses: Repository error: %v", err)
		return nil, err
	}

	log.Printf("[DEBUG] Service.GetAllCourses: Retrieved %d courses from database", len(courses))

	// 写入缓存
	_ = s.cache.SetList(courses)

	return courses, nil
}

// UpdateCourse 更新课程
func (s *courseService) UpdateCourse(course *model.Course) error {
	err := s.repo.Update(course)
	if err != nil {
		return err
	}

	// 清除相关缓存
	s.cache.ClearByID(course.ID)
	s.cache.ClearListCache()
	return nil
}

// DeleteCourse 删除课程
func (s *courseService) DeleteCourse(id int64) error {
	err := s.repo.Delete(id)
	if err != nil {
		return err
	}

	// 清除相关缓存
	s.cache.ClearByID(id)
	s.cache.ClearListCache()
	return nil
}
