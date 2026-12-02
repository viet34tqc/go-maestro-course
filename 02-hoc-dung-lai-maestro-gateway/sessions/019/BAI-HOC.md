# Buổi 019 — OpenAPI, HTTP transcoding và Envoy bootstrap

> **Đặt bài này vào hệ thống:** [business/actors](../../hieu-he-thong/01-business.md) · [system context](../../hieu-he-thong/02-system-context.md) · [đường HTTP/gRPC](../../hieu-he-thong/03-read-flow.md) · [startup/registration](../../hieu-he-thong/06-runtime-operations.md). Các bài này nối actor, kết quả nghiệp vụ và flow thực tế trước khi đi sâu kỹ thuật.

[Epic: E03 — Gateway và nhiều service](../../epics/03-gateway-va-nhieu-service.md) · [Đề bài dự án](../../DE-BAI-DU-AN.md) · [Session trước](../018/BAI-HOC.md) · [Session tiếp](../020/BAI-HOC.md)

## 0. Từ requirement đến bước triển khai này

**Yêu cầu đang giải quyết:** Browser gọi HTTP/JSON trong khi backend phục vụ gRPC.

**Người hướng dẫn phân tích:** Ta cần mapping method/path/field và descriptor cho transcoder, không cần viết lại business rule bằng HTTP.

**Quyết định và trade-off:** HTTP adapter riêng linh hoạt nhưng lặp mapping; Envoy transcoding dùng proto annotations, đổi lại cần config/descriptor đồng bộ. Bản học chọn transcoding.

**Plan của bước này:** Khai báo HTTP annotation → đối chiếu OpenAPI → tạo descriptor → cấu hình Envoy tĩnh → gọi HTTP và kiểm RPC/output.

**Nghiệm thu và điều cần quan sát:** Kiểm request/response qua HTTP boundary; proto compile không thay cho smoke Envoy thực tế.

