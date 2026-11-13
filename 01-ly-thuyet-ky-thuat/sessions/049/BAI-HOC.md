# Session 049 — Health và observability

**Nhóm:** Backend thường dùng. Bạn nên đọc trước [Session 042](../042/BAI-HOC.md). Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Qua bài này, bạn sẽ viết được `Probe` và giải thích vì sao các bước xử lý được đặt theo thứ tự đó. Bạn cũng sẽ dùng ví dụ và test để phân biệt kết quả đúng với những lỗi thường gặp khi áp dụng kỹ thuật này.

## 2. Fundamental concepts

Một service có thể còn chạy nhưng tạm thời không nên nhận việc mới, chẳng hạn đang dừng hoặc DB cần thiết chưa sẵn sàng. Nếu dùng chung một cờ cho mọi trạng thái, hệ thống điều phối có thể khởi động lại service chỉ vì dependency tạm lỗi. Health check vì vậy thường tách ba câu hỏi.

Liveness hỏi tiến trình còn hoạt động không; startup hỏi khởi tạo đã xong chưa; readiness hỏi lúc này có nên gửi request mới vào không. Ví dụ đầu chỉ tính readiness từ ba cờ tương ứng.

## 3. Mental model

Observability giúp trả lời hệ thống đang phục vụ người dùng ra sao. Logs mô tả sự kiện, metrics gom số lượng theo thời gian, traces nối các bước của một request; ba loại bằng chứng bổ sung cho nhau.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

func ready(started, available, draining bool) bool {
	return started && available && !draining
}
func main() {
	fmt.Println(ready(true, true, false))
	fmt.Println(ready(true, true, true))
}

// Output:
// true
// false
```

Hàm ready yêu cầu started và available đều true, đồng thời draining phải false. Lời gọi đầu in true vì service đã khởi tạo, có thể phục vụ và chưa dừng. Lời gọi sau chỉ đổi draining thành true nhưng kết quả đã thành false: service cần hoàn tất việc cũ thay vì nhận thêm request.

Điều đó không có nghĩa startup quay về trạng thái chưa xong. Khởi tạo là việc đã hoàn tất trong quá khứ, còn readiness phản ánh khả năng nhận việc hiện tại. Bài Probe chuyển những câu hỏi này thành mã HTTP cụ thể.

Ví dụ thứ hai: DB ngắt kết nối tạm thời có thể làm readiness false nếu service cần DB để nhận việc mới. Liveness không tự phải thất bại trong tình huống đó, vì restart service chưa chắc sửa được DB. Tách hai probe giúp tránh vòng lặp restart không cần thiết.

## 5. Why & Trade-offs

Các probe giúp hệ thống điều phối chọn đúng hành động: đợi khởi tạo, ngừng gửi request hoặc khởi động lại tiến trình. atomic.Bool làm từng lần đọc/ghi cờ an toàn, nhưng đọc nhiều cờ riêng không tự tạo một snapshot chung. Hãy dùng mô hình trạng thái đủ rõ cho yêu cầu thay vì gộp mọi lỗi thành một cờ khỏe/không khỏe.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu Go về chủ đề này](https://kubernetes.io/docs/concepts/workloads/pods/probes/)
- [Các lệnh go](https://pkg.go.dev/cmd/go)

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

#### Bài tập 1 — Viết mã

Viết function theo tên, parameters và return types đã cho:

```go
func Probe(h *Health, kind string) int
```

Hãy giữ các hành vi sau khi triển khai:

- Nếu Health là nil, Probe trả 503. Khi object tồn tại, live trả 200; startup chỉ trả 200 sau khi Started đã đúng.
- Readiness trả 200 khi Started và Ready đều đúng, còn Draining sai. Nếu thiếu điều kiện nào, ready trả 503.
- Kind không được nhận diện trả 404. Không tự đổi liveness thành thất bại chỉ vì một dependency bị mất kết nối.


#### Bài tập 2 — Giải thích

DB mất kết nối có nên làm liveness thất bại không? Vì sao lúc drain readiness false nhưng startup vẫn true?

Hãy giải thích bằng một tình huống cụ thể: dữ liệu hoặc công việc nào bị ảnh hưởng, rồi bạn sẽ kiểm tra điều gì để phát hiện vấn đề. So sánh với [đáp án](../049/BAI-HOC.md#solutions) sau khi tự trả lời.

#### Dự đoán output

Hãy quay lại chương trình độc lập trong mục Worked examples của bài học và tự viết ra các dòng kết quả trước khi chạy. Với mỗi dòng, chỉ rõ giá trị nào đã đi qua phép xử lý nào; sau đó mới chạy chương trình để đối chiếu.

#### Tìm và sửa lỗi

Đoạn sau cố ý có lỗi và chỉ là phần trích để bạn phân tích. Hãy tìm tình huống làm nó trả sai kết quả hoặc dùng tài nguyên sai, rồi đề xuất sửa ở đâu. Cuối cùng, nêu một test đủ cụ thể để lỗi đó không quay lại.

```go
if !databaseOK {
	return http.StatusServiceUnavailable
} // mọi loại probe
```

### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

```go
// Starter: implement the target function; supporting code is provided.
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

