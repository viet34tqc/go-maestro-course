# 06 — Runtime & Operations: startup, lỗi, scaling và shutdown

> **Cập nhật auth 09/12/2026:** user service nay phục vụ ext_authz riêng, default :50051; local không cần Authorino/k3s. Envoy vẫn route/transcode và Control PDP vẫn check quyền. Xem [cutover và giới hạn bằng chứng](../THAY-DOI-AUTH-AUTHORINO-K3S.md). Các startup/health checkpoints của Tech Toolbox bên dưới giữ mốc source 02/12.

[Lộ trình 5 nhóm kiến thức](README.md) · [Mục lục Maestro](../README.md)

Đối chiếu source local ngày **02/12/2026**. “Đã thấy trong source” mô tả code đọc được; chưa có nghĩa đã chạy qua môi trường thật. Vai trò nghiệp vụ dùng để học được phân biệt với role kỹ thuật cấu hình trong policy. Tài liệu không dùng environment hoặc credentials của dự án.

## 1. Learning objectives

Bạn đọc được startup/composition root và biết request qua những network boundaries nào. Bạn chọn được log/metric/trace để điều tra một triệu chứng, phân biệt readiness với khả năng phục vụ nghiệp vụ, và nêu được dữ liệu nào bị ảnh hưởng khi tăng replica.

## 2. Fundamental concepts

### Runtime là các process cùng config, không chỉ source

Binary, image, config, tenant registry, auth mode, descriptor và dependency endpoints phải tương thích. Source đúng chưa chứng minh workload hiện chạy đúng revision hoặc được cấp config đó. Không đọc environment thật để học; chỉ xem tên biến/default trong config source và dùng giá trị giả khi vẽ flow.

| Giai đoạn startup rpc-techtoolbox | Source thể hiện | Failure cần quan sát |
|---|---|---|
| Bootstrap | sys.Run dựng JSON logger, tracing và signal handling | Bootstrap config/tracer setup lỗi có thể kết thúc process |
| Load module config | GRPC/Metrics address, tenant path, XDS config | Thiếu/sai config hoặc bind address |
| Wire providers | Load tenant registry, tạo router và AO client, register adapter | Sai tenant config/capability/client config |
| Tạo gRPC server | Backend auth options, metrics/tracing interceptors, handlers | Auth config không hợp lệ hoặc thiếu registration |
| Health và serving | Register health, MarkStarted, periodic Run, Serve | Probe không đồng nghĩa mọi upstream hoạt động |
| Service registration | Khi enabled, gửi descriptor/address tới Control trong goroutine | gRPC port đã listen nhưng registration còn thất bại |

Config module có default gRPC `:9007`, metrics `:9107` và route prefix `/tech-toolbox`. Đây là default trong source, không phải địa chỉ cam kết của mọi deployment. Host/container/cluster DNS và gateway public URL là các lớp khác nhau.

### Authentication và Authorization trong request đang chạy

Browser dùng MaestroService với cookie; gateway auth boundary kiểm tra danh tính theo mode. PDP quyết định quyền route/resource theo policy và backend guard kiểm tra trusted evidence theo cấu hình. User service/Keycloak xử lý login; session register của Tech Toolbox không đăng nhập người dùng. UI ProtectedRoute hỗ trợ trải nghiệm, không thay server authorization.

### Health không phải một lời hứa vượt source

Core hiện gọi `runtimehealth.New(cfg.Health)` mà không truyền AO dependency check. Health manager khi không có checks có thể set readiness serving sau startup. Vì vậy AO đang lỗi vẫn có thể có readiness serving ở nhánh này. Registration goroutine cũng không được buộc vào health readiness bằng đoạn wiring đang đọc.

Kubernetes base có startup/readiness/liveness gRPC probes cho rpc-techtoolbox, nhưng probe chỉ hỏi điều health implementation biết. Không suy ra “upstream reachable” từ một probe xanh.

## 3. Mental model

Khi có sự cố, tìm **checkpoint đầu tiên khác expected**: UI chưa gửi, gateway từ chối, route sai, backend reject, provider lỗi hay response không render. Với scaling, hỏi “state này ở process, browser hay shared storage?” trước khi tăng replica.

## 4. Worked examples

### Quan sát startup thật trong source

Code trích từ [main.go](/home/viet/apps/maestro-api-gateway/modules/core/techtoolbox/cmd/server/main.go:67). Đây là đoạn đọc cơ chế; imports và phần còn lại nằm trong source.

```go
	healthManager := runtimehealth.New(cfg.Health)
	healthManager.Register(grpcSrv)

	handlers.Register(tracer, grpcSrv, routers)
	healthManager.MarkStarted(ctx)
	go healthManager.Run(ctx)

	startXDSRegistration(ctx, cfg)
```

Health và service registration là hai bước; thứ tự gọi không tạo bảo đảm Envoy đã ACK. Hãy tìm evidence ở registry/xDS/Envoy stats khi thực hành runtime.

### Một bảng điều tra triệu chứng

| Triệu chứng | Kiểm tra trước | Bằng chứng cần lấy |
|---|---|---|
| UI session loading, không có raw-data GET | Readiness ID, session precheck/register/poll | Browser Network và state transition; chưa vội tìm SQL |
| Có request nhưng bị từ chối | Cookie/CSRF theo operation, auth/PDP/backend logs | Status/decision và correlation, không in credential |
| gRPC process khỏe nhưng gateway không gọi được | Service registration, advertised host, descriptor, route/cluster | Registration log, xDS/Envoy config và upstream status |
| GET chậm | Gateway/backend/provider duration, timeout, trace spans | Điểm chờ đầu tiên; không coi mọi chậm là DB |
| HTTP 200 nhưng UI error | Body/content type/API shape guard | Response đã redact và branch frontend tương ứng |
| Socket đứt còn giá trị cũ | Proxy/connection/replay/metric action | Connection state và lastUpdated; không gán giá trị 0 |

