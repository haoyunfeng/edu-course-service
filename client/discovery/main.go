package main

import (
	"context"
	"fmt"
	"log"

	coursepb "github.com/haoyunfeng/edu-course-api/pkg/course"

	grpcClient "github.com/go-micro/plugins/v4/client/grpc"
	consulReg "github.com/go-micro/plugins/v4/registry/consul"
	"go-micro.dev/v4"
	"go-micro.dev/v4/registry"
)

func main() {
	// Consul 地址（与服务端配置一致）
	consulAddress := "47.113.220.106:8500"

	// 创建 Consul 注册中心
	consulRegistry := consulReg.NewRegistry(
		registry.Addrs(consulAddress),
	)

	// 创建微服务客户端（使用 gRPC 客户端和 Consul 服务发现）
	service := micro.NewService(
		micro.Client(grpcClient.NewClient()),
		micro.Registry(consulRegistry),
	)

	// 初始化服务
	service.Init()

	// 服务名称（必须与服务端注册的名称一致）
	serviceName := "edu-course"

	fmt.Printf("正在从 Consul (%s) 发现服务: %s\n", consulAddress, serviceName)

	// 获取 go-micro 客户端
	microClient := service.Client()

	// 测试：获取所有课程
	fmt.Println("\n=== 使用 go-micro 方式调用 GetAllCourses ===")

	req := &coursepb.GetAllCoursesRequest{}
	rsp := &coursepb.GetAllCoursesResponse{}

	// 使用 go-micro 的 Call 方法调用服务
	// 方法名格式：/package.Service/Method（使用 gRPC 完整方法名）
	err := microClient.Call(
		context.Background(),
		microClient.NewRequest(serviceName, "/course.CourseService/GetAllCourses", req),
		rsp,
	)

	if err != nil {
		log.Fatalf("GetAllCourses 失败: %v", err)
	}

	if rsp.Error != "" {
		log.Printf("业务错误: %s", rsp.Error)
	} else {
		fmt.Printf("成功获取 %d 门课程:\n", len(rsp.Courses))
		for _, course := range rsp.Courses {
			fmt.Printf("  - ID: %d, 标题: %s, 价格: %.2f\n", course.Id, course.Title, course.Price)
		}
	}

	// 测试：获取单个课程（如果有数据）
	if len(rsp.Courses) > 0 {
		courseID := rsp.Courses[0].Id
		fmt.Printf("\n=== 使用 go-micro 方式调用 GetCourse (ID: %d) ===\n", courseID)

		getReq := &coursepb.GetCourseRequest{Id: courseID}
		getRsp := &coursepb.GetCourseResponse{}

		err := microClient.Call(
			context.Background(),
			microClient.NewRequest(serviceName, "/course.CourseService/GetCourse", getReq),
			getRsp,
		)

		if err != nil {
			log.Printf("GetCourse 失败: %v", err)
		} else if getRsp.Error != "" {
			log.Printf("业务错误: %s", getRsp.Error)
		} else {
			fmt.Printf("课程信息: ID=%d, 标题=%s, 价格=%.2f\n",
				getRsp.Course.Id, getRsp.Course.Title, getRsp.Course.Price)
		}
	}

	fmt.Println("\n=== go-micro 方式调用完成 ===")
}
