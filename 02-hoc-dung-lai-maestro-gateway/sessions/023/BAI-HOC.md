# Buổi 023 — Multi-module composition, discovery và lifecycle

> **Đặt bài này vào hệ thống:** [business/actors](../../hieu-he-thong/01-business.md) · [system context](../../hieu-he-thong/02-system-context.md) · [đường HTTP/gRPC](../../hieu-he-thong/03-read-flow.md) · [startup/registration](../../hieu-he-thong/06-runtime-operations.md). Các bài này nối actor, kết quả nghiệp vụ và flow thực tế trước khi đi sâu kỹ thuật.

[Epic: E03 — Gateway và nhiều service](../../epics/03-gateway-va-nhieu-service.md) · [Đề bài dự án](../../DE-BAI-DU-AN.md) · [Session trước](../022/BAI-HOC.md) · [Session tiếp](../024/BAI-HOC.md)

## 0. Từ requirement đến bước triển khai này

**Yêu cầu đang giải quyết:** Nhiều module phải build và khởi động được với ownership rõ.

**Người hướng dẫn phân tích:** Build dependency và runtime discovery là hai đồ thị khác nhau; go.work không làm Envoy biết địa chỉ service.

**Quyết định và trade-off:** Một binary dễ chạy; module/process riêng giúp boundary rõ nhưng thêm startup/shutdown. Lab dùng composition nhỏ để thấy cả hai mặt.

**Plan của bước này:** Lập module imports/replace → tạo server public API → compose listeners → register runtime khi cần → readiness → shutdown/join.

**Nghiệm thu và điều cần quan sát:** Build độc lập và lifecycle đúng; registration, module import và readiness không bị coi là cùng một bằng chứng.

