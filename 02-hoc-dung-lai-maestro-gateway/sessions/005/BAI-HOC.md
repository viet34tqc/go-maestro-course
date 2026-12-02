# Buổi 05 — HTTP server, health và public contract đầu tiên

> **Đặt bài này vào hệ thống:** [business/actors](../../hieu-he-thong/01-business.md) · [system context](../../hieu-he-thong/02-system-context.md) · [read flow](../../hieu-he-thong/03-read-flow.md) · [ownership và dữ liệu](../../hieu-he-thong/04-domain-data.md). Các bài này nối actor, kết quả nghiệp vụ và flow thực tế trước khi đi sâu kỹ thuật.

[Epic: E01 — Tra cứu đúng thiết bị](../../epics/01-tra-cuu-thiet-bi.md) · [Đề bài dự án](../../DE-BAI-DU-AN.md) · [Session trước](../004/BAI-HOC.md) · [Session tiếp](../006/BAI-HOC.md)

## 0. Từ requirement đến bước triển khai này

**Yêu cầu đang giải quyết:** Ứng dụng phải gọi được lookup qua HTTP và hiểu lỗi trả về.

**Người hướng dẫn phân tích:** Sau khi hành vi đúng đã rõ, ta mới quyết định cách đưa ID vào use case và map kết quả ra response.

**Quyết định và trade-off:** Viết nghiệp vụ trong handler ngắn lúc đầu nhưng khó dùng lại; adapter HTTP mỏng thêm mapping nhưng giữ use case độc lập.

**Plan của bước này:** Chốt method/path/input của lab → đăng ký handler → parse/validate → gọi service → map error/JSON → health endpoint.

**Nghiệm thu và điều cần quan sát:** Tests đi qua HTTP handler kiểm status/body; health sống không tự chứng minh provider sẵn sàng.

