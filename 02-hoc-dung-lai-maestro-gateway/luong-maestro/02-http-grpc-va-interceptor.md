# 02 — Từ HTTP request đến đúng method Go

[Quay lại bản đồ](../LUONG-BEN-TRONG-MAESTRO.md)

Đối chiếu mã nguồn local ngày **23/11/2026**, checkout `420b7654`. Các đoạn “Code thật” được trích nguyên văn; phần import hoặc helper có thể nằm ngoài đoạn trích. Ví dụ đầu vào dùng để lần theo code, không phải kết quả gọi môi trường thật.

## 1. Ví dụ: ai gọi `Handler.GetDeviceRawData`?

Bạn gửi HTTP GET tới `/tech-toolbox/v1/devices/cpe-1/raw-data`. File handler không có đoạn đăng ký HTTP router cho URL này. Envoy dùng descriptor để đổi request HTTP thành RPC; gRPC server dùng code sinh tự động để gọi method trên object Handler đã đăng ký.

```text
HTTP path + query
  → Envoy: các filter auth → JSON transcoder → router
  → RPC /techtoolbox.TechToolboxService/GetDeviceRawData
  → gRPC service descriptor chọn generated handler
  → _TechToolboxService_GetDeviceRawData_Handler
      → decode protobuf request
      → interceptor chain nếu có
      → srv.(TechToolboxServiceServer).GetDeviceRawData(ctx, req)
  → Handler.GetDeviceRawData
```

Đây là ba việc nối tiếp: chọn backend, đổi dạng request, gọi method Go. Tên giống nhau giữa URL/RPC/hàm không làm các bước tự nối với nhau; cần cấu hình và registration tương ứng.

## 2. URL được gắn với RPC ở đâu?

Code thật — [techtoolbox.proto](/home/viet/apps/maestro-api-gateway/modules/core/techtoolbox/pb/techtoolbox.proto:1):

```protobuf
syntax = "proto3";

package techtoolbox;

option go_package = "./pb";

import "google/api/annotations.proto";
import "google/api/httpbody.proto";
import "google/protobuf/empty.proto";
import "google/protobuf/struct.proto";

service TechToolboxService {
  rpc GetStatus(TechToolboxStatusRequest) returns (TechToolboxStatusResponse) {
    option (google.api.http) = {
      get: "/tech-toolbox/v1/status"
    };
  }

  rpc GetDatasetConfig(google.protobuf.Empty) returns (google.api.HttpBody) {
    option (google.api.http) = {
      get: "/tech-toolbox/v1/datasets/full"
    };
  }

  rpc RegisterDataSession(JSONBodyRequest) returns (google.api.HttpBody) {
    option (google.api.http) = {
      post: "/tech-toolbox/v1/sessions/register"
      body: "body"
    };
  }

  rpc GetDataSubscriptionState(GetDataSubscriptionStateRequest) returns (google.api.HttpBody) {
    option (google.api.http) = {
      get: "/tech-toolbox/v1/devices/{deviceId}/subscription-state"
    };
  }

  rpc GetDeviceRawData(GetDeviceRawDataRequest) returns (google.api.HttpBody) {
    option (google.api.http) = {
      get: "/tech-toolbox/v1/devices/{deviceId}/raw-data"
    };
  }

  rpc KeepAliveDataSession(JSONBodyRequest) returns (google.api.HttpBody) {
    option (google.api.http) = {
      post: "/tech-toolbox/v1/sessions/keep-alive"
      body: "body"
    };
  }

  rpc DeregisterDataSession(JSONBodyRequest) returns (google.api.HttpBody) {
    option (google.api.http) = {
      post: "/tech-toolbox/v1/sessions/deregister"
      body: "body"
    };
  }
}

message TechToolboxStatusRequest {}

message TechToolboxStatusResponse {
  string status = 1;
  string message = 2;
  string traceId = 3;
}

message JSONBodyRequest {
  google.protobuf.Struct body = 1;
}

message GetDataSubscriptionStateRequest {
  string device_id = 1;
}

message GetDeviceRawDataRequest {
  string device_id = 1;
  string json_path = 2;
  optional bool single_layer = 3;
}
```

Annotation của RPC đặt HTTP path. Các query field dựa trên message/descriptor. `single_layer` là `optional bool`, nên request Go giữ được việc caller không gửi field hay chủ động gửi `false`.

