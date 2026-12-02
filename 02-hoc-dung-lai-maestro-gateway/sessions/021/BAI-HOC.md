# Buổi 021 — xDS thật: snapshots, ADS và ACK/NACK

> **Đặt bài này vào hệ thống:** [business/actors](../../hieu-he-thong/01-business.md) · [system context](../../hieu-he-thong/02-system-context.md) · [đường HTTP/gRPC](../../hieu-he-thong/03-read-flow.md) · [startup/registration](../../hieu-he-thong/06-runtime-operations.md). Các bài này nối actor, kết quả nghiệp vụ và flow thực tế trước khi đi sâu kỹ thuật.

[Epic: E03 — Gateway và nhiều service](../../epics/03-gateway-va-nhieu-service.md) · [Đề bài dự án](../../DE-BAI-DU-AN.md) · [Session trước](../020/BAI-HOC.md) · [Session tiếp](../022/BAI-HOC.md)

## 0. Từ requirement đến bước triển khai này

**Yêu cầu đang giải quyết:** Cập nhật cấu hình traffic cần biết bản nào được gửi và bản nào được chấp nhận.

**Người hướng dẫn phân tích:** Publication là desired state; ACK/NACK và nonce giúp quan sát phản hồi discovery của client.

**Quyết định và trade-off:** Restart với config tĩnh đơn giản; xDS tránh một số restart config nhưng thêm state/version và failure mode. Lab dùng thư viện xDS thật để thấy protocol.

**Plan của bước này:** Tạo resource/snapshot → validate → gắn node/version → phục vụ ADS → đọc response/nonce → theo dõi ACK/NACK.

**Nghiệm thu và điều cần quan sát:** Snapshot hợp lệ và stream test đúng; ACK từ test client chưa chứng minh Envoy thật áp config.

