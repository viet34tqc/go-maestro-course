# Buổi 020 — Service registration, registry và descriptor closure

> **Đặt bài này vào hệ thống:** [business/actors](../../hieu-he-thong/01-business.md) · [system context](../../hieu-he-thong/02-system-context.md) · [đường HTTP/gRPC](../../hieu-he-thong/03-read-flow.md) · [startup/registration](../../hieu-he-thong/06-runtime-operations.md). Các bài này nối actor, kết quả nghiệp vụ và flow thực tế trước khi đi sâu kỹ thuật.

[Epic: E03 — Gateway và nhiều service](../../epics/03-gateway-va-nhieu-service.md) · [Đề bài dự án](../../DE-BAI-DU-AN.md) · [Session trước](../019/BAI-HOC.md) · [Session tiếp](../021/BAI-HOC.md)

## 0. Từ requirement đến bước triển khai này

**Yêu cầu đang giải quyết:** Service mới phải khai báo địa chỉ và contract để gateway có thể cấu hình tới nó.

**Người hướng dẫn phân tích:** Registry giữ dữ kiện cấu hình; registration thành công không chứng minh process healthy hoặc Envoy đã nhận route.

**Quyết định và trade-off:** Config tĩnh dễ audit; self-registration giảm khai báo lặp nhưng cần validate/trusted channel/ownership. Lab dạy record và validation trước xDS.

**Plan của bước này:** Chốt name/service/host/port/descriptor → validate bytes và imports → kiểm đúng service descriptor → lưu copy → đọc registry an toàn.

**Nghiệm thu và điều cần quan sát:** Thiếu descriptor dependency hoặc service name sai bị từ chối; thay slice bên ngoài không sửa registry.

