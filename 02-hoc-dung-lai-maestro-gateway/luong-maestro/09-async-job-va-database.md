# 09 — Trigger IP ping, lưu job rồi đọc kết quả ở request sau

[Quay lại bản đồ](../LUONG-BEN-TRONG-MAESTRO.md)

Đối chiếu mã nguồn local ngày **23/11/2026**, checkout `420b7654`. Các đoạn “Code thật” được trích nguyên văn; phần import hoặc helper có thể nằm ngoài đoạn trích. Ví dụ đầu vào dùng để lần theo code, không phải kết quả gọi môi trường thật.

## 1. Ví dụ: bấm kiểm tra ping không trả ngay kết quả cuối

Giả sử tenant A yêu cầu thiết bị `cpe-1` ping `192.0.2.1`. AO nhận tác vụ và trả job ID J1. Maestro lưu thông tin của J1 rồi trả ID/status URL cho caller. Một request khác về sau dùng URL đó để hỏi trạng thái hoặc lấy kết quả.

```text
Request 1: TriggerIpPing
  → kiểm tra tenant/device/targetIP → chọn IPPingRepo
  → provider.TriggerIPPing → AO nhận tác vụ và trả request ID J1
  → jobaction.Save(tenant A, cpe-1, J1, action, upstream ID)
  → metadata Accepted + response jobId/statusUrl
  → request 1 kết thúc

Request 2: GetActionJob(J1)
  → kiểm tra tenant/device/job ID
  → jobaction.Lookup(tenant A, cpe-1, J1)
  → pollActionJob theo action của mapping
  → provider.GetIPPingJob(device, upstream ID)
      → hỏi status → nếu cần, đọc result
  → map job/result thành protobuf response
  → request 2 kết thúc
```

Không có goroutine của handler giữ request 1 mở chờ ping hoàn tất. AO thực hiện tác vụ; PostgreSQL trong Maestro giữ thông tin để các lần poll biết tìm đúng tác vụ.

## 2. Trigger kiểm tra và lưu gì?

Code thật — [IPPingHandler.TriggerIpPing](/home/viet/apps/maestro-api-gateway/modules/core/broadband/internal/handlers/cpe/ip_ping_handler.go:42):

```go
func (h *IPPingHandler) TriggerIpPing(
	ctx context.Context,
	req *pb.TriggerIpPingRequest,
) (*pb.TriggerIpPingResponse, error) {
	ctx, span := h.tracer.Start(ctx, "TriggerIpPing")
	defer span.End()

	tenantID, cpeID, err := utils.TenantIDAndCpeIDFromRequest(ctx, req.GetDeviceId())
	if err != nil {
		return nil, err
	}

	targetIP := strings.TrimSpace(req.GetBody().GetTargetIp())
	if targetIP == "" {
		return nil, status.Error(codes.InvalidArgument, "targetIp is required")
	}

	// Validate IP address format
	if net.ParseIP(targetIP) == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid IP address format")
	}

	provider, err := tenant.ResolveAsFromRouter[cpe.IPPingRepo](h.routers, tenantID)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	result, err := provider.TriggerIPPing(ctx, cpeID, targetIP)
	if err != nil {
		if errors.Is(err, cpe.ErrIPPingTriggerNotFound) {
			return nil, status.Error(codes.NotFound, ipPingTriggerNotFoundMessage)
		}
		if errors.Is(err, cpe.ErrIPPingInProgress) {
			return nil, status.Error(codes.AlreadyExists, "IP ping is already in progress")
		}
		return nil, status.Error(codes.Internal, ipPingTriggerFailedMessage)
	}

	if result == nil || strings.TrimSpace(result.JobID) == "" {
		return nil, status.Error(codes.Internal, ipPingTriggerFailedMessage)
	}
	if err := jobaction.Save(ctx, jobaction.Job{
		TenantID: tenantID, DeviceID: cpeID, JobID: result.JobID,
		Action: deviceActionIPPing, UpstreamRequestID: result.JobID,
	}); err != nil {
		span.RecordError(err)
		return nil, status.Error(codes.Internal, "Failed to save device action job")
	}
	if err := utils.SetHTTPResponse(ctx, http.StatusAccepted); err != nil {
		return nil, status.Error(codes.Internal, "Failed to set device action response metadata")
	}
	return &pb.TriggerIpPingResponse{
		JobId:     result.JobID,
		StatusUrl: "/broadband/v2/devices/" + url.PathEscape(cpeID) + "/actions/jobs/" + url.PathEscape(result.JobID),
	}, nil
}
```