Bạn có thể đọc hướng dẫn và code ngay tại [mục 7](#solutions), cùng tests ở phần ví dụ. Mục 6 là phạm vi triển khai để theo dõi, không yêu cầu tự giải trước. Các quyết định mẫu ở đây phục vụ bản học; contract và chính sách production cần đối chiếu riêng.


[Phạm vi triển khai](BAI-HOC.md#exercises) · [Hướng dẫn và code](BAI-HOC.md#solutions) · [Milestone transport](../../MILESTONE-TRANSPORT.md)

Thời lượng gợi ý: 90–130 phút. Go 1.25 trở lên. Lab 017–023 độc lập; chỉ buổi 024 là bộ source transport ghép. Không chép các package solution riêng vào cùng thư mục.

## 1. Learning objectives

Dựng workspace có module composition và core riêng, nối chúng qua generated registration API công khai, và quản lý ownership server/listener khi shutdown. Bạn phân biệt Go module dependency, runtime service discovery và readiness của process.

## 2. Fundamental concepts

Go module xác định import path và dependency graph khi build. go.work chọn các module local khi phát triển. Nó không đăng ký endpoint mạng và không giúp Envoy biết port backend. Ngược lại registration ở buổi 20 là runtime discovery, không thay go.mod. Maestro dùng nhiều module core/infra; lab dựng hai module nhỏ để bạn thực hành cả ranh giới build và process ownership.

Root module chứa Run; module core xuất NewServer và tự đăng ký health service. Root test import core qua public module path có local replace và go.work. Dùng cả replace trong go.mod giúp module root vẫn hiểu dependency local khi GOWORK=off; workspace giúp bạn chạy cả module bằng một lệnh. Không import internal package của repository thật.

Run nhận listener đã mở, nhận grpc.Server đã composition xong và chịu trách nhiệm Serve đến lúc ctx hủy. GracefulStop cho RPC hiện tại kết thúc nhưng có thể chờ vô hạn nếu handler không hợp tác. Timer một giây là budget shutdown của bài; sau đó Stop buộc đóng transport. Chờ goroutine GracefulStop và Serve kết thúc giúp không bỏ tài nguyên sống sau khi hàm trả về.

Readiness nên phản ánh quá trình registration và khả năng phục vụ request, còn process alive chỉ nói vòng lặp chưa chết. Lab này chưa cung cấp readiness HTTP endpoint; milestone kiểm registration riêng và xDS ACK riêng. Root ./... không tự đi vào nested module, nên phải chạy thêm ./core/... khi dùng workspace.

## 3. Mental model

Composition root là người lắp máy: mở tài nguyên, gắn module, rồi đóng theo thứ tự ngược. Module core không tự quyết định đời sống toàn process. go.work là bàn lắp ráp khi compile; registry là danh bạ lúc máy đang chạy.

Integration map: [HTTP snapshot chặng trước](../../UNG-DUNG-HOAN-CHINH.md) xử lý identity→tenant→Service.Get→provider/cache bằng net/http. Buổi 023 bổ sung lớp **Multi-module composition, discovery và lifecycle**; [milestone 024](../../MILESTONE-TRANSPORT.md) dùng cơ chế này trên đường HTTP→Envoy→gRPC hoặc đường registration→xDS. Điểm nối nghiệp vụ là DeviceServer.Lookup; bài lab riêng không tự động cài vào process tích hợp.

## 4. Worked examples

Test mở bufconn, tạo server từ core.NewServer, gọi Run trong goroutine, hủy context rồi đợi kết quả bằng timeout ngoài. Nó kiểm shutdown bounded và ownership cơ bản; nó không thay test in-flight RPC quá hạn. Xem core/go.mod để thấy module độc lập thật, không chỉ hai package cùng module được gọi là multi-module.

File `lifecycle_test.go` dưới đây chạy cùng implementation đầy đủ trong lời giải; các imports là thư viện thật.

```go
package transport

import (
	"context"
	"example.com/learn/transport-core"
	"google.golang.org/grpc/test/bufconn"
	"testing"
	"time"
)

func TestRun(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- Run(ctx, bufconn.Listen(1024), core.NewServer()) }()
	cancel()
	select {
	case e := <-done:
		if e != nil {
			t.Fatal(e)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("leaked server")
	}
}
```

## 5. Why & Trade-offs

Nhiều module cho phép ranh giới dependency và release riêng, nhưng làm versioning/generated contracts khó hơn. Với milestone học transport, một public module được dùng để giảm copy; module bridge foundation riêng vẫn chứng minh composition giữa chặng. Tách process tăng fault isolation nhưng thêm discovery, retry và health transitions.

<a id="exercises"></a>

## 6. Phạm vi triển khai và tiêu chí nghiệm thu

[Phạm vi triển khai](BAI-HOC.md#exercises) · [Hướng dẫn và code](BAI-HOC.md#solutions) · [Milestone transport](../../MILESTONE-TRANSPORT.md)

Tạo root go.mod, go.work và core/go.mod đúng lời giải. Core.NewServer đăng ký generated health API thật; root Run sở hữu Serve/shutdown có grace budget. Test cả hai module bằng workspace. Giải thích discovery registration nằm ở đâu trong 24, và vì sao go.work không làm backend tự xuất hiện trong Envoy.

Nếu muốn chạy, tạo thư mục trống riêng và lấy implementation từ mục 7 theo đúng tên file. Có thể đọc code ngay để theo dõi cách dựng. Giữ nguyên acceptance test ở bài học. Không import module private của Maestro, không đọc `.env` và không gộp lab độc lập với snapshot trước.

Các bước thực hành:

1. Ghi input/output, invariants và lỗi cần từ chối bằng một bảng ngắn.
2. Tạo `go.mod`, imports và types bằng các thư viện trong bài; dùng test bài học làm acceptance test.
3. Chạy test và giải thích từng failure trước khi đổi code. Phải giữ cả negative cases.
4. Đối chiếu integration map trong bài học: thay đổi nằm trên request path hay control path? Ai sở hữu tài nguyên và ai hủy context?
5. Ghi bằng chứng đã chạy, giới hạn chưa chạy, và một trade-off bạn chấp nhận.

Tiêu chí hoàn thành: source đủ compile, test có assertion về hành vi và lỗi, không bỏ qua lỗi setup, không dùng fixture identity như authentication thật. Buổi 024 cần phân biệt codegen, bufconn, snapshot validation và HTTP xuyên Envoy.

Integration map: [HTTP snapshot chặng trước](../../UNG-DUNG-HOAN-CHINH.md) xử lý identity→tenant→Service.Get→provider/cache bằng net/http. Buổi 023 bổ sung lớp **Multi-module composition, discovery và lifecycle**; [milestone 024](../../MILESTONE-TRANSPORT.md) dùng cơ chế này trên đường HTTP→Envoy→gRPC hoặc đường registration→xDS. Điểm nối nghiệp vụ là DeviceServer.Lookup; bài lab riêng không tự động cài vào process tích hợp.

<a id="solutions"></a>

## 7. Hướng dẫn triển khai và code đầy đủ

Mở phần dưới để theo dõi cách triển khai, code và tests ngay trong buổi học. Tự làm lại là tùy chọn; bạn không cần giải bài trước khi xem hướng dẫn.

<details>
<summary>Mở hướng dẫn triển khai và code đầy đủ</summary>

<!-- BEGIN SOLUTIONS -->

[Phạm vi triển khai](BAI-HOC.md#exercises) · [Hướng dẫn và code](BAI-HOC.md#solutions) · [Milestone transport](../../MILESTONE-TRANSPORT.md)

Integration map: [HTTP snapshot chặng trước](../../UNG-DUNG-HOAN-CHINH.md) xử lý identity→tenant→Service.Get→provider/cache bằng net/http. Buổi 023 bổ sung lớp **Multi-module composition, discovery và lifecycle**; [milestone 024](../../MILESTONE-TRANSPORT.md) dùng cơ chế này trên đường HTTP→Envoy→gRPC hoặc đường registration→xDS. Điểm nối nghiệp vụ là DeviceServer.Lookup; bài lab riêng không tự động cài vào process tích hợp.

Tạo thư mục lab riêng và lưu tất cả file sau theo đúng tên. Không chép code fence. Các bài dùng cùng bộ phiên bản transport đã pin để dễ đối chiếu; go.mod có thể giữ dependency chưa dùng ở một lab nhỏ. `go.sum` được Go sinh khi tải dependency công khai.

```sh
go mod download
go test -race -count=1 ./... ./core/...
```

#### `core/go.mod`

```text
module example.com/learn/transport-core

go 1.25.0

require google.golang.org/grpc v1.83.2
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

require example.com/learn/transport-core v0.0.0
replace example.com/learn/transport-core => ./core
```

#### `core/server.go`

```go
package core
import("google.golang.org/grpc";"google.golang.org/grpc/health";hp "google.golang.org/grpc/health/grpc_health_v1")
func NewServer()*grpc.Server{s:=grpc.NewServer();h:=health.NewServer();h.SetServingStatus("core",hp.HealthCheckResponse_SERVING);hp.RegisterHealthServer(s,h);return s}
```

#### `go.work`

```text
go 1.25.0

use (
 .
 ./core
)
```

#### `lifecycle.go`

```go
package transport

import (
	"context"
	"errors"
	"google.golang.org/grpc"
	"net"
	"time"
)

// Run owns listener and gRPC server. Caller owns cancelling ctx.
func Run(ctx context.Context, l net.Listener, s *grpc.Server) error {
	done := make(chan error, 1)
	go func() { done <- s.Serve(l) }()
	select {
	case e := <-done:
		if errors.Is(e, grpc.ErrServerStopped) {
			return nil
		}
		return e
	case <-ctx.Done():
		drained := make(chan struct{})
		go func() { s.GracefulStop(); close(drained) }()
		timer := time.NewTimer(time.Second)
		defer timer.Stop()
		select {
		case <-drained:
		case <-timer.C:
			s.Stop()
			<-drained
		}
		e := <-done
		if errors.Is(e, grpc.ErrServerStopped) {
			return nil
		}
		return e
	}
}
```

#### `lifecycle_test.go`

```go
package transport

import (
	"context"
	"example.com/learn/transport-core"
	"google.golang.org/grpc/test/bufconn"
	"testing"
	"time"
)

func TestRun(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- Run(ctx, bufconn.Listen(1024), core.NewServer()) }()
	cancel()
	select {
	case e := <-done:
		if e != nil {
			t.Fatal(e)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("leaked server")
	}
}
```

Cách đọc lời giải: tìm invariant ở entry point, lần theo nhánh lỗi trước nhánh thành công, rồi đối chiếu test. Test dùng thư viện runtime thực; mỗi lab vẫn chỉ chứng minh phạm vi được mô tả trong bài học.

Đã chạy tại môi trường biên soạn: Go 1.26.5, `go test -race -count=1`; dependency lấy từ cache công khai bằng GOPROXY=off và GOSUMDB=off chỉ cho lần kiểm offline. Lệnh học viên bình thường giữ checksum database mặc định. Không suy từ bufconn/validator ra việc đã chạy Envoy, TLS hoặc môi trường production.

<!-- END SOLUTIONS -->

</details>
