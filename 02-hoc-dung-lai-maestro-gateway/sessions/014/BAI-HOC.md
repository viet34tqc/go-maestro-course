# Buổi 14 — Boundary tests và hai Go fixtures để chạy end-to-end

> **Đặt bài này vào hệ thống:** [business/actors](../../hieu-he-thong/01-business.md) · [system context](../../hieu-he-thong/02-system-context.md) · [read flow](../../hieu-he-thong/03-read-flow.md) · [ownership và dữ liệu](../../hieu-he-thong/04-domain-data.md). Các bài này nối actor, kết quả nghiệp vụ và flow thực tế trước khi đi sâu kỹ thuật.

[Epic: E02 — Provider và độ tin cậy](../../epics/02-provider-va-do-tin-cay.md) · [Đề bài dự án](../../DE-BAI-DU-AN.md) · [Session trước](../013/BAI-HOC.md) · [Session tiếp](../015/BAI-HOC.md)

## 0. Từ requirement đến bước triển khai này

**Yêu cầu đang giải quyết:** Cần biết lỗi nằm ở use case hay cách gọi API bên ngoài.

**Người hướng dẫn phân tích:** Fake thuần kiểm quy tắc, còn HTTP boundary kiểm method/path/header/body và context. Hai phép kiểm chứng minh hai điều khác nhau.

**Quyết định và trade-off:** Chỉ unit test nhanh nhưng bỏ wiring; HTTP fixtures tốn setup/socket nhưng thấy serialization. Lab kết hợp theo ranh giới cần quan sát.

**Plan của bước này:** Định nghĩa fixture đúng/lỗi → gọi adapter qua HTTP boundary → đi qua handler/use case → kiểm response/cancel → cleanup servers.

**Nghiệm thu và điều cần quan sát:** Assertion kiểm dữ liệu và lỗi thật, không chỉ log; ghi rõ nếu môi trường không mở được loopback socket.

Bạn có thể đọc hướng dẫn và code ngay tại [mục 7](#solutions), cùng tests ở phần ví dụ. Mục 6 là phạm vi triển khai để theo dõi, không yêu cầu tự giải trước. Các quyết định mẫu ở đây phục vụ bản học; contract và chính sách production cần đối chiếu riêng.


> Session này thuộc chặng HTTP foundation 001–016. “Ứng dụng cuối” trong chặng này là snapshot HTTP; các tầng gRPC/xDS, identity/data và vận hành được học tiếp ở 017–040. Xem [lộ trình mở rộng](../../LO-TRINH-40-SESSION.md).

[Mục lục](../../README.md) · [Phạm vi triển khai](BAI-HOC.md#exercises) · [Hướng dẫn và code](BAI-HOC.md#solutions)

Thời lượng gợi ý: 75–110 phút. Đây là một focused implementation lab độc lập; module của buổi này không import file của buổi khác. Sau khi làm, dùng integration map để tìm cơ chế tương ứng trong gateway cuối.

## 1. Learning objectives

Bạn phân biệt unit test, HTTP boundary test và smoke test process. Bạn dùng hai httptest servers port động để kiểm adapter và sau đó chạy hai fixtures Go của snapshot.

## 2. Fundamental concepts

Unit test cho biết quy tắc đúng với fake; boundary test kiểm chi tiết serialization và HTTP; smoke test kiểm các process được lắp và dừng thật. Ba tầng bổ sung nhau. Một fake trả Device đúng không phát hiện sai JSON field CloudCheck; một HTTP 200 cũng không bảo đảm process nhận SIGTERM và cleanup đúng.

httptest.NewServer dùng listener local với port động nên không giành một port cố định của máy. Defer Close giữ ownership rõ. Lab tạo AO fixture trả id/name và CloudCheck fixture trả serial/label, gọi cùng /devices/x rồi normalize. Dùng schema sai phải lỗi, giúp test không chỉ kiểm happy path.

Test cần socket khác với recorder test ở buổi 5. Nếu môi trường không cho mở loopback socket, báo giới hạn môi trường thay vì sửa assertion để test “xanh”. Không kill process lạ để lấy port; đổi port của fixtures và gateway theo hướng dẫn.

Trong snapshot cuối, `cmd/fixtures` là chương trình Go chạy hai upstream mô phỏng, còn `cmd/gateway` là chương trình Go riêng. Chạy chúng ở hai terminal giúp người học thấy ranh giới process thật. Dữ liệu demo-a/demo-b là fixture công khai, không phải credential production.

## 3. Mental model

Unit test là kiểm từng bánh răng, boundary test là thử hai bánh khớp nhau, smoke test là bật cả máy rồi tắt đúng cách. Một tầng tốt không miễn cho hai tầng còn lại.

## 4. Worked examples

Đoạn dưới là file `solution_test.go` đầy đủ, chạy cùng implementation của buổi này trong [lời giải](BAI-HOC.md#solutions). Đọc input và điều kiện lỗi cùng implementation để thấy từng yêu cầu được kiểm chứng thế nào. Đây cũng là bộ acceptance test cho bài tập; không cần tài khoản provider hoặc repository source.

```go
package solution

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTwoFixtures(t *testing.T) {
	ao := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/devices/x" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"x","name":"AO fixture"}`))
	}))
	defer ao.Close()
	cc := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/devices/x" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"serial":"x","label":"CloudCheck fixture"}`))
	}))
	defer cc.Close()
	a, e := Fetch(context.Background(), ao.Client(), ao.URL, "ao")
	if e != nil || a.Name != "AO fixture" {
		t.Fatal(a, e)
	}
	b, e := Fetch(context.Background(), cc.Client(), cc.URL, "cc")
	if e != nil || b.Name != "CloudCheck fixture" {
		t.Fatal(b, e)
	}
	if _, e = Fetch(context.Background(), cc.Client(), cc.URL, "ao"); e == nil {
		t.Fatal("wrong schema accepted")
	}
}
```

Mỗi nhánh test thay đổi một điều kiện ở ranh giới đang học. `t.Fatal` làm test thất bại ngay nếu invariant bị vi phạm; không chỉ in log rồi vẫn báo pass. Phần giải thích cơ chế phía trên cho biết vì sao output đó đúng. Hãy đổi một input sau khi chạy thành công để chứng minh bạn hiểu điều kiện đang bảo vệ.

## 5. Why & Trade-offs

Local fixtures cho kịch bản xác định nhưng không mô phỏng đầy đủ provider production, TLS, rate limit hay outages kéo dài. Bộ test này không tuyên bố coverage toàn bộ repository. Trước khi thêm nhiều test giống nhau, chọn ranh giới nào còn chưa được kiểm chứng.

### Integration map vào gateway cuối

`http_test.go` và `service_test.go` chứa tests snapshot; `cmd/fixtures/main.go` chạy hai upstream Go. Các lệnh chạy process cuối nằm ở UNG-DUNG-HOAN-CHINH, không cần Python fixture hoặc dịch vụ thật.

[Buổi trước](../013/BAI-HOC.md) · [Buổi sau](../015/BAI-HOC.md)

<a id="exercises"></a>

## 6. Phạm vi triển khai và tiêu chí nghiệm thu

### Sản phẩm cần hoàn thành

Một module Go riêng gồm `go.mod`, `solution.go` và `solution_test.go`. Không chép source của buổi trước vào module này. Các type lặp tên là chủ ý để từng lab có thể đọc và kiểm tra độc lập.

### Nội dung sẽ được hướng dẫn

Viết Fetch và TestTwoFixtures đầy đủ. Dùng port động từ httptest.NewServer; test AO, CC và dùng sai schema. Sau đó chạy snapshot với hai Go fixtures theo hướng dẫn, gọi hai bearer demo và thử request chỉ có X-Tenant-ID.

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

Bắt đầu fixture tối thiểu với path/status/body rõ. Kiểm normalize qua client thật. Đóng cả hai server bằng defer; không dùng port hardcode trong automated test.

Đây là toàn bộ code của lab, không có file ẩn hoặc import từ source Maestro. Chép ba khối dưới vào một thư mục thực hành trống. Tên package của lab là `solution`; snapshot cuối dùng package `gateway` và được lắp riêng.

#### `go.mod`

```text
module example.com/learn/maestro-lab/014

