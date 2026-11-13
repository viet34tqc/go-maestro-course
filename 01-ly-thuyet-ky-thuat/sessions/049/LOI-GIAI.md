# Session 049 — Lời giải: Health và observability

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Hàm cần giữ nguyên tên, tham số và kiểu trả về sau:

```go
func Probe(h *Health,kind string)int
```

Nếu h là nil, trả 503 vì không có dữ liệu để xác nhận sức khỏe. Sau đó chọn theo kind: live trả 200 khi object tồn tại, startup xét Started, còn ready cần Started và Ready cùng đúng và Draining sai. Dùng Load để đọc các atomic.Bool thay vì truy cập trực tiếp bộ nhớ của chúng.

Với startup hoặc ready chưa đạt điều kiện, trả 503. Nếu kind không thuộc ba giá trị đã biết, trả 404. Đừng thêm điều kiện DB vào nhánh live chỉ vì nó cần cho nhánh ready; như vậy sẽ làm thay đổi ý nghĩa từng probe.

```sh
GOWORK=off GOTOOLCHAIN=local go test -tags exercise ./exercises/b11
```

## Đáp án bài tập 2

DB mất kết nối có thể khiến service không xử lý được request mới nên readiness thất bại. Nếu coi sự cố đó là liveness thất bại, hệ thống có thể liên tục restart mọi bản sao trong khi DB chưa phục hồi, làm tình hình tệ hơn.

Trong lúc drain, startup vẫn true vì khởi tạo đã hoàn thành. Readiness chuyển false để ngừng nhận việc mới, còn liveness có thể tiếp tục true để service có thời gian kết thúc việc cũ. Test nên kiểm tra các trạng thái này riêng thay vì chỉ kiểm tra lúc service hoàn toàn khỏe.

## Đáp án dự đoán output

Chương trình in các dòng sau:

```text
true
false
```

Lần đầu đủ cả điều kiện nhận việc. Lần sau draining đã true nên readiness false, dù khởi tạo và tài nguyên vẫn sẵn sàng.

## Đáp án tìm và sửa lỗi

Điều kiện databaseOK bị áp dụng cho mọi probe nên DB tạm lỗi cũng làm liveness thất bại. Tách xử lý theo kind như yêu cầu Probe. Trong test, cho dependency chưa sẵn sàng rồi kiểm tra ready trả 503 nhưng live vẫn trả 200 khi Health tồn tại.

Bạn có thể đối chiếu [bài học](../049/BAI-HOC.md) và [code đầy đủ và tests](LOI-GIAI.md) để chọn trường hợp kiểm tra tương ứng.


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session049

go 1.25.0
```

### `main.go`

```go
package main

import (
	"fmt"
	"net/http"
	"sync/atomic"
)

type Health struct {
	Started  atomic.Bool
	Ready    atomic.Bool
	Draining atomic.Bool
}

func Probe(h *Health, kind string) int {
	if h == nil {
		return http.StatusServiceUnavailable
	}
	switch kind {
	case "live":
		return http.StatusOK
	case "startup":
		if h.Started.Load() {
			return http.StatusOK
		}
	case "ready":
		if h.Started.Load() && h.Ready.Load() && !h.Draining.Load() {
			return http.StatusOK
		}
	default:
		return http.StatusNotFound
	}
	return http.StatusServiceUnavailable
}
func (h *Health) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	code := Probe(h, r.URL.Query().Get("kind"))
	w.WriteHeader(code)
	fmt.Fprintln(w, http.StatusText(code))
}
func main() {
	h := &Health{}
	h.Started.Store(true)
	h.Ready.Store(true)
	fmt.Println(Probe(h, "live"), Probe(h, "ready"))
	h.Draining.Store(true)
	fmt.Println(Probe(h, "ready"))
}
```


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `main_test.go`

```go
package main

import (
	"net/http/httptest"
	"testing"
)

func TestProbe(t *testing.T) {
	h := &Health{}
	if Probe(h, "live") != 200 || Probe(h, "ready") != 503 || Probe(h, "startup") != 503 {
		t.Fatal("initial semantics")
	}
	h.Started.Store(true)
	h.Ready.Store(true)
	if Probe(h, "ready") != 200 {
		t.Fatal("ready")
	}
	h.Draining.Store(true)
	if Probe(h, "ready") != 503 || Probe(h, "live") != 200 {
		t.Fatal("draining must not imply dead")
	}
	h.Draining.Store(false)
	h.Ready.Store(false)
	if Probe(h, "ready") != 503 || Probe(h, "startup") != 200 {
		t.Fatal("dependency outage must not undo startup")
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/?kind=ready", nil))
	if w.Code != 503 || w.Body.String() != "Service Unavailable\n" {
		t.Fatalf("response %d %q", w.Code, w.Body.String())
	}
	if Probe(h, "unknown") != 404 || Probe(nil, "ready") != 503 {
		t.Fatal("invalid probe handling")
	}
}
```


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
