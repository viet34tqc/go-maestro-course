# Session 081 — OpenTelemetry, Prometheus và observability

**Nhóm:** Architecture và nâng cao. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Bạn sẽ chọn dữ liệu phù hợp cho trace, log và metric để vừa tìm được nguyên nhân vừa tránh số series tăng không giới hạn. Hàm Observe giúp luyện nhóm method/status thành tập hữu hạn và đếm đúng khi nhiều goroutine gọi cùng lúc.

## 2. Fundamental concepts

Khi một request chậm, chỉ biết HTTP trả 500 chưa cho biết nó chậm ở gateway, provider hay database. Trace nối các bước của request thành các span, còn metrics tổng hợp tần suất, lỗi và thời gian qua nhiều request. Logs giữ những sự kiện cụ thể với tên field để người vận hành tra chi tiết. OpenTelemetry, Prometheus và slog hỗ trợ ba phần này, nhưng chúng không tự liên kết chỉ vì cùng nằm trong một deployment.

Context phải được lấy từ request vào rồi truyền tiếp khi gọi upstream để các span thuộc cùng trace. Nếu client helper đổi sang context.Background, nó có thể làm upstream bắt đầu trace khác dù root trace vẫn tồn tại. Trace ID chỉ giúp nối dấu vết, không phải credential để quyết định quyền, nên caller tự đặt traceparent không đổi được danh tính. Khi ghi span hoặc log cũng phải lọc token và giới hạn dữ liệu thay vì ghi mọi metadata hoặc body.

Chương trình sau tách riêng cơ chế vừa giải thích để bạn theo dõi được dữ liệu trước và sau khi xử lý. Đây là chương trình Go độc lập, chỉ dùng standard library:

## 3. Mental model

Một trace nối các spans bằng context được truyền giữa các bước. Metrics gom nhiều request thành số liệu, nên labels phải có số lượng giá trị được kiểm soát thay vì chứa mọi user ID.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

func main() {
	counts := map[string]int{}
	for i := 0; i < 1000; i++ {
		rawPath := fmt.Sprintf("/devices/%d", i)
		_ = rawPath
		counts["get_device:2xx"]++
	}
	fmt.Println(len(counts), counts["get_device:2xx"])
}

// Output:
// 1 1000
```

Chương trình xử lý một nghìn path khác nhau nhưng chỉ tạo một key get_device:2xx, nên số series không tăng theo số thiết bị. Nếu thêm device_id vào label, Prometheus phải giữ nhiều tổ hợp giá trị, và histogram còn nhân thêm buckets khiến bộ nhớ cùng truy vấn đắt hơn. RED là rate, errors và duration cho request; duration thường ghi bằng giây, còn method và status nên được nhóm thành tập hữu hạn. Chi tiết ID phù hợp hơn với log có quyền truy cập hoặc trace được sampling, không nhất thiết với metric label.

## 5. Why & Trade-offs

Trace, metrics và logs phù hợp với những câu hỏi khác nhau nên cần được nối bằng context và các thông tin tương quan ổn định. Metric có label ít giá trị giúp nhìn toàn hệ thống, còn log hoặc trace giữ chi tiết của một request. Khi triển khai, nhóm phát triển cần tính cả sampling, exporter và shutdown để dữ liệu chẩn đoán không mất ngay lúc service đang gặp vấn đề hoặc bị dừng.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết code:** hoàn thành `func(r *Recorder) Observe(method string,status int) string` trong khung code bên dưới. Giữ nguyên tên hàm, tham số, kiểu trả về và tests. Observe cần đưa method và status về các nhóm hữu hạn, để một nghìn device path không tạo một nghìn series. Khi được gọi đồng thời, Recorder không được race và phải đếm chính xác tổng số lần quan sát.
2. **Giải thích:** Thêm device_id vào label của histogram giúp tìm từng thiết bị, nhưng sẽ tốn gì khi số thiết bị tăng? Cho một ví dụ cụ thể và cách kiểm tra.
3. **Đoán kết quả:** trước khi hoàn thiện và chạy chương trình ở khung code bài tập, dự đoán output của `main` trong source. Giải thích nhánh code tạo từng giá trị, không dựa vào tốc độ goroutine.
4. **Tìm lỗi:** Client helper tạo `context.Background()` trước khi gọi upstream. Root trace có dữ liệu nhưng upstream dùng trace ID khác. Phải truyền context nào và kiểm tra liên kết span ra sao? Chỉ rõ nơi cần sửa và một test ngăn lỗi quay lại.

### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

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

func NewRecorder() *Recorder                                 { return &Recorder{Counts: map[string]int{}} }
func (r *Recorder) Observe(method string, status int) string { panic("exercise not implemented") }
func main()                                                  { r := NewRecorder(); fmt.Println(r.Observe("/devices/customer-secret", http.StatusOK)) }

var (
	_ = fmt.Sprint
	_ = http.StatusOK
	_ = sync.Mutex{}
)
```


### Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](BAI-HOC.md#solutions) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.

<a id="solutions"></a>

## 7. Solutions

Hãy thử làm bài tập trước, rồi mở phần dưới để đối chiếu cách làm, code và tests.

<details>
<summary>Xem lời giải và code đầy đủ</summary>

<!-- BEGIN SOLUTIONS -->

### Cách suy nghĩ và đáp án


### Đáp án bài tập 1

Hàm cần viết: `func(r *Recorder) Observe(method string,status int) string`.

Bạn có thể đối chiếu với [code đầy đủ và tests](BAI-HOC.md#solutions); các kiểu và hàm phụ nằm cùng file để bạn xem chúng phối hợp ra sao. Đoạn hàm dưới cần đặt trong package của ví dụ, vì vậy không chạy độc lập như chương trình nhỏ ở phần lý thuyết:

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


### Đáp án bài tập 2

**Câu hỏi:** Thêm device_id vào histogram labels để debug nhanh có đánh đổi gì?

Thêm device_id làm số series tăng theo số thiết bị nhân với method, status và các bucket của histogram. Khi số thiết bị lớn, việc tìm lỗi thuận tiện cho một ID có thể đổi thành tốn nhiều bộ nhớ và query chậm cho cả hệ thống. Metric nên dùng các nhóm hữu hạn như route và outcome, thay vì tạo một chuỗi mới cho mỗi thiết bị.

Chi tiết device ID có thể nằm trong log với quyền đọc phù hợp hoặc sampled trace; nếu hệ thống hỗ trợ thì exemplar có thể giúp nối từ metric tới trace. Test nhiều nghìn raw path nhưng số series vẫn nhỏ kiểm tra được giới hạn này. Trong deployment còn cần theo dõi series count thực tế để bắt label mới gây tăng tải.

### Đáp án bài tập 3 — Đoán kết quả

```text
other:2xx
```

Path /devices/customer-secret không phải method nằm trong danh sách đã biết nên đổi thành other. HTTP 200 được nhóm vào 2xx, tạo key other:2xx.

### Đáp án bài tập 4 — Tìm lỗi

Giữ context của handler khi gọi client, để client inject trace context vào request ra. Không thay bằng context.Background ở giữa chuỗi. Dùng exporter trong bộ nhớ để kiểm tra span upstream cùng trace ID và có parent phù hợp; deployment thật còn cần kiểm tra collector nhận trace.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session081

go 1.25.0
```

#### `main.go`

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


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `main_test.go`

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


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