go 1.25.0
```

#### `solution.go`

```go
package solution

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type Device struct{ ID, Name string }

func Fetch(ctx context.Context, client *http.Client, base, schema string) (Device, error) {
	req, e := http.NewRequestWithContext(ctx, http.MethodGet, base+"/devices/x", nil)
	if e != nil {
		return Device{}, e
	}
	resp, e := client.Do(req)
	if e != nil {
		return Device{}, e
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return Device{}, fmt.Errorf("status %d", resp.StatusCode)
	}
	raw, e := io.ReadAll(io.LimitReader(resp.Body, 65537))
	if e != nil {
		return Device{}, e
	}
	if len(raw) > 65536 {
		return Device{}, fmt.Errorf("too large")
	}
	var w struct {
		ID     string `json:"id"`
		Name   string `json:"name"`
		Serial string `json:"serial"`
		Label  string `json:"label"`
	}
	if e = json.Unmarshal(raw, &w); e != nil {
		return Device{}, e
	}
	var d Device
	switch schema {
	case "ao":
		d = Device{w.ID, w.Name}
	case "cc":
		d = Device{w.Serial, w.Label}
	default:
		return d, fmt.Errorf("schema")
	}
	if d.ID != "x" || d.Name == "" {
		return Device{}, fmt.Errorf("invalid device")
	}
	return d, nil
}
```

#### `solution_test.go`

```go
package solution

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTwoFixtures(t *testing.T) {
	ao := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/devices/x" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"x","name":"AO fixture"}`))
	}))
	defer ao.Close()
	cc := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/devices/x" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"serial":"x","label":"CloudCheck fixture"}`))
	}))
	defer cc.Close()
	a, e := Fetch(context.Background(), ao.Client(), ao.URL, "ao")
	if e != nil || a.Name != "AO fixture" {
		t.Fatal(a, e)
	}
	b, e := Fetch(context.Background(), cc.Client(), cc.URL, "cc")
	if e != nil || b.Name != "CloudCheck fixture" {
		t.Fatal(b, e)
	}
	if _, e = Fetch(context.Background(), cc.Client(), cc.URL, "ao"); e == nil {
		t.Fatal("wrong schema accepted")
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

`http_test.go` và `service_test.go` chứa tests snapshot; `cmd/fixtures/main.go` chạy hai upstream Go. Các lệnh chạy process cuối nằm ở UNG-DUNG-HOAN-CHINH, không cần Python fixture hoặc dịch vụ thật.

Đọc [hướng dẫn lắp ghép](../../CHUAN-BI.md) trước khi chuyển lab thành thay đổi thật. Đừng nối các `solution.go` vào cùng package: chúng là các mô hình độc lập để làm lộ cơ chế, còn snapshot cuối đã hợp nhất các trách nhiệm một cách nhất quán.

<!-- END SOLUTIONS -->

</details>
