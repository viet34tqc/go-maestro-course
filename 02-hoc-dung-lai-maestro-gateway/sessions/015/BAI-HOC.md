# Buổi 15 — Maestro transport architecture: Protobuf, gRPC, OpenAPI và Envoy

> **Mốc auth 09/12/2026:** develop đã merge `0e676212` (MR !630). Envoy vẫn giữ; user service ext_authz thay Authorino/k3s. Đọc [thay đổi, lý do và trade-offs](../../THAY-DOI-AUTH-AUTHORINO-K3S.md). Code lab dưới đây giữ nguyên để học cơ chế; không phải bản sao cấu hình production mới.

> **Đặt bài này vào hệ thống:** [business/actors](../../hieu-he-thong/01-business.md) · [system context](../../hieu-he-thong/02-system-context.md) · [read flow](../../hieu-he-thong/03-read-flow.md) · [ownership và dữ liệu](../../hieu-he-thong/04-domain-data.md). Các bài này nối actor, kết quả nghiệp vụ và flow thực tế trước khi đi sâu kỹ thuật.

[Epic: E02 — Provider và độ tin cậy](../../epics/02-provider-va-do-tin-cay.md) · [Đề bài dự án](../../DE-BAI-DU-AN.md) · [Session trước](../014/BAI-HOC.md) · [Session tiếp](../016/BAI-HOC.md)

## 0. Từ requirement đến bước triển khai này

**Yêu cầu đang giải quyết:** Cần hiểu vị trí gateway nhỏ trong toàn bộ Maestro trước khi mở rộng transport.

**Người hướng dẫn phân tích:** Ta tách xử lý traffic, cấp cấu hình và nghiệp vụ để biết phần tiếp theo bổ sung trách nhiệm nào.

**Quyết định và trade-off:** HTTP Go trực tiếp đủ cho foundation; Envoy/gRPC/xDS thêm khả năng gateway chung nhưng tăng contract/codegen/vận hành. Bài này giải thích lựa chọn, chưa dựng hết.

**Plan của bước này:** Vẽ request HTTP hiện tại → đặt Envoy/core/control vào sơ đồ → chỉ data path/control path → lập dependency cho E03.

**Nghiệm thu và điều cần quan sát:** Giải thích component nào xử lý mỗi bước; chưa đánh dấu transcoding/xDS đã chạy chỉ vì đã vẽ sơ đồ.

