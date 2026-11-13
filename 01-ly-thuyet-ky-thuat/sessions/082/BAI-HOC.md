# Session 082 — Codegen, Compose, CI và Kubernetes deployment

**Nhóm:** Architecture và nâng cao. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Bạn sẽ nối thay đổi schema với generated code, descriptor, image và cấu hình thực sự được triển khai. Qua Drain, bạn cần giữ cửa nhận việc mới đóng trong khi chờ request cũ, rồi giải thích quá trình tắt service cần thêm những bước nào ngoài readiness.

## 2. Fundamental concepts

Một thay đổi protobuf chỉ tới được người dùng khi generated Go, descriptor, binary và container image cùng chứa phiên bản phù hợp. Nếu binary có method mới mà descriptor trong image vẫn cũ, gRPC trực tiếp có thể chạy được nhưng HTTP qua transcoder vẫn lỗi. Vì vậy pipeline cần tạo các artifact, tức những bản sinh ra để build hoặc phát hành, từ input và tool version đã xác định. go.work giúp phát triển nhiều module, còn GOWORK=off trong ví dụ học tập giữ lab khỏi vô tình dùng module từ workspace khác.

Khi chạy container, localhost là chính container đó, nên một service gọi Redis bên cạnh cần tên service Compose thay vì localhost. Runtime image gọi HTTPS còn cần CA certificates, và cache CI chỉ giúp tăng tốc chứ không thay artifact phát hành gắn với commit. Kubernetes/Kustomize giúp mô tả cấu hình triển khai, nhưng render thành công chưa chứng minh scheduling, secrets và network thật đã hoạt động. Startup probe chờ khởi động, readiness quyết định có nhận traffic, còn liveness giúp quyết định có cần restart process.

Chương trình sau tách riêng cơ chế vừa giải thích để bạn theo dõi được dữ liệu trước và sau khi xử lý. Đây là chương trình Go độc lập, chỉ dùng standard library:

## 3. Mental model

Deployment là giai đoạn nhiều instances và nhiều version có thể cùng sống. Readiness điều khiển việc nhận traffic, còn drain xử lý việc đã nhận; cần phối hợp cả hai với thời hạn chấm dứt process.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

func main() {
	draining, active := false, 1
	enter := func() bool {
		if draining {
			return false
		}
		active++
		return true
	}
	draining = true
	fmt.Println(enter(), active)
	active--
	fmt.Println("finished:", active == 0)
}

// Output:
// false 1
// finished: true
```

Chương trình đóng cửa nhận việc mới khi draining=true nên Enter trả false, nhưng request cũ vẫn được hoàn tất trước khi active về 0. Đây là lý do readiness=false rồi kill ngay chưa bảo vệ request đang chạy: thay đổi routing cần thời gian lan truyền và không tự đợi handler hoàn tất. Service phải dừng nhận việc, đợi trong grace period hữu hạn, rồi force stop nếu hết hạn, đồng thời dừng HTTP/gRPC/WebSocket đúng API và đợi goroutine thoát. Sau đó mới dọn tài nguyên và flush telemetry; context hết hạn không tự giết công việc không hợp tác.

## 5. Why & Trade-offs

Compose giúp dựng dependencies cục bộ có thể lặp lại, còn Kubernetes/Kustomize giúp mô tả cách triển khai theo môi trường. Các công cụ này vẫn cần binary, descriptor và cấu hình khớp phiên bản để artifact chạy giống thứ đã kiểm tra. Một quá trình deploy bình thường cũng có thể cắt request nếu thiếu drain, nên probes và thứ tự shutdown phải được kiểm chứng cùng đường traffic thật.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết code:** hoàn thành `func(g *Gate) Drain(ctx context.Context) error` trong khung code bên dưới. Giữ nguyên tên hàm, tham số, kiểu trả về và tests. Drain phải đóng cửa nhận request mới trước khi chờ nhưng vẫn cho request cũ Leave để hoàn tất. Hủy lúc chờ cần trả lỗi context và vẫn chặn Enter, còn gọi Drain lặp lại không được đóng done lần thứ hai.
2. **Giải thích:** Đặt readiness=false rồi kill process ngay có bảo vệ request đang chạy không? Vì sao? Cho một ví dụ cụ thể và cách kiểm tra.
3. **Đoán kết quả:** trước khi hoàn thiện và chạy chương trình ở khung code bài tập, dự đoán output của `main` trong source. Giải thích nhánh code tạo từng giá trị, không dựa vào tốc độ goroutine.
4. **Tìm lỗi:** Drain gọi `close(done)` mỗi lần thấy active=0. Shutdown lần hai panic do channel đã đóng. Phần nào được đóng done, và làm sao bảo đảm chỉ đóng một lần? Chỉ rõ nơi cần sửa và một test ngăn lỗi quay lại.

### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

```go
package main

import (
	"context"
	"fmt"
	"sync"
)

type Gate struct {
	mu       sync.Mutex
	draining bool
	active   int
	done     chan struct{}
}

