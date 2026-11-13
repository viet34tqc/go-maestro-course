# Session 062 — Request coalescing và distributed leases

**Nhóm:** Architecture và nâng cao. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Bạn sẽ viết `Start` để nhiều người đọc cùng key chia sẻ một lần fetch trong process. Sau đó, bạn có thể giải thích vì sao lease giữa các pod cần owner token khi release nhưng vẫn cần fencing hoặc version để chặn chủ cũ ghi muộn.

## 2. Fundamental concepts

Khi nhiều request cùng hỏi một thiết bị ngay lúc chưa có dữ liệu, mỗi request tự fetch có thể tạo một đợt tải trùng lên upstream. Request coalescing gom các read cùng key đang chạy để chúng chờ một lần fetch chung. Nó khác cache ở chỗ khi fetch xong, lần gọi tiếp theo sẽ bắt đầu fetch mới thay vì dùng lại kết quả cũ. Key vẫn phải tách tenant và quyền truy cập nếu những thông tin đó làm thay đổi dữ liệu.

Những người cùng đợi cần nhận được cùng kết quả, chứ không tranh nhau lấy một value từ channel. Lab lưu value và error trong Flight rồi đóng channel done để thông báo công việc đã xong. Một channel đã đóng cho phép mọi waiter đi tiếp và đọc kết quả được ghi trước đó. Nếu chỉ gửi value một lần vào channel chung, một người nhận được còn những người khác có thể tiếp tục đợi mãi.

Chương trình sau tách riêng cơ chế vừa giải thích để bạn theo dõi được dữ liệu trước và sau khi xử lý. Đây là chương trình Go độc lập, chỉ dùng standard library:

## 3. Mental model

Singleflight gom việc trùng trong một process; lease phối hợp quyền làm việc trong một khoảng thời gian. Lease hết hạn không làm worker cũ ngừng chạy, nên storage vẫn có thể cần fencing hoặc version checks để chặn stale writes.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

func main() {
	done := make(chan struct{})
	value := "snapshot"
	close(done)
	for i := 0; i < 2; i++ {
		<-done
		fmt.Println(value)
	}
}

// Output:
// snapshot
// snapshot
```

Chương trình in snapshot hai lần vì channel done đã đóng, nên cả hai lần nhận đều đi tiếp để đọc cùng value. Channel ở đây chỉ báo công việc đã xong, còn dữ liệu nằm trong biến riêng; nó không bị lấy mất bởi người nhận đầu tiên. Group dùng ý tưởng này để nhiều người đợi cùng Flight đọc được value và error sau khi fetch hoàn tất.

Khi các request nằm ở hai pod khác nhau, chúng không cùng dùng map hay mutex của Group. Hệ thống có thể dùng lease, tức quyền giữ một key trong thời gian hữu hạn, để điều phối công việc qua Redis. Giả sử pod A được giữ key tới giây 10 nhưng công việc chưa xong, còn pod B lấy lease mới ở giây 11. A vẫn có thể đang chạy ở giây 12, vì thời hạn lease chỉ làm quyền giữ key hết hiệu lực chứ không tự dừng goroutine của A.

Owner token là mã nhận diện riêng cho mỗi lần lấy lease, để khi release, A chỉ được xóa key nếu key vẫn chứa mã của A. Phép so owner và xóa phải nguyên tử; nếu chỉ DEL, A sẽ xóa lease của B, còn GET rồi DEL riêng vẫn có thể gặp thay đổi ở giữa hai lệnh. Tuy nhiên owner token chỉ bảo vệ bước xóa khóa, chưa ngăn A ghi kết quả cũ sau khi lease đã mất. Muốn chặn lần ghi đó, nơi nhận dữ liệu phải kiểm tra fencing token tăng dần hoặc expected version, rồi từ chối writer mang số cũ.

## 5. Why & Trade-offs

Coalescing hữu ích khi nhiều người cùng đọc một dữ liệu vào đúng lúc fetch còn chạy, vì upstream chỉ phải xử lý một lần trong process đó. Sau khi fetch kết thúc, Group không giữ kết quả cho request tới sau, nên nếu muốn dùng lại dữ liệu còn mới bạn phải thiết kế cache riêng. Khi chạy nhiều pod, việc gom trong bộ nhớ cũng không thay cho lease chung và các biện pháp chặn chủ cũ ghi muộn.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu gốc cho khái niệm của bài](https://redis.io/docs/latest/develop/clients/patterns/distributed-locks/).
- [Go standard library](https://pkg.go.dev/std) cho các hàm dùng trong ví dụ.

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết code:** hoàn thành `func Start(g *Group, key string, fetch func() (string, error)) *Flight` trong khung code bên dưới. Giữ nguyên tên hàm, tham số, kiểu trả về và tests. Khi fetch cùng key còn chạy, các caller phải nhận cùng Flight và mọi người đợi đều phải đọc được kết quả. Sau completion, Group không được giữ kết quả như cache. Với phần lease, quyền hết TTL có thể được lấy lại nhưng chủ cũ không được xóa lease mà chủ mới đang giữ.
2. **Giải thích:** Lease A hết hạn rồi B acquire. A chạy xong gọi DEL key. Điều gì sai, và owner token đã đủ bảo đảm exactly-once chưa? Cho một ví dụ cụ thể và cách kiểm tra.

### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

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
	panic("exercise not implemented")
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

Hàm cần viết: `func Start(g *Group, key string, fetch func() (string, error)) *Flight`.

Bạn có thể đối chiếu với [code đầy đủ và tests](BAI-HOC.md#solutions); các kiểu và hàm phụ nằm cùng file để bạn xem chúng phối hợp ra sao. Đoạn hàm dưới cần đặt trong package của ví dụ, vì vậy không chạy độc lập như chương trình nhỏ ở phần lý thuyết:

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


### Đáp án bài tập 2

**Tình huống:** Lease A hết hạn rồi B acquire. A chạy xong gọi DEL key. Điều gì sai, và owner token đã đủ bảo đảm exactly-once chưa?

Giả sử lease của A hết ở giây 10, B lấy key ở giây 11, rồi A hoàn tất công việc ở giây 12. Nếu A gọi DEL lúc đó, nó xóa quyền giữ key của B dù B vẫn đang làm việc. Release phải so owner token của lần acquire trước khi xóa trong cùng một thao tác nguyên tử; làm GET rồi DEL riêng vẫn để key bị đổi giữa hai lệnh.

Owner token chưa bảo đảm thao tác chỉ xảy ra đúng một lần, vì việc mất lease không dừng A hoặc thu hồi request A đã gửi. Để chặn A ghi muộn, nơi nhận write cần kiểm tra fencing token, tức số thứ tự tăng sau mỗi lần cấp quyền, hoặc expected version rồi từ chối số cũ. Group của lab chỉ gom read trong một process; muốn biết Redis bảo vệ được release và storage chặn được writer cũ, phải kiểm tra riêng cả hai nơi nhận thao tác.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session062

go 1.25.0
```

#### `main.go`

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


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `main_test.go`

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


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
