# 07 — BFF ghép nhiều lần đọc thành response LAN ports

[Quay lại bản đồ](../LUONG-BEN-TRONG-MAESTRO.md)

Đối chiếu mã nguồn local ngày **23/11/2026**, checkout `420b7654`. Các đoạn “Code thật” được trích nguyên văn; phần import hoặc helper có thể nằm ngoài đoạn trích. Ví dụ đầu vào dùng để lần theo code, không phải kết quả gọi môi trường thật.

## 1. Ví dụ: cần những dữ liệu gì để trả danh sách port?

Caller gửi device ID và `realtimeRequestId`. Endpoint cần dữ liệu line/LAN, thông tin AP và version; kiểm tra diagnostics cần kết quả AP/version trước. Sau khi các bước bắt buộc thành công, model mới map dữ liệu thành danh sách port.

“Realtime” ở tên endpoint này là một lần đọc HTTP/gRPC theo request, không tự tạo một stream WebSocket.

```text
RealtimeLanPortsController.GetRealtimeLanPorts
  → kiểm tra schema/mock → kiểm tra input → lấy tenant/provider
  → models.GetRealtimeLanPorts
      ├─ nhánh A: LoadLanPortsLine
      └─ nhánh B:
          ├─ GetRealtimeLanPortsAPInfo
          └─ version(ctx)
          → chờ cả AP và version
          → CheckRealtimeLanPortsResult
      → chờ nhánh A và B
      → chọn AP của device → mapLanPorts → sửa role theo isConnected
  ← ports
  → realtimeLanPortsResponse → protobuf response → caller
```

## 2. Controller chuẩn bị gì trước khi gọi model?

Code thật — [RealtimeLanPortsController.GetRealtimeLanPorts](/home/viet/apps/maestro-api-gateway/modules/core/broadband/internal/bff/controllers/realtime_lan_ports.go:35):

```go
func (c *RealtimeLanPortsController) GetRealtimeLanPorts(
	ctx context.Context, request *pb.GetRealtimeLanPortsRequest,
) (*pb.GetRealtimeLanPortsResponse, error) {
	ctx, span := c.tracer.Start(ctx, "GetRealtimeLanPorts")
	defer span.End()
	mockResponse, err := realtimeLanPortsMock(ctx, request)
	if err != nil {
		return nil, err
	}
	if mockResponse != nil {
		return mockResponse, nil
	}
	if validationErr := wanValidateDeviceID(ctx, request.GetDeviceId()); validationErr != nil {
		return nil, validationErr
	}
	if request.GetRealtimeRequestId() == "" {
		return nil, status.Error(codes.InvalidArgument, models.WanConfigMessage(ctx, "cpe.missing_realtime_request_id"))
	}
	tenantID, err := utils.RequiredTenantIDFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	provider, err := tenant.ResolveAsFromRouter[models.RealtimeLanPortsProvider](c.router, tenantID)
	if err != nil {
		return nil, cpeInfoRoutingError(err)
	}
	md, _ := metadata.FromIncomingContext(ctx)
	lang := portRequestLanguage(md)
	ports, err := models.GetRealtimeLanPorts(
		ctx, provider, request.GetDeviceId(), request.GetRealtimeRequestId(), lang, c.ccVersion,
	)
	if err != nil {
		if mapped, ok := providerServiceErrorToStatus(err); ok {
			return nil, mapped
		}
		return nil, status.Error(codes.Internal, models.LanPortsMessage(lang, "error"))
	}
	data := make([]any, len(ports))
	for i, port := range ports {
		data[i] = port
	}
	return realtimeLanPortsResponse(data)
}
```

Controller tạo span, xử lý schema/mock, kiểm tra device và request ID, lấy tenant rồi resolve `RealtimeLanPortsProvider`. Nó đọc ngôn ngữ từ metadata và truyền `c.ccVersion` vào model dưới dạng callback.

Các lần gọi trong model dùng provider đã chọn. Đây không phải một bước tự động gọi mọi provider của tenant; helper fan-out nhiều provider ở package shared không được endpoint này gọi.

## 3. Ba method provider có nhiệm vụ gì?

Code thật — [RealtimeLanPortsProvider](/home/viet/apps/maestro-api-gateway/modules/core/broadband/internal/bff/models/realtime_lan_ports.go:14):

