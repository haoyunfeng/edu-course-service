package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"edu-course/cache"
	"edu-course/config"
	"edu-course/handler"
	"edu-course/proto"
	"edu-course/repository"

	consulReg "github.com/go-micro/plugins/v4/registry/consul"
	grpcServer "github.com/go-micro/plugins/v4/server/grpc"
	"go-micro.dev/v4"
	"go-micro.dev/v4/registry"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	// 初始化配置
	cfg := config.AppConfig

	// 初始化数据库
	if err := repository.InitDB(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer repository.CloseDB()

	// 初始化Redis
	if err := cache.InitRedis(); err != nil {
		log.Fatalf("Failed to initialize redis: %v", err)
	}
	defer cache.CloseRedis()

	// 创建Consul注册中心
	consulRegistry := consulReg.NewRegistry(
		registry.Addrs(cfg.Consul.Address),
	)

	// 创建gRPC服务器实例并注册handler
	grpcSrv := grpc.NewServer()
	courseHandler := handler.NewCourseHandler()
	proto.RegisterCourseServiceServer(grpcSrv, courseHandler)

	// 启用gRPC反射服务（用于grpcurl等工具）
	reflection.Register(grpcSrv)

	// 创建微服务
	srv := micro.NewService(
		micro.Server(grpcServer.NewServer(grpcServer.Server(grpcSrv))),
		micro.Name(cfg.Service.Name),
		micro.Version(cfg.Service.Version),
		micro.Address(fmt.Sprintf(":%d", cfg.Service.Port)),
		micro.Registry(consulRegistry),
	)

	// 初始化服务
	srv.Init()

	// 启动服务
	log.Printf("Service %s is starting on port %d...", cfg.Service.Name, cfg.Service.Port)
	log.Printf("Consul registry: %s", cfg.Consul.Address)

	// 优雅关闭
	go func() {
		if err := srv.Run(); err != nil {
			log.Fatalf("Service run error: %v", err)
		}
	}()

	// 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Service is shutting down...")

	// 停止服务
	if err := srv.Server().Stop(); err != nil {
		log.Printf("Error stopping server: %v", err)
	}

	log.Println("Service stopped")
}