Mô tả YAML trong Scalar là contract để tra cứu. Runtime HTTP/gRPC của luồng này còn cần protobuf descriptor và cấu hình Envoy tương ứng; chỉ sửa một tài liệu YAML không tự tạo method đang phục vụ.

## 3. Envoy xử lý gì trước khi gửi đến module?

Code thật — [buildHttpFilters](/home/viet/apps/maestro-api-gateway/modules/infra/control/internal/xds/snapshot.go:1704):

```go
func buildHttpFilters(
	mergedDesc []byte,
	serviceNames []string,
	services []*registry.Service,
	rateLimitEnabled, metricsAggregationEnabled bool,
) []*hcmv3.HttpFilter {
	filters := []*hcmv3.HttpFilter{
		corsFilter(),
		luaFilter(metricsAggregationEnabled, services),
		extAuthzFilter(),
		controlAuthzFilter(),
		tenantLogFilter(),
		faultFilter(),
	}
	if rateLimitEnabled {
		filters = append(filters, rateLimitFilter())
	}
	filters = append(filters,
		grpcJsonTranscoderFilter(mergedDesc, serviceNames),
		routerFilter(),
	)
	return filters
}
```

Code thật — [grpcJsonTranscoderFilter](/home/viet/apps/maestro-api-gateway/modules/infra/control/internal/xds/snapshot.go:1677):

```go
func grpcJsonTranscoderFilter(mergedDesc []byte, serviceNames []string) *hcmv3.HttpFilter {
	return &hcmv3.HttpFilter{
		Name: "envoy.filters.http.grpc_json_transcoder",
		ConfigType: &hcmv3.HttpFilter_TypedConfig{TypedConfig: mustAny(&transcoderv3.GrpcJsonTranscoder{
			DescriptorSet: &transcoderv3.GrpcJsonTranscoder_ProtoDescriptorBin{
				ProtoDescriptorBin: mergedDesc,
			},
			Services:                     serviceNames,
			ConvertGrpcStatus:            true,
			IgnoreUnknownQueryParameters: true,
			PrintOptions: &transcoderv3.GrpcJsonTranscoder_PrintOptions{
				AddWhitespace:              true,
				AlwaysPrintPrimitiveFields: true,
				AlwaysPrintEnumsAsInts:     false,
				PreserveProtoFieldNames:    false,
			},
		})},
	}
}
```

Auth filters đứng trước transcoder; router filter nằm cuối. Khi rate limit được bật thì filter đó cũng được thêm trước transcoder. Filter có thể trả lỗi sớm nên chưa có lời gọi handler trong backend.

Transcoder dùng descriptor đã merge. `ConvertGrpcStatus` cho phép chuyển lỗi gRPC về dạng HTTP; `IgnoreUnknownQueryParameters` đang bật. Vì vậy một query parameter không được nhận diện chưa chắc bị endpoint này từ chối; không áp quy tắc validation của code lab vào production nếu config thực tế khác.

## 4. Registration nối object Handler với gRPC runtime thế nào?

Code thật — [handlers.go](/home/viet/apps/maestro-api-gateway/modules/core/techtoolbox/internal/handlers/handlers.go:1):

```go
package handlers

import (
	"gitlab.com/axon-networks2/maestro-api-gateway/modules/core/pkg/tenant"
	"gitlab.com/axon-networks2/maestro-api-gateway/modules/core/techtoolbox/pb"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"
)

type Handler struct {
	pb.UnimplementedTechToolboxServiceServer
	tracer  trace.Tracer
	routers *tenant.Router
}

func NewHandler(tracer trace.Tracer, routers *tenant.Router) *Handler {
	return &Handler{tracer: tracer, routers: routers}
}

func Register(tracer trace.Tracer, grpcServer *grpc.Server, routers *tenant.Router) {
	pb.RegisterTechToolboxServiceServer(grpcServer, NewHandler(tracer, routers))
}
```

`NewHandler` tạo object có router/tracer. `pb.RegisterTechToolboxServiceServer` đưa object đó cùng service descriptor vào gRPC server. Trong [TechToolboxService_ServiceDesc](/home/viet/apps/maestro-api-gateway/modules/core/techtoolbox/pb/techtoolbox_grpc.pb.go:316), mục `MethodName: "GetDeviceRawData"` trỏ tới generated function dưới đây:

Code thật — [Generated dispatcher cho raw-data](/home/viet/apps/maestro-api-gateway/modules/core/techtoolbox/pb/techtoolbox_grpc.pb.go:259):

