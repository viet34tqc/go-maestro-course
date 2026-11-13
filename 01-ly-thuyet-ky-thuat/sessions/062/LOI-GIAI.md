# Session 062 — Lời giải: Request coalescing và distributed leases

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Hàm cần viết: `func Start(g *Group, key string, fetch func() (string, error)) *Flight`.

Bạn có thể đối chiếu với [code đầy đủ và tests](LOI-GIAI.md); các kiểu và hàm phụ nằm cùng file để bạn xem chúng phối hợp ra sao. Đoạn hàm dưới cần đặt trong package của ví dụ, vì vậy không chạy độc lập như chương trình nhỏ ở phần lý thuyết:

```go
func Start(g *Group, key string, fetch func() (string, error)) *Flight {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.active == nil {
		g.active = map[string]*Flight{}
	}
	if f, ok := g.active[key]; ok {
		return f
	}
	f := &Flight{done: make(chan struct{})}
	g.active[key] = f
	go func() { f.value, f.err = fetch(); g.mu.Lock(); delete(g.active, key); close(f.done); g.mu.Unlock() }()
	return f
}
```

Start giữ mutex khi tìm Flight đang chạy để hai caller cùng key không đồng thời tạo hai fetch trong Group. Caller tới sau nhận lại Flight đã có, còn caller đầu đăng ký Flight mới rồi để goroutine chạy fetch. Khi công việc hoàn tất, goroutine lưu value và error trước khi đóng done, nên mọi waiter đều đọc được cùng kết quả. Entry đang chạy được xóa ở bước hoàn tất để lần gọi sau fetch lại thay vì vô tình biến Group thành cache.


## Đáp án bài tập 2

**Tình huống:** Lease A hết hạn rồi B acquire. A chạy xong gọi DEL key. Điều gì sai, và owner token đã đủ bảo đảm exactly-once chưa?

Giả sử lease của A hết ở giây 10, B lấy key ở giây 11, rồi A hoàn tất công việc ở giây 12. Nếu A gọi DEL lúc đó, nó xóa quyền giữ key của B dù B vẫn đang làm việc. Release phải so owner token của lần acquire trước khi xóa trong cùng một thao tác nguyên tử; làm GET rồi DEL riêng vẫn để key bị đổi giữa hai lệnh.

Owner token chưa bảo đảm thao tác chỉ xảy ra đúng một lần, vì việc mất lease không dừng A hoặc thu hồi request A đã gửi. Để chặn A ghi muộn, nơi nhận write cần kiểm tra fencing token, tức số thứ tự tăng sau mỗi lần cấp quyền, hoặc expected version rồi từ chối số cũ. Group của lab chỉ gom read trong một process; muốn biết Redis bảo vệ được release và storage chặn được writer cũ, phải kiểm tra riêng cả hai nơi nhận thao tác.


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session062

go 1.25.0
```

### `main.go`

```go
// Educational standard-library model; see lesson for integration limits.
package main

import (
	"fmt"
	"sync"
	"time"
)

var (
	_ = fmt.Sprint
	_ = sync.Mutex{}
	_ = time.Second
)

type Flight struct {
	done  chan struct{}
	value string
	err   error
}

func (f *Flight) Wait() (string, error) { <-f.done; return f.value, f.err }

type Group struct {
	mu     sync.Mutex
	active map[string]*Flight
}

// Start coalesces only in this process; fetch owns its execution timeout.
func Start(g *Group, key string, fetch func() (string, error)) *Flight {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.active == nil {
		g.active = map[string]*Flight{}
	}
	if f, ok := g.active[key]; ok {
		return f
	}
	f := &Flight{done: make(chan struct{})}
	g.active[key] = f
	go func() { f.value, f.err = fetch(); g.mu.Lock(); delete(g.active, key); close(f.done); g.mu.Unlock() }()
	return f
}

type Lease struct {
	Owner string
	Until time.Time
}

func (l *Lease) Acquire(owner string, ttl time.Duration, now time.Time) bool {
	if owner == "" || ttl <= 0 || now.Before(l.Until) {
		return false
	}
	l.Owner = owner
	l.Until = now.Add(ttl)
	return true
}
func (l *Lease) Release(owner string) bool {
	if owner == "" || owner != l.Owner {
		return false
	}
	l.Owner = ""
	l.Until = time.Time{}
	return true
}

func main() {
	g := &Group{}
	v, err := Start(g, "tenant:user:device", func() (string, error) { return "snapshot", nil }).Wait()
	fmt.Println(v, err)
}
```


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `main_test.go`

```go
package main

import "testing"
import (
	"fmt"
	"sync"
	"time"
)

var (
	_ = fmt.Sprint
	_ = sync.Mutex{}
	_ = time.Second
)

func TestContracts(t *testing.T) {
	g := &Group{}
	release := make(chan struct{})
	started := make(chan struct{})
	one := Start(g, "t:u:d", func() (string, error) { close(started); <-release; return "shared", nil })
	<-started
	two := Start(g, "t:u:d", func() (string, error) { t.Error("duplicate fetch"); return "wrong", nil })
	other, otherErr := Start(g, "different-scope", func() (string, error) { return "isolated", nil }).Wait()
	if other != "isolated" || otherErr != nil {
		t.Fatal(other, otherErr)
	}
	if one != two {
		t.Fatal("not coalesced")
	}
	close(release)
	for _, f := range []*Flight{one, two} {
		v, err := f.Wait()
		if err != nil || v != "shared" {
			t.Fatal(v, err)
		}
	}
	three := Start(g, "t:u:d", func() (string, error) { return "new", nil })
	v, _ := three.Wait()
	if v != "new" {
		t.Fatal("coalescing became caching")
	}
	now := time.Unix(100, 0)
	lease := &Lease{}
	if !lease.Acquire("A", time.Minute, now) || lease.Acquire("B", time.Minute, now) {
		t.Fatal("lease conflict")
	}
	if !lease.Acquire("B", time.Minute, now.Add(time.Minute)) {
		t.Fatal("expiry")
	}
	if lease.Release("A") || lease.Owner != "B" {
		t.Fatal("old owner deleted new lease")
	}
	if !lease.Release("B") {
		t.Fatal("owner release")
	}
	boom := fmt.Errorf("upstream failed")
	_, fetchErr := Start(g, "error", func() (string, error) { return "", boom }).Wait()
	if fetchErr != boom {
		t.Fatal("upstream error lost", fetchErr)
	}

}
```


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