Handler kiểm tra tenant/device, trim target IP và dùng `net.ParseIP`. Sau khi chọn provider, nó gọi `TriggerIPPing`; kết quả phải có job ID không rỗng. Lỗi thiết bị không thấy và đang ping được map riêng.

Chỉ sau khi `jobaction.Save` thành công, handler mới đặt metadata HTTP Accepted và trả `jobId`, `statusUrl`. URL dùng path escaping cho device/job ID. Accepted nghĩa là tác vụ được nhận và có tham chiếu để theo dõi, chưa có nghĩa ping thành công.

### Từ metadata gRPC đến HTTP 202

Code thật — [SetHTTPResponse: đặt metadata cho HTTP success status](/home/viet/apps/maestro-api-gateway/modules/core/pkg/utils/http_response.go:18):

```go
func SetHTTPResponse(ctx context.Context, statusCode int) error {
	if statusCode == 0 {
		return nil
	}
	if statusCode < 200 || statusCode > 299 {
		return fmt.Errorf("HTTP response status must be between 200 and 299: %d", statusCode)
	}
	if err := grpc.SetHeader(ctx, metadata.Pairs("x-http-code", strconv.Itoa(statusCode))); err != nil {
		return fmt.Errorf("set HTTP response metadata: %w", err)
	}
	return nil
}
```

`SetHTTPResponse(ctx, 202)` không tự ghi một HTTP response trong handler gRPC. Nó đặt header metadata `x-http-code: 202`. Trong [hook rewrite_response của Envoy](/home/viet/apps/maestro-api-gateway/modules/infra/control/internal/xds/snapshot.go:1286), gateway đọc rồi bỏ header nội bộ này; với response HTTP sau transcoding, hook áp mã success phù hợp. Native gRPC vẫn giữ HTTP 200 theo cách vận chuyển gRPC, không đổi transport status thành 202 chỉ vì metadata này.

Vì vậy đường về của trigger là: protobuf response + metadata → gRPC runtime → Envoy transcoder/response hook → HTTP 202 cùng body chứa job ID/status URL. Tìm riêng `return TriggerIpPingResponse` sẽ bỏ sót bước tạo mã HTTP.

## 3. Database giữ nội dung nào giữa hai request?

Code thật — [model.go](/home/viet/apps/maestro-api-gateway/modules/infra/pkg/database/postgres/job-action/model.go:1):

```go
// Package jobaction persists device action routing metadata in PostgreSQL.
package jobaction

import "time"

// Job identifies the action and upstream request for a tenant's device job.
// Mappings have no expiry; the caller deletes them when upstream invalidates them.
type Job struct {
	TenantID          string    `gorm:"column:tenant_id;primaryKey;not null"`
	DeviceID          string    `gorm:"column:device_id;primaryKey;not null"`
	JobID             string    `gorm:"column:job_id;primaryKey;not null"`
	Action            string    `gorm:"column:action;not null"`
	UpstreamRequestID string    `gorm:"column:upstream_request_id;not null"`
	CreatedAt         time.Time `gorm:"column:created_at;autoCreateTime;not null"`
	UpdatedAt         time.Time `gorm:"column:updated_at;autoUpdateTime;not null"`
}

// TableName returns the table containing device action job mappings.
func (Job) TableName() string { return "job_actions" }
```

Ví dụ bản ghi minh họa:

| Field | Giá trị | Dùng cho bước nào? |
| --- | --- | --- |
| `TenantID` | tenant A | Giới hạn đúng tenant khi poll. |
| `DeviceID` | `cpe-1` | Giới hạn đúng thiết bị. |
| `JobID` | J1 | ID caller dùng trong status URL. |
| `Action` | Giá trị `deviceActionIPPing` | Chọn nhánh xử lý trong `pollActionJob`. |
| `UpstreamRequestID` | J1 trong flow hiện tại | ID thực sự gửi sang provider để poll. |