func NewGate() *Gate { return &Gate{done: make(chan struct{})} }
func (g *Gate) Enter() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.draining {
		return false
	}
	g.active++
	return true
}
func (g *Gate) Leave() {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.active == 0 {
		panic("unbalanced Leave")
	}
	g.active--
	if g.draining && g.active == 0 {
		close(g.done)
	}
}
func (g *Gate) Drain(ctx context.Context) error { panic("exercise not implemented") }
func main()                                     { g := NewGate(); _ = g.Drain(context.Background()); fmt.Println(g.Enter()) }

var (
	_ = context.Background
	_ = fmt.Sprint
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

Hàm cần viết: `func(g *Gate) Drain(ctx context.Context) error`.

Bạn có thể đối chiếu với [code đầy đủ và tests](BAI-HOC.md#solutions); các kiểu và hàm phụ nằm cùng file để bạn xem chúng phối hợp ra sao. Đoạn hàm dưới cần đặt trong package của ví dụ, vì vậy không chạy độc lập như chương trình nhỏ ở phần lý thuyết:

```go
func (g *Gate) Drain(ctx context.Context) error {
	g.mu.Lock()
	if !g.draining {
		g.draining = true
		if g.active == 0 {
			close(g.done)
		}
	}
	done := g.done
	g.mu.Unlock()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
```

Drain chuyển gate sang draining dưới mutex để Enter không thể thêm request sau thời điểm bắt đầu chờ. Nếu chưa còn việc, lần chuyển đầu đóng done ngay; nếu còn request, Leave cuối là nơi đóng khi active về 0. Drain nhả mutex trước khi chờ để Leave vẫn có thể cập nhật active và báo hoàn tất. Context hủy chỉ kết thúc lần chờ, không mở lại admission hoặc cho lần Drain sau đóng channel lần nữa.


### Đáp án bài tập 2

**Câu hỏi:** Readiness false rồi kill ngay có bảo vệ requests đang chạy không?

Không, readiness=false không tự chờ handler đang chạy và cũng không lập tức xóa mọi đường routing tới pod. Nếu kill ngay, request cũ vẫn có thể bị cắt trước khi hoàn tất. Cần đóng cửa nhận việc mới, cho thay đổi routing lan truyền phù hợp rồi đợi công việc cũ trong grace period hữu hạn.

Khi hết hạn mới dùng force stop theo quy tắc service, đồng thời dừng HTTP, gRPC và WebSocket đúng cách. Đợi goroutine thoát rồi đóng tài nguyên, flush telemetry để không còn công việc dùng tài nguyên đã đóng hoặc mất span cuối. Test SIGTERM trong lúc có request thật đang chạy mới kiểm tra được quá trình này, còn unit test Gate chỉ chứng minh admission và cách chờ trong mô hình.

### Đáp án bài tập 3 — Đoán kết quả

```text
false
```

Không còn request đang chạy nên Drain đóng cửa nhận request và đóng done ngay. Enter sau đó thấy đang drain và trả false.

### Đáp án bài tập 4 — Tìm lỗi

Chỉ lần đầu chuyển sang draining được đóng done nếu active=0. Nếu còn việc, Leave cuối cùng đóng done. Tất cả quyết định này nằm dưới cùng mutex. Test Drain hai lần trên gate rỗng và trên gate có request; không được panic hoặc nhận việc mới sau drain.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session082

go 1.25.0
```

#### `main.go`

```go
package main

import (
	"context"
	"fmt"
	"sync"
)

type Gate struct {
	mu       sync.Mutex
	draining bool
	active   int
	done     chan struct{}
}

func NewGate() *Gate { return &Gate{done: make(chan struct{})} }
func (g *Gate) Enter() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.draining {
		return false
	}
	g.active++
	return true
}
func (g *Gate) Leave() {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.active == 0 {
		panic("unbalanced Leave")
	}
	g.active--
	if g.draining && g.active == 0 {
		close(g.done)
	}
}
func (g *Gate) Drain(ctx context.Context) error {
	g.mu.Lock()
	if !g.draining {
		g.draining = true
		if g.active == 0 {
			close(g.done)
		}
	}
	done := g.done
	g.mu.Unlock()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
func main() { g := NewGate(); _ = g.Drain(context.Background()); fmt.Println(g.Enter()) }
```


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `main_test.go`

```go
package main

import (
	"context"
	"testing"
)

func TestDrain(t *testing.T) {
	g := NewGate()
	if !g.Enter() {
		t.Fatal("admission")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if g.Drain(ctx) == nil {
		t.Fatal("active wait must cancel")
	}
	if g.Enter() {
		t.Fatal("accepted during drain")
	}
	g.Leave()
	if e := g.Drain(context.Background()); e != nil {
		t.Fatal(e)
	}
	if e := g.Drain(context.Background()); e != nil {
		t.Fatal(e)
	}
}
func TestEmptyDrain(t *testing.T) {
	g := NewGate()
	if e := g.Drain(context.Background()); e != nil || g.Enter() {
		t.Fatal(e)
	}
}
```


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
