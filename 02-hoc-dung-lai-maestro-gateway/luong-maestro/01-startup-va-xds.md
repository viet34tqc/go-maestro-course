# 01 — Khi khởi động, Maestro tạo và nối những gì?

[Quay lại bản đồ](../LUONG-BEN-TRONG-MAESTRO.md)

Đối chiếu mã nguồn local ngày **23/11/2026**, checkout `420b7654`. Các đoạn “Code thật” được trích nguyên văn; phần import hoặc helper có thể nằm ngoài đoạn trích. Ví dụ đầu vào dùng để lần theo code, không phải kết quả gọi môi trường thật.

## 1. Ví dụ sẽ lần theo

Bạn khởi động module Tech Toolbox. Để xử lý được request, chương trình cần đọc cấu hình, tạo AO client, đưa adapter vào tenant router, gắn handler vào gRPC server và cung cấp địa chỉ/API cho Control. Sau đó các request dùng lại những object này.

Có ba việc cùng mang tên “đăng ký” nhưng tác động khác nhau:

| Lời gọi | Ghi thông tin ở đâu? | Request sau này dùng kết quả thế nào? |
| --- | --- | --- |
| `routers.Register(adapter)` | Map provider trong bộ nhớ module | Handler chọn được object AO cho tenant. |
| `handlers.Register(...)` | Bảng service/method trong gRPC server của module | gRPC runtime biết method Go nào cần gọi. |
| `xdsregistration.RegisterWithRetry(...)` | Gửi qua gRPC tới chương trình Control | Control tạo cấu hình để Envoy chuyển request vào module. |

Hai lời gọi đầu làm việc với object trong cùng chương trình. Lời gọi thứ ba đi qua mạng đến một chương trình khác.

## 2. Từ `main` đến cổng gRPC đang phục vụ

```text
main → sys.Run(serviceName, run)
  → run(ctx)
      → config.Load
      → configDynamicRouters
          → tenant.LoadRegistry → tenant.NewRouter
          → ao.NewAOClient → adapterAO.NewAOAdapter → routers.Register
      → tạo listener → backendauth.ServerOptions → grpc.NewServer
      → handlers.Register → health lifecycle
      → startXDSRegistration
      → runtimehealth.Serve
```

| Bước | Dữ liệu/object được tạo | Ai dùng tiếp? |
| --- | --- | --- |
| `config.Load` | Địa chỉ nghe, đường dẫn tenant config, cấu hình xDS/health | Các bước khởi động phía sau. |
| `tenant.LoadRegistry` | Tenant nào dùng provider nào | `tenant.Router` khi handler cần chọn provider. |
| `NewAOClient` | Client biết cấu hình gọi AO | AO adapter. |
| `routers.Register` | Map provider ID → adapter đã tạo | Handler thông qua `ResolveAsFromRouter`. |
| `handlers.Register` | Object Handler giữ tracer và router | Generated gRPC dispatcher. |
| `runtimehealth.Serve` | Chạy server theo lifecycle process | Nhận RPC và xử lý shutdown. |

Code thật — [run](/home/viet/apps/maestro-api-gateway/modules/core/techtoolbox/cmd/server/main.go:34):

```go
func run(ctx context.Context) error {
	var debug bool
	flag.BoolVar(&debug, "debug", false, "enable debug logging")
	flag.Parse()

	cfg, err := config.Load(ctx)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	routers, err := configDynamicRouters(ctx, cfg)
	if err != nil {
		return fmt.Errorf("load config dynamic routers: %w", err)
	}

	tracer := otel.Tracer(serviceName)
	go sys.StartMetricsServer(ctx, cfg.MetricsAddr)

	var lc net.ListenConfig
	lis, err := lc.Listen(ctx, "tcp", cfg.GRPCAddr) // #nosec G102
	if err != nil {
		return fmt.Errorf("failed to listen: %w", err)
	}

	authOptions, err := backendauth.ServerOptions(serviceName)
	if err != nil {
		return err
	}
	grpcSrv := grpc.NewServer(append(authOptions,
		grpc.ChainUnaryInterceptor(
			netutil.UnaryMetricsInterceptor(serviceName),
			netutil.UnaryTracingInterceptor(tracer),
		),
	)...)
	healthManager := runtimehealth.New(cfg.Health)
	healthManager.Register(grpcSrv)

	handlers.Register(tracer, grpcSrv, routers)
	healthManager.MarkStarted(ctx)
	go healthManager.Run(ctx)

	startXDSRegistration(ctx, cfg)
	slog.Info("gRPC server listening", "service", serviceName, "address", cfg.GRPCAddr)
	if err := runtimehealth.Serve(ctx, grpcSrv, lis, healthManager); err != nil {
		return err
	}
	slog.Info("gRPC server stopped")
	return nil
}
```