Code thật — [jobaction.Save](/home/viet/apps/maestro-api-gateway/modules/infra/pkg/database/postgres/job-action/repository.go:18):

```go
func Save(ctx context.Context, job Job) error {
	if err := validateScope(job.TenantID, job.DeviceID, job.JobID); err != nil {
		return fmt.Errorf("save action job: %w", err)
	}
	if strings.TrimSpace(job.Action) == "" || strings.TrimSpace(job.UpstreamRequestID) == "" {
		return errors.New("action job action and upstream request ID are required")
	}
	db, err := postgres.GetDB()
	if err != nil {
		return fmt.Errorf("get action job db: %w", err)
	}
	if err := db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "tenant_id"}, {Name: "device_id"}, {Name: "job_id"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"action", "upstream_request_id", "updated_at",
		}),
	}).Create(&job).Error; err != nil {
		return fmt.Errorf("save action job: %w", err)
	}
	return nil
}
```

`jobaction.Save` kiểm tra scope/action/upstream ID rồi lấy DB connection; `db.WithContext(ctx).Clauses(...).Create(&job)` là bước ghi DB. Khi trùng bộ ba tenant/device/job, nó cập nhật action/upstream ID và thời gian sửa. Đây là I/O thật, khác việc tạo struct `jobaction.Job` trong handler.

Poll dùng lại đủ ba thành phần scope đó:

Code thật — [Lookup](/home/viet/apps/maestro-api-gateway/modules/infra/pkg/database/postgres/job-action/repository.go:41):

```go
func Lookup(ctx context.Context, tenantID, deviceID, jobID string) (*Job, error) {
	if err := validateScope(tenantID, deviceID, jobID); err != nil {
		return nil, fmt.Errorf("lookup action job: %w", err)
	}
	db, err := postgres.GetDB()
	if err != nil {
		return nil, fmt.Errorf("get action job db: %w", err)
	}
	var job Job
	err = db.WithContext(ctx).
		Where("tenant_id = ? AND device_id = ? AND job_id = ?", tenantID, deviceID, jobID).
		Take(&job).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrJobNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("lookup action job: %w", err)
	}
	return &job, nil
}
```

Nếu request 2 đến replica khác nhưng cùng truy cập database chứa mapping, nó vẫn có thể tra J1 mà không cần call stack của request 1. Bản ghi không phải worker queue thực thi ping và không bảo đảm AO còn giữ job mãi. Code hiện không áp expiry tự động cho mapping.

## 4. Poll tìm action, chọn provider và dựng response

Code thật — [IPPingHandler.GetActionJob](/home/viet/apps/maestro-api-gateway/modules/core/broadband/internal/handlers/cpe/ip_ping_handler.go:100):

```go
func (h *IPPingHandler) GetActionJob(ctx context.Context, req *pb.GetActionJobRequest) (*pb.GetActionJobResponse, error) {
	ctx, span := h.tracer.Start(ctx, "GetActionJob")
	defer span.End()
	tenantID, deviceID, err := utils.TenantIDAndCpeIDFromRequest(ctx, req.GetDeviceId())
	if err != nil {
		return nil, err
	}
	jobID := strings.TrimSpace(req.GetJobId())
	if jobID == "" {
		return nil, status.Error(codes.InvalidArgument, "jobId is required")
	}
	_, err = tenant.ResolveAsFromRouter[any](h.routers, tenantID)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "unsupported tenant")
	}
	mapping, err := jobaction.Lookup(ctx, tenantID, deviceID, jobID)
	if err != nil {
		if errors.Is(err, jobaction.ErrJobNotFound) {
			return nil, status.Error(codes.NotFound, "Device action job not found")
		}
		span.RecordError(err)
		return nil, status.Error(codes.Internal, "Failed to get device action job mapping")
	}
	if mapping == nil || strings.TrimSpace(mapping.UpstreamRequestID) == "" {
		return nil, status.Error(codes.Internal, "Invalid device action job mapping")
	}
	job, err := h.pollActionJob(ctx, span, tenantID, deviceID, jobID, mapping)
	if err != nil {
		return nil, err
	}
	if job == nil || job.JobID != mapping.UpstreamRequestID {
		return nil, status.Error(codes.Internal, "Invalid device action job response")
	}
	switch job.Status {
	case cpe.ActionJobPending, cpe.ActionJobRunning, cpe.ActionJobCompleted, cpe.ActionJobFailed:
	default:
		return nil, status.Error(codes.Internal, "Invalid device action job status")
	}
	result := structpb.NewNullValue()
	if job.Status == cpe.ActionJobCompleted {
		if job.Result == nil {
			return nil, status.Error(codes.Internal, "Completed device action job has no result")
		}
		result = ipPingJobResultToPb(job.Result)
	}
	return &pb.GetActionJobResponse{JobId: jobID, Action: mapping.Action, Status: string(job.Status), Result: result}, nil
}
```