```go
type RealtimeLanPortsProvider interface {
	LoadLanPortsLine(context.Context, string) (*LanPortsLine, error)
	GetRealtimeLanPortsAPInfo(context.Context, string) ([]RealtimeAPInfo, error)
	CheckRealtimeLanPortsResult(context.Context, string, map[string]string) error
}
```

| Method | Kết quả model cần |
| --- | --- |
| `LoadLanPortsLine` | Line chứa AP/interfaces/stations để tạo danh sách port. |
| `GetRealtimeLanPortsAPInfo` | Danh sách selector AP, đặc biệt `LineID` để tạo headers cho diagnostics. |
| `CheckRealtimeLanPortsResult` | Xác nhận lần đọc diagnostics bắt buộc thành công; method trả error, không cung cấp trực tiếp mảng port. |

Với CC adapter, method cuối gọi `CheckRealtimeDiagnostics`: yêu cầu lần đọc thành công và phần `data` không null. Nó không diễn giải `results`, `finished`, `currentStep` để tạo mảng port. Vì thế diagnostics ở đây là điều kiện bắt buộc trước mapping, còn dữ liệu port được lấy từ line.

Nguồn adapter: [CheckRealtimeLanPortsResult](/home/viet/apps/maestro-api-gateway/modules/core/broadband/internal/adapters/cc/realtime_lan_ports.go:23).

## 4. Tại sao có nhóm goroutine lồng nhau?

Code thật — [GetRealtimeLanPorts](/home/viet/apps/maestro-api-gateway/modules/core/broadband/internal/bff/models/realtime_lan_ports.go:21):

```go
func GetRealtimeLanPorts(
	ctx context.Context, provider RealtimeLanPortsProvider, deviceID, requestID, lang string,
	version func(context.Context) string,
) ([]map[string]any, error) {
	group, workCtx := errgroup.WithContext(ctx)
	var line *LanPortsLine
	group.Go(func() error {
		var err error
		line, err = provider.LoadLanPortsLine(workCtx, deviceID)
		return err
	})
	group.Go(func() error {
		prerequisites, readCtx := errgroup.WithContext(workCtx)
		var aps []RealtimeAPInfo
		var ccVersion string
		prerequisites.Go(func() error {
			var err error
			aps, err = provider.GetRealtimeLanPortsAPInfo(readCtx, deviceID)
			return err
		})
		prerequisites.Go(func() error {
			ccVersion = version(readCtx)
			return nil
		})
		if err := prerequisites.Wait(); err != nil {
			return err
		}
		if len(aps) == 0 {
			return fmt.Errorf("ap_info_not_found")
		}
		return provider.CheckRealtimeLanPortsResult(workCtx, requestID, realtimeWanHeaders(aps[0].LineID, requestID, ccVersion))
	})
	if err := group.Wait(); err != nil {
		return nil, err
	}
	if line == nil {
		return nil, ErrLanPortsDevice
	}
	ap, _ := findLanPortsAP(line.APs, deviceID)
	if ap == nil || ap.Interfaces == nil {
		return nil, ErrLanPortsDevice
	}
	ports, err := mapLanPorts(ap, nil, line.Stations, deviceID, lang, false)
	if err != nil {
		return nil, err
	}
	// The shared historical mapper retains roles independently of enabled state.
	// This realtime view follows the current BFF rule for false and missing enabled.
	for _, port := range ports {
		if port["isConnected"] != true {
			port["role"] = nil
		}
	}
	return ports, nil
}
```

`errgroup` ngoài cho line load chạy cùng nhánh diagnostics. Nhánh diagnostics tạo nhóm trong để lấy AP và version đồng thời. Nhưng `CheckRealtimeLanPortsResult` cần `aps[0].LineID` và version headers, nên chỉ được chạy sau `prerequisites.Wait()`.

Ví dụ minh họa: line load mất 100 ms, AP info mất 80 ms, version mất 30 ms, diagnostics mất 60 ms. Bỏ qua overhead, phần diagnostics có thể mất khoảng `max(80, 30) + 60 = 140 ms`; hai nhánh ngoài kết thúc sau khoảng `max(100, 140) = 140 ms`. Nếu gọi tuần tự hết thì khoảng 270 ms. Đây là ví dụ giải thích quan hệ chờ, không phải số đo deployment.