Code thật — [configDynamicRouters](/home/viet/apps/maestro-api-gateway/modules/core/techtoolbox/cmd/server/main.go:83):

```go
func configDynamicRouters(ctx context.Context, cfg config.Config) (*tenant.Router, error) {
	registry, err := tenant.LoadRegistry(cfg.TenantConfigPath)
	if err != nil {
		return nil, fmt.Errorf("load tenant registry: %w", err)
	}

	routers, err := tenant.NewRouter(registry)
	if err != nil {
		return nil, fmt.Errorf("create dynamic routers: %w", err)
	}

	aoClient, err := ao.NewAOClient(ctx)
	if err != nil {
		return nil, fmt.Errorf("create new ao client: %w", err)
	}
	if err := routers.Register(adapterAO.NewAOAdapter(pkgconfig.ProviderAO, aoClient)); err != nil {
		return nil, fmt.Errorf("register ao router: %w", err)
	}

	return routers, nil
}
```

Nếu đọc cấu hình, tạo router/client hoặc mở listener lỗi, `run` trả lỗi trước khi phục vụ bình thường. Trong một lần `run` thành công, đoạn này tạo AO client một lần; các request gọi lại cùng dependency, không tạo lại client cho từng thiết bị.

## 3. Module báo địa chỉ và API cho Control bằng cách nào?

Code thật — [startXDSRegistration](/home/viet/apps/maestro-api-gateway/modules/core/techtoolbox/cmd/server/main.go:105):

```go
func startXDSRegistration(ctx context.Context, cfg config.Config) {
	if !cfg.XDS.Enabled {
		return
	}
	descriptor, err := pb.DescriptorSet()
	if err != nil {
		slog.ErrorContext(ctx, "build protobuf descriptor set failed", "error", err)
		return
	}
	go func() {
		reg := cfg.XDS.Registration(descriptor)
		slog.InfoContext(ctx, "registering service with xDS control plane", "service", reg.Name, "control", cfg.XDS.ControlAddress)
		if err := xdsregistration.RegisterWithRetry(ctx, cfg.XDS.ControlAddress, reg, 3*time.Second); err != nil {
			slog.ErrorContext(ctx, "xDS registration failed", "service", reg.Name, "error", err)
			return
		}

		slog.InfoContext(ctx, "service registered with xDS control plane", "service", reg.Name)
	}()
}
```

Khi `cfg.XDS.Enabled` sai, hàm trả ngay. Khi bật, module lấy descriptor protobuf, tạo thông tin đăng ký rồi chạy `RegisterWithRetry` trong goroutine. Descriptor chứa mô tả service/message và quy tắc HTTP ↔ RPC; địa chỉ host/port cho biết Envoy có thể kết nối backend ở đâu.

Vì đăng ký chạy riêng với việc serve, cổng gRPC đang nghe chưa đủ chứng minh HTTP qua Envoy đã sẵn sàng.

## 4. Control nhận đăng ký rồi Envoy nhận gì?

```text
Module: RegisterWithRetry
  → RPC đăng ký đến Control
  → registration.Server.RegisterService
      → store.UpsertService
      → xds.Server.Push
          → BuildSnapshot từ service/route/policy hiện tại
          → cache.SetSnapshot(nodeID, snapshot)
      → store.Save
  → Envoy nhận cấu hình qua xDS
```

Code thật — [Control: RegisterService](/home/viet/apps/maestro-api-gateway/modules/infra/control/internal/registration/server.go:26):

```go
func (s *Server) RegisterService(ctx context.Context, reg xdsregistration.ServiceRegistration) error {
	healthCheckService := ""
	healthFailureMessage := ""
	if existing, ok := s.store.GetService(reg.Name); ok {
		healthCheckService = existing.HealthCheckService
		healthFailureMessage = existing.HealthFailureMessage
	}
	svc := &registry.Service{
		Name:                 reg.Name,
		ClusterName:          reg.ClusterName,
		ProtoService:         reg.ProtoService,
		Host:                 reg.Host,
		Port:                 reg.Port,
		RoutePrefix:          reg.RoutePrefix,
		IsGRPC:               reg.IsGRPC,
		HealthCheckService:   healthCheckService,
		HealthFailureMessage: healthFailureMessage,
		Descriptor:           reg.Descriptor,
		Source:               registry.SourceAPI,
		Tenants:              convertTenants(reg.Tenants),
	}

	s.store.UpsertService(svc)
	if err := s.srv.Push(ctx); err != nil {
		return err
	}
	if err := s.store.Save(); err != nil {
		slog.ErrorContext(ctx, "registry persist error after xDS registration", "service", reg.Name, "error", err)
	}
	slog.InfoContext(ctx, "service registered through xDS gRPC API", "service", reg.Name)
	return nil
}
```

