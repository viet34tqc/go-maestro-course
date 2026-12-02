# Buổi 13 — Lifecycle: drain, readiness và shutdown có giới hạn

> **Đặt bài này vào hệ thống:** [business/actors](../../hieu-he-thong/01-business.md) · [system context](../../hieu-he-thong/02-system-context.md) · [read flow](../../hieu-he-thong/03-read-flow.md) · [ownership và dữ liệu](../../hieu-he-thong/04-domain-data.md). Các bài này nối actor, kết quả nghiệp vụ và flow thực tế trước khi đi sâu kỹ thuật.

[Epic: E02 — Provider và độ tin cậy](../../epics/02-provider-va-do-tin-cay.md) · [Đề bài dự án](../../DE-BAI-DU-AN.md) · [Session trước](../012/BAI-HOC.md) · [Session tiếp](../014/BAI-HOC.md)

## 0. Từ requirement đến bước triển khai này

**Yêu cầu đang giải quyết:** Khi rollout, service ngừng nhận việc mới và cho việc đã nhận thời gian kết thúc.

**Người hướng dẫn phân tích:** Phải phân biệt admission, drain, chờ và cưỡng bức dừng; hết thời gian chờ không tự hủy goroutine.

**Quyết định và trade-off:** Thoát ngay làm dở request; chờ mãi chặn deploy. Ta chọn drain có budget và cleanup idempotent, thêm lifecycle state nhưng hành vi rõ.

**Plan của bước này:** Chặn admission atomically → đổi readiness → chờ in-flight → xử lý deadline/cancel → đóng dependencies theo owner.

**Nghiệm thu và điều cần quan sát:** Không Add việc mới sau drain; finish lặp không panic; timeout chờ không bị diễn giải là worker đã dừng.