Bạn có thể đọc hướng dẫn và code ngay tại [mục 7](#solutions), cùng tests ở phần ví dụ. Mục 6 là phạm vi triển khai để theo dõi, không yêu cầu tự giải trước. Các quyết định mẫu ở đây phục vụ bản học; contract và chính sách production cần đối chiếu riêng.


[Phạm vi triển khai](BAI-HOC.md#exercises) · [Hướng dẫn và code](BAI-HOC.md#solutions) · [Milestone transport](../../MILESTONE-TRANSPORT.md)

Thời lượng gợi ý: 90–130 phút. Go 1.25 trở lên. Lab 017–023 độc lập; chỉ buổi 024 là bộ source transport ghép. Không chép các package solution riêng vào cùng thư mục.

## 1. Learning objectives

Nối hợp đồng HTTP với protobuf method, đọc Envoy bootstrap và phân biệt cấu hình khởi động với tài nguyên động xDS. Bạn viết validator YAML có test âm, biết chính xác validator kiểm được gì, và biết các bước còn thiếu để HTTP thật đi tới gRPC.

## 2. Fundamental concepts

OpenAPI mô tả giao diện cho HTTP client: path, query, status và JSON schema. Nó không tự sinh route cho Envoy. Trong milestone, google.api.http annotation trên GetDevice quyết định GET /v1/devices/{device_id}; Envoy đọc annotation từ descriptor closure. Route sau transcoding nhìn thấy tên gRPC /course.v1.DeviceService/GetDevice. Nếu nhầm route theo đường HTTP cũ mà không bật cơ chế tương ứng, request có thể chuyển mã thành công nhưng không tìm thấy route.

Bootstrap khai node ID, địa chỉ control plane, HTTP/2 cluster cho xDS và CDS/LDS qua ADS. Nó chưa có business listener vì listener đến từ control plane. XDS cluster phải tồn tại tĩnh trước khi control plane có thể cung cấp business clusters. Node ID course-envoy cũng phải khớp key SetSnapshot; node ID khác khiến Envoy chờ cấu hình đúng node mãi.

HTTP JSON revision là string vì ProtoJSON dùng chuỗi cho int64; tài liệu OpenAPI phải phản ánh điều đó. Optional online ở bản ghép cuối có thể bị lược khi chưa biết, khác false. Tham số limit optional không cho phép âm; kiểm tra range thuộc server, còn parse query và kiểu dữ liệu thuộc transcoder.

Validator dưới đây kiểm cấu trúc YAML và các invariants bootstrap của bài. KnownFields bắt typo ở phần đã khai báo type; các map bên trong vẫn là vùng chưa kiểm sâu. Nó không validate toàn bộ Envoy schema, không chạy Envoy và không chứng minh cluster health. `envoy --mode validate` là bước khác, cần binary tương thích và không chứng minh upstream đang sống.

## 3. Mental model

Bootstrap là địa chỉ nơi lấy bản đồ. Snapshot là bản đồ đang dùng. OpenAPI là tài liệu cho người gọi, descriptor là hợp đồng máy dùng để đổi HTTP sang protobuf. Cả ba phải thống nhất nhưng không file nào thay thế hai file còn lại.

Integration map: [HTTP snapshot chặng trước](../../UNG-DUNG-HOAN-CHINH.md) xử lý identity→tenant→Service.Get→provider/cache bằng net/http. Buổi 019 bổ sung lớp **OpenAPI, HTTP transcoding và Envoy bootstrap**; [milestone 024](../../MILESTONE-TRANSPORT.md) dùng cơ chế này trên đường HTTP→Envoy→gRPC hoặc đường registration→xDS. Điểm nối nghiệp vụ là DeviceServer.Lookup; bài lab riêng không tự động cài vào process tích hợp.

## 4. Worked examples

Giữ nguyên envoy.yaml và openapi.yaml trong lời giải rồi chạy TestConfig. Test sửa node ID và thêm top-level typo để chứng minh validator thực sự từ chối lỗi. Sau đó xem buổi 24 tạo listener/transcoder/router bằng protobuf Envoy thật, thay vì tưởng bootstrap đã chứa cả hệ thống.

File `config_test.go` dưới đây chạy cùng implementation đầy đủ trong lời giải; các imports là thư viện thật.

```go
package transport

import (
	"os"
	"strings"
	"testing"
)

func TestConfig(t *testing.T) {
	b, e := os.ReadFile("envoy.yaml")
	if e != nil {
		t.Fatal(e)
	}
	if e = ValidateBootstrap(b); e != nil {
		t.Fatal(e)
	}
	if e = ValidateBootstrap([]byte(strings.Replace(string(b), "course-envoy", "wrong", 1))); e == nil {
		t.Fatal("accepted wrong node")
	}
	if e = ValidateBootstrap(append(b, []byte("typo: true\n")...)); e == nil {
		t.Fatal("unknown top-level field")
	}
}

func TestMissingHTTP2(t *testing.T) {
	b, e := os.ReadFile("envoy.yaml")
	if e != nil {
		t.Fatal(e)
	}
	if e = ValidateBootstrap([]byte(strings.ReplaceAll(string(b), "http2_protocol_options", "http_protocol_options"))); e == nil {
		t.Fatal("HTTP/1 xDS accepted")
	}
}
```

## 5. Why & Trade-offs

Cấu hình động cho phép thêm service mà không xây lại Envoy image, đổi lại cần quản lý version, dependency và diagnostics. Strict YAML decoding giúp phát hiện lỗi gõ, nhưng map[string]any linh hoạt làm giảm độ sâu validation. Vì thế test này là contract check có phạm vi hẹp, không mang tên end-to-end.

<a id="exercises"></a>

## 6. Phạm vi triển khai và tiêu chí nghiệm thu

[Phạm vi triển khai](BAI-HOC.md#exercises) · [Hướng dẫn và code](BAI-HOC.md#solutions) · [Milestone transport](../../MILESTONE-TRANSPORT.md)

Tạo hai YAML đầy đủ trong lời giải, định nghĩa Bootstrap có yaml tags và ValidateBootstrap. Từ chối thiếu CDS/LDS/ADS, thiếu xds_control HTTP/2 declaration và node sai. Viết test cho cấu hình hợp lệ, typo top-level và node sai. Liệt kê riêng điều chưa được validator chứng minh.

Nếu muốn chạy, tạo thư mục trống riêng và lấy implementation từ mục 7 theo đúng tên file. Có thể đọc code ngay để theo dõi cách dựng. Giữ nguyên acceptance test ở bài học. Không import module private của Maestro, không đọc `.env` và không gộp lab độc lập với snapshot trước.

Các bước thực hành:

1. Ghi input/output, invariants và lỗi cần từ chối bằng một bảng ngắn.
2. Tạo `go.mod`, imports và types bằng các thư viện trong bài; dùng test bài học làm acceptance test.
3. Chạy test và giải thích từng failure trước khi đổi code. Phải giữ cả negative cases.
4. Đối chiếu integration map trong bài học: thay đổi nằm trên request path hay control path? Ai sở hữu tài nguyên và ai hủy context?
5. Ghi bằng chứng đã chạy, giới hạn chưa chạy, và một trade-off bạn chấp nhận.

Tiêu chí hoàn thành: source đủ compile, test có assertion về hành vi và lỗi, không bỏ qua lỗi setup, không dùng fixture identity như authentication thật. Buổi 024 cần phân biệt codegen, bufconn, snapshot validation và HTTP xuyên Envoy.

Integration map: [HTTP snapshot chặng trước](../../UNG-DUNG-HOAN-CHINH.md) xử lý identity→tenant→Service.Get→provider/cache bằng net/http. Buổi 019 bổ sung lớp **OpenAPI, HTTP transcoding và Envoy bootstrap**; [milestone 024](../../MILESTONE-TRANSPORT.md) dùng cơ chế này trên đường HTTP→Envoy→gRPC hoặc đường registration→xDS. Điểm nối nghiệp vụ là DeviceServer.Lookup; bài lab riêng không tự động cài vào process tích hợp.

<a id="solutions"></a>

## 7. Hướng dẫn triển khai và code đầy đủ

Mở phần dưới để theo dõi cách triển khai, code và tests ngay trong buổi học. Tự làm lại là tùy chọn; bạn không cần giải bài trước khi xem hướng dẫn.

<details>
<summary>Mở hướng dẫn triển khai và code đầy đủ</summary>

<!-- BEGIN SOLUTIONS -->

[Phạm vi triển khai](BAI-HOC.md#exercises) · [Hướng dẫn và code](BAI-HOC.md#solutions) · [Milestone transport](../../MILESTONE-TRANSPORT.md)

Integration map: [HTTP snapshot chặng trước](../../UNG-DUNG-HOAN-CHINH.md) xử lý identity→tenant→Service.Get→provider/cache bằng net/http. Buổi 019 bổ sung lớp **OpenAPI, HTTP transcoding và Envoy bootstrap**; [milestone 024](../../MILESTONE-TRANSPORT.md) dùng cơ chế này trên đường HTTP→Envoy→gRPC hoặc đường registration→xDS. Điểm nối nghiệp vụ là DeviceServer.Lookup; bài lab riêng không tự động cài vào process tích hợp.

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

#### `config.go`

```go
package transport

import (
	"fmt"
	"gopkg.in/yaml.v3"
	"strings"
)

type Bootstrap struct {
	Node struct {
		ID      string `yaml:"id"`
		Cluster string `yaml:"cluster"`
	} `yaml:"node"`
	Dynamic struct {
		CDS map[string]any `yaml:"cds_config"`
		LDS map[string]any `yaml:"lds_config"`
		ADS map[string]any `yaml:"ads_config"`
	} `yaml:"dynamic_resources"`
	Static struct {
		Clusters []struct {
			Name       string         `yaml:"name"`
			Type       string         `yaml:"type"`
			Connect    string         `yaml:"connect_timeout"`
			Protocol   map[string]any `yaml:"typed_extension_protocol_options"`
			Assignment map[string]any `yaml:"load_assignment"`
		} `yaml:"clusters"`
	} `yaml:"static_resources"`
	Admin map[string]any `yaml:"admin"`
}

func ValidateBootstrap(b []byte) error {
	var c Bootstrap
	d := yaml.NewDecoder(strings.NewReader(string(b)))
	d.KnownFields(true)
	if e := d.Decode(&c); e != nil {
		return e
	}
	if c.Node.ID != "course-envoy" || len(c.Dynamic.CDS) == 0 || len(c.Dynamic.LDS) == 0 || len(c.Dynamic.ADS) == 0 {
		return fmt.Errorf("node/CDS/LDS/ADS required")
	}
	for _, cl := range c.Static.Clusters {
		if cl.Name != "xds_control" || cl.Connect == "" {
			continue
		}
		opts, ok := cl.Protocol["envoy.extensions.upstreams.http.v3.HttpProtocolOptions"].(map[string]any)
		if !ok {
			continue
		}
		explicit, ok := opts["explicit_http_config"].(map[string]any)
		if !ok {
			continue
		}
		if _, ok = explicit["http2_protocol_options"]; ok {
			return nil
		}
	}
	return fmt.Errorf("missing HTTP/2 xds_control")
}
```

#### `config_test.go`

```go
package transport

import (
	"os"
	"strings"
	"testing"
)

func TestConfig(t *testing.T) {
	b, e := os.ReadFile("envoy.yaml")
	if e != nil {
		t.Fatal(e)
	}
	if e = ValidateBootstrap(b); e != nil {
		t.Fatal(e)
	}
	if e = ValidateBootstrap([]byte(strings.Replace(string(b), "course-envoy", "wrong", 1))); e == nil {
		t.Fatal("accepted wrong node")
	}
	if e = ValidateBootstrap(append(b, []byte("typo: true\n")...)); e == nil {
		t.Fatal("unknown top-level field")
	}
}

func TestMissingHTTP2(t *testing.T) {
	b, e := os.ReadFile("envoy.yaml")
	if e != nil {
		t.Fatal(e)
	}
	if e = ValidateBootstrap([]byte(strings.ReplaceAll(string(b), "http2_protocol_options", "http_protocol_options"))); e == nil {
		t.Fatal("HTTP/1 xDS accepted")
	}
}
```

#### `envoy.yaml`

```yaml
node: {id: course-envoy, cluster: course}
admin:
  address: {socket_address: {address: 127.0.0.1, port_value: 19000}}
dynamic_resources:
  ads_config:
    api_type: GRPC
    transport_api_version: V3
    grpc_services: [{envoy_grpc: {cluster_name: xds_control}}]
  cds_config: {ads: {}, resource_api_version: V3}
  lds_config: {ads: {}, resource_api_version: V3}
static_resources:
  clusters:
  - name: xds_control
    type: STATIC
    connect_timeout: 2s
    typed_extension_protocol_options:
      envoy.extensions.upstreams.http.v3.HttpProtocolOptions:
        '@type': type.googleapis.com/envoy.extensions.upstreams.http.v3.HttpProtocolOptions
        explicit_http_config: {http2_protocol_options: {}}
    load_assignment:
      cluster_name: xds_control
      endpoints:
      - lb_endpoints:
        - endpoint:
            address: {socket_address: {address: 127.0.0.1, port_value: 18000}}
```

#### `openapi.yaml`

```yaml
openapi: 3.0.3
info: {title: Course transport, version: 1.0.0}
paths:
  /v1/devices/{device_id}:
    get:
      operationId: getDevice
      parameters:
      - {name: device_id, in: path, required: true, schema: {type: string, minLength: 1}}
      - {name: limit, in: query, schema: {type: integer, format: int32, minimum: 0}}
      responses:
        '200':
          description: Device
          content:
            application/json:
              schema:
                type: object
                properties:
                  deviceId: {type: string}
                  tenantId: {type: string}
                  revision: {type: string, pattern: '^-?[0-9]+$'}
        '400': {description: Invalid argument}
        '401': {description: Missing trusted identity}
```

Cách đọc lời giải: tìm invariant ở entry point, lần theo nhánh lỗi trước nhánh thành công, rồi đối chiếu test. Test dùng thư viện runtime thực; mỗi lab vẫn chỉ chứng minh phạm vi được mô tả trong bài học.

Đã chạy tại môi trường biên soạn: Go 1.26.5, `go test -race -count=1`; dependency lấy từ cache công khai bằng GOPROXY=off và GOSUMDB=off chỉ cho lần kiểm offline. Lệnh học viên bình thường giữ checksum database mặc định. Không suy từ bufconn/validator ra việc đã chạy Envoy, TLS hoặc môi trường production.

<!-- END SOLUTIONS -->

</details>
