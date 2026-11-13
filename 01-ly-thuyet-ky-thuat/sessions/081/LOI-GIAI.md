# Session 081 — Lời giải: OpenTelemetry, Prometheus và observability

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Hàm cần viết: `func(r *Recorder) Observe(method string,status int) string`.

Bạn có thể đối chiếu với [code đầy đủ và tests](LOI-GIAI.md); các kiểu và hàm phụ nằm cùng file để bạn xem chúng phối hợp ra sao. Đoạn hàm dưới cần đặt trong package của ví dụ, vì vậy không chạy độc lập như chương trình nhỏ ở phần lý thuyết:

```go
func (r *Recorder) Observe(method string, status int) string {
	route := "other"
	switch method {
	case "/stack.v1.DeviceService/GetDevice":
		route = "get_device"
	case "/stack.v1.DeviceService/CreateAction":
		route = "create_action"
	}
	class := "5xx"
	if status >= 100 && status < 600 {
		class = fmt.Sprintf("%dxx", status/100)
	}
	key := route + ":" + class
	r.mu.Lock()
	r.Counts[key]++
	r.mu.Unlock()
	return key
}
```

Observe đưa method vào danh sách tên đã biết hoặc nhóm other, rồi đưa status về một nhóm hữu hạn trước khi tạo key. Vì raw URL không trở thành key riêng, một nghìn device path vẫn được cộng vào cùng series trong mô hình. Mutex bảo vệ bước tăng Counts để các goroutine không làm mất lượt đếm. Test số series và tổng counts kiểm tra hai thuộc tính khác nhau: giới hạn số tổ hợp label và tính đúng khi gọi đồng thời.


## Đáp án bài tập 2

**Câu hỏi:** Thêm device_id vào histogram labels để debug nhanh có đánh đổi gì?

Thêm device_id làm số series tăng theo số thiết bị nhân với method, status và các bucket của histogram. Khi số thiết bị lớn, việc tìm lỗi thuận tiện cho một ID có thể đổi thành tốn nhiều bộ nhớ và query chậm cho cả hệ thống. Metric nên dùng các nhóm hữu hạn như route và outcome, thay vì tạo một chuỗi mới cho mỗi thiết bị.

Chi tiết device ID có thể nằm trong log với quyền đọc phù hợp hoặc sampled trace; nếu hệ thống hỗ trợ thì exemplar có thể giúp nối từ metric tới trace. Test nhiều nghìn raw path nhưng số series vẫn nhỏ kiểm tra được giới hạn này. Trong deployment còn cần theo dõi series count thực tế để bắt label mới gây tăng tải.

## Đáp án bài tập 3 — Đoán kết quả

```text
other:2xx
```

Path /devices/customer-secret không phải method nằm trong danh sách đã biết nên đổi thành other. HTTP 200 được nhóm vào 2xx, tạo key other:2xx.

## Đáp án bài tập 4 — Tìm lỗi

Giữ context của handler khi gọi client, để client inject trace context vào request ra. Không thay bằng context.Background ở giữa chuỗi. Dùng exporter trong bộ nhớ để kiểm tra span upstream cùng trace ID và có parent phù hợp; deployment thật còn cần kiểm tra collector nhận trace.


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session081

go 1.25.0
```

### `main.go`

```go
package main

import (
	"fmt"
	"net/http"
	"sync"
)

type Recorder struct {
	mu     sync.Mutex
	Counts map[string]int
}

func NewRecorder() *Recorder { return &Recorder{Counts: map[string]int{}} }
func (r *Recorder) Observe(method string, status int) string {
	route := "other"
	switch method {
	case "/stack.v1.DeviceService/GetDevice":
		route = "get_device"
	case "/stack.v1.DeviceService/CreateAction":
		route = "create_action"
	}
	class := "5xx"
	if status >= 100 && status < 600 {
		class = fmt.Sprintf("%dxx", status/100)
	}
	key := route + ":" + class
	r.mu.Lock()
	r.Counts[key]++
	r.mu.Unlock()
	return key
}
func main() { r := NewRecorder(); fmt.Println(r.Observe("/devices/customer-secret", http.StatusOK)) }
```


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `main_test.go`

```go
package main

import (
	"fmt"
	"sync"
	"testing"
)

func TestCardinality(t *testing.T) {
	r := NewRecorder()
	for i := 0; i < 1000; i++ {
		r.Observe(fmt.Sprintf("/devices/%d", i), 200)
	}
	if len(r.Counts) != 1 || r.Counts["other:2xx"] != 1000 {
		t.Fatal(r.Counts)
	}
	if r.Observe("/stack.v1.DeviceService/GetDevice", 503) != "get_device:5xx" {
		t.Fatal("known route")
	}
}
func TestConcurrent(t *testing.T) {
	r := NewRecorder()
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); r.Observe("x", 200) }()
	}
	wg.Wait()
	if r.Counts["other:2xx"] != 20 {
		t.Fatal(r.Counts)
	}
}
```


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