Callback version cũng cần đọc đúng chữ ký: nó trả `string`, không trả `error`. [ccVersion](/home/viet/apps/maestro-api-gateway/modules/core/broadband/internal/bff/controllers/realtime_lan_ports.go:104) trả chuỗi rỗng nếu không có service version, lần đọc version lỗi hoặc không có `CCVersion`. Nhóm trong chờ callback hoàn tất nhưng không tự biến lỗi version đã được callback xử lý thành lỗi errgroup. Đây là khác biệt với AP info, nơi error được trả thẳng ra nhóm.

## 5. Lỗi và response được ghép ở đâu?

| Điểm xử lý | Khi lỗi hoặc thiếu dữ liệu | Có map port chưa? |
| --- | --- | --- |
| Nhóm AP/version | AP call lỗi | Chưa; nhánh trả lỗi. |
| Sau nhóm trong | AP list rỗng | Trả `ap_info_not_found`, không gọi diagnostics bằng ID đoán. |
| Diagnostics | Method trả lỗi | Chưa; lỗi đi về `group.Wait`. |
| Sau nhóm ngoài | Bất kỳ task bắt buộc lỗi | Trả lỗi ra controller. |
| Kiểm tra line/AP/interfaces | Dữ liệu cần dùng không có | Trả `ErrLanPortsDevice`. |
| Mapping thành công | Có dữ liệu hợp lệ | Trả danh sách port. |

Nhóm `Wait` là điểm chờ trước khi đọc các biến kết quả. Context của errgroup hỗ trợ hủy nhánh còn lại khi có lỗi, nhưng callee phải tôn trọng context thì I/O mới dừng theo.

Sau `mapLanPorts`, model còn đặt `role = nil` với port có `isConnected != true`, gồm cả thiếu giá trị. Vì thế không nên coi mapper lịch sử dùng chung đã tự làm đủ quy tắc của view realtime.

Controller đổi `[]map[string]any` thành `[]any`, rồi `realtimeLanPortsResponse` tạo protobuf response. Lỗi provider có thể được map riêng; lỗi còn lại thành `Internal` theo controller.

Nguồn response mapper: [realtimeLanPortsResponse](/home/viet/apps/maestro-api-gateway/modules/core/broadband/internal/bff/controllers/realtime_lan_ports.go:116).

## 6. Vì sao cần model riêng ở endpoint này?

Raw-data chỉ chuyển một tác vụ xuống repository. LAN ports có thêm quyết định thật: việc nào chạy đồng thời, việc nào phải chờ, thiếu dữ liệu nào thì lỗi và các field port cần sửa ra sao. Đặt chúng vào model giúp nhìn và test được chuỗi phụ thuộc mà không trộn với protobuf/schema của controller.

Đổi lại, chạy đồng thời tạo thêm điểm chờ và đường lỗi. Không thể cải thiện bằng cách thêm `go` cho mọi call: nếu diagnostics chưa có `LineID` thì nó chưa đủ input để chạy đúng.

## Tự lần theo — có lời giải

**Câu 1. AP info lỗi trong khi line load còn chạy: có trả những port đọc được không?**

Không theo code hiện tại. AP/diagnostics là nhánh bắt buộc; lỗi làm nhóm trả error và không đi tiếp mapping. Đây không phải response một phần.

**Câu 2. Tại sao diagnostics không chạy hoàn toàn song song với AP info?**

Nó cần `aps[0].LineID`, request ID và version để tạo headers. Trước khi AP/version xong chưa có đủ đầu vào. Điểm `prerequisites.Wait()` giữ thứ tự đó.

**Câu 3. Diagnostics result có phải dữ liệu được map thẳng thành port không?**

Không trong model này. Method `CheckRealtimeLanPortsResult` trả error; port được map từ line/AP/interfaces/stations sau khi các điều kiện bắt buộc thành công. Đừng dùng tên “result” để đoán nội dung cuối mà không đọc caller.

**Câu 4. Port không có `isConnected=true` thì role được trả thế nào?**

Vòng lặp sau mapper đặt `port["role"] = nil`. Điều kiện dùng `!= true`, nên cả `false` và thiếu field đều đi qua nhánh đó.

**Câu 5. Có thể hỗ trợ response một phần bằng cách bỏ `Wait` không?**

Không. Bỏ điểm chờ có thể làm đọc dữ liệu chưa được tạo và phá điều kiện bắt buộc. Muốn trả một phần cần xác định contract, trạng thái thiếu dữ liệu và quy tắc mapping tương ứng trước.
