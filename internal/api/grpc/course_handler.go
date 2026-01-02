package grpc

import (
	"context"

	"github.com/haoyunfeng/edu-course-service/internal/model"
	coursepb "github.com/haoyunfeng/edu-course-api/pkg/course"
	"github.com/haoyunfeng/edu-course-service/internal/service"

	"go-micro.dev/v4/logger"
)

// CourseHandler 课程处理器
// 需要嵌入coursepb.UnimplementedCourseServiceServer以保持向前兼容
type CourseHandler struct {
	coursepb.UnimplementedCourseServiceServer
	courseService service.CourseService
}

// NewCourseHandler 创建课程处理器实例
func NewCourseHandler() *CourseHandler {
	return &CourseHandler{
		courseService: service.NewCourseService(),
	}
}

// CreateCourse 创建课程
func (h *CourseHandler) CreateCourse(ctx context.Context, req *coursepb.CreateCourseRequest) (*coursepb.CreateCourseResponse, error) {
	rsp := &coursepb.CreateCourseResponse{}
	course := &model.Course{
		Title:       req.Title,
		Content:     req.Content,
		Description: req.Description,
		Price:       req.Price,
		TypeID:      int(req.TypeId),
		TypeCode:    req.TypeCode,
		CreatedBy:   req.CreatedBy,
		UpdatedBy:   req.UpdatedBy,
		Status:      int(req.Status),
	}

	if err := h.courseService.CreateCourse(course); err != nil {
		logger.Error("Failed to create course:", err)
		rsp.Error = err.Error()
		return rsp, err
	}

	rsp.Course = modelToProto(course)
	return rsp, nil
}

// GetCourse 获取课程
func (h *CourseHandler) GetCourse(ctx context.Context, req *coursepb.GetCourseRequest) (*coursepb.GetCourseResponse, error) {
	rsp := &coursepb.GetCourseResponse{}
	course, err := h.courseService.GetCourseByID(req.Id)
	if err != nil {
		logger.Error("Failed to get course:", err)
		rsp.Error = err.Error()
		return rsp, err
	}

	rsp.Course = modelToProto(course)
	return rsp, nil
}

// GetAllCourses 获取所有课程
func (h *CourseHandler) GetAllCourses(ctx context.Context, req *coursepb.GetAllCoursesRequest) (*coursepb.GetAllCoursesResponse, error) {
	logger.Info("GetAllCourses called")
	rsp := &coursepb.GetAllCoursesResponse{}
	courses, err := h.courseService.GetAllCourses()
	if err != nil {
		logger.Errorf("Failed to get all courses: %v", err)
		rsp.Error = err.Error()
		return rsp, err
	}

	logger.Infof("GetAllCourses: Found %d courses", len(courses))
	rsp.Courses = make([]*coursepb.Course, len(courses))
	for i, course := range courses {
		rsp.Courses[i] = modelToProto(course)
	}

	return rsp, nil
}

// UpdateCourse 更新课程
func (h *CourseHandler) UpdateCourse(ctx context.Context, req *coursepb.UpdateCourseRequest) (*coursepb.UpdateCourseResponse, error) {
	rsp := &coursepb.UpdateCourseResponse{}
	course := &model.Course{
		ID:          req.Id,
		Title:       req.Title,
		Content:     req.Content,
		Description: req.Description,
		Price:       req.Price,
		TypeID:      int(req.TypeId),
		TypeCode:    req.TypeCode,
		UpdatedBy:   req.UpdatedBy,
		Status:      int(req.Status),
	}

	if err := h.courseService.UpdateCourse(course); err != nil {
		logger.Error("Failed to update course:", err)
		rsp.Error = err.Error()
		return rsp, err
	}

	rsp.Course = modelToProto(course)
	return rsp, nil
}

// DeleteCourse 删除课程
func (h *CourseHandler) DeleteCourse(ctx context.Context, req *coursepb.DeleteCourseRequest) (*coursepb.DeleteCourseResponse, error) {
	rsp := &coursepb.DeleteCourseResponse{}
	if err := h.courseService.DeleteCourse(req.Id); err != nil {
		logger.Error("Failed to delete course:", err)
		rsp.Error = err.Error()
		return rsp, err
	}

	rsp.Success = true
	return rsp, nil
}

// modelToProto 将model转换为proto
func modelToProto(course *model.Course) *coursepb.Course {
	result := &coursepb.Course{
		Id:          course.ID,
		Title:       course.Title,
		Content:     course.Content,
		Description: course.Description,
		Price:       course.Price,
		TypeId:      int32(course.TypeID),
		TypeCode:    course.TypeCode,
		CreatedBy:   course.CreatedBy,
		UpdatedBy:   course.UpdatedBy,
		Status:      int32(course.Status),
		CreatedAt:   course.CreatedAt.Unix(),
		UpdatedAt:   course.UpdatedAt.Unix(),
	}

	// 处理软删除时间
	if course.DeletedAt != nil {
		result.DeletedAt = course.DeletedAt.Unix()
	}

	return result
}