Code thật — [Server.Push](/home/viet/apps/maestro-api-gateway/modules/infra/control/internal/xds/server.go:85):

```go
func (s *Server) Push(ctx context.Context) error {
	ctx, span := s.tracer.Start(ctx, "PushSnapshot")
	defer span.End()

	ver := fmt.Sprintf("%d", s.version.Add(1))
	snap, err := BuildSnapshot(SnapshotInput{
		Version:                   ver,
		Services:                  s.store.ListServices(),
		Routes:                    s.store.ListRoutes(),
		TenantPolicies:            s.store.ListTenantPolicies(),
		RateLimitEnabled:          s.rateLimitEnabled,
		CORSAllowedOrigins:        s.corsAllowedOrigins,
		MetricsAggregationEnabled: s.metricsAggregationEnabled,
	})
	if err != nil {
		return fmt.Errorf("build snapshot v%s: %w", ver, err)
	}

	pushCtx, cancel := context.WithTimeout(ctx, pushTimeout)
	defer cancel()

	if err := s.cache.SetSnapshot(pushCtx, nodeID, snap); err != nil {
		slog.ErrorContext(ctx, "failed to set snapshot", "version", ver, "error", err)
		return fmt.Errorf("set snapshot v%s: %w", ver, err)
	}
	slog.InfoContext(ctx, "xDS snapshot pushed", "version", ver, "node", nodeID)
	return nil
}
```

`UpsertService` ghi thông tin module vào registry trong bộ nhớ Control. `Push` dựng một bộ cấu hình mới, tăng version và đưa vào snapshot cache của xDS. Envoy đang kết nối xDS sẽ nhận cấu hình qua cơ chế đó; `SetSnapshot` thành công không tự chứng minh Envoy đã áp dụng thành công cấu hình mới.

Trong `RegisterService`, nếu `Push` lỗi thì trả lỗi; nếu bước lưu file registry sau đó lỗi thì ghi log nhưng vẫn trả thành công. Registry của Control và tenant registry của module là hai nguồn thông tin khác nhau.

## 5. Vì sao đặt việc nối dependency ở startup?

Ví dụ cần kiểm tra handler mà không muốn gọi AO thật: handler chỉ nhận router, nên test có thể đưa provider giả vào router. Ở chương trình thật, `main` là nơi nối object AO. Cách này giúp biết implementation thực tế nằm ở đâu và tránh giấu việc tạo network client sâu trong handler.

Đổi lại, cấu hình AO hoặc tenant không hợp lệ có thể khiến cả module không khởi động được. Đăng ký động cũng cần theo dõi thêm log registration và trạng thái xDS; chỉ kiểm tra health của module sẽ bỏ sót phần đường đi qua Envoy.

## Tự lần theo — có lời giải

**Câu 1. Cổng gRPC đã mở nhưng gọi HTTP qua Envoy không vào handler: kiểm tra gì?**

Kiểm tra xDS có bật không → descriptor có tạo được không → module có đăng ký thành công với Control không → registry có đúng service/host/port không → snapshot có route/cluster phù hợp không → Envoy đã nhận/chấp nhận cấu hình chưa. Sau đó kiểm tra auth/transcoder ở bài 02. Cổng mở chỉ chứng minh listener có tồn tại.

**Câu 2. Có 100 request raw-data thì đoạn startup này tạo 100 AO client không?**

Không. Một lần `run` gọi `configDynamicRouters` một lần, tạo client rồi đưa vào adapter. Nhiều request dùng lại object này. Mỗi replica/process chạy riêng vẫn có bộ dependency riêng.

**Câu 3. Mỗi request có gọi `RegisterWithRetry` lại không?**

Không trong luồng này. Đó là việc startup. Request đọc raw-data dùng router/client đã lắp sẵn; không đi lại bước báo danh với Control.

**Câu 4. `SetSnapshot` thành công có chứng minh route đang phục vụ tốt không?**

Chưa. Nó chứng minh Control đã đặt snapshot vào cache. Cần kiểm tra Envoy nhận/chấp nhận cấu hình, kết nối được cluster và request qua được các filter. Snapshot publication và kiểm tra runtime là hai bước khác nhau.
