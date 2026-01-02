package grpc

import (
	coursepb "github.com/haoyunfeng/edu-course-api/pkg/course"

	"google.golang.org/grpc"
)

// courseServiceAdapter 课程服务适配器
// 实现 ServiceRegistrar 接口，用于自动注册
type courseServiceAdapter struct{}

var courseServiceAdapterInstance = &courseServiceAdapter{}

// Register 实现 ServiceRegistrar 接口
func (a *courseServiceAdapter) Register(server *grpc.Server) error {
	courseHandler := NewCourseHandler()
	coursepb.RegisterCourseServiceServer(server, courseHandler)
	return nil
}

// Name 返回服务名称
func (a *courseServiceAdapter) Name() string {
	return "CourseService"
}

func init() {
	// 自动注册课程服务到全局注册表
	RegisterService(courseServiceAdapterInstance)
}
