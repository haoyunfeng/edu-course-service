# gRPC NewServer 方法详细解释

## 方法签名

```go
func NewServer(opt ...ServerOption) *Server
```

## 功能说明

`NewServer` 是 gRPC 库中创建服务器实例的核心函数。它创建一个新的 gRPC 服务器，此时服务器：
- **尚未注册任何服务**
- **尚未开始接受请求**

需要调用 `RegisterService` 注册服务，然后调用 `Serve` 开始监听请求。

## 代码详细注释

```go
// NewServer 创建一个 gRPC 服务器实例
// 参数:
//   opt ...ServerOption - 可选的服务器配置选项（可变参数）
// 返回:
//   *Server - 新创建的服务器实例
func NewServer(opt ...ServerOption) *Server {
	// 步骤1: 初始化服务器选项
	// 从默认配置开始
	opts := defaultServerOptions
	
	// 步骤2: 应用全局服务器选项
	// globalServerOptions 是全局级别的配置，会应用到所有服务器实例
	for _, o := range globalServerOptions {
		o.apply(&opts)  // 应用全局选项到 opts
	}
	
	// 步骤3: 应用传入的服务器选项
	// 传入的选项会覆盖全局选项和默认选项
	for _, o := range opt {
		o.apply(&opts)  // 应用用户指定的选项到 opts
	}
	
	// 步骤4: 创建服务器结构体实例
	s := &Server{
		// lis: 监听器映射表，用于跟踪所有活动的网络监听器
		// key: net.Listener, value: bool (是否激活)
		lis: make(map[net.Listener]bool),
		
		// opts: 服务器配置选项，包含所有已应用的配置
		opts: opts,
		
		// statsHandler: 统计处理器，用于收集服务器性能指标
		// 合并多个统计处理器（如果配置了多个）
		statsHandler: istats.NewCombinedHandler(opts.statsHandlers...),
		
		// conns: 连接映射表，用于管理所有客户端连接
		// 两层映射: [监听器地址][传输层连接] -> bool
		conns: make(map[string]map[transport.ServerTransport]bool),
		
		// services: 服务映射表，存储所有注册的 gRPC 服务
		// key: 服务名称, value: 服务信息
		services: make(map[string]*serviceInfo),
		
		// quit: 退出事件信号，用于通知服务器停止接受新连接
		quit: grpcsync.NewEvent(),
		
		// done: 完成事件信号，用于通知服务器已完全关闭
		done: grpcsync.NewEvent(),
		
		// channelz: 通道监控服务，用于提供服务器运行时信息
		// 可以通过 channelz API 查询连接状态、统计信息等
		channelz: channelz.RegisterServer(""),
	}
	
	// 步骤5: 链式组装一元 RPC 拦截器
	// 拦截器用于在 RPC 调用前后执行额外逻辑（如日志、认证、限流等）
	chainUnaryServerInterceptors(s)
	
	// 步骤6: 链式组装流式 RPC 拦截器
	// 用于流式 RPC 调用的拦截器
	chainStreamServerInterceptors(s)
	
	// 步骤7: 初始化条件变量
	// cv 用于服务器状态的同步控制（等待/通知机制）
	s.cv = sync.NewCond(&s.mu)
	
	// 步骤8: 如果启用了追踪功能，初始化事件日志
	if EnableTracing {
		// 获取调用者信息（文件名和行号）
		_, file, line, _ := runtime.Caller(1)
		// 创建追踪事件日志，用于调试和性能分析
		s.events = newTraceEventLog("grpc.Server", fmt.Sprintf("%s:%d", file, line))
	}
	
	// 步骤9: 如果配置了服务器工作协程，初始化工作池
	// 工作协程用于并发处理连接，减少 runtime.morestack 的开销
	if s.opts.numServerWorkers > 0 {
		s.initServerWorkers()  // 创建指定数量的工作协程
	}
	
	// 步骤10: 记录服务器创建日志（通过 channelz）
	channelz.Info(logger, s.channelz, "Server created")
	
	// 返回配置完成的服务器实例
	return s
}
```

## 关键数据结构说明

### Server 结构体的主要字段

1. **lis (map[net.Listener]bool)**
   - 存储所有网络监听器
   - 用于管理服务器的监听端点

2. **opts (serverOptions)**
   - 服务器配置选项
   - 包含：最大消息大小、连接超时、拦截器列表等

3. **statsHandler (stats.Handler)**
   - 统计处理器
   - 收集 RPC 调用的性能指标

4. **conns (map[string]map[transport.ServerTransport]bool)**
   - 客户端连接管理
   - 两层映射：监听器地址 -> 连接列表

5. **services (map[string]*serviceInfo)**
   - 已注册的服务列表
   - 通过 `RegisterService` 方法添加

6. **quit/done (grpcsync.Event)**
   - 服务器生命周期事件
   - quit: 停止接受新连接
   - done: 完全关闭

7. **channelz (channelz.Server)**
   - 运行时监控服务
   - 提供连接状态、统计信息查询接口

## 使用示例

```go
// 1. 创建服务器（使用默认配置）
server := grpc.NewServer()

// 2. 创建服务器（使用自定义配置）
server := grpc.NewServer(
	grpc.MaxRecvMsgSize(4 * 1024 * 1024),  // 最大接收消息 4MB
	grpc.MaxSendMsgSize(4 * 1024 * 1024),  // 最大发送消息 4MB
	grpc.ConnectionTimeout(30 * time.Second), // 连接超时 30秒
)

// 3. 注册服务
pb.RegisterCourseServiceServer(server, courseHandler)

// 4. 启动服务器
listener, _ := net.Listen("tcp", ":8080")
server.Serve(listener)
```

## 选项应用顺序

选项的优先级（从低到高）：
1. **defaultServerOptions** - 默认配置（最低优先级）
2. **globalServerOptions** - 全局配置
3. **传入的 opt 参数** - 用户配置（最高优先级，会覆盖前面的）

## 注意事项

1. **服务器创建后需要注册服务**
   - 调用 `RegisterService` 或使用生成的 `RegisterXXXServer` 函数

2. **需要调用 Serve 才会开始监听**
   - `NewServer` 只是创建实例，不会自动启动

3. **拦截器的执行顺序**
   - 按照注册顺序执行
   - 一元拦截器在 RPC 方法调用前后执行
   - 流式拦截器在流创建时执行

4. **服务器工作协程**
   - 可选功能，用于提高并发性能
   - 通过 `NumServerWorkers` 选项配置

## 相关方法

- `RegisterService` - 注册服务实现
- `Serve` - 开始监听并处理请求
- `Stop` - 优雅停止服务器
- `GracefulStop` - 等待所有 RPC 完成后停止
