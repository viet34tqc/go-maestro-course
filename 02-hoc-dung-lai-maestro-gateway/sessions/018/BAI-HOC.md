# Buổi 018 — gRPC thật: registration, interceptor và deadline

> **Đặt bài này vào hệ thống:** [business/actors](../../hieu-he-thong/01-business.md) · [system context](../../hieu-he-thong/02-system-context.md) · [đường HTTP/gRPC](../../hieu-he-thong/03-read-flow.md) · [startup/registration](../../hieu-he-thong/06-runtime-operations.md). Các bài này nối actor, kết quả nghiệp vụ và flow thực tế trước khi đi sâu kỹ thuật.

[Epic: E03 — Gateway và nhiều service](../../epics/03-gateway-va-nhieu-service.md) · [Đề bài dự án](../../DE-BAI-DU-AN.md) · [Session trước](../017/BAI-HOC.md) · [Session tiếp](../019/BAI-HOC.md)

## 0. Từ requirement đến bước triển khai này

**Yêu cầu đang giải quyết:** Backend phải nhận RPC, xử lý deadline và có boundary chung cho cross-cutting logic.

**Người hướng dẫn phân tích:** Use case đã có; server gRPC thêm registration, metadata/interceptor và quản lý lifetime request.

**Quyết định và trade-off:** Copy checks vào mỗi RPC dễ lệch; interceptor tập trung policy chung, đổi lại phải xác định đúng thứ tự. Business validation vẫn ở use case.

**Plan của bước này:** Tạo server/service → register → thêm interceptor/deadline → gọi client test → kiểm status/cancel → stop server.

**Nghiệm thu và điều cần quan sát:** RPC registration đúng; deadline và metadata đi đúng đường. Bufconn pass chưa chứng minh HTTP xuyên Envoy.

