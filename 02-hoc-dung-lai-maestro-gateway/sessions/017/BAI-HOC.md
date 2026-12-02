# Buổi 017 — Protocol Buffers: schema, codegen và presence

> **Đặt bài này vào hệ thống:** [business/actors](../../hieu-he-thong/01-business.md) · [system context](../../hieu-he-thong/02-system-context.md) · [đường HTTP/gRPC](../../hieu-he-thong/03-read-flow.md) · [startup/registration](../../hieu-he-thong/06-runtime-operations.md). Các bài này nối actor, kết quả nghiệp vụ và flow thực tế trước khi đi sâu kỹ thuật.

[Epic: E03 — Gateway và nhiều service](../../epics/03-gateway-va-nhieu-service.md) · [Đề bài dự án](../../DE-BAI-DU-AN.md) · [Session trước](../016/BAI-HOC.md) · [Session tiếp](../018/BAI-HOC.md)

## 0. Từ requirement đến bước triển khai này

**Yêu cầu đang giải quyết:** HTTP công khai và backend nội bộ cần cùng hiểu dữ liệu, kể cả field bị bỏ trống.

**Người hướng dẫn phân tích:** Ta xác định schema/presence trước codegen để không làm default của protobuf thay đổi ý nghĩa API.

**Quyết định và trade-off:** JSON tự do linh hoạt; protobuf typed cần toolchain/generated artifacts nhưng phát hiện sai schema rõ hơn. Lab chọn proto để nối kiến trúc Maestro.

**Plan của bước này:** Chốt messages/service → optional cho field cần presence → chạy generator theo bài → đọc generated API → marshal/roundtrip test.

**Nghiệm thu và điều cần quan sát:** Omitted khác explicit false/zero theo contract; generated code/descriptor xuất phát cùng schema.