Bạn có thể đọc hướng dẫn và code ngay tại [mục 7](#solutions), cùng tests ở phần ví dụ. Mục 6 là phạm vi triển khai để theo dõi, không yêu cầu tự giải trước. Các quyết định mẫu ở đây phục vụ bản học; contract và chính sách production cần đối chiếu riêng.


> Session này thuộc chặng HTTP foundation 001–016. “Ứng dụng cuối” trong chặng này là snapshot HTTP; các tầng gRPC/xDS, identity/data và vận hành được học tiếp ở 017–040. Xem [lộ trình mở rộng](../../LO-TRINH-40-SESSION.md).

[Mục lục](../../README.md) · [Phạm vi triển khai](BAI-HOC.md#exercises) · [Hướng dẫn và code](BAI-HOC.md#solutions)

Thời lượng gợi ý: 75–110 phút. Đây là một focused implementation lab độc lập; module của buổi này không import file của buổi khác. Sau khi làm, dùng integration map để tìm cơ chế tương ứng trong gateway cuối.

## 1. Learning objectives

Bạn viết handler GET có JSON contract, liveness, validation ID và no-store. Bạn kiểm tra routing bằng httptest recorder trước khi chạy process thật.

## 2. Fundamental concepts

Handler là adapter từ HTTP sang use case. Nó lấy path parameter, kiểm tra input, truyền request context vào Reader, rồi serialize domain result. Không mở kết nối upstream ngay trong handler nếu điều đó làm lẫn routing, retry và cache với contract HTTP.

Public contract gồm method, path, status, header và JSON shape. Chỉ trả đúng JSON là chưa đủ: POST tới endpoint chỉ đọc phải bị từ chối, lỗi không được vô tình cache chung giữa các tenant. Cache-Control: no-store trong bản học yêu cầu intermediary không giữ response riêng tư; nó không thay thế auth hoặc scoped cache phía service.

Liveness trả lời process có thể phục vụ HTTP ở mức tối thiểu hay không. Nó không cần gọi AO/CloudCheck cho mỗi probe. Readiness ở buổi 13 còn phản ánh service có đang drain và được nhận công việc mới không. Nếu gộp hai probe, upstream chậm có thể khiến orchestrator restart process không cần thiết.

Go ServeMux có pattern method/path từ Go 1.22; bộ lab chọn Go 1.25 để thống nhất toolchain với ứng dụng tổng hợp. httptest.NewRecorder không mở socket, giúp kiểm tra HTTP boundary nhanh và xác định. Lab này chưa có auth nên chỉ là bài cục bộ; buổi 6 bổ sung ranh giới identity.

## 3. Mental model

Handler là phiên dịch viên ở cửa: chuyển câu hỏi HTTP thành lời gọi Go và chuyển kết quả Go thành response. Nó không nên vừa phiên dịch vừa quyết định account upstream và cách retry.

## 4. Worked examples

Đoạn dưới là file `solution_test.go` đầy đủ, chạy cùng implementation của buổi này trong [lời giải](BAI-HOC.md#solutions). Đọc input và điều kiện lỗi cùng implementation để thấy từng yêu cầu được kiểm chứng thế nào. Đây cũng là bộ acceptance test cho bài tập; không cần tài khoản provider hoặc repository source.

```go
package solution

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"
)

type reader struct{}

func (reader) Get(_ context.Context, id string) (Device, error) {
	return Device{ID: id, Name: "Router"}, nil
}
func TestHTTP(t *testing.T) {
	h := Handler(reader{})
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/devices/x", nil))
	if w.Code != 200 || w.Header().Get("Cache-Control") != "no-store" || !strings.Contains(w.Body.String(), `"id":"x"`) {
		t.Fatal(w)
	}
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("POST", "/devices/x", nil))
	if w.Code != 405 {
		t.Fatal(w.Code)
	}
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/health/live", nil))
	if w.Code != 204 {
		t.Fatal(w.Code)
	}
}
```

Mỗi nhánh test thay đổi một điều kiện ở ranh giới đang học. `t.Fatal` làm test thất bại ngay nếu invariant bị vi phạm; không chỉ in log rồi vẫn báo pass. Phần giải thích cơ chế phía trên cho biết vì sao output đó đúng. Hãy đổi một input sau khi chạy thành công để chứng minh bạn hiểu điều kiện đang bảo vệ.

## 5. Why & Trade-offs

net/http đủ cho lát cắt nhỏ và ít dependency. Framework có thể tiện khi nhiều endpoint nhưng không tự giải quyết trust, ownership hay error contract. Bản lab chỉ có liveness và chưa có trusted identity; không xem nó là server public hoàn chỉnh.

### Integration map vào gateway cuối

`http.go` chứa Handler của snapshot, có cả liveness/readiness và IdentityResolver. `cmd/gateway/main.go` tạo http.Server với timeout; module handler không tự bind port.

[Buổi trước](../004/BAI-HOC.md) · [Buổi sau](../006/BAI-HOC.md)

<a id="exercises"></a>

## 6. Phạm vi triển khai và tiêu chí nghiệm thu

### Sản phẩm cần hoàn thành

Một module Go riêng gồm `go.mod`, `solution.go` và `solution_test.go`. Không chép source của buổi trước vào module này. Các type lặp tên là chủ ý để từng lab có thể đọc và kiểm tra độc lập.

### Nội dung sẽ được hướng dẫn

Viết Reader và Handler có GET /devices/{id}, GET /health/live. ID trắng/quá dài trả 400, lỗi Reader trả 502, success JSON và no-store. Test success, 405 và liveness bằng recorder.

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

Đặt method trong mux pattern rồi đọc PathValue. Ghi header trước body. Khi JSON encode đã bắt đầu mà lỗi socket xảy ra, không cố ghi một response lỗi thứ hai.

Đây là toàn bộ code của lab, không có file ẩn hoặc import từ source Maestro. Chép ba khối dưới vào một thư mục thực hành trống. Tên package của lab là `solution`; snapshot cuối dùng package `gateway` và được lắp riêng.

#### `go.mod`

```text
module example.com/learn/maestro-lab/005

go 1.25.0
```

#### `solution.go`

```go
package solution

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
)

type Device struct {
	ID   string `json:"id"`
	Name string `json:"displayName"`
}
type Reader interface {
	Get(context.Context, string) (Device, error)
}

func Handler(reader Reader) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health/live", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) })
	mux.HandleFunc("GET /devices/{id}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		id := r.PathValue("id")
		if strings.TrimSpace(id) == "" || len(id) > 128 {
			http.Error(w, "invalid id", 400)
			return
		}
		d, e := reader.Get(r.Context(), id)
		if e != nil {
			http.Error(w, "upstream unavailable", 502)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(d)
	})
	return mux
}
```

#### `solution_test.go`

```go
package solution

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"
)

type reader struct{}

func (reader) Get(_ context.Context, id string) (Device, error) {
	return Device{ID: id, Name: "Router"}, nil
}
func TestHTTP(t *testing.T) {
	h := Handler(reader{})
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/devices/x", nil))
	if w.Code != 200 || w.Header().Get("Cache-Control") != "no-store" || !strings.Contains(w.Body.String(), `"id":"x"`) {
		t.Fatal(w)
	}
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("POST", "/devices/x", nil))
	if w.Code != 405 {
		t.Fatal(w.Code)
	}
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/health/live", nil))
	if w.Code != 204 {
		t.Fatal(w.Code)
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

`http.go` chứa Handler của snapshot, có cả liveness/readiness và IdentityResolver. `cmd/gateway/main.go` tạo http.Server với timeout; module handler không tự bind port.

Đọc [hướng dẫn lắp ghép](../../CHUAN-BI.md) trước khi chuyển lab thành thay đổi thật. Đừng nối các `solution.go` vào cùng package: chúng là các mô hình độc lập để làm lộ cơ chế, còn snapshot cuối đã hợp nhất các trách nhiệm một cách nhất quán.

<!-- END SOLUTIONS -->

</details>
