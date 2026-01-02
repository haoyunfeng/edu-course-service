package handler

import (
	"log"
	"sync"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

// ServiceRegistrar 服务注册器接口
// 所有需要注册的服务handler都应实现此接口
type ServiceRegistrar interface {
	// Register 将服务注册到gRPC服务器
	Register(server *grpc.Server) error
	// Name 返回服务名称（用于日志）
	Name() string
}

// serviceRegistry 服务注册表（全局单例）
type serviceRegistry struct {
	mu       sync.RWMutex
	services []ServiceRegistrar
}

var registry = &serviceRegistry{
	services: make([]ServiceRegistrar, 0),
}

// RegisterService 注册一个服务到全局注册表
// 这个方法通常在handler的init函数中调用，实现自动注册
func RegisterService(service ServiceRegistrar) {
	registry.mu.Lock()
	defer registry.mu.Unlock()
	registry.services = append(registry.services, service)
	log.Printf("Service '%s' added to registry (auto-register)", service.Name())
}

// ServerOptions 服务器配置选项
type ServerOptions struct {
	// EnableReflection 是否启用 gRPC 反射服务（用于 grpcurl 等工具）
	EnableReflection bool
}

// DefaultServerOptions 返回默认服务器选项
func DefaultServerOptions() *ServerOptions {
	return &ServerOptions{
		EnableReflection: true, // 默认启用反射，方便调试
	}
}

// RegisterServices 自动注册所有已注册的服务到gRPC服务器
// 这个方法会遍历全局注册表中的所有服务，并自动注册它们
//
//	server: gRPC 服务器实例
//	opts: 服务器配置选项，如果为 nil 则使用默认选项
func RegisterServices(server *grpc.Server, opts *ServerOptions) error {
	if opts == nil {
		opts = DefaultServerOptions()
	}

	log.Println("Registering gRPC services...")

	// 从注册表中获取所有服务
	registry.mu.RLock()
	services := make([]ServiceRegistrar, len(registry.services))
	copy(services, registry.services)
	registry.mu.RUnlock()

	// 自动注册所有服务
	for _, service := range services {
		if err := service.Register(server); err != nil {
			return err
		}
		log.Printf("Service '%s' registered successfully", service.Name())
	}

	// 如果启用了反射，注册反射服务
	if opts.EnableReflection {
		reflection.Register(server)
		log.Println("gRPC reflection service enabled")
	}

	log.Printf("All gRPC services (%d) registered successfully", len(services))
	return nil
}

// RegisterServicesWithDefaults 使用默认选项自动注册所有服务
// 这是一个便捷函数，适用于大多数场景
func RegisterServicesWithDefaults(server *grpc.Server) error {
	return RegisterServices(server, DefaultServerOptions())
}
