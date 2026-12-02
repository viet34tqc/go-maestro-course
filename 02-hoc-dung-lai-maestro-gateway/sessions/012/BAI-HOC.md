# Buổi 12 — Singleflight: caller context khác shared-work context

> **Đặt bài này vào hệ thống:** [business/actors](../../hieu-he-thong/01-business.md) · [system context](../../hieu-he-thong/02-system-context.md) · [read flow](../../hieu-he-thong/03-read-flow.md) · [ownership và dữ liệu](../../hieu-he-thong/04-domain-data.md). Các bài này nối actor, kết quả nghiệp vụ và flow thực tế trước khi đi sâu kỹ thuật.

[Epic: E02 — Provider và độ tin cậy](../../epics/02-provider-va-do-tin-cay.md) · [Đề bài dự án](../../DE-BAI-DU-AN.md) · [Session trước](../011/BAI-HOC.md) · [Session tiếp](../013/BAI-HOC.md)

## 0. Từ requirement đến bước triển khai này

**Yêu cầu đang giải quyết:** Nhiều caller cùng lookup không cần tạo nhiều fetch giống hệt đang chạy.

**Người hướng dẫn phân tích:** Dùng chung tác vụ tạo thêm câu hỏi: caller nào sở hữu nó và một người hủy chờ có được hủy cho tất cả?

**Quyết định và trade-off:** Fetch riêng dễ cancellation nhưng tải thừa; shared fetch cần context/timeout riêng và đồng bộ kết quả. Lab chọn Group sở hữu công việc, Ticket sở hữu chờ.

**Plan của bước này:** Chốt identity công việc → tạo/join flight → worker có owner context → từng caller Await bằng context riêng → publish kết quả/dọn flight.

**Nghiệm thu và điều cần quan sát:** Một caller bỏ chờ không phá caller khác; worker có lifetime hữu hạn và entry được giải phóng.

