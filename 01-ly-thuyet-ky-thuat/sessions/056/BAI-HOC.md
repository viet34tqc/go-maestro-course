# Session 056 — Server-side sessions và refresh coordination

**Nhóm:** Architecture và nâng cao. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Bạn sẽ viết SaveRotation để một lần ghi từ session version cũ không thay token mới đã được lưu. Sau bài này, bạn cũng có thể giải thích điều CAS bảo vệ được và điều nó không sửa được khi hai pod đã cùng gọi refresh ra IdP.

## 2. Fundamental concepts

Browser thường chỉ nên giữ một mã session khó đoán, còn backend giữ access token và refresh token. Khi access token sắp hết hạn, hai request tới hai pod có thể cùng muốn refresh. Với refresh token được đổi sau mỗi lần dùng, hai cuộc gọi cùng dùng token cũ có thể làm phiên đăng nhập hỏng. Vì thế cần điều phối cả lúc đọc session, gọi IdP và lưu token mới, chứ không chỉ khóa riêng một lệnh ghi.

Lab tập trung vào compare-and-swap, hay CAS: chỉ lưu nếu version hiện tại vẫn bằng version mà người ghi đã đọc. Ví dụ A và B cùng đọc version 3, B lưu trước thành version 4 thì A không được ghi đè bằng dữ liệu của version 3. CAS bảo vệ dữ liệu trong store, nhưng không thu hồi cuộc gọi refresh mà A đã gửi ra IdP. Nếu dùng lease, tức quyền giữ khóa có thời hạn, chủ cũ vẫn có thể chạy tiếp sau khi quyền đó hết hạn.

Chương trình sau tách riêng cơ chế vừa giải thích để bạn theo dõi được dữ liệu trước và sau khi xử lý. Đây là chương trình Go độc lập, chỉ dùng standard library:

## 3. Mental model

Session là state phía server gắn với một mã mà browser giữ. Refresh là thay đổi shared state, nên nhiều request hoặc replicas cần phối hợp để không ghi đè token mới bằng kết quả cũ.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

func main() {
	version := 3
	expectedA, expectedB := version, version
	save := func(expected int) bool {
		if expected != version {
			return false
		}
		version++
		return true
	}
	fmt.Println(save(expectedB), save(expectedA), version)
}