Bạn có thể đọc hướng dẫn và code ngay tại [mục 7](#solutions), cùng tests ở phần ví dụ. Mục 6 là phạm vi triển khai để theo dõi, không yêu cầu tự giải trước. Các quyết định mẫu ở đây phục vụ bản học; contract và chính sách production cần đối chiếu riêng.


> Session này thuộc chặng HTTP foundation 001–016. “Ứng dụng cuối” trong chặng này là snapshot HTTP; các tầng gRPC/xDS, identity/data và vận hành được học tiếp ở 017–040. Xem [lộ trình mở rộng](../../LO-TRINH-40-SESSION.md).

[Mục lục](../../README.md) · [Phạm vi triển khai](BAI-HOC.md#exercises) · [Hướng dẫn và code](BAI-HOC.md#solutions)

Thời lượng gợi ý: 75–110 phút. Đây là một focused implementation lab độc lập; module của buổi này không import file của buổi khác. Sau khi làm, dùng integration map để tìm cơ chế tương ứng trong gateway cuối.

## 1. Learning objectives

Bạn đặt các contract đúng tầng và chuyển field có presence qua transport mà không đánh mất unknown. Bạn phân biệt generated code với handwritten adapter và xác định các bước tích hợp thật còn thiếu.

## 2. Fundamental concepts

Ứng dụng cuối dùng net/http để người học chạy bằng standard library. Maestro production có thể tổ chức public OpenAPI contract, protobuf service, gRPC handler/transcoding và Envoy route/filter. Những mảnh này không thay thế domain: cùng một Device có thể được đưa ra qua JSON hoặc protobuf nhưng invariant tenant/presence phải được giữ.

OpenAPI mô tả contract HTTP gồm path, security, request/response. Protobuf mô tả message/service và có generated code từ protoc. Với proto3, optional bool phân biệt field không có với false; nếu dùng bool thông thường rồi chỉ đọc zero value, unknown có thể biến thành false. JSON contract của bản học thể hiện unknown bằng online:null. Mapping phải nói rõ hai biểu diễn khác nhau của cùng ý nghĩa.

Lab ProtoView là struct viết tay để thử semantic mapping, tuyệt đối không phải mã generated hay một gRPC server đang chạy. Khi tích hợp thật cần .proto, annotation HTTP nếu dùng transcoding, generation toolchain, registration server, descriptors và Envoy config tương ứng. Chỉ viết một struct có tên Proto không hoàn tất các bước đó.

Envoy data plane xử lý traffic theo cấu hình; control plane/xDS cấp cấu hình động. Một module Go có thể cung cấp nghiệp vụ hoặc dịch vụ cấu hình nhưng phải xác định vai trò cụ thể. Khóa học đặt sơ đồ và checklist, không tự thêm Envoy, Keycloak hoặc Authorino vào app mock.

## 3. Mental model

Contract là bản vẽ đầu nối; generated code là đầu nối được gia công; adapter là phần nối nó với nghiệp vụ. Có bản vẽ không có nghĩa máy đã được lắp và chạy.

## 4. Worked examples

Đoạn dưới là file `solution_test.go` đầy đủ, chạy cùng implementation của buổi này trong [lời giải](BAI-HOC.md#solutions). Đọc input và điều kiện lỗi cùng implementation để thấy từng yêu cầu được kiểm chứng thế nào. Đây cũng là bộ acceptance test cho bài tập; không cần tài khoản provider hoặc repository source.

```go
package solution

import (
	"encoding/json"
	"testing"
)

func TestTransportPresence(t *testing.T) {
	d := Device{ID: "x", Name: "Router"}
	p := ToProto(d)
	if p.Online != nil {
		t.Fatal("unknown became false")
	}
	raw, e := ToJSON(d)
	if e != nil {
		t.Fatal(e)
	}
	var fields map[string]any
	if e = json.Unmarshal(raw, &fields); e != nil {
		t.Fatal(e)
	}
	v, exists := fields["online"]
	if !exists || v != nil {
		t.Fatal("JSON contract requires null")
	}
	offline := false
	d.Online = &offline
	p = ToProto(d)
	if p.Online == nil || *p.Online {
		t.Fatal("false lost")
	}
	*p.Online = true
	if *d.Online {
		t.Fatal("pointer leaked")
	}
}
```

Mỗi nhánh test thay đổi một điều kiện ở ranh giới đang học. `t.Fatal` làm test thất bại ngay nếu invariant bị vi phạm; không chỉ in log rồi vẫn báo pass. Phần giải thích cơ chế phía trên cho biết vì sao output đó đúng. Hãy đổi một input sau khi chạy thành công để chứng minh bạn hiểu điều kiện đang bảo vệ.

### Hai contract nhỏ để đọc cùng mapping

Đây là contract minh họa cho bước mở rộng; chúng chưa được protoc/codegen/Envoy nạp trong snapshot. File `.proto` biểu diễn unknown bằng optional field không present; OpenAPI giữ field online bắt buộc xuất hiện nhưng cho phép null.

```proto
syntax = "proto3";
package learning.gateway.v1;
option go_package = "example.com/learn/contracts/gateway/v1;gatewayv1";
message GetDeviceRequest { string id = 1; }
message Device { string id = 1; string display_name = 2; optional bool online = 3; }
service Devices { rpc GetDevice(GetDeviceRequest) returns (Device); }
```

```yaml
openapi: 3.0.3
info:
  title: Learning Gateway
  version: 1.0.0
paths:
  /devices/{id}:
    get:
      operationId: getDevice
      security:
        - bearerAuth: []
      parameters:
        - in: path
          name: id
          required: true
          schema: { type: string, minLength: 1, maxLength: 128 }
      responses:
        '200':
          description: Device thuộc tenant đã được xác minh
          content:
            application/json:
              schema:
                type: object
                required: [id, displayName, online]
                properties:
                  id: { type: string }
                  displayName: { type: string }
                  online: { type: boolean, nullable: true }
        '401': { description: Chưa có identity hợp lệ }
        '404': { description: Không tìm thấy device }
        '502': { description: Dữ liệu hoặc upstream không hợp lệ }
components:
  securitySchemes:
    bearerAuth:
      type: http
      scheme: bearer
```

Hai contract không tự ánh xạ path sang RPC: nếu chọn transcoding còn phải khai báo annotation hoặc service config, sinh descriptor và nạp cấu hình route/filter tương ứng. Security declaration trong OpenAPI chỉ mô tả yêu cầu, không tự thực hiện JWT validation.

## 5. Why & Trade-offs

HTTP stdlib giúp học vòng đời và test không cần code generation. gRPC/Protobuf cho contract typed và streaming semantics nhưng thêm toolchain và compatibility constraints. Buổi này là integration extension có code mapping chạy được; không claim đã dựng transport stack của Maestro.

### Integration map vào gateway cuối

`domain.go` là nguồn nghĩa chung; `http.go` hiện serialize JSON. Protobuf/gRPC/OpenAPI/Envoy trong buổi này là hướng mở rộng có chủ ý, chưa có source generated hoặc Envoy config trong snapshot. Core Go và data plane là hai ranh giới khác nhau.

[Buổi trước](../014/BAI-HOC.md) · [Buổi sau](../016/BAI-HOC.md)

<a id="exercises"></a>

## 6. Phạm vi triển khai và tiêu chí nghiệm thu

### Sản phẩm cần hoàn thành

Một module Go riêng gồm `go.mod`, `solution.go` và `solution_test.go`. Không chép source của buổi trước vào module này. Các type lặp tên là chủ ý để từng lab có thể đọc và kiểm tra độc lập.

### Nội dung sẽ được hướng dẫn

Viết ToProto/ToJSON với defensive copy. Unknown phải giữ nil ở ProtoView và null ở JSON; false phải vẫn present. Đọc contract mẫu và liệt kê phần generation/registration/Envoy chưa triển khai.

Dùng nguyên bộ acceptance test trong worked example của [bài học](BAI-HOC.md). Theo dõi implementation cùng bộ test; không thay assertion chỉ để có kết quả xanh. Nếu muốn tự viết lại sau khi đọc, dùng cùng tiêu chí nghiệm thu.

### Cách theo dõi hướng dẫn

1. Liệt kê input, output và invariant: trường hợp nào phải thành công, trường hợp nào phải lỗi, dữ liệu hoặc tài nguyên nào không được dùng chung.
2. Tìm đúng ranh giới đang học. Hãy giữ HTTP, identity, cache và context ở đúng nơi thay vì cho một function làm tất cả.
3. Đọc phần “Từng bước giải” ở mục 7, rồi theo từng function để nối requirement với code. Không cần tự viết trước khi xem hướng dẫn.

### Tiêu chí nghiệm thu

Code dùng standard library, `go test -count=1 -race -timeout 30s ./...` thành công trong module lab và bạn giải thích được từng case test. Nếu môi trường không cho mở socket ở buổi 14, ghi đúng giới hạn môi trường; không tuyên bố đã chạy HTTP integration.

Viết thêm ba câu: ranh giới nào được kiểm tra, lỗi nào chưa được kiểm tra, cơ chế này ở file nào trong snapshot cuối. Integration map trong bài học giúp đối chiếu nhưng không có nghĩa lab là một patch trực tiếp của snapshot.

<a id="solutions"></a>

## 7. Hướng dẫn triển khai và code đầy đủ

Mở phần dưới để theo dõi cách triển khai, code và tests ngay trong buổi học. Tự làm lại là tùy chọn; bạn không cần giải bài trước khi xem hướng dẫn.

<details>
<summary>Mở hướng dẫn triển khai và code đầy đủ</summary>

<!-- BEGIN SOLUTIONS -->

### Từng bước giải

Chốt nghĩa domain trước khi chọn wire representation. Test unknown và false riêng. Sau đó đối chiếu optional field của protobuf và nullable JSON; không dùng một phép ép kiểu để thay cho adapter.

Đây là toàn bộ code của lab, không có file ẩn hoặc import từ source Maestro. Chép ba khối dưới vào một thư mục thực hành trống. Tên package của lab là `solution`; snapshot cuối dùng package `gateway` và được lắp riêng.

#### `go.mod`

```text
module example.com/learn/maestro-lab/015

go 1.25.0
```

#### `solution.go`

```go
package solution

import "encoding/json"

type Device struct {
	ID, Name string
	Online   *bool
}

// ProtoView chỉ là type mô phỏng để học presence, không phải code do protoc sinh.
type ProtoView struct {
	ID, DisplayName string
	Online          *bool
}
type JSONView struct {
	ID          string `json:"id"`
	DisplayName string `json:"displayName"`
	Online      *bool  `json:"online"`
}

func copyBool(v *bool) *bool {
	if v == nil {
		return nil
	}
	copy := *v
	return &copy
}
func ToProto(d Device) ProtoView {
	return ProtoView{ID: d.ID, DisplayName: d.Name, Online: copyBool(d.Online)}
}
func ToJSON(d Device) ([]byte, error) {
	return json.Marshal(JSONView{ID: d.ID, DisplayName: d.Name, Online: copyBool(d.Online)})
}
```

#### `solution_test.go`

```go
package solution

import (
	"encoding/json"
	"testing"
)

func TestTransportPresence(t *testing.T) {
	d := Device{ID: "x", Name: "Router"}
	p := ToProto(d)
	if p.Online != nil {
		t.Fatal("unknown became false")
	}
	raw, e := ToJSON(d)
	if e != nil {
		t.Fatal(e)
	}
	var fields map[string]any
	if e = json.Unmarshal(raw, &fields); e != nil {
		t.Fatal(e)
	}
	v, exists := fields["online"]
	if !exists || v != nil {
		t.Fatal("JSON contract requires null")
	}
	offline := false
	d.Online = &offline
	p = ToProto(d)
	if p.Online == nil || *p.Online {
		t.Fatal("false lost")
	}
	*p.Online = true
	if *d.Online {
		t.Fatal("pointer leaked")
	}
}
```

### Chạy và đối chiếu

Từ thư mục lab đã chép file, dùng Go 1.25 trở lên. Không cần tải dependencies ngoài standard library:

```sh
GOWORK=off GOTOOLCHAIN=local go test -count=1 -race -timeout 30s ./...
```

Kết quả mong đợi: package có trạng thái `ok`, không có assertion failure hoặc báo cáo data race. Không so chính xác thời lượng chạy vì nó thay đổi theo máy. `-race` yêu cầu toolchain hỗ trợ race detector trên nền tảng đang dùng; nếu không hỗ trợ, chạy lại không có flag và ghi rõ chưa kiểm chứng data race.

### Đưa kiến thức vào ứng dụng cuối

`domain.go` là nguồn nghĩa chung; `http.go` hiện serialize JSON. Protobuf/gRPC/OpenAPI/Envoy trong buổi này là hướng mở rộng có chủ ý, chưa có source generated hoặc Envoy config trong snapshot. Core Go và data plane là hai ranh giới khác nhau.

Đọc [hướng dẫn lắp ghép](../../CHUAN-BI.md) trước khi chuyển lab thành thay đổi thật. Đừng nối các `solution.go` vào cùng package: chúng là các mô hình độc lập để làm lộ cơ chế, còn snapshot cuối đã hợp nhất các trách nhiệm một cách nhất quán.

<!-- END SOLUTIONS -->

</details>