Bạn có thể đọc hướng dẫn và code ngay tại [mục 7](#solutions), cùng tests ở phần ví dụ. Mục 6 là phạm vi triển khai để theo dõi, không yêu cầu tự giải trước. Các quyết định mẫu ở đây phục vụ bản học; contract và chính sách production cần đối chiếu riêng.


> Session này thuộc chặng HTTP foundation 001–016. “Ứng dụng cuối” trong chặng này là snapshot HTTP; các tầng gRPC/xDS, identity/data và vận hành được học tiếp ở 017–040. Xem [lộ trình mở rộng](../../LO-TRINH-40-SESSION.md).

[Mục lục](../../README.md) · [Phạm vi triển khai](BAI-HOC.md#exercises) · [Hướng dẫn và code](BAI-HOC.md#solutions)

Thời lượng gợi ý: 75–110 phút. Đây là một focused implementation lab độc lập; module của buổi này không import file của buổi khác. Sau khi làm, dùng integration map để tìm cơ chế tương ứng trong gateway cuối.

## 1. Learning objectives

Bạn cho hai callers chờ cùng công việc nhưng một caller hủy không giết shared fetch. Bạn sở hữu goroutine bằng Group, dùng channel completion để publish kết quả và Close để cancel/join.

## 2. Fundamental concepts

Singleflight hay request coalescing ghép các request đang đồng thời đọc cùng key thành một lần fetch. Nó khác cache: cache tái dùng kết quả đã hoàn tất, còn coalescing tái dùng công việc đang chạy. Cả hai đều cần key đúng tenant/provider/device.

Nếu fetch được tạo bằng context của caller đầu tiên, caller đó ngắt kết nối sẽ làm những callers còn lại thất bại theo. Lab tách Join khỏi Await: Group sở hữu context parent và timeout cho công việc; mỗi Ticket.Await nhận context riêng của người chờ. Caller bỏ đợi không lấy mất công việc đang phục vụ người khác.

Ticket giữ done channel và kết quả. Worker ghi value/err trước close(done); các waiter nhận done rồi đọc kết quả đã được publish. Map flights và WaitGroup được bảo vệ bởi cùng mutex với cờ closed, để không có Add mới đua với Close/Wait sau khi service đã chốt nhận công việc.

Test dùng started/release channel để xác định thứ tự. Hai Join được gọi trước khi release, nên chắc chắn cùng ticket. Không cần Sleep để hy vọng hai goroutine chạm nhau đúng lúc. Provider vẫn phải hợp tác với context: Go không có cơ chế ép một goroutine tùy ý dừng an toàn.

## 3. Mental model

Những người chờ cùng một chuyến xe có thể rời hàng riêng; một người về nhà không hủy chuyến xe của mọi người. Group là đơn vị điều hành chuyến xe và có quyền kết thúc cả hệ thống.

## 4. Worked examples

Đoạn dưới là file `solution_test.go` đầy đủ, chạy cùng implementation của buổi này trong [lời giải](BAI-HOC.md#solutions). Đọc input và điều kiện lỗi cùng implementation để thấy từng yêu cầu được kiểm chứng thế nào. Đây cũng là bộ acceptance test cho bài tập; không cần tài khoản provider hoặc repository source.

```go
package solution

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func TestSharedWork(t *testing.T) {
	g := NewGroup(context.Background(), time.Second)
	defer g.Close()
	started, release := make(chan struct{}), make(chan struct{})
	var calls atomic.Int32
	fetch := func(ctx context.Context) (string, error) {
		calls.Add(1)
		close(started)
		select {
		case <-release:
			return "ok", nil
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}
	a, e := g.Join("tenant-a/ao/x", fetch)
	if e != nil {
		t.Fatal(e)
	}
	<-started
	b, e := g.Join("tenant-a/ao/x", fetch)
	if e != nil || a != b {
		t.Fatal("not shared", e)
	}
	caller, cancel := context.WithCancel(context.Background())
	cancel()
	if _, e = a.Await(caller); !errors.Is(e, context.Canceled) {
		t.Fatal(e)
	}
	close(release)
	value, e := b.Await(context.Background())
	if e != nil || value != "ok" || calls.Load() != 1 {
		t.Fatal(value, e, calls.Load())
	}
}
```

Mỗi nhánh test thay đổi một điều kiện ở ranh giới đang học. `t.Fatal` làm test thất bại ngay nếu invariant bị vi phạm; không chỉ in log rồi vẫn báo pass. Phần giải thích cơ chế phía trên cho biết vì sao output đó đúng. Hãy đổi một input sau khi chạy thành công để chứng minh bạn hiểu điều kiện đang bảo vệ.

## 5. Why & Trade-offs

Shared work có thể còn chạy khi không còn caller nào đợi, đổi lại tránh coupling với caller đầu. Có thể thêm ref count/cancel-when-unused sau, nhưng phải giải quyết races mới. Flights map chưa có tổng capacity nên production cần giới hạn inflight riêng; cache capacity không giải quyết phần này.

### Integration map vào gateway cuối

`service.go` gộp Join/Await vào Service.Get và dùng flight.done. Context caller chỉ điều khiển chờ; load dùng service context + FetchTimeout. Ticket là API lab để làm cơ chế lộ rõ, không phải public API snapshot.

[Buổi trước](../011/BAI-HOC.md) · [Buổi sau](../013/BAI-HOC.md)

<a id="exercises"></a>

## 6. Phạm vi triển khai và tiêu chí nghiệm thu

### Sản phẩm cần hoàn thành

Một module Go riêng gồm `go.mod`, `solution.go` và `solution_test.go`. Không chép source của buổi trước vào module này. Các type lặp tên là chủ ý để từng lab có thể đọc và kiểm tra độc lập.

### Nội dung sẽ được hướng dẫn

Viết Group, Ticket, Join, Await và Close. Hai Join cùng key phải cùng ticket. Hủy context caller a, b vẫn nhận ok và fetch được gọi đúng một lần.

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

Tách đăng ký vào flight khỏi chờ kết quả để test deterministic. Lưu done channel, khởi worker có timeout của Group, publish trước close. Close khóa nhận việc mới rồi cancel và Wait.

Đây là toàn bộ code của lab, không có file ẩn hoặc import từ source Maestro. Chép ba khối dưới vào một thư mục thực hành trống. Tên package của lab là `solution`; snapshot cuối dùng package `gateway` và được lắp riêng.

#### `go.mod`

```text
module example.com/learn/maestro-lab/012

go 1.25.0
```

#### `solution.go`

```go
package solution

import (
	"context"
	"errors"
	"sync"
	"time"
)

type Ticket struct {
	done  chan struct{}
	value string
	err   error
}

func (t *Ticket) Await(ctx context.Context) (string, error) {
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case <-t.done:
		if e := ctx.Err(); e != nil {
			return "", e
		}
		return t.value, t.err
	}
}

type Group struct {
	mu      sync.Mutex
	flights map[string]*Ticket
	ctx     context.Context
	cancel  context.CancelFunc
	timeout time.Duration
	wg      sync.WaitGroup
	closed  bool
}

func NewGroup(parent context.Context, timeout time.Duration) *Group {
	ctx, cancel := context.WithCancel(parent)
	return &Group{flights: map[string]*Ticket{}, ctx: ctx, cancel: cancel, timeout: timeout}
}
func (g *Group) Join(key string, fetch func(context.Context) (string, error)) (*Ticket, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.closed {
		return nil, errors.New("closed")
	}
	if t, ok := g.flights[key]; ok {
		return t, nil
	}
	t := &Ticket{done: make(chan struct{})}
	g.flights[key] = t
	g.wg.Add(1)
	go func() {
		defer g.wg.Done()
		ctx, cancel := context.WithTimeout(g.ctx, g.timeout)
		defer cancel()
		value, e := fetch(ctx)
		if ctx.Err() != nil {
			e = ctx.Err()
		}
		g.mu.Lock()
		t.value, t.err = value, e
		delete(g.flights, key)
		close(t.done)
		g.mu.Unlock()
	}()
	return t, nil
}
func (g *Group) Close() { g.mu.Lock(); g.closed = true; g.cancel(); g.mu.Unlock(); g.wg.Wait() }
```

#### `solution_test.go`

```go
package solution

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func TestSharedWork(t *testing.T) {
	g := NewGroup(context.Background(), time.Second)
	defer g.Close()
	started, release := make(chan struct{}), make(chan struct{})
	var calls atomic.Int32
	fetch := func(ctx context.Context) (string, error) {
		calls.Add(1)
		close(started)
		select {
		case <-release:
			return "ok", nil
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}
	a, e := g.Join("tenant-a/ao/x", fetch)
	if e != nil {
		t.Fatal(e)
	}
	<-started
	b, e := g.Join("tenant-a/ao/x", fetch)
	if e != nil || a != b {
		t.Fatal("not shared", e)
	}
	caller, cancel := context.WithCancel(context.Background())
	cancel()
	if _, e = a.Await(caller); !errors.Is(e, context.Canceled) {
		t.Fatal(e)
	}
	close(release)
	value, e := b.Await(context.Background())
	if e != nil || value != "ok" || calls.Load() != 1 {
		t.Fatal(value, e, calls.Load())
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

`service.go` gộp Join/Await vào Service.Get và dùng flight.done. Context caller chỉ điều khiển chờ; load dùng service context + FetchTimeout. Ticket là API lab để làm cơ chế lộ rõ, không phải public API snapshot.

Đọc [hướng dẫn lắp ghép](../../CHUAN-BI.md) trước khi chuyển lab thành thay đổi thật. Đừng nối các `solution.go` vào cùng package: chúng là các mô hình độc lập để làm lộ cơ chế, còn snapshot cuối đã hợp nhất các trách nhiệm một cách nhất quán.

<!-- END SOLUTIONS -->

</details>
