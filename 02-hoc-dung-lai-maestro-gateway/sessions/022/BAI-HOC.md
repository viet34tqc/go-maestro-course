# Buổi 022 — Tenant-aware routes và ranh giới trusted header

> **Đặt bài này vào hệ thống:** [business/actors](../../hieu-he-thong/01-business.md) · [system context](../../hieu-he-thong/02-system-context.md) · [đường HTTP/gRPC](../../hieu-he-thong/03-read-flow.md) · [startup/registration](../../hieu-he-thong/06-runtime-operations.md). Các bài này nối actor, kết quả nghiệp vụ và flow thực tế trước khi đi sâu kỹ thuật.

[Epic: E03 — Gateway và nhiều service](../../epics/03-gateway-va-nhieu-service.md) · [Đề bài dự án](../../DE-BAI-DU-AN.md) · [Session trước](../021/BAI-HOC.md) · [Session tiếp](../023/BAI-HOC.md)

## 0. Từ requirement đến bước triển khai này

**Yêu cầu đang giải quyết:** Tenant chỉ được đi vào route theo scope đã xác minh.

**Người hướng dẫn phân tích:** Routing chọn backend, không xác minh người gọi; thứ tự route và fallback quyết định request lạ đi đâu.

**Quyết định và trade-off:** Header match dễ cấu hình nhưng nguy hiểm nếu tin client. Ta yêu cầu boundary loại/ghi đè header tự khai, cộng deny fallback; fixture vẫn chỉ là fixture.

**Plan của bước này:** Chốt trusted header → tạo exact match → đặt fallback cuối → validate route config → kiểm request không được phép.

**Nghiệm thu và điều cần quan sát:** Route rộng không nuốt route hẹp; hai tenant cùng backend vẫn cần scope ở repository/cache.