Bạn có thể đọc hướng dẫn và code ngay tại [mục 7](#solutions), cùng tests ở phần ví dụ. Mục 6 là phạm vi triển khai để theo dõi, không yêu cầu tự giải trước. Các quyết định mẫu ở đây phục vụ bản học; contract và chính sách production cần đối chiếu riêng.


[Phạm vi triển khai](BAI-HOC.md#exercises) · [Hướng dẫn và code](BAI-HOC.md#solutions) · [Milestone transport](../../MILESTONE-TRANSPORT.md)

Thời lượng gợi ý: 90–130 phút. Go 1.25 trở lên. Lab 017–023 độc lập; chỉ buổi 024 là bộ source transport ghép. Không chép các package solution riêng vào cùng thư mục.

## 1. Learning objectives

Dựng grpc.Server, gọi generated client qua HTTP/2 transport của grpc-go với bufconn, kiểm metadata, status code và deadline. Bạn tách được application failure khỏi transport failure và giải thích được vì sao interceptor kiểm tenant header chưa phải authentication.

## 2. Fundamental concepts

gRPC method có tên đầy đủ như /grpc.health.v1.Health/Check. RegisterHealthServer gắn implementation với service descriptor vào server; tạo Health struct mà quên đăng ký sẽ nhận Unimplemented. Generated client marshals protobuf, grpc-go quản lý framing, connection state và deadline propagation. bufconn thay socket TCP bằng listener trong bộ nhớ; serialization và gRPC machinery vẫn hoạt động.

Unary interceptor nhận context, request, method info và handler kế tiếp. Nó có thể dừng request trước handler bằng status.Error. Metadata khác HTTP header trong code Go: outgoing metadata nằm trên client context, incoming metadata được server đọc từ context mới. Nhiều giá trị cùng tên có thể tồn tại, nên `Get()[0]` mà không kiểm tra độ dài dễ bỏ qua header ambiguity.

Deadline là một thời điểm kết thúc ngân sách, không phải lệnh cưỡng chế goroutine dừng. Client trả DeadlineExceeded; handler vẫn phải quan sát ctx.Done và dừng công việc. Status NotFound mô tả ứng dụng không có service, Unauthenticated mô tả thiếu danh tính đáng tin cậy, còn Unavailable thường thuộc khả năng kết nối. Đừng chuyển mọi error thành Internal hoặc retry mọi status.

Lab dùng generated health API chính thức để tập trung vào transport. Điều đó không có nghĩa ứng dụng nghiệp vụ dùng Health thay DeviceService; buổi 24 thay API bằng codegen của chính mình. insecure.NewCredentials chỉ thích hợp vì bufconn không rời process, không chứng minh đã cấu hình TLS.

## 3. Mental model

Một cuộc gọi có ba lớp: protobuf message, gRPC procedure và transport. Interceptor là trạm kiểm tra ở ranh giới procedure. Nó không tự biến một chuỗi tự khai thành principal. Chỉ khi upstream đã xác minh identity và hop đến backend được bảo vệ, tenant metadata mới có thể được tin.

Integration map: [HTTP snapshot chặng trước](../../UNG-DUNG-HOAN-CHINH.md) xử lý identity→tenant→Service.Get→provider/cache bằng net/http. Buổi 018 bổ sung lớp **gRPC thật: registration, interceptor và deadline**; [milestone 024](../../MILESTONE-TRANSPORT.md) dùng cơ chế này trên đường HTTP→Envoy→gRPC hoặc đường registration→xDS. Điểm nối nghiệp vụ là DeviceServer.Lookup; bài lab riêng không tự động cài vào process tích hợp.

## 4. Worked examples

Test gọi thiếu metadata, gọi service hợp lệ, gọi service không có, rồi gọi handler chờ context bằng budget ngắn. Thứ tự này tách registration khỏi validation và cancellation. Hàm Check chờ ctx.Done thay vì time.Sleep nên server hợp tác với cancellation; test giới hạn toàn bộ request bằng context cha một giây.

File `grpc_test.go` dưới đây chạy cùng implementation đầy đủ trong lời giải; các imports là thư viện thật.

```go
package transport

import (
	"context"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
	"net"
	"testing"
	"time"
)

func TestGRPC(t *testing.T) {
	l := bufconn.Listen(1 << 20)
	s := grpc.NewServer(grpc.UnaryInterceptor(Tenant))
	healthpb.RegisterHealthServer(s, Health{})
	done := make(chan error, 1)
	go func() { done <- s.Serve(l) }()
	t.Cleanup(func() { s.Stop(); l.Close(); <-done })
	c, e := grpc.NewClient("passthrough:///memory", grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return l.Dial() }))
	if e != nil {
		t.Fatal(e)
	}
	defer c.Close()
	client := healthpb.NewHealthClient(c)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if _, e = client.Check(ctx, &healthpb.HealthCheckRequest{Service: "course"}); status.Code(e) != codes.Unauthenticated {
		t.Fatal(e)
	}
	ctx = metadata.NewOutgoingContext(ctx, metadata.Pairs("x-tenant-id", "tenant-a"))
	r, e := client.Check(ctx, &healthpb.HealthCheckRequest{Service: "course"})
	if e != nil || r.Status != healthpb.HealthCheckResponse_SERVING {
		t.Fatal(r, e)
	}
	if _, e = client.Check(ctx, &healthpb.HealthCheckRequest{Service: "missing"}); status.Code(e) != codes.NotFound {
		t.Fatal(e)
	}
	short, stop := context.WithTimeout(ctx, 20*time.Millisecond)
	defer stop()
	if _, e = client.Check(short, &healthpb.HealthCheckRequest{Service: "slow"}); status.Code(e) != codes.DeadlineExceeded {
		t.Fatal(e)
	}
}
```

## 5. Why & Trade-offs

Unary interceptor gọn và dùng chung được, nhưng streaming RPC cần stream interceptor riêng. Một connection nên được tái sử dụng; tạo connection mỗi request làm mất lợi ích HTTP/2 và tăng churn. Test deadline không dùng ngưỡng đo tốc độ CPU; nó kiểm status và có timeout ngoài để tránh treo suite.

<a id="exercises"></a>

## 6. Phạm vi triển khai và tiêu chí nghiệm thu

[Phạm vi triển khai](BAI-HOC.md#exercises) · [Hướng dẫn và code](BAI-HOC.md#solutions) · [Milestone transport](../../MILESTONE-TRANSPORT.md)

Cài Tenant interceptor và Health.Check. Chạy real generated client qua bufconn; không gọi thẳng method để thay integration test. Từ chối metadata vắng, trả Serving cho course, NotFound cho tên khác và DeadlineExceeded cho slow. Ghi rõ tenant-a là dữ liệu fixture, không phải identity đã xác minh.

Nếu muốn chạy, tạo thư mục trống riêng và lấy implementation từ mục 7 theo đúng tên file. Có thể đọc code ngay để theo dõi cách dựng. Giữ nguyên acceptance test ở bài học. Không import module private của Maestro, không đọc `.env` và không gộp lab độc lập với snapshot trước.

Các bước thực hành:

1. Ghi input/output, invariants và lỗi cần từ chối bằng một bảng ngắn.
2. Tạo `go.mod`, imports và types bằng các thư viện trong bài; dùng test bài học làm acceptance test.
3. Chạy test và giải thích từng failure trước khi đổi code. Phải giữ cả negative cases.
4. Đối chiếu integration map trong bài học: thay đổi nằm trên request path hay control path? Ai sở hữu tài nguyên và ai hủy context?
5. Ghi bằng chứng đã chạy, giới hạn chưa chạy, và một trade-off bạn chấp nhận.

Tiêu chí hoàn thành: source đủ compile, test có assertion về hành vi và lỗi, không bỏ qua lỗi setup, không dùng fixture identity như authentication thật. Buổi 024 cần phân biệt codegen, bufconn, snapshot validation và HTTP xuyên Envoy.

Integration map: [HTTP snapshot chặng trước](../../UNG-DUNG-HOAN-CHINH.md) xử lý identity→tenant→Service.Get→provider/cache bằng net/http. Buổi 018 bổ sung lớp **gRPC thật: registration, interceptor và deadline**; [milestone 024](../../MILESTONE-TRANSPORT.md) dùng cơ chế này trên đường HTTP→Envoy→gRPC hoặc đường registration→xDS. Điểm nối nghiệp vụ là DeviceServer.Lookup; bài lab riêng không tự động cài vào process tích hợp.

<a id="solutions"></a>

## 7. Hướng dẫn triển khai và code đầy đủ

Mở phần dưới để theo dõi cách triển khai, code và tests ngay trong buổi học. Tự làm lại là tùy chọn; bạn không cần giải bài trước khi xem hướng dẫn.

<details>
<summary>Mở hướng dẫn triển khai và code đầy đủ</summary>

<!-- BEGIN SOLUTIONS -->

[Phạm vi triển khai](BAI-HOC.md#exercises) · [Hướng dẫn và code](BAI-HOC.md#solutions) · [Milestone transport](../../MILESTONE-TRANSPORT.md)

Integration map: [HTTP snapshot chặng trước](../../UNG-DUNG-HOAN-CHINH.md) xử lý identity→tenant→Service.Get→provider/cache bằng net/http. Buổi 018 bổ sung lớp **gRPC thật: registration, interceptor và deadline**; [milestone 024](../../MILESTONE-TRANSPORT.md) dùng cơ chế này trên đường HTTP→Envoy→gRPC hoặc đường registration→xDS. Điểm nối nghiệp vụ là DeviceServer.Lookup; bài lab riêng không tự động cài vào process tích hợp.

Tạo thư mục lab riêng và lưu tất cả file sau theo đúng tên. Không chép code fence. Các bài dùng cùng bộ phiên bản transport đã pin để dễ đối chiếu; go.mod có thể giữ dependency chưa dùng ở một lab nhỏ. `go.sum` được Go sinh khi tải dependency công khai.

```sh
go mod download
go test -mod=mod -race -count=1 ./...
```

#### `go.mod`

```text
module example.com/learn/maestro-transport

go 1.25.0

require (
	github.com/envoyproxy/go-control-plane v0.14.0
	github.com/envoyproxy/go-control-plane/envoy v1.37.0
	google.golang.org/grpc v1.83.2
	google.golang.org/protobuf v1.36.12
	gopkg.in/yaml.v3 v3.0.1
)

require (
	golang.org/x/net v0.58.0 // indirect
	golang.org/x/sys v0.47.0 // indirect
	golang.org/x/text v0.41.0 // indirect
)

require (
 google.golang.org/genproto/googleapis/api v0.0.0-20260825221802-da73d73af1c5
 google.golang.org/genproto/googleapis/rpc v0.0.0-20260825221802-da73d73af1c5
)
```

#### `grpc.go`

```go
package transport

import (
	"context"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func Tenant(ctx context.Context, req any, info *grpc.UnaryServerInfo, next grpc.UnaryHandler) (any, error) {
	md, _ := metadata.FromIncomingContext(ctx)
	values := md.Get("x-tenant-id")
	if len(values) != 1 || values[0] != "tenant-a" {
		return nil, status.Error(codes.Unauthenticated, "trusted tenant required")
	}
	return next(ctx, req)
}

type Health struct {
	healthpb.UnimplementedHealthServer
}

func (Health) Check(ctx context.Context, r *healthpb.HealthCheckRequest) (*healthpb.HealthCheckResponse, error) {
	if r.Service == "slow" {
		<-ctx.Done()
		return nil, status.FromContextError(ctx.Err()).Err()
	}
	if r.Service != "course" {
		return nil, status.Error(codes.NotFound, "service")
	}
	return &healthpb.HealthCheckResponse{Status: healthpb.HealthCheckResponse_SERVING}, nil
}
```

#### `grpc_test.go`

```go
package transport

import (
	"context"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
	"net"
	"testing"
	"time"
)

func TestGRPC(t *testing.T) {
	l := bufconn.Listen(1 << 20)
	s := grpc.NewServer(grpc.UnaryInterceptor(Tenant))
	healthpb.RegisterHealthServer(s, Health{})
	done := make(chan error, 1)
	go func() { done <- s.Serve(l) }()
	t.Cleanup(func() { s.Stop(); l.Close(); <-done })
	c, e := grpc.NewClient("passthrough:///memory", grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return l.Dial() }))
	if e != nil {
		t.Fatal(e)
	}
	defer c.Close()
	client := healthpb.NewHealthClient(c)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if _, e = client.Check(ctx, &healthpb.HealthCheckRequest{Service: "course"}); status.Code(e) != codes.Unauthenticated {
		t.Fatal(e)
	}
	ctx = metadata.NewOutgoingContext(ctx, metadata.Pairs("x-tenant-id", "tenant-a"))
	r, e := client.Check(ctx, &healthpb.HealthCheckRequest{Service: "course"})
	if e != nil || r.Status != healthpb.HealthCheckResponse_SERVING {
		t.Fatal(r, e)
	}
	if _, e = client.Check(ctx, &healthpb.HealthCheckRequest{Service: "missing"}); status.Code(e) != codes.NotFound {
		t.Fatal(e)
	}
	short, stop := context.WithTimeout(ctx, 20*time.Millisecond)
	defer stop()
	if _, e = client.Check(short, &healthpb.HealthCheckRequest{Service: "slow"}); status.Code(e) != codes.DeadlineExceeded {
		t.Fatal(e)
	}
}
```

Cách đọc lời giải: tìm invariant ở entry point, lần theo nhánh lỗi trước nhánh thành công, rồi đối chiếu test. Test dùng thư viện runtime thực; mỗi lab vẫn chỉ chứng minh phạm vi được mô tả trong bài học.

Đã chạy tại môi trường biên soạn: Go 1.26.5, `go test -race -count=1`; dependency lấy từ cache công khai bằng GOPROXY=off và GOSUMDB=off chỉ cho lần kiểm offline. Lệnh học viên bình thường giữ checksum database mặc định. Không suy từ bufconn/validator ra việc đã chạy Envoy, TLS hoặc môi trường production.

<!-- END SOLUTIONS -->

</details>