Bạn có thể đọc hướng dẫn và code ngay tại [mục 7](#solutions), cùng tests ở phần ví dụ. Mục 6 là phạm vi triển khai để theo dõi, không yêu cầu tự giải trước. Các quyết định mẫu ở đây phục vụ bản học; contract và chính sách production cần đối chiếu riêng.


[Phạm vi triển khai](BAI-HOC.md#exercises) · [Hướng dẫn và code](BAI-HOC.md#solutions) · [Milestone transport](../../MILESTONE-TRANSPORT.md)

Thời lượng gợi ý: 90–130 phút. Go 1.25 trở lên. Lab 017–023 độc lập; chỉ buổi 024 là bộ source transport ghép. Không chép các package solution riêng vào cùng thư mục.

## 1. Learning objectives

Thiết kế registration record có endpoint và protobuf descriptor, validate bằng protobuf runtime, bảo vệ ownership khi đọc/ghi registry và nhận biết registration khác readiness. Bạn giải thích được dependency descriptor bị thiếu làm transcoder thất bại ra sao.

## 2. Fundamental concepts

Registry là tập dữ kiện về service; control plane đọc nó để tạo xDS. Record trong bài gồm tên logic, protobuf service đầy đủ, host, port và FileDescriptorSet. Name là khóa quản lý, ProtoService là tên để transcoder tìm trong descriptor, Host/Port là đích mạng. Chúng có liên quan nhưng không thay nhau. Đăng ký nhầm message name thay service name phải bị từ chối.

proto.Unmarshal chỉ chứng minh bytes đọc được như protobuf. protodesc.NewFiles kiểm import closure và xây reflection graph; FindDescriptorByName tìm tên; type assertion ServiceDescriptor xác nhận đúng loại. Đây là ba bước khác nhau. Một descriptor root import annotations.proto nhưng thiếu annotations/http/descriptor dependencies không đủ cho standalone Envoy dù application có thể từng compile.

Registry dùng RWMutex vì registration và rebuild snapshot có thể chạy đồng thời. Clone descriptor ở cả chiều vào và chiều ra ngăn caller sửa mảng bytes sau khi đã đăng ký. Sort đầu ra làm snapshot deterministic và giảm thay đổi không có nghĩa. Lab không lưu đĩa, không có distributed lease và cấm trùng tên; đó là contract nhỏ, không ngầm hứa auto-expiry.

Registration accepted chưa chứng minh backend bắt đầu Serve, Envoy nhận update, ACK hay upstream healthy. Chuỗi kiểm tra phải có từng bước riêng. Registry của Maestro thật còn có nguồn builtin/config/API và tenant overrides; bài chỉ giữ các invariant cần cho control plane tối thiểu, tránh kéo private imports vào module học.

## 3. Mental model

Registry giống danh bạ có bản thiết kế API kèm theo. Việc thêm số vào danh bạ không bảo đảm đầu dây đang nghe. Snapshot compiler chuyển danh bạ thành tuyến đường; Envoy mới là nơi dùng đường ấy để gửi request.

Integration map: [HTTP snapshot chặng trước](../../UNG-DUNG-HOAN-CHINH.md) xử lý identity→tenant→Service.Get→provider/cache bằng net/http. Buổi 020 bổ sung lớp **Service registration, registry và descriptor closure**; [milestone 024](../../MILESTONE-TRANSPORT.md) dùng cơ chế này trên đường HTTP→Envoy→gRPC hoặc đường registration→xDS. Điểm nối nghiệp vụ là DeviceServer.Lookup; bài lab riêng không tự động cài vào process tích hợp.

## 4. Worked examples

Test dùng descriptor health thật từ generated package để tạo registration hợp lệ. Nó thử đăng ký trùng, sửa input bytes, sửa output bytes và tìm protobuf service không tồn tại. Test bổ sung tạo root descriptor import missing.proto: bytes hợp lệ nhưng closure không hợp lệ và phải bị từ chối trước khi ghi registry.

File `registry_test.go` dưới đây chạy cùng implementation đầy đủ trong lời giải; các imports là thư viện thật.

```go
package transport

import (
	hp "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/types/descriptorpb"
	"testing"
)

func TestRegistry(t *testing.T) {
	b, e := proto.Marshal(&descriptorpb.FileDescriptorSet{File: []*descriptorpb.FileDescriptorProto{protodesc.ToFileDescriptorProto(hp.File_grpc_health_v1_health_proto)}})
	if e != nil {
		t.Fatal(e)
	}
	s := Service{Name: "health", ProtoService: "grpc.health.v1.Health", Host: "127.0.0.1", Port: 19090, Descriptor: b}
	var r Registry
	if e = r.Register(s); e != nil {
		t.Fatal(e)
	}
	if e = r.Register(s); e == nil {
		t.Fatal("duplicate")
	}
	b[0] ^= 255
	if r.List()[0].Descriptor[0] == b[0] {
		t.Fatal("input alias")
	}
	v := r.List()
	v[0].Descriptor[0] ^= 255
	if v[0].Descriptor[0] == r.List()[0].Descriptor[0] {
		t.Fatal("output alias")
	}
	s.Name = "invalid"
	s.ProtoService = "missing.Service"
	s.Descriptor = r.List()[0].Descriptor
	if e = r.Register(s); e == nil {
		t.Fatal("unknown proto service")
	}
}

func TestMissingDependency(t *testing.T){
 set:=&descriptorpb.FileDescriptorSet{File:[]*descriptorpb.FileDescriptorProto{{Name:proto.String("root.proto"),Syntax:proto.String("proto3"),Dependency:[]string{"missing.proto"}}}}
 b,e:=proto.Marshal(set);if e!=nil{t.Fatal(e)}
 var r Registry
 if e=r.Register(Service{Name:"broken",Host:"127.0.0.1",Port:19090,ProtoService:"course.v1.DeviceService",Descriptor:b});e==nil{t.Fatal("accepted incomplete descriptor closure")}
}
```

## 5. Why & Trade-offs

Cấm trùng đơn giản hóa idempotency nhưng khiến backend restart phải restart control trong milestone demo. Hệ thật cần upsert có version/ownership hoặc lease, không âm thầm ghi đè endpoint của tên khác. Copy descriptor tốn bộ nhớ, đổi lại giữ invariant rõ ràng; với số service nhỏ đây là chi phí hợp lý.

<a id="exercises"></a>

## 6. Phạm vi triển khai và tiêu chí nghiệm thu

[Phạm vi triển khai](BAI-HOC.md#exercises) · [Hướng dẫn và code](BAI-HOC.md#solutions) · [Milestone transport](../../MILESTONE-TRANSPORT.md)

Cài Service, Registry.Register và Registry.List. Validate endpoint, descriptor closure và service name; reject duplicate. Tests phải kiểm alias hai chiều và import thiếu. Không chỉ kiểm len(descriptor)>0. Sau khi đăng ký, giải thích vì sao chưa thể tuyên bố endpoint HTTP sẵn sàng.

Nếu muốn chạy, tạo thư mục trống riêng và lấy implementation từ mục 7 theo đúng tên file. Có thể đọc code ngay để theo dõi cách dựng. Giữ nguyên acceptance test ở bài học. Không import module private của Maestro, không đọc `.env` và không gộp lab độc lập với snapshot trước.

Các bước thực hành:

1. Ghi input/output, invariants và lỗi cần từ chối bằng một bảng ngắn.
2. Tạo `go.mod`, imports và types bằng các thư viện trong bài; dùng test bài học làm acceptance test.
3. Chạy test và giải thích từng failure trước khi đổi code. Phải giữ cả negative cases.
4. Đối chiếu integration map trong bài học: thay đổi nằm trên request path hay control path? Ai sở hữu tài nguyên và ai hủy context?
5. Ghi bằng chứng đã chạy, giới hạn chưa chạy, và một trade-off bạn chấp nhận.

Tiêu chí hoàn thành: source đủ compile, test có assertion về hành vi và lỗi, không bỏ qua lỗi setup, không dùng fixture identity như authentication thật. Buổi 024 cần phân biệt codegen, bufconn, snapshot validation và HTTP xuyên Envoy.

Integration map: [HTTP snapshot chặng trước](../../UNG-DUNG-HOAN-CHINH.md) xử lý identity→tenant→Service.Get→provider/cache bằng net/http. Buổi 020 bổ sung lớp **Service registration, registry và descriptor closure**; [milestone 024](../../MILESTONE-TRANSPORT.md) dùng cơ chế này trên đường HTTP→Envoy→gRPC hoặc đường registration→xDS. Điểm nối nghiệp vụ là DeviceServer.Lookup; bài lab riêng không tự động cài vào process tích hợp.

<a id="solutions"></a>

## 7. Hướng dẫn triển khai và code đầy đủ

Mở phần dưới để theo dõi cách triển khai, code và tests ngay trong buổi học. Tự làm lại là tùy chọn; bạn không cần giải bài trước khi xem hướng dẫn.

<details>
<summary>Mở hướng dẫn triển khai và code đầy đủ</summary>

<!-- BEGIN SOLUTIONS -->

[Phạm vi triển khai](BAI-HOC.md#exercises) · [Hướng dẫn và code](BAI-HOC.md#solutions) · [Milestone transport](../../MILESTONE-TRANSPORT.md)

Integration map: [HTTP snapshot chặng trước](../../UNG-DUNG-HOAN-CHINH.md) xử lý identity→tenant→Service.Get→provider/cache bằng net/http. Buổi 020 bổ sung lớp **Service registration, registry và descriptor closure**; [milestone 024](../../MILESTONE-TRANSPORT.md) dùng cơ chế này trên đường HTTP→Envoy→gRPC hoặc đường registration→xDS. Điểm nối nghiệp vụ là DeviceServer.Lookup; bài lab riêng không tự động cài vào process tích hợp.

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

#### `registry.go`

```go
package transport

import (
	"fmt"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
	"sort"
	"sync"
)

type Service struct {
	Name, ProtoService, Host string
	Port                     uint32
	Descriptor               []byte
}
type Registry struct {
	mu       sync.RWMutex
	services map[string]Service
}

func (r *Registry) Register(s Service) error {
	if s.Name == "" || s.Host == "" || s.Port == 0 || s.Port > 65535 {
		return fmt.Errorf("invalid service endpoint")
	}
	set := new(descriptorpb.FileDescriptorSet)
	if e := proto.Unmarshal(s.Descriptor, set); e != nil {
		return e
	}
	files, e := protodesc.NewFiles(set)
	if e != nil {
		return fmt.Errorf("dependency closure: %w", e)
	}
	d, e := files.FindDescriptorByName(protoreflect.FullName(s.ProtoService))
	if e != nil {
		return e
	}
	if _, ok := d.(protoreflect.ServiceDescriptor); !ok {
		return fmt.Errorf("not a service")
	}
	s.Descriptor = append([]byte(nil), s.Descriptor...)
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.services == nil {
		r.services = map[string]Service{}
	}
	if _, ok := r.services[s.Name]; ok {
		return fmt.Errorf("duplicate service")
	}
	r.services[s.Name] = s
	return nil
}
func (r *Registry) List() []Service {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]Service, 0, len(r.services))
	for _, s := range r.services {
		s.Descriptor = append([]byte(nil), s.Descriptor...)
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}
```

#### `registry_test.go`

```go
package transport

import (
	hp "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/types/descriptorpb"
	"testing"
)

func TestRegistry(t *testing.T) {
	b, e := proto.Marshal(&descriptorpb.FileDescriptorSet{File: []*descriptorpb.FileDescriptorProto{protodesc.ToFileDescriptorProto(hp.File_grpc_health_v1_health_proto)}})
	if e != nil {
		t.Fatal(e)
	}
	s := Service{Name: "health", ProtoService: "grpc.health.v1.Health", Host: "127.0.0.1", Port: 19090, Descriptor: b}
	var r Registry
	if e = r.Register(s); e != nil {
		t.Fatal(e)
	}
	if e = r.Register(s); e == nil {
		t.Fatal("duplicate")
	}
	b[0] ^= 255
	if r.List()[0].Descriptor[0] == b[0] {
		t.Fatal("input alias")
	}
	v := r.List()
	v[0].Descriptor[0] ^= 255
	if v[0].Descriptor[0] == r.List()[0].Descriptor[0] {
		t.Fatal("output alias")
	}
	s.Name = "invalid"
	s.ProtoService = "missing.Service"
	s.Descriptor = r.List()[0].Descriptor
	if e = r.Register(s); e == nil {
		t.Fatal("unknown proto service")
	}
}

func TestMissingDependency(t *testing.T){
 set:=&descriptorpb.FileDescriptorSet{File:[]*descriptorpb.FileDescriptorProto{{Name:proto.String("root.proto"),Syntax:proto.String("proto3"),Dependency:[]string{"missing.proto"}}}}
 b,e:=proto.Marshal(set);if e!=nil{t.Fatal(e)}
 var r Registry
 if e=r.Register(Service{Name:"broken",Host:"127.0.0.1",Port:19090,ProtoService:"course.v1.DeviceService",Descriptor:b});e==nil{t.Fatal("accepted incomplete descriptor closure")}
}
```

Cách đọc lời giải: tìm invariant ở entry point, lần theo nhánh lỗi trước nhánh thành công, rồi đối chiếu test. Test dùng thư viện runtime thực; mỗi lab vẫn chỉ chứng minh phạm vi được mô tả trong bài học.

Đã chạy tại môi trường biên soạn: Go 1.26.5, `go test -race -count=1`; dependency lấy từ cache công khai bằng GOPROXY=off và GOSUMDB=off chỉ cho lần kiểm offline. Lệnh học viên bình thường giữ checksum database mặc định. Không suy từ bufconn/validator ra việc đã chạy Envoy, TLS hoặc môi trường production.

<!-- END SOLUTIONS -->

</details>