Bootstrap dùng structured JSON logging ra stdout. Trace handler thêm trace/span ID khi context có span; tracing interceptor/provider calls mới quyết định chuỗi nối thực tế. Metrics server cung cấp `/metrics`. Prometheus/Jaeger/Loki/Grafana là các công cụ cần đối chiếu cấu hình scrape/export/collector của deployment; có tên trong tài liệu không chứng minh log/trace đã được ingest. Không log cookies, bearer tokens, client secret hoặc toàn bộ environment.

### Scaling có thể thay đổi điều gì?

| State/dependency | Khi tăng core replicas |
|---|---|
| Tenant router/adapter | Mỗi process có instance riêng, config cần nhất quán |
| In-process singleflight/cache ở các module có dùng | Không tự dùng chung giữa replicas; raw-data handler này không có lớp cache đó |
| AO data session | State ở provider và identity trong browser/controller; thêm core replica không tự nhân đôi ownership hay tạo distributed lock |
| Redis/PostgreSQL | Shared state theo chức năng; cần capacity/pool/availability, không vô hạn |
| Notification connection | Là kết nối dài trên proxy đang giữ nó; restart không chuyển nguyên TCP connection sang pod khác |

Base manifest hiện khai báo một replica và image tag latest cho rpc-techtoolbox. Đây là mô tả file đã đọc, không phải bằng chứng HA hay immutable release. Muốn đánh giá rollout phải xem overlay/pipeline và image digest đang chạy. Không tự thay deployment trong bài học.

### Shutdown đi qua ai?

`sys.Run` nhận SIGINT/SIGTERM, cancel shared context rồi chờ service return với budget 20s trong code hiện tại. `health.Serve` gọi gRPC GracefulStop khi context bị cancel; bản thân helper không có nhánh forced Stop bằng timer. Nếu service không return kịp, outer runner báo timeout và main kết thúc process. Tracer có budget shutdown riêng. Kubernetes termination timing cần được đối chiếu với các budget này.

Ở browser, effect cleanup/abort/deregister là một lifecycle khác. Không lấy GracefulStop phía Go làm bảo đảm browser beforeunload đã hoàn tất AO cleanup.

## 5. Why & Trade-offs

Health check nhẹ giúp tránh tăng tải và restart loop khi dependency chung lỗi, nhưng mức readiness chỉ đáng tin với checks thực sự được wire. Nhiều replica có thể tăng throughput nhưng cũng tăng connections/upstream load. Không có phép đo workload/budget thì chưa kết luận hệ thống chịu được bao nhiêu request hoặc có cần autoscaling.

## 6. Bài tập đọc hệ thống

1. Health serving có chứng minh AO reachable và Envoy đã nhận route không?
2. Core logs không thấy request trong khi browser đang lỗi: liệt kê các checkpoint trước core.
3. Tăng replicas có làm một in-process singleflight thành distributed singleflight không?
4. SIGTERM có buộc mọi request hoàn tất thành công không?
5. Lập runbook cho “load device mãi không xong” gồm symptom, expected, evidence và bước tiếp theo.

## 7. Lời giải

<details>
<summary>Mở giải thích và đáp án</summary>

1. Không. AO check không được truyền trong wiring đang đọc; registration/ACK có evidence khác.
2. UI readiness/query enabled, browser network, base URL/cookie, gateway route/auth/PDP và upstream routing. Kiểm tra lần lượt, không bỏ qua tầng chưa có evidence.
3. Không. Mỗi process có map/flight riêng. Shared coordination cần một thiết kế khác và failure model riêng.
4. Không. Cancellation có thể chấm dứt công việc; shutdown budget có thể hết. Cần phân biệt graceful attempt và kết quả nghiệp vụ đã hoàn thành.
5. Ví dụ: xem loaded/readiness IDs → dataset/precheck/register responses → poll state → gateway/backend/provider evidence → late result/cleanup guards. Mỗi bước ghi timestamp/correlation đã redact, expected và observed; không kết luận “DB lỗi” trước khi thấy flow có truy cập DB.

</details>

## Đọc tiếp và nguồn đối chiếu

[Quay lại lộ trình](README.md) · [Epic vận hành](../epics/08-van-hanh-va-nghiem-thu.md) · [Startup sâu](../luong-maestro/01-startup-va-xds.md) · [Sessions 037–040](../LO-TRINH-40-SESSION.md).

Nguồn: [main.go](/home/viet/apps/maestro-api-gateway/modules/core/techtoolbox/cmd/server/main.go); [config.go](/home/viet/apps/maestro-api-gateway/modules/core/techtoolbox/internal/config/config.go); [manager.go](/home/viet/apps/maestro-api-gateway/modules/infra/pkg/health/manager.go); [bootstrap.go](/home/viet/apps/maestro-api-gateway/modules/core/pkg/sys/bootstrap.go); [metrics.go](/home/viet/apps/maestro-api-gateway/modules/core/pkg/sys/metrics.go); [log_handler.go](/home/viet/apps/maestro-api-gateway/modules/core/pkg/sys/log_handler.go); [deployments.yaml](/home/viet/apps/maestro-api-gateway/deploy/base/deployments.yaml); [services.yaml](/home/viet/apps/maestro-api-gateway/deploy/base/services.yaml).