Bạn có thể đọc hướng dẫn và code ngay tại [mục 7](#solutions), cùng tests ở phần ví dụ. Mục 6 là phạm vi triển khai để theo dõi, không yêu cầu tự giải trước. Các quyết định mẫu ở đây phục vụ bản học; contract và chính sách production cần đối chiếu riêng.


> Session này thuộc chặng HTTP foundation 001–016. “Ứng dụng cuối” trong chặng này là snapshot HTTP; các tầng gRPC/xDS, identity/data và vận hành được học tiếp ở 017–040. Xem [lộ trình mở rộng](../../LO-TRINH-40-SESSION.md).

[Mục lục](../../README.md) · [Phạm vi triển khai](BAI-HOC.md#exercises) · [Hướng dẫn và code](BAI-HOC.md#solutions)

Thời lượng gợi ý: 75–110 phút. Đây là một focused implementation lab độc lập; module của buổi này không import file của buổi khác. Sau khi làm, dùng integration map để tìm cơ chế tương ứng trong gateway cuối.

## 1. Learning objectives

Bạn chặn công việc mới khi drain, giữ công việc đã nhận và phân biệt readiness/liveness. Bạn test cleanup idempotent và hiểu thứ tự ngừng nhận traffic→Shutdown→cancel/join resources.

## 2. Fundamental concepts

Shutdown không chỉ là thoát main. Khi chuẩn bị dừng, service cần báo không sẵn sàng nhận traffic mới, từ chối công việc mới và cho việc đã nhận một khoảng thời gian hoàn tất. Nếu process biến mất ngay, client có thể nhận response dở; nếu đợi vô hạn, deployment có thể bị kẹt.

Lab Gate mô phỏng admission và drain. Begin giữ mutex khi kiểm cờ rồi Add vào WaitGroup; Drain giữ cùng mutex khi chốt cờ, nên không có công việc mới được thêm sau lúc bắt đầu Wait. Hàm finish dùng sync.Once vì cleanup lặp không được gọi Done hai lần và gây panic.

Drain chỉ dừng admission, không cưỡng bức hủy công việc đã nhận. Wait nhận context của người chờ shutdown và có thể timeout. Timeout chờ không tự dừng goroutine nghiệp vụ; owner riêng vẫn phải cancel dependency context và join công việc. Trong snapshot, Service.Close làm phần cancel/join, còn http.Server.Shutdown xử lý connections.

Readiness false khi drain; liveness có thể vẫn true trong lúc dọn. Nếu orchestration liên tục gọi readiness vào upstream thay vì trạng thái admission, một sự cố dependency có thể lan thành restart không cần thiết. Policy probe phải khớp với lifecycle đã chọn.

## 3. Mental model

Nhà hàng ngừng nhận khách mới nhưng chưa tắt đèn khi khách cũ còn dùng bữa. Giờ đóng cửa có giới hạn; sau đó quản lý phải xử lý những tài nguyên còn lại có chủ đích.

## 4. Worked examples

Đoạn dưới là file `solution_test.go` đầy đủ, chạy cùng implementation của buổi này trong [lời giải](BAI-HOC.md#solutions). Đọc input và điều kiện lỗi cùng implementation để thấy từng yêu cầu được kiểm chứng thế nào. Đây cũng là bộ acceptance test cho bài tập; không cần tài khoản provider hoặc repository source.

```go
package solution

import (
	"context"
	"errors"
	"testing"
)

func TestDrain(t *testing.T) {
	g := NewGate()
	finish, e := g.Begin()
	if e != nil {
		t.Fatal(e)
	}
	g.Drain()
	g.Drain()
	if g.Ready() {
		t.Fatal("still ready")
	}
	if _, e = g.Begin(); e == nil {
		t.Fatal("new work admitted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if e = g.Wait(ctx); !errors.Is(e, context.Canceled) {
		t.Fatal(e)
	}
	finish()
	finish()
	if e = g.Wait(context.Background()); e != nil {
		t.Fatal(e)
	}
}
```

Mỗi nhánh test thay đổi một điều kiện ở ranh giới đang học. `t.Fatal` làm test thất bại ngay nếu invariant bị vi phạm; không chỉ in log rồi vẫn báo pass. Phần giải thích cơ chế phía trên cho biết vì sao output đó đúng. Hãy đổi một input sau khi chạy thành công để chứng minh bạn hiểu điều kiện đang bảo vệ.

## 5. Why & Trade-offs

Graceful shutdown giảm gián đoạn nhưng cần ngân sách thời gian ở HTTP server, service và orchestrator khớp nhau. Không có thứ tự shutdown hoàn hảo cho mọi dependency; phải biết ai tạo ai và ai chờ ai. Gate lab không phải full server lifecycle.

### Integration map vào gateway cuối

`Service.BeginDrain/Close` ở `service.go`, readiness ở `http.go`, signal handling và http.Server.Shutdown ở `cmd/gateway/main.go`. Snapshot có timeout shutdown; providers phải dùng context để Close không đợi vô hạn.

[Buổi trước](../012/BAI-HOC.md) · [Buổi sau](../014/BAI-HOC.md)

<a id="exercises"></a>

## 6. Phạm vi triển khai và tiêu chí nghiệm thu

### Sản phẩm cần hoàn thành

Một module Go riêng gồm `go.mod`, `solution.go` và `solution_test.go`. Không chép source của buổi trước vào module này. Các type lặp tên là chủ ý để từng lab có thể đọc và kiểm tra độc lập.

### Nội dung sẽ được hướng dẫn

Viết Gate với Begin, Ready, Drain và Wait. Finish và Drain gọi lặp phải an toàn. Test sau drain không nhận việc mới, Wait context canceled trả lỗi và finish cuối cho Wait hoàn tất.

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

Giữ Add và cờ drain trong một critical section. Chỉ tạo một goroutine chờ WaitGroup trong Drain lần đầu. Cuối cùng đối chiếu BeginDrain/Shutdown/Close trong composition root.

Đây là toàn bộ code của lab, không có file ẩn hoặc import từ source Maestro. Chép ba khối dưới vào một thư mục thực hành trống. Tên package của lab là `solution`; snapshot cuối dùng package `gateway` và được lắp riêng.

#### `go.mod`

```text
module example.com/learn/maestro-lab/013

go 1.25.0
```

#### `solution.go`

```go
package solution

import (
	"context"
	"errors"
	"sync"
)

type Gate struct {
	mu       sync.Mutex
	draining bool
	wg       sync.WaitGroup
	done     chan struct{}
}

func NewGate() *Gate { return &Gate{done: make(chan struct{})} }
func (g *Gate) Begin() (func(), error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.draining {
		return nil, errors.New("draining")
	}
	g.wg.Add(1)
	var once sync.Once
	return func() { once.Do(g.wg.Done) }, nil
}
func (g *Gate) Ready() bool { g.mu.Lock(); defer g.mu.Unlock(); return !g.draining }
func (g *Gate) Drain() {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.draining {
		return
	}
	g.draining = true
	go func() { g.wg.Wait(); close(g.done) }()
}
func (g *Gate) Wait(ctx context.Context) error {
	select {
	case <-g.done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
```

#### `solution_test.go`

```go
package solution

import (
	"context"
	"errors"
	"testing"
)

func TestDrain(t *testing.T) {
	g := NewGate()
	finish, e := g.Begin()
	if e != nil {
		t.Fatal(e)
	}
	g.Drain()
	g.Drain()
	if g.Ready() {
		t.Fatal("still ready")
	}
	if _, e = g.Begin(); e == nil {
		t.Fatal("new work admitted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if e = g.Wait(ctx); !errors.Is(e, context.Canceled) {
		t.Fatal(e)
	}
	finish()
	finish()
	if e = g.Wait(context.Background()); e != nil {
		t.Fatal(e)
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

`Service.BeginDrain/Close` ở `service.go`, readiness ở `http.go`, signal handling và http.Server.Shutdown ở `cmd/gateway/main.go`. Snapshot có timeout shutdown; providers phải dùng context để Close không đợi vô hạn.

Đọc [hướng dẫn lắp ghép](../../CHUAN-BI.md) trước khi chuyển lab thành thay đổi thật. Đừng nối các `solution.go` vào cùng package: chúng là các mô hình độc lập để làm lộ cơ chế, còn snapshot cuối đã hợp nhất các trách nhiệm một cách nhất quán.

<!-- END SOLUTIONS -->

</details>