```go
func _TechToolboxService_GetDeviceRawData_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetDeviceRawDataRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(TechToolboxServiceServer).GetDeviceRawData(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: TechToolboxService_GetDeviceRawData_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(TechToolboxServiceServer).GetDeviceRawData(ctx, req.(*GetDeviceRawDataRequest))
	}
	return interceptor(ctx, in, info, handler)
}
```

Đây là câu trả lời cụ thể cho “ai gọi method Go?”:

1. `dec(in)` giải mã request thành `GetDeviceRawDataRequest`.
2. Không có interceptor thì gọi trực tiếp method trên `srv`.
3. Có interceptor thì tạo `info.FullMethod`, tạo callback `handler` gọi method Go, rồi đưa callback đó vào interceptor.
4. Chỉ khi interceptor gọi tiếp callback, business handler mới được chạy.

Code này được sinh từ protobuf; bình thường sửa contract rồi sinh lại code, không chỉnh tay dispatcher để thêm một route.

## 5. Interceptor dừng hoặc cho đi tiếp ở đâu?

Code thật — [Guard.Unary](/home/viet/apps/maestro-api-gateway/modules/infra/pkg/backendauth/backendauth.go:592):

```go
func (g *Guard) Unary() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, next grpc.UnaryHandler) (any, error) {
		if exempt(info.FullMethod) {
			return next(ctx, req)
		}
		result := g.check(ctx, info.FullMethod)
		if decideErr := g.decide(ctx, info.FullMethod, result); decideErr != nil {
			return nil, decideErr
		}
		return next(g.withRoles(ctx, result), req)
	}
}
```

`next` đại diện phần xử lý tiếp theo trong chain. Guard có thể trả lỗi từ `decide` mà không gọi `next`; lúc ấy `Handler.GetDeviceRawData` chưa được chạy. Hành vi thực tế còn tùy mode và method exempt, giải thích ở bài 06.

Filter chạy trong Envoy; interceptor chạy trong module Go. Chúng nằm ở hai chương trình khác nhau, dù cùng có thể chặn request trước nghiệp vụ.

## 6. Response quay về HTTP ra sao?

```text
Handler trả HttpBody hoặc gRPC error
  → interceptor trả ngược kết quả
  → gRPC runtime gửi response/status về Envoy
  → transcoder xử lý response
  → HTTP caller nhận body/content type hoặc lỗi
```

Với raw-data, handler dùng `google.api.HttpBody` để trả content type và bytes. Với lỗi, handler trả gRPC status; Envoy thực hiện phần chuyển về HTTP. Trạng thái HTTP caller thấy cần đọc cùng cấu hình gateway, không phải chỉ xem một `return err` trong Go.

Dùng chung một handler cho HTTP và gRPC giảm việc viết hai lần nghiệp vụ. Đổi lại, khi thay contract phải giữ đồng bộ route, descriptor và code backend.

## Tự lần theo — có lời giải

**Câu 1. Chưa thấy span `GetDeviceRawData` mà request đã lỗi thì có thể dừng ở đâu?**

Có thể tại route/cluster, filter auth, transcoder, giải mã gRPC hoặc interceptor. Điểm tạo span nằm bên trong method Go nên lỗi trước đó không xuất hiện như một lần xử lý trong span ấy. Cũng cần kiểm tra việc thu thập trace trước khi coi thiếu span là bằng chứng chắc chắn.

**Câu 2. Vì sao sửa logic trong handler không chữa được mọi HTTP 404?**

Nếu URL không khớp route hoặc descriptor đang cũ, request không đến method đó. Cần kiểm tra mapping URL → RPC và route/cluster trước; thay code sau điểm không được gọi sẽ không đổi kết quả của nhánh lỗi trước đó.

**Câu 3. Tìm được tên RPC rồi thì mở file nào để thấy lời gọi method Go?**

Mở `techtoolbox_grpc.pb.go`, tìm `TechToolboxService_ServiceDesc`, mục method tương ứng và `_TechToolboxService_GetDeviceRawData_Handler`. Lời gọi `srv.(TechToolboxServiceServer).GetDeviceRawData(...)` trong generated callback nối đến object Handler được registration truyền vào.

**Câu 4. Thấy `next` có đồng nghĩa handler chắc chắn chạy không?**

Không. Guard chỉ gọi `next` sau khi kiểm tra cho phép, hoặc ngay ở nhánh exempt. Những interceptor khác trong chain vẫn có thể chặn. Phải lần theo nhánh thực sự được chạy.