Code thật — [IPPingHandler.pollActionJob](/home/viet/apps/maestro-api-gateway/modules/core/broadband/internal/handlers/cpe/ip_ping_handler.go:148):

```go
func (h *IPPingHandler) pollActionJob(
	ctx context.Context,
	span trace.Span,
	tenantID, deviceID, jobID string,
	mapping *jobaction.Job,
) (*cpe.IPPingJob, error) {
	var job *cpe.IPPingJob
	var err error
	switch mapping.Action {
	case deviceActionIPPing:
		provider, resolveErr := tenant.ResolveAsFromRouter[cpe.IPPingRepo](h.routers, tenantID)
		if resolveErr != nil {
			return nil, status.Error(codes.InvalidArgument, "unsupported tenant")
		}
		job, err = provider.GetIPPingJob(ctx, deviceID, mapping.UpstreamRequestID)
	default:
		return nil, status.Error(codes.Internal, "Unsupported device action job mapping")
	}
	if err != nil {
		if errors.Is(err, cpe.ErrActionJobInvalidated) {
			if deleteErr := jobaction.Delete(ctx, tenantID, deviceID, jobID); deleteErr != nil {
				span.RecordError(deleteErr)
				return nil, status.Error(codes.Internal, "Failed to delete device action job mapping")
			}
			return nil, status.Error(codes.NotFound, "Device action job not found")
		}
		if errors.Is(err, cpe.ErrIPPingJobNotFound) {
			return nil, status.Error(codes.NotFound, "Device action job not found")
		}
		return nil, status.Error(codes.Internal, "Failed to get device action job")
	}
	return job, nil
}
```

`GetActionJob` kiểm tra tenant/device/job, xác nhận tenant resolve được, rồi lookup mapping. `pollActionJob` nhìn `mapping.Action`; nhánh IP ping resolve `IPPingRepo` và truyền `mapping.UpstreamRequestID` vào `GetIPPingJob`.

Khi provider trả kết quả, handler còn kiểm tra job ID có khớp và status có nằm trong tập pending/running/completed/failed. Chỉ completed mới map result; trạng thái khác trả result null. Completed mà không có result hợp lệ là lỗi.

Nếu provider báo job đã invalidated, handler xóa mapping trước rồi trả NotFound. Xóa mapping lỗi thì trả Internal; không giả vờ đã dọn thành công.

## 5. AO đã báo COMPLETE mà tại sao caller vẫn thấy running?

Code thật — [adapter.GetIPPingJob](/home/viet/apps/maestro-api-gateway/modules/core/broadband/internal/adapters/ao/ip_ping.go:32):

```go
func (a *adapter) GetIPPingJob(ctx context.Context, deviceID, jobID string) (*domain.IPPingJob, error) {
	state, err := a.client.GetIPPingStatus(ctx, deviceID, jobID)
	if err != nil {
		return nil, ipPingJobError(err)
	}
	if state == nil || state.RequestID != jobID {
		return nil, domain.ErrIPPingJobNotFound
	}
	jobStatus, err := ipPingJobStatus(state.DiagnosticsState)
	if err != nil {
		return nil, err
	}
	job := &domain.IPPingJob{JobID: jobID, Status: jobStatus}
	if jobStatus != domain.ActionJobCompleted {
		return job, nil
	}
	result, err := a.client.GetIPPingResult(ctx, deviceID, jobID)
	if err != nil {
		return nil, ipPingJobError(err)
	}
	if result == nil || result.RequestID != jobID {
		return nil, domain.ErrIPPingJobNotFound
	}
	// AO may observe completion before packet details become readable. A null
	// details list is not a completed result; an empty, non-null list is.
	if result.PackageDetails == nil {
		job.Status = domain.ActionJobRunning
		return job, nil
	}
	job.Result = &domain.IPPingResultData{
		AverageResponseTime: result.AverageResponseTime,
		MinResponseTime:     result.MinResponseTime,
		MaxResponseTime:     result.MaxResponseTime,
		SuccessCount:        result.SuccessCount,
		FailureCount:        result.FailureCount,
		PackageDetails:      mapAOIPPingPackageDetails(result.PackageDetails),
	}
	return job, nil
}
```