func Probe(h *Health, kind string) int { panic("exercise not implemented") }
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

Hàm cần giữ nguyên tên, tham số và kiểu trả về sau:

```go
func Probe(h *Health,kind string)int
```

Nếu h là nil, trả 503 vì không có dữ liệu để xác nhận sức khỏe. Sau đó chọn theo kind: live trả 200 khi object tồn tại, startup xét Started, còn ready cần Started và Ready cùng đúng và Draining sai. Dùng Load để đọc các atomic.Bool thay vì truy cập trực tiếp bộ nhớ của chúng.

Với startup hoặc ready chưa đạt điều kiện, trả 503. Nếu kind không thuộc ba giá trị đã biết, trả 404. Đừng thêm điều kiện DB vào nhánh live chỉ vì nó cần cho nhánh ready; như vậy sẽ làm thay đổi ý nghĩa từng probe.

```sh
GOWORK=off GOTOOLCHAIN=local go test -tags exercise ./exercises/b11
```

### Đáp án bài tập 2

DB mất kết nối có thể khiến service không xử lý được request mới nên readiness thất bại. Nếu coi sự cố đó là liveness thất bại, hệ thống có thể liên tục restart mọi bản sao trong khi DB chưa phục hồi, làm tình hình tệ hơn.

Trong lúc drain, startup vẫn true vì khởi tạo đã hoàn thành. Readiness chuyển false để ngừng nhận việc mới, còn liveness có thể tiếp tục true để service có thời gian kết thúc việc cũ. Test nên kiểm tra các trạng thái này riêng thay vì chỉ kiểm tra lúc service hoàn toàn khỏe.

### Đáp án dự đoán output

Chương trình in các dòng sau:

```text
true
false
```

Lần đầu đủ cả điều kiện nhận việc. Lần sau draining đã true nên readiness false, dù khởi tạo và tài nguyên vẫn sẵn sàng.

### Đáp án tìm và sửa lỗi

Điều kiện databaseOK bị áp dụng cho mọi probe nên DB tạm lỗi cũng làm liveness thất bại. Tách xử lý theo kind như yêu cầu Probe. Trong test, cho dependency chưa sẵn sàng rồi kiểm tra ready trả 503 nhưng live vẫn trả 200 khi Health tồn tại.

Bạn có thể đối chiếu [bài học](../049/BAI-HOC.md) và [code đầy đủ và tests](BAI-HOC.md#solutions) để chọn trường hợp kiểm tra tương ứng.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session049

go 1.25.0
```

#### `main.go`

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


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `main_test.go`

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


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
