package main

import (
	"context"
	"fmt"
	"log"
	"time"

	coursepb "github.com/haoyunfeng/edu-course-api/pkg/course"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	// 连接到 gRPC 服务器
	// 默认地址：localhost:8081（根据 config.yml 中的配置）
	conn, err := grpc.NewClient("localhost:8081", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	// 创建客户端
	client := coursepb.NewCourseServiceClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// 示例 1: 创建课程
	fmt.Println("=== 创建课程 ===")
	createResp, err := client.CreateCourse(ctx, &coursepb.CreateCourseRequest{
		Title:       "Go语言微服务实战222",
		Content:     "本课程将深入讲解如何使用Go语言构建微服务系统...",
		Description: "从零开始学习Go语言微服务开发",
		Price:       199.00,
		TypeId:      1, // 1: VIDEO
		TypeCode:    "VIDEO",
		CreatedBy:   "admin",
		UpdatedBy:   "admin",
		Status:      1, // 1: 启用
	})
	if err != nil {
		log.Fatalf("CreateCourse failed: %v", err)
	}
	if createResp.Error != "" {
		log.Printf("CreateCourse error: %s", createResp.Error)
	} else {
		fmt.Printf("课程创建成功! ID: %d, 标题: %s\n", createResp.Course.Id, createResp.Course.Title)
		courseID := createResp.Course.Id

		// 示例 2: 获取课程
		fmt.Println("\n=== 获取课程 ===")
		getResp, err := client.GetCourse(ctx, &coursepb.GetCourseRequest{
			Id: courseID,
		})
		if err != nil {
			log.Printf("GetCourse failed: %v", err)
		} else if getResp.Error != "" {
			log.Printf("GetCourse error: %s", getResp.Error)
		} else {
			fmt.Printf("课程信息: ID=%d, 标题=%s, 价格=%.2f, 状态=%d\n",
				getResp.Course.Id, getResp.Course.Title, getResp.Course.Price, getResp.Course.Status)
		}

		// 示例 3: 更新课程
		fmt.Println("\n=== 更新课程 ===")
		updateResp, err := client.UpdateCourse(ctx, &coursepb.UpdateCourseRequest{
			Id:          courseID,
			Title:       "Go语言微服务实战（更新版）",
			Content:     "更新后的课程内容...",
			Description: "更新后的课程描述",
			Price:       299.00,
			TypeId:      1,
			TypeCode:    "VIDEO",
			UpdatedBy:   "admin",
			Status:      1,
		})
		if err != nil {
			log.Printf("UpdateCourse failed: %v", err)
		} else if updateResp.Error != "" {
			log.Printf("UpdateCourse error: %s", updateResp.Error)
		} else {
			fmt.Printf("课程更新成功! 新价格: %.2f\n", updateResp.Course.Price)
		}
	}

	// 示例 4: 获取所有课程
	fmt.Println("\n=== 获取所有课程 ===")
	getAllResp, err := client.GetAllCourses(ctx, &coursepb.GetAllCoursesRequest{})
	if err != nil {
		log.Printf("GetAllCourses failed: %v", err)
	} else if getAllResp.Error != "" {
		log.Printf("GetAllCourses error: %s", getAllResp.Error)
	} else {
		fmt.Printf("共有 %d 门课程:\n", len(getAllResp.Courses))
		for _, course := range getAllResp.Courses {
			fmt.Printf("  - ID: %d, 标题: %s, 价格: %.2f, 类型: %s\n",
				course.Id, course.Title, course.Price, course.TypeCode)
		}
	}

	// 示例 5: 删除课程（软删除）
	fmt.Println("\n=== 删除课程 ===")
	if createResp.Error == "" && createResp.Course.Id > 0 {
		deleteResp, err := client.DeleteCourse(ctx, &coursepb.DeleteCourseRequest{
			Id: createResp.Course.Id,
		})
		if err != nil {
			log.Printf("DeleteCourse failed: %v", err)
		} else if deleteResp.Error != "" {
			log.Printf("DeleteCourse error: %s", deleteResp.Error)
		} else {
			fmt.Printf("课程删除成功! Success: %v\n", deleteResp.Success)
		}
	}

	fmt.Println("\n=== 示例完成 ===")
}