Adapter hỏi status trước. Nếu chưa completed thì trả trạng thái hiện tại và chưa gọi result API. Nếu completed, nó gọi result API rồi kiểm tra ID.

Có tình huống status API đã báo COMPLETE nhưng phần packet details ở result API vẫn `nil`. Code coi kết quả chưa sẵn sàng và đổi view về running để caller poll tiếp. List rỗng nhưng non-nil có thể được chấp nhận là completed; đó là khác biệt về việc payload đã sẵn sàng, không phải chỉ đếm số packet.

Khi map kết quả ra protobuf, helper hiện có thể biểu diễn package details rỗng bằng null. Cần phân biệt điều kiện chấp nhận upstream result với cách field cuối cùng được trình bày trong response.

## 6. Hai bước nào không nằm trong cùng transaction?

Trigger AO và lưu PostgreSQL là hai thao tác ở hai hệ thống. Ví dụ AO đã bắt đầu J1 nhưng DB Save lỗi: handler trả lỗi cho caller, trong khi ping J1 vẫn có thể đang chạy ở AO. Lỗi phía Maestro lúc này không chứng minh tác vụ chưa được thực hiện.

Lưu mapping bền giúp poll qua nhiều request/replica, nhưng thêm một điểm có thể lỗi sau tác dụng phụ upstream. Retry trigger ngay mà chưa biết tình trạng job có thể tạo tác vụ trùng; flow này không tự cung cấp giao dịch phân tán hoặc cơ chế chống lặp đầy đủ.

## Tự lần theo — có lời giải

**Câu 1. AO trigger thành công nhưng Save DB lỗi: có chắc ping chưa chạy không?**

Không. `provider.TriggerIPPing` xảy ra trước `jobaction.Save`. Tác vụ ở AO có thể đã bắt đầu dù request Maestro kết thúc bằng lỗi lưu mapping.

**Câu 2. Status COMPLETE nhưng result details là nil thì trả completed chưa?**

Chưa. Adapter đổi status về running và trả để caller hỏi lại sau. Nếu details là list rỗng nhưng non-nil, nó không đi nhánh chưa sẵn sàng này.

**Câu 3. Chỉ biết J1 có đủ để poll đúng scope không?**

Không. Lookup dùng cả tenant ID, device ID và job ID. Cùng một chuỗi job ID ở scope khác không được dùng như cùng một mapping.

**Câu 4. Request poll có cần chạy trên đúng replica đã trigger không?**

Không bắt buộc theo thiết kế lưu mapping trong PostgreSQL. Replica có cùng quyền truy cập dữ liệu/cấu hình provider có thể lookup mapping. Khả năng poll thành công còn phụ thuộc DB và job upstream có sẵn.

**Câu 5. AO báo job invalidated thì mapping biến mất khi nào?**

`pollActionJob` nhận `ErrActionJobInvalidated`, gọi `jobaction.Delete` theo tenant/device/job. Xóa thành công mới trả NotFound; xóa lỗi trả Internal. Đây là nhánh dọn chủ động, không phải expiry tự động của bản ghi.

**Câu 6. Vì sao handler gRPC không gọi `WriteHeader(202)` mà HTTP caller vẫn nhận Accepted?**

Handler đặt `x-http-code` bằng `grpc.SetHeader` qua `SetHTTPResponse`. Hook response của Envoy đọc metadata sau transcoding và áp mã HTTP. Gọi native gRPC vẫn dùng transport status gRPC; không được suy HTTP 202 trực tiếp từ protobuf message.