Bạn có thể đọc hướng dẫn và code ngay tại [mục 7](#solutions), cùng tests ở phần ví dụ. Mục 6 là phạm vi triển khai để theo dõi, không yêu cầu tự giải trước. Các quyết định mẫu ở đây phục vụ bản học; contract và chính sách production cần đối chiếu riêng.


[Phạm vi triển khai](BAI-HOC.md#exercises) · [Hướng dẫn và code](BAI-HOC.md#solutions) · [Milestone transport](../../MILESTONE-TRANSPORT.md)

Thời lượng gợi ý: 90–130 phút. Go 1.25 trở lên. Lab 017–023 độc lập; chỉ buổi 024 là bộ source transport ghép. Không chép các package solution riêng vào cùng thư mục.

## 1. Learning objectives

Tạo cachev3.Snapshot thật chứa Cluster protobuf, phục vụ ADS qua grpc-go và quan sát DiscoveryRequest/Response. Bạn phân biệt desired version, accepted version, nonce, ACK và NACK, đồng thời không nhầm một fake client ACK với việc Envoy đã áp dụng cấu hình.

## 2. Fundamental concepts

go-control-plane cung cấp cache và server xDS, không phải một Envoy chạy trong Go. NewSnapshot đóng gói resource theo type URL; SetSnapshot gắn snapshot với node key. Server.NewServer phục vụ giao thức discovery. Cluster ở đây là Envoy v3 protobuf có endpoint STATIC và HTTP/2, không phải map route tự chế.

State-of-the-world xDS trả version_info và nonce trong DiscoveryResponse. Client gửi request tiếp theo cùng response_nonce để xác nhận response cụ thể. ACK không có error_detail, version_info phản ánh version đã chấp nhận. NACK có error_detail, response_nonce trỏ response bị từ chối, version_info thường vẫn là version tốt cuối cùng. Nonce không phải version ứng dụng; version không tự tăng khi bạn sửa registry, control plane phải đặt giá trị mới.

Snapshot.Consistent kiểm một số quan hệ tham chiếu giữa các tài nguyên, chẳng hạn EDS hoặc RDS khi được dùng. Nó không gọi mạng, không kiểm backend healthy và không thay toàn bộ Envoy validation. Snapshot chỉ chứa STATIC cluster trong lab không cần EDS. Bản ghép 24 thêm listener và inline route, nên không khai RDS resource mà không cung cấp route tương ứng.

Callbacks giúp quan sát ACK/NACK nhưng phải nhanh vì chạy trên đường xử lý stream. Test dùng channel có buffer và số event giới hạn. Log production nên tránh in dữ liệu identity nhạy cảm; ví dụ chỉ in type/version/nonce/error. Control plane thường giữ last known good thay vì coi SetSnapshot thành công là rollout thành công.

## 3. Mental model

Control plane xuất bản đề nghị cấu hình. Envoy trả biên nhận đã hiểu hoặc từ chối. Bưu điện phát thư thành công khác người nhận đọc và áp dụng thư. Test dưới đóng vai một client biết giao thức; nó không có bộ validator của Envoy.

Integration map: [HTTP snapshot chặng trước](../../UNG-DUNG-HOAN-CHINH.md) xử lý identity→tenant→Service.Get→provider/cache bằng net/http. Buổi 021 bổ sung lớp **xDS thật: snapshots, ADS và ACK/NACK**; [milestone 024](../../MILESTONE-TRANSPORT.md) dùng cơ chế này trên đường HTTP→Envoy→gRPC hoặc đường registration→xDS. Điểm nối nghiệp vụ là DeviceServer.Lookup; bài lab riêng không tự động cài vào process tích hợp.

## 4. Worked examples

Test mở ADS stream thật qua bufconn, đăng ký ClusterType cho node course-envoy, nhận v1, gửi ACK đúng nonce, xuất bản v2 rồi gửi NACK mô phỏng giữ accepted version v1. Callback xác nhận message qua stream. Khi không có Envoy binary, đây là mức bằng chứng mạnh hơn một struct fake nhưng vẫn là protocol test.

File `snapshot_test.go` dưới đây chạy cùng implementation đầy đủ trong lời giải; các imports là thư viện thật.

```go
package transport

import (
	"context"
	core "github.com/envoyproxy/go-control-plane/envoy/config/core/v3"
	discovery "github.com/envoyproxy/go-control-plane/envoy/service/discovery/v3"
	cache "github.com/envoyproxy/go-control-plane/pkg/cache/v3"
	resource "github.com/envoyproxy/go-control-plane/pkg/resource/v3"
	server "github.com/envoyproxy/go-control-plane/pkg/server/v3"
	rpcstatus "google.golang.org/genproto/googleapis/rpc/status"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
	"net"
	"testing"
	"time"
)

func TestADS(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	snapshots := cache.NewSnapshotCache(true, cache.IDHash{}, nil)
	s, e := BuildSnapshot("v1")
	if e != nil {
		t.Fatal(e)
	}
	if e = snapshots.SetSnapshot(ctx, "course-envoy", s); e != nil {
		t.Fatal(e)
	}
	events := make(chan *discovery.DiscoveryRequest, 8)
	callbacks := server.CallbackFuncs{StreamRequestFunc: func(_ int64, r *discovery.DiscoveryRequest) error { events <- r; return nil }}
	gs := grpc.NewServer()
	discovery.RegisterAggregatedDiscoveryServiceServer(gs, server.NewServer(ctx, snapshots, callbacks))
	l := bufconn.Listen(1 << 20)
	done := make(chan error, 1)
	go func() { done <- gs.Serve(l) }()
	defer func() { gs.Stop(); l.Close(); <-done }()
	c, e := grpc.NewClient("passthrough:///ads", grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return l.Dial() }))
	if e != nil {
		t.Fatal(e)
	}
	defer c.Close()
	stream, e := discovery.NewAggregatedDiscoveryServiceClient(c).StreamAggregatedResources(ctx)
	if e != nil {
		t.Fatal(e)
	}
	send := func(r *discovery.DiscoveryRequest) {
		t.Helper()
		if e := stream.Send(r); e != nil {
			t.Fatal(e)
		}
	}
	node := &core.Node{Id: "course-envoy"}
	send(&discovery.DiscoveryRequest{Node: node, TypeUrl: resource.ClusterType})
	response, e := stream.Recv()
	if e != nil || response.VersionInfo != "v1" || len(response.Resources) != 1 {
		t.Fatal(response, e)
	}
	<-events
	send(&discovery.DiscoveryRequest{Node: node, TypeUrl: resource.ClusterType, VersionInfo: "v1", ResponseNonce: response.Nonce})
	select {
	case r := <-events:
		if r.ErrorDetail != nil || r.ResponseNonce != response.Nonce {
			t.Fatal(r)
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	next, e := BuildSnapshot("v2")
	if e != nil {
		t.Fatal(e)
	}
	if e = snapshots.SetSnapshot(ctx, node.Id, next); e != nil {
		t.Fatal(e)
	}
	response, e = stream.Recv()
	if e != nil || response.VersionInfo != "v2" {
		t.Fatal(response, e)
	}
	send(&discovery.DiscoveryRequest{Node: node, TypeUrl: resource.ClusterType, VersionInfo: "v1", ResponseNonce: response.Nonce, ErrorDetail: &rpcstatus.Status{Code: 3, Message: "simulated invalid resource"}})
	select {
	case r := <-events:
		if r.ErrorDetail == nil || r.VersionInfo != "v1" {
			t.Fatal(r)
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	// This is a protocol-level simulated NACK, not an Envoy validation run.
}
```

## 5. Why & Trade-offs

SotW dễ hiểu nhưng gửi toàn bộ nhóm resource khi đổi version; Delta giảm dữ liệu với hệ lớn nhưng có state phức tạp hơn. Cache Consistent giúp bắt lỗi sớm, còn rollout an toàn cần telemetry ACK/NACK theo node và resource type. Không dùng ACK của CDS để suy ra LDS cũng đã nhận.

<a id="exercises"></a>

## 6. Phạm vi triển khai và tiêu chí nghiệm thu

[Phạm vi triển khai](BAI-HOC.md#exercises) · [Hướng dẫn và code](BAI-HOC.md#solutions) · [Milestone transport](../../MILESTONE-TRANSPORT.md)

Dùng cachev3.NewSnapshot, SetSnapshot và serverv3.NewServer. Test ADS qua generated Discovery client, kiểm v1/ACK rồi v2/NACK với accepted v1. Không gọi trực tiếp callback để giả stream. Ghi rõ NACK là mô phỏng bởi test client và chưa chứng minh Envoy từ chối resource cụ thể.

Nếu muốn chạy, tạo thư mục trống riêng và lấy implementation từ mục 7 theo đúng tên file. Có thể đọc code ngay để theo dõi cách dựng. Giữ nguyên acceptance test ở bài học. Không import module private của Maestro, không đọc `.env` và không gộp lab độc lập với snapshot trước.

Các bước thực hành:

1. Ghi input/output, invariants và lỗi cần từ chối bằng một bảng ngắn.
2. Tạo `go.mod`, imports và types bằng các thư viện trong bài; dùng test bài học làm acceptance test.
3. Chạy test và giải thích từng failure trước khi đổi code. Phải giữ cả negative cases.
4. Đối chiếu integration map trong bài học: thay đổi nằm trên request path hay control path? Ai sở hữu tài nguyên và ai hủy context?
5. Ghi bằng chứng đã chạy, giới hạn chưa chạy, và một trade-off bạn chấp nhận.

Tiêu chí hoàn thành: source đủ compile, test có assertion về hành vi và lỗi, không bỏ qua lỗi setup, không dùng fixture identity như authentication thật. Buổi 024 cần phân biệt codegen, bufconn, snapshot validation và HTTP xuyên Envoy.

Integration map: [HTTP snapshot chặng trước](../../UNG-DUNG-HOAN-CHINH.md) xử lý identity→tenant→Service.Get→provider/cache bằng net/http. Buổi 021 bổ sung lớp **xDS thật: snapshots, ADS và ACK/NACK**; [milestone 024](../../MILESTONE-TRANSPORT.md) dùng cơ chế này trên đường HTTP→Envoy→gRPC hoặc đường registration→xDS. Điểm nối nghiệp vụ là DeviceServer.Lookup; bài lab riêng không tự động cài vào process tích hợp.

<a id="solutions"></a>

## 7. Hướng dẫn triển khai và code đầy đủ

Mở phần dưới để theo dõi cách triển khai, code và tests ngay trong buổi học. Tự làm lại là tùy chọn; bạn không cần giải bài trước khi xem hướng dẫn.

<details>
<summary>Mở hướng dẫn triển khai và code đầy đủ</summary>

<!-- BEGIN SOLUTIONS -->

[Phạm vi triển khai](BAI-HOC.md#exercises) · [Hướng dẫn và code](BAI-HOC.md#solutions) · [Milestone transport](../../MILESTONE-TRANSPORT.md)

Integration map: [HTTP snapshot chặng trước](../../UNG-DUNG-HOAN-CHINH.md) xử lý identity→tenant→Service.Get→provider/cache bằng net/http. Buổi 021 bổ sung lớp **xDS thật: snapshots, ADS và ACK/NACK**; [milestone 024](../../MILESTONE-TRANSPORT.md) dùng cơ chế này trên đường HTTP→Envoy→gRPC hoặc đường registration→xDS. Điểm nối nghiệp vụ là DeviceServer.Lookup; bài lab riêng không tự động cài vào process tích hợp.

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
	cel.dev/expr v0.25.2 // indirect
	github.com/cncf/xds/go v0.0.0-20260202195803-dba9d589def2 // indirect
	github.com/envoyproxy/go-control-plane/ratelimit v0.1.0 // indirect
	github.com/envoyproxy/protoc-gen-validate v1.3.3 // indirect
	golang.org/x/net v0.58.0 // indirect
	golang.org/x/sys v0.47.0 // indirect
	golang.org/x/text v0.41.0 // indirect
)

require (
 google.golang.org/genproto/googleapis/api v0.0.0-20260825221802-da73d73af1c5
 google.golang.org/genproto/googleapis/rpc v0.0.0-20260825221802-da73d73af1c5
)
```

#### `snapshot.go`

```go
package transport

import (
	"fmt"
	cluster "github.com/envoyproxy/go-control-plane/envoy/config/cluster/v3"
	core "github.com/envoyproxy/go-control-plane/envoy/config/core/v3"
	endpoint "github.com/envoyproxy/go-control-plane/envoy/config/endpoint/v3"
	cachetypes "github.com/envoyproxy/go-control-plane/pkg/cache/types"
	cache "github.com/envoyproxy/go-control-plane/pkg/cache/v3"
	resource "github.com/envoyproxy/go-control-plane/pkg/resource/v3"
	"google.golang.org/protobuf/types/known/durationpb"
	"time"
)

func BuildSnapshot(version string) (*cache.Snapshot, error) {
	if version == "" {
		return nil, fmt.Errorf("version required")
	}
	c := &cluster.Cluster{Name: "core", ConnectTimeout: durationpb.New(time.Second), ClusterDiscoveryType: &cluster.Cluster_Type{Type: cluster.Cluster_STATIC}, Http2ProtocolOptions: &core.Http2ProtocolOptions{},
		LoadAssignment: &endpoint.ClusterLoadAssignment{ClusterName: "core", Endpoints: []*endpoint.LocalityLbEndpoints{{LbEndpoints: []*endpoint.LbEndpoint{{HostIdentifier: &endpoint.LbEndpoint_Endpoint{Endpoint: &endpoint.Endpoint{Address: &core.Address{Address: &core.Address_SocketAddress{SocketAddress: &core.SocketAddress{Address: "127.0.0.1", PortSpecifier: &core.SocketAddress_PortValue{PortValue: 19090}}}}}}}}}}}}
	s, e := cache.NewSnapshot(version, map[resource.Type][]cachetypes.Resource{resource.ClusterType: {c}})
	if e != nil {
		return nil, e
	}
	if e = s.Consistent(); e != nil {
		return nil, e
	}
	return s, nil
}
```

#### `snapshot_test.go`

```go
package transport

import (
	"context"
	core "github.com/envoyproxy/go-control-plane/envoy/config/core/v3"
	discovery "github.com/envoyproxy/go-control-plane/envoy/service/discovery/v3"
	cache "github.com/envoyproxy/go-control-plane/pkg/cache/v3"
	resource "github.com/envoyproxy/go-control-plane/pkg/resource/v3"
	server "github.com/envoyproxy/go-control-plane/pkg/server/v3"
	rpcstatus "google.golang.org/genproto/googleapis/rpc/status"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
	"net"
	"testing"
	"time"
)

func TestADS(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	snapshots := cache.NewSnapshotCache(true, cache.IDHash{}, nil)
	s, e := BuildSnapshot("v1")
	if e != nil {
		t.Fatal(e)
	}
	if e = snapshots.SetSnapshot(ctx, "course-envoy", s); e != nil {
		t.Fatal(e)
	}
	events := make(chan *discovery.DiscoveryRequest, 8)
	callbacks := server.CallbackFuncs{StreamRequestFunc: func(_ int64, r *discovery.DiscoveryRequest) error { events <- r; return nil }}
	gs := grpc.NewServer()
	discovery.RegisterAggregatedDiscoveryServiceServer(gs, server.NewServer(ctx, snapshots, callbacks))
	l := bufconn.Listen(1 << 20)
	done := make(chan error, 1)
	go func() { done <- gs.Serve(l) }()
	defer func() { gs.Stop(); l.Close(); <-done }()
	c, e := grpc.NewClient("passthrough:///ads", grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return l.Dial() }))
	if e != nil {
		t.Fatal(e)
	}
	defer c.Close()
	stream, e := discovery.NewAggregatedDiscoveryServiceClient(c).StreamAggregatedResources(ctx)
	if e != nil {
		t.Fatal(e)
	}
	send := func(r *discovery.DiscoveryRequest) {
		t.Helper()
		if e := stream.Send(r); e != nil {
			t.Fatal(e)
		}
	}
	node := &core.Node{Id: "course-envoy"}
	send(&discovery.DiscoveryRequest{Node: node, TypeUrl: resource.ClusterType})
	response, e := stream.Recv()
	if e != nil || response.VersionInfo != "v1" || len(response.Resources) != 1 {
		t.Fatal(response, e)
	}
	<-events
	send(&discovery.DiscoveryRequest{Node: node, TypeUrl: resource.ClusterType, VersionInfo: "v1", ResponseNonce: response.Nonce})
	select {
	case r := <-events:
		if r.ErrorDetail != nil || r.ResponseNonce != response.Nonce {
			t.Fatal(r)
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	next, e := BuildSnapshot("v2")
	if e != nil {
		t.Fatal(e)
	}
	if e = snapshots.SetSnapshot(ctx, node.Id, next); e != nil {
		t.Fatal(e)
	}
	response, e = stream.Recv()
	if e != nil || response.VersionInfo != "v2" {
		t.Fatal(response, e)
	}
	send(&discovery.DiscoveryRequest{Node: node, TypeUrl: resource.ClusterType, VersionInfo: "v1", ResponseNonce: response.Nonce, ErrorDetail: &rpcstatus.Status{Code: 3, Message: "simulated invalid resource"}})
	select {
	case r := <-events:
		if r.ErrorDetail == nil || r.VersionInfo != "v1" {
			t.Fatal(r)
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	// This is a protocol-level simulated NACK, not an Envoy validation run.
}
```

Cách đọc lời giải: tìm invariant ở entry point, lần theo nhánh lỗi trước nhánh thành công, rồi đối chiếu test. Test dùng thư viện runtime thực; mỗi lab vẫn chỉ chứng minh phạm vi được mô tả trong bài học.

Đã chạy tại môi trường biên soạn: Go 1.26.5, `go test -race -count=1`; dependency lấy từ cache công khai bằng GOPROXY=off và GOSUMDB=off chỉ cho lần kiểm offline. Lệnh học viên bình thường giữ checksum database mặc định. Không suy từ bufconn/validator ra việc đã chạy Envoy, TLS hoặc môi trường production.

<!-- END SOLUTIONS -->

</details>