Bạn có thể đọc hướng dẫn và code ngay tại [mục 7](#solutions), cùng tests ở phần ví dụ. Mục 6 là phạm vi triển khai để theo dõi, không yêu cầu tự giải trước. Các quyết định mẫu ở đây phục vụ bản học; contract và chính sách production cần đối chiếu riêng.


[Phạm vi triển khai](BAI-HOC.md#exercises) · [Hướng dẫn và code](BAI-HOC.md#solutions) · [Milestone transport](../../MILESTONE-TRANSPORT.md)

Thời lượng gợi ý: 90–130 phút. Go 1.25 trở lên. Lab 017–023 độc lập; chỉ buổi 024 là bộ source transport ghép. Không chép các package solution riêng vào cùng thư mục.

## 1. Learning objectives

Tạo RouteConfiguration protobuf có header match và deny fallback, validate bằng Envoy generated API, rồi giải thích ranh giới xác thực trước routing. Bạn nhận ra hai tenant đi cùng backend vẫn cần identity isolation ở ứng dụng và cache.

## 2. Fundamental concepts

Envoy kiểm routes theo thứ tự; route đầu tiên khớp được chọn. Bài dùng canonical gRPC prefix sau transcoding, header x-tenant-id exact tenant-a/tenant-b và fallback 403. Prefix / phải nằm cuối nếu không sẽ nuốt mọi request. Header name không mang tính xác thực: client có thể tự gửi chuỗi tenant-a nếu boundary không loại bỏ hoặc ghi đè.

Có hai quyết định khác nhau: danh tính được phép hoạt động trong tenant nào, và tenant ấy được route đến backend nào. RouteConfiguration chỉ thực hiện quyết định thứ hai. Trong bản 24, Lua loại hết header tenant từ client và gắn tenant-a fixture công khai. Điều đó chỉ minh họa overwrite và cho chạy luồng; không xác minh OIDC, không có logout và không cấp quyền cho user thật.

Interceptor gRPC chỉ được tin metadata khi hop được bảo vệ. Loopback hạn chế truy cập từ mạng nhưng process khác trên cùng host vẫn có thể gọi; do đó không coi localhost là authentication hoàn chỉnh. Chặng identity thay Lua bằng authorization service đã verify session/OIDC và bảo vệ backend bằng internal credential hoặc mTLS. Nếu authz chạy sau route selection hoặc sau transcoding mà không hiểu path, policy có thể sai dù từng filter riêng chạy tốt.

Hai routes trong lab đều dùng cluster core để tập trung vào match semantics. Service vẫn nhận tenant riêng và cache của foundation vẫn phải có tenant trong key. Đây chưa phải tenant-specific cluster isolation. Để tách network destination, thêm cluster riêng rồi đổi RouteAction; không chỉ đổi HeaderMatcher và gọi là backend isolation.

## 3. Mental model

Hộ chiếu được kiểm ở cổng; bảng chỉ đường dùng kết quả đã kiểm. Cho người điền tên tenant lên tờ giấy rồi dùng bảng chỉ đường không phải kiểm hộ chiếu. Đường fallback giúp fail closed khi boundary chưa cung cấp tenant hợp lệ.

Integration map: [HTTP snapshot chặng trước](../../UNG-DUNG-HOAN-CHINH.md) xử lý identity→tenant→Service.Get→provider/cache bằng net/http. Buổi 022 bổ sung lớp **Tenant-aware routes và ranh giới trusted header**; [milestone 024](../../MILESTONE-TRANSPORT.md) dùng cơ chế này trên đường HTTP→Envoy→gRPC hoặc đường registration→xDS. Điểm nối nghiệp vụ là DeviceServer.Lookup; bài lab riêng không tự động cài vào process tích hợp.

## 4. Worked examples

Test không tự viết hàm route math để thay Envoy. Nó tạo RouteConfiguration thật, chạy ValidateAll, kiểm matcher protobuf cho hai tenant và direct response 403 cuối. FixtureBoundaryOptions minh họa overwrite header bằng core.HeaderValueOption; bản runtime 24 dùng Lua để overwrite trước transcoder/routing, không ngầm trông chờ response header option đổi request.

File `routes_test.go` dưới đây chạy cùng implementation đầy đủ trong lời giải; các imports là thư viện thật.

```go
package transport

import (
	"google.golang.org/protobuf/encoding/protojson"
	"testing"
)

func TestTenantRoutes(t *testing.T) {
	r := TenantRoutes()
	if e := r.ValidateAll(); e != nil {
		t.Fatal(e)
	}
	vh := r.VirtualHosts[0]
	if len(vh.Routes) != 3 {
		t.Fatal(vh)
	}
	for i, want := range []string{"tenant-a", "tenant-b"} {
		m := vh.Routes[i].Match.Headers[0]
		if m.Name != "x-tenant-id" || m.GetStringMatch().GetExact() != want {
			t.Fatal(m)
		}
	}
	if vh.Routes[2].GetDirectResponse().Status != 403 {
		t.Fatal("missing deny")
	}
	opt := FixtureBoundaryOptions()
	if opt.Append.GetValue() {
		t.Fatal("must overwrite")
	}
	if _, e := protojson.Marshal(r); e != nil {
		t.Fatal(e)
	}
}
```

## 5. Why & Trade-offs

Header exact match dễ quan sát nhưng tăng số route khi số tenant lớn. Chọn backend động hoặc tenant policy table có thể giảm cấu hình nhưng thêm trust và validation. Header overwrite ở một proxy chưa bảo vệ direct gRPC access; phải kiểm network boundary và credential tại backend trong chặng identity.

<a id="exercises"></a>

## 6. Phạm vi triển khai và tiêu chí nghiệm thu

[Phạm vi triển khai](BAI-HOC.md#exercises) · [Hướng dẫn và code](BAI-HOC.md#solutions) · [Milestone transport](../../MILESTONE-TRANSPORT.md)

Xây TenantRoutes bằng Envoy protobuf, hai header exact match trước deny fallback. Test ValidateAll và cấu trúc route. Viết rõ cách loại header giả tại boundary và vì sao interceptor chỉ đọc metadata chưa đủ. Đừng tuyên bố đã chạy routing trong Envoy từ test cấu trúc này.

Nếu muốn chạy, tạo thư mục trống riêng và lấy implementation từ mục 7 theo đúng tên file. Có thể đọc code ngay để theo dõi cách dựng. Giữ nguyên acceptance test ở bài học. Không import module private của Maestro, không đọc `.env` và không gộp lab độc lập với snapshot trước.

Các bước thực hành:

1. Ghi input/output, invariants và lỗi cần từ chối bằng một bảng ngắn.
2. Tạo `go.mod`, imports và types bằng các thư viện trong bài; dùng test bài học làm acceptance test.
3. Chạy test và giải thích từng failure trước khi đổi code. Phải giữ cả negative cases.
4. Đối chiếu integration map trong bài học: thay đổi nằm trên request path hay control path? Ai sở hữu tài nguyên và ai hủy context?
5. Ghi bằng chứng đã chạy, giới hạn chưa chạy, và một trade-off bạn chấp nhận.

Tiêu chí hoàn thành: source đủ compile, test có assertion về hành vi và lỗi, không bỏ qua lỗi setup, không dùng fixture identity như authentication thật. Buổi 024 cần phân biệt codegen, bufconn, snapshot validation và HTTP xuyên Envoy.

Integration map: [HTTP snapshot chặng trước](../../UNG-DUNG-HOAN-CHINH.md) xử lý identity→tenant→Service.Get→provider/cache bằng net/http. Buổi 022 bổ sung lớp **Tenant-aware routes và ranh giới trusted header**; [milestone 024](../../MILESTONE-TRANSPORT.md) dùng cơ chế này trên đường HTTP→Envoy→gRPC hoặc đường registration→xDS. Điểm nối nghiệp vụ là DeviceServer.Lookup; bài lab riêng không tự động cài vào process tích hợp.

<a id="solutions"></a>

## 7. Hướng dẫn triển khai và code đầy đủ

Mở phần dưới để theo dõi cách triển khai, code và tests ngay trong buổi học. Tự làm lại là tùy chọn; bạn không cần giải bài trước khi xem hướng dẫn.

<details>
<summary>Mở hướng dẫn triển khai và code đầy đủ</summary>

<!-- BEGIN SOLUTIONS -->

[Phạm vi triển khai](BAI-HOC.md#exercises) · [Hướng dẫn và code](BAI-HOC.md#solutions) · [Milestone transport](../../MILESTONE-TRANSPORT.md)

Integration map: [HTTP snapshot chặng trước](../../UNG-DUNG-HOAN-CHINH.md) xử lý identity→tenant→Service.Get→provider/cache bằng net/http. Buổi 022 bổ sung lớp **Tenant-aware routes và ranh giới trusted header**; [milestone 024](../../MILESTONE-TRANSPORT.md) dùng cơ chế này trên đường HTTP→Envoy→gRPC hoặc đường registration→xDS. Điểm nối nghiệp vụ là DeviceServer.Lookup; bài lab riêng không tự động cài vào process tích hợp.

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
	github.com/envoyproxy/protoc-gen-validate v1.3.3 // indirect
)

require (
 google.golang.org/genproto/googleapis/api v0.0.0-20260825221802-da73d73af1c5
 google.golang.org/genproto/googleapis/rpc v0.0.0-20260825221802-da73d73af1c5
)
```

#### `routes.go`

```go
package transport

import (
	core "github.com/envoyproxy/go-control-plane/envoy/config/core/v3"
	route "github.com/envoyproxy/go-control-plane/envoy/config/route/v3"
	matcher "github.com/envoyproxy/go-control-plane/envoy/type/matcher/v3"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

func TenantRoutes() *route.RouteConfiguration {
	out := &route.RouteConfiguration{Name: "devices"}
	vh := &route.VirtualHost{Name: "devices", Domains: []string{"*"}}
	for _, tenant := range []string{"tenant-a", "tenant-b"} {
		vh.Routes = append(vh.Routes, &route.Route{Match: &route.RouteMatch{PathSpecifier: &route.RouteMatch_Prefix{Prefix: "/course.v1.DeviceService/"}, Headers: []*route.HeaderMatcher{{Name: "x-tenant-id", HeaderMatchSpecifier: &route.HeaderMatcher_StringMatch{StringMatch: &matcher.StringMatcher{MatchPattern: &matcher.StringMatcher_Exact{Exact: tenant}}}}}}, Action: &route.Route_Route{Route: &route.RouteAction{ClusterSpecifier: &route.RouteAction_Cluster{Cluster: "core"}}}})
	}
	vh.Routes = append(vh.Routes, &route.Route{Match: &route.RouteMatch{PathSpecifier: &route.RouteMatch_Prefix{Prefix: "/"}}, Action: &route.Route_DirectResponse{DirectResponse: &route.DirectResponseAction{Status: 403}}})
	out.VirtualHosts = []*route.VirtualHost{vh}
	return out
}

// FixtureBoundaryOptions illustrates overwrite semantics, not token verification.
func FixtureBoundaryOptions() *core.HeaderValueOption {
	return &core.HeaderValueOption{Header: &coreHeader, Append: wrapperspb.Bool(false)}
}

var coreHeader = core.HeaderValue{Key: "x-tenant-id", Value: "tenant-a"}
```

#### `routes.yaml`

```yaml
name: devices
virtual_hosts:
- name: devices
  domains: ['*']
  routes:
  - match:
      prefix: /course.v1.DeviceService/
      headers:
      - name: x-tenant-id
        string_match: {exact: tenant-a}
    route: {cluster: core}
  - match:
      prefix: /course.v1.DeviceService/
      headers:
      - name: x-tenant-id
        string_match: {exact: tenant-b}
    route: {cluster: core}
  - match: {prefix: /}
    direct_response: {status: 403}
```

#### `routes_test.go`

```go
package transport

import (
	"google.golang.org/protobuf/encoding/protojson"
	"testing"
)

func TestTenantRoutes(t *testing.T) {
	r := TenantRoutes()
	if e := r.ValidateAll(); e != nil {
		t.Fatal(e)
	}
	vh := r.VirtualHosts[0]
	if len(vh.Routes) != 3 {
		t.Fatal(vh)
	}
	for i, want := range []string{"tenant-a", "tenant-b"} {
		m := vh.Routes[i].Match.Headers[0]
		if m.Name != "x-tenant-id" || m.GetStringMatch().GetExact() != want {
			t.Fatal(m)
		}
	}
	if vh.Routes[2].GetDirectResponse().Status != 403 {
		t.Fatal("missing deny")
	}
	opt := FixtureBoundaryOptions()
	if opt.Append.GetValue() {
		t.Fatal("must overwrite")
	}
	if _, e := protojson.Marshal(r); e != nil {
		t.Fatal(e)
	}
}
```

Cách đọc lời giải: tìm invariant ở entry point, lần theo nhánh lỗi trước nhánh thành công, rồi đối chiếu test. Test dùng thư viện runtime thực; mỗi lab vẫn chỉ chứng minh phạm vi được mô tả trong bài học.

Đã chạy tại môi trường biên soạn: Go 1.26.5, `go test -race -count=1`; dependency lấy từ cache công khai bằng GOPROXY=off và GOSUMDB=off chỉ cho lần kiểm offline. Lệnh học viên bình thường giữ checksum database mặc định. Không suy từ bufconn/validator ra việc đã chạy Envoy, TLS hoặc môi trường production.

<!-- END SOLUTIONS -->

</details>