// Output:
// true false 4
```

Chương trình cho B lưu trước nên lần lưu đầu trả true và version tăng lên 4. Lần của A trả false vì expected vẫn là 3, nhờ vậy token mới không bị thay bằng token cũ. Trong hệ thống nhiều pod, release lease phải so owner trong thao tác nguyên tử để A không xóa khóa B vừa lấy. Muốn ngăn ghi muộn còn cần version hoặc fencing được kiểm tra tại nơi nhận write; lease không tạo ra bảo đảm chỉ gọi IdP đúng một lần.

## 5. Why & Trade-offs

Session ở backend phù hợp khi ứng dụng không muốn đưa token tới JavaScript và cần chủ động quản lý refresh hoặc logout. Sự thuận tiện đó đi cùng việc phải giới hạn tuổi session, xử lý store lỗi và điều phối nhiều pod cùng refresh. Vì lease có thể hết hạn trong khi chủ cũ chưa dừng, thiết kế cần tính cả ghi muộn và kết quả IdP chưa rõ chứ không chỉ kiểm tra khóa đã được lấy thành công.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu gốc cho khái niệm của bài](https://redis.io/docs/latest/develop/clients/patterns/distributed-locks/).
- [Go standard library](https://pkg.go.dev/std) cho các hàm dùng trong ví dụ.

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết code:** hoàn thành `func SaveRotation(s *SessionStore, expected int, token string, expiry, now time.Time) bool` trong khung code bên dưới. Giữ nguyên tên hàm, tham số, kiểu trả về và tests. SaveRotation chỉ được lưu khi expected khớp version hiện tại, token không rỗng và các thời hạn còn hợp lệ tại now. Nếu một lần lưu mới đã tăng version, lần ghi dùng version cũ phải bị chặn để token mới còn nguyên.
2. **Giải thích:** Hai pods cùng refresh; lease pod A hết hạn, pod B refresh và lưu trước. CAS giải quyết mọi rủi ro chưa? Cho một ví dụ cụ thể và cách kiểm tra.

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

type Session struct {
	Version int
	Token   string
	Expires time.Time
}
type SessionStore struct {
	mu      sync.Mutex
	Current Session
}

func SaveRotation(s *SessionStore, expected int, token string, expiry, now time.Time) bool {
	panic("exercise not implemented")
}

func main() {
	now := time.Unix(0, 0)
	s := &SessionStore{}
	fmt.Println(SaveRotation(s, 0, "new", now.Add(time.Minute), now), s.Current.Version)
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

Hàm cần viết: `func SaveRotation(s *SessionStore, expected int, token string, expiry, now time.Time) bool`.

Bạn có thể đối chiếu với [code đầy đủ và tests](BAI-HOC.md#solutions); các kiểu và hàm phụ nằm cùng file để bạn xem chúng phối hợp ra sao. Đoạn hàm dưới cần đặt trong package của ví dụ, vì vậy không chạy độc lập như chương trình nhỏ ở phần lý thuyết:

```go
func SaveRotation(s *SessionStore, expected int, token string, expiry, now time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Current.Version != expected || token == "" || !expiry.After(now) {
		return false
	}
	s.Current = Session{Version: expected + 1, Token: token, Expires: expiry}
	return true
}
```

SaveRotation chỉ thay store khi expected vẫn khớp version đang giữ và token cùng các thời hạn đều hợp lệ tại now. Nếu một writer khác đã lưu trước, version đổi khiến lần ghi cũ trả false mà không chạm token mới. Lần ghi được nhận cập nhật token, expiry và version cùng nhau trong mô hình của bài. Với storage thật, chính phép so và ghi này phải nguyên tử; gọi CAS trong code không tự khiến hai thao tác mạng tách rời trở thành một.


### Đáp án bài tập 2

**Tình huống:** Hai pods cùng refresh; lease pod A hết hạn, pod B refresh và lưu trước. CAS giải quyết mọi rủi ro chưa?

CAS giải quyết việc ghi đè trong store, nhưng chưa giải quyết hết những gì đã xảy ra với IdP. Nếu B đã lưu version mới, A bị chặn khi ghi bằng version cũ; tuy nhiên A có thể đã gọi refresh và làm token ở IdP đổi trạng thái. Với refresh token rotation, lỗi đó không thể được hoàn tác chỉ bằng việc từ chối lần save của A.

Cần đọc lại session sau khi lấy khóa, hiểu quy tắc refresh của IdP và đặt thời hạn khóa phù hợp với công việc. Lease hết hạn không dừng chủ cũ, nên owner token khi release chỉ ngăn xóa khóa mới; nơi ghi còn phải kiểm tra version hoặc fencing nếu cần chặn ghi muộn. Khi kết quả refresh còn mơ hồ, không retry mù mà phải xử lý theo khả năng kiểm tra và khôi phục của IdP.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session056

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

type Session struct {
	Version int
	Token   string
	Expires time.Time
}
type SessionStore struct {
	mu      sync.Mutex
	Current Session
}

func SaveRotation(s *SessionStore, expected int, token string, expiry, now time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Current.Version != expected || token == "" || !expiry.After(now) {
		return false
	}
	s.Current = Session{Version: expected + 1, Token: token, Expires: expiry}
	return true
}

func main() {
	now := time.Unix(0, 0)
	s := &SessionStore{}
	fmt.Println(SaveRotation(s, 0, "new", now.Add(time.Minute), now), s.Current.Version)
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
	now := time.Unix(100, 0)
	s := &SessionStore{}
	if !SaveRotation(s, 0, "new", now.Add(time.Minute), now) {
		t.Fatal("rotation rejected")
	}
	if SaveRotation(s, 0, "stale", now.Add(time.Minute), now) {
		t.Fatal("stale writer won")
	}
	if SaveRotation(s, 1, "expired", now, now) {
		t.Fatal("expired accepted")
	}
	if SaveRotation(s, 1, "", now.Add(time.Minute), now) {
		t.Fatal("empty token accepted")
	}
	if s.Current.Token != "new" || s.Current.Version != 1 {
		t.Fatal(s.Current)
	}
	concurrent := &SessionStore{}
	wins := make(chan bool, 12)
	var wg sync.WaitGroup
	for range 12 {
		wg.Add(1)
		go func() { defer wg.Done(); wins <- SaveRotation(concurrent, 0, "winner", now.Add(time.Minute), now) }()
	}
	wg.Wait()
	close(wins)
	count := 0
	for won := range wins {
		if won {
			count++
		}
	}
	if count != 1 || concurrent.Current.Version != 1 {
		t.Fatal("CAS has multiple winners", count)
	}

}
```


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