Bạn có thể đọc hướng dẫn và code ngay tại [mục 7](#solutions), cùng tests ở phần ví dụ. Mục 6 là phạm vi triển khai để theo dõi, không yêu cầu tự giải trước. Các quyết định mẫu ở đây phục vụ bản học; contract và chính sách production cần đối chiếu riêng.


[Phạm vi triển khai](BAI-HOC.md#exercises) · [Hướng dẫn và code](BAI-HOC.md#solutions) · [Milestone transport](../../MILESTONE-TRANSPORT.md)

Thời lượng gợi ý: 90–130 phút. Go 1.25 trở lên. Lab 017–023 độc lập; chỉ buổi 024 là bộ source transport ghép. Không chép các package solution riêng vào cùng thư mục.

## 1. Learning objectives

Đọc được một `.proto` như một hợp đồng wire, phân biệt field number với tên JSON, rồi dùng thư viện protobuf thật để kiểm tra absent và explicit zero. Bạn biết `protoc` tạo descriptor và Go code nào, tại sao generated struct không thay thế domain model, và khi nào phải dùng `protojson` thay cho `encoding/json`.

## 2. Fundamental concepts

Protocol Buffers truyền field theo number và wire type. Đổi `device_id` thành tên khác không tự đổi số 1 trên wire, nhưng có thể đổi JSON contract; tái sử dụng số đã xóa có thể khiến dữ liệu cũ mang nghĩa mới. Hãy dùng `reserved` cho số và tên đã bỏ. Codegen không phải parser JSON: `protoc` kiểm schema, plugin Go sinh message có reflection, plugin gRPC sinh client, server interface và registration function.

Trong proto3, scalar thông thường trả giá trị mặc định khi không được gửi. Với `optional int32 limit`, nil có nghĩa chưa chỉ định; con trỏ đến 0 có nghĩa người gọi chủ động yêu cầu 0. `GetLimit()` chỉ trả số nên làm mất phân biệt này nếu bạn không kiểm tra field presence trước. Dynamic message có cùng quy tắc qua `Has` và `Set`; đó là message của protobuf runtime, không phải một struct tự đặt tên Proto.

Descriptor set mô tả schema ở runtime. Một file import file khác cần dependency closure; `--include_imports` cung cấp closure cho Envoy transcoder. `--include_source_info` thêm vị trí/comment để tooling đọc, không bắt buộc cho chuyển mã. ProtoJSON dùng lowerCamelCase và biểu diễn int64 bằng chuỗi để tránh mất độ chính xác ở JavaScript. Một field optional vắng mặt thường bị lược khỏi JSON; điều này khác JSON null.

## 3. Mental model

Hãy xem `.proto` là bản thiết kế, generated Go là dụng cụ thao tác an toàn, còn FileDescriptorSet là bản thiết kế mà một chương trình khác đọc được. Domain Device vẫn thuộc nghiệp vụ. Chuyển domain sang protobuf là một bước mapping có thể mất thông tin nếu schema thiếu field hoặc dùng scalar không có presence.

Integration map: [HTTP snapshot chặng trước](../../UNG-DUNG-HOAN-CHINH.md) xử lý identity→tenant→Service.Get→provider/cache bằng net/http. Buổi 017 bổ sung lớp **Protocol Buffers: schema, codegen và presence**; [milestone 024](../../MILESTONE-TRANSPORT.md) dùng cơ chế này trên đường HTTP→Envoy→gRPC hoặc đường registration→xDS. Điểm nối nghiệp vụ là DeviceServer.Lookup; bài lab riêng không tự động cài vào process tích hợp.

## 4. Worked examples

Lab tự xây FileDescriptorProto hợp lệ rồi đi qua protodesc, dynamicpb và protojson. Nó tập trung vào presence nên không cần protoc. Ở buổi 24, cùng nguyên tắc được thực hiện với api/course.proto thật và lệnh codegen chạy được; không tự viết struct thay generated message. Hãy dự đoán hai JSON trước khi chạy test: không truyền limit cho ra object rỗng; truyền con trỏ đến 0 giữ key limit.

File `presence_test.go` dưới đây chạy cùng implementation đầy đủ trong lời giải; các imports là thư viện thật.

```go
package transport

import (
	"encoding/json"
	"testing"
)

func TestPresence(t *testing.T) {
	z := int32(0)
	for _, tc := range []struct {
		p       *int32
		present bool
	}{{nil, false}, {&z, true}} {
		b, e := Request(tc.p)
		if e != nil {
			t.Fatal(e)
		}
		var got map[string]any
		if e = json.Unmarshal(b, &got); e != nil {
			t.Fatal(e)
		}
		_, ok := got["limit"]
		if ok != tc.present {
			t.Fatalf("%s: presence=%v", b, ok)
		}
	}
}
```

## 5. Why & Trade-offs

Dynamic descriptor thuận tiện khi đang viết tooling hoặc transcoder, nhưng dễ mắc lỗi schema và khó refactor hơn generated Go. Generated code dài vì chứa reflection và compatibility checks; không nên rút ngắn bằng cách chép mỗi struct. `encoding/json` hiểu Go struct nhưng không đảm bảo ProtoJSON contract. Số int64 trên HTTP vì vậy không nên tự đổi thành JSON number chỉ để nhìn ngắn hơn.

<a id="exercises"></a>

## 6. Phạm vi triển khai và tiêu chí nghiệm thu

[Phạm vi triển khai](BAI-HOC.md#exercises) · [Hướng dẫn và code](BAI-HOC.md#solutions) · [Milestone transport](../../MILESTONE-TRANSPORT.md)

Viết Request(limit *int32) ([]byte,error) bằng protobuf runtime thật. Không tự nối JSON. Giữ trường limit optional, có synthetic oneof hợp lệ. Test phải chứng minh nil không có key, con trỏ đến 0 có key; mọi lỗi tạo descriptor hoặc marshal đều được trả về. Sau đó chỉ ra lệnh tạo Go message, gRPC stub và descriptor closure trong milestone.

Nếu muốn chạy, tạo thư mục trống riêng và lấy implementation từ mục 7 theo đúng tên file. Có thể đọc code ngay để theo dõi cách dựng. Giữ nguyên acceptance test ở bài học. Không import module private của Maestro, không đọc `.env` và không gộp lab độc lập với snapshot trước.

Các bước thực hành:

1. Ghi input/output, invariants và lỗi cần từ chối bằng một bảng ngắn.
2. Tạo `go.mod`, imports và types bằng các thư viện trong bài; dùng test bài học làm acceptance test.
3. Chạy test và giải thích từng failure trước khi đổi code. Phải giữ cả negative cases.
4. Đối chiếu integration map trong bài học: thay đổi nằm trên request path hay control path? Ai sở hữu tài nguyên và ai hủy context?
5. Ghi bằng chứng đã chạy, giới hạn chưa chạy, và một trade-off bạn chấp nhận.

Tiêu chí hoàn thành: source đủ compile, test có assertion về hành vi và lỗi, không bỏ qua lỗi setup, không dùng fixture identity như authentication thật. Buổi 024 cần phân biệt codegen, bufconn, snapshot validation và HTTP xuyên Envoy.

Integration map: [HTTP snapshot chặng trước](../../UNG-DUNG-HOAN-CHINH.md) xử lý identity→tenant→Service.Get→provider/cache bằng net/http. Buổi 017 bổ sung lớp **Protocol Buffers: schema, codegen và presence**; [milestone 024](../../MILESTONE-TRANSPORT.md) dùng cơ chế này trên đường HTTP→Envoy→gRPC hoặc đường registration→xDS. Điểm nối nghiệp vụ là DeviceServer.Lookup; bài lab riêng không tự động cài vào process tích hợp.

<a id="solutions"></a>

## 7. Hướng dẫn triển khai và code đầy đủ

Mở phần dưới để theo dõi cách triển khai, code và tests ngay trong buổi học. Tự làm lại là tùy chọn; bạn không cần giải bài trước khi xem hướng dẫn.

<details>
<summary>Mở hướng dẫn triển khai và code đầy đủ</summary>

<!-- BEGIN SOLUTIONS -->

[Phạm vi triển khai](BAI-HOC.md#exercises) · [Hướng dẫn và code](BAI-HOC.md#solutions) · [Milestone transport](../../MILESTONE-TRANSPORT.md)

Integration map: [HTTP snapshot chặng trước](../../UNG-DUNG-HOAN-CHINH.md) xử lý identity→tenant→Service.Get→provider/cache bằng net/http. Buổi 017 bổ sung lớp **Protocol Buffers: schema, codegen và presence**; [milestone 024](../../MILESTONE-TRANSPORT.md) dùng cơ chế này trên đường HTTP→Envoy→gRPC hoặc đường registration→xDS. Điểm nối nghiệp vụ là DeviceServer.Lookup; bài lab riêng không tự động cài vào process tích hợp.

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
 google.golang.org/genproto/googleapis/api v0.0.0-20260825221802-da73d73af1c5
 google.golang.org/genproto/googleapis/rpc v0.0.0-20260825221802-da73d73af1c5
 gopkg.in/yaml.v3 v3.0.1
)

require (
 google.golang.org/genproto/googleapis/api v0.0.0-20260825221802-da73d73af1c5
 google.golang.org/genproto/googleapis/rpc v0.0.0-20260825221802-da73d73af1c5
)
```

#### `api/request.proto`

```protobuf
syntax = "proto3";
package course.v1;
option go_package = "example.com/learn/maestro-transport/pb;pb";
message GetDeviceRequest { optional int32 limit = 1; }
```

#### `presence.go`

```go
package transport

import (
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/dynamicpb"
)

// Synthetic oneof is how proto3 optional is represented in FileDescriptorProto.
func Request(limit *int32) ([]byte, error) {
	f, err := protodesc.NewFile(&descriptorpb.FileDescriptorProto{
		Name: proto.String("request.proto"), Package: proto.String("course.v1"), Syntax: proto.String("proto3"),
		MessageType: []*descriptorpb.DescriptorProto{{Name: proto.String("GetDeviceRequest"),
			OneofDecl: []*descriptorpb.OneofDescriptorProto{{Name: proto.String("_limit")}},
			Field: []*descriptorpb.FieldDescriptorProto{{Name: proto.String("limit"), Number: proto.Int32(1),
				Label: descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL.Enum(), Type: descriptorpb.FieldDescriptorProto_TYPE_INT32.Enum(),
				Proto3Optional: proto.Bool(true), OneofIndex: proto.Int32(0)}},
		}},
	}, nil)
	if err != nil {
		return nil, err
	}
	m := dynamicpb.NewMessage(f.Messages().ByName("GetDeviceRequest"))
	if limit != nil {
		m.Set(m.Descriptor().Fields().ByName("limit"), protoreflect.ValueOfInt32(*limit))
	}
	return protojson.Marshal(m)
}
```

#### `presence_test.go`

```go
package transport

import (
	"encoding/json"
	"testing"
)

func TestPresence(t *testing.T) {
	z := int32(0)
	for _, tc := range []struct {
		p       *int32
		present bool
	}{{nil, false}, {&z, true}} {
		b, e := Request(tc.p)
		if e != nil {
			t.Fatal(e)
		}
		var got map[string]any
		if e = json.Unmarshal(b, &got); e != nil {
			t.Fatal(e)
		}
		_, ok := got["limit"]
		if ok != tc.present {
			t.Fatalf("%s: presence=%v", b, ok)
		}
	}
}
```

Cách đọc lời giải: tìm invariant ở entry point, lần theo nhánh lỗi trước nhánh thành công, rồi đối chiếu test. Test dùng thư viện runtime thực; mỗi lab vẫn chỉ chứng minh phạm vi được mô tả trong bài học.

Đã chạy tại môi trường biên soạn: Go 1.26.5, `go test -race -count=1`; dependency lấy từ cache công khai bằng GOPROXY=off và GOSUMDB=off chỉ cho lần kiểm offline. Lệnh học viên bình thường giữ checksum database mặc định. Không suy từ bufconn/validator ra việc đã chạy Envoy, TLS hoặc môi trường production.

<!-- END SOLUTIONS -->

</details>
