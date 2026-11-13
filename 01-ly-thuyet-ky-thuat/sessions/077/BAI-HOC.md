# Session 077 — OAuth2/OIDC, Keycloak và server sessions

**Nhóm:** Architecture và nâng cao. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Bạn sẽ hiểu những bước OIDC login cần gắn với lần đăng nhập và browser ban đầu. Hàm Consume tập trung vào state dùng một lần, còn phần giải thích giúp bạn phân biệt việc này với xác minh ID token, nonce và PKCE.

## 2. Fundamental concepts

Khi người dùng bấm đăng nhập, ứng dụng đưa browser tới Keycloak rồi nhận callback mang authorization code. OIDC bổ sung cách xác minh danh tính trên flow đăng nhập này, chứ không phải chỉ decode một JWT rồi tin nội dung. Backend thường lưu tạm thông tin lần login, sau đó dùng nó khi callback trở về. Nếu callback không được gắn với lần login và browser đã bắt đầu nó, ứng dụng có thể nhận nhầm phản hồi hoặc cho dùng lại một lần login cũ.

Flow này giữ ba giá trị khác nhau vì mỗi giá trị bảo vệ một bước. Khi đọc code callback, bạn nên kiểm tra chúng ở đúng nơi sử dụng, thay vì coi cả ba đều là một loại token đăng nhập.

- State nối callback với lần login và browser đã bắt đầu nó. Backend phải kiểm tra state cùng thông tin ràng buộc với browser trước khi nhận phản hồi, để không lấy callback của một lần đăng nhập khác làm kết quả hiện tại.
- Nonce được gửi khi bắt đầu flow và kiểm tra trong ID token đã được xác minh. Nó giúp gắn ID token với lần login đang xử lý, nhưng không thay việc kiểm tra chữ ký, issuer, audience hoặc thời hạn token.
- PKCE dùng code verifier tại lúc backend đổi authorization code lấy token. Bên chỉ lấy trộm được code mà không có verifier phù hợp sẽ không đổi code theo flow được bảo vệ này.

Lab tập trung vào consume state, nghĩa là lấy rồi xóa entry một lần trong thao tác được bảo vệ. Giả sử hai replica cùng GET trước khi DEL, cả hai có thể đọc được state nên cùng tiếp tục callback; Redis vì vậy cần thao tác nguyên tử như GETDEL cùng kiểm tra thời hạn. Việc entry chỉ được lấy một lần vẫn chưa thay phần thư viện OIDC xác minh token và các ràng buộc login còn lại.

Chương trình sau tách riêng cơ chế vừa giải thích để bạn theo dõi được dữ liệu trước và sau khi xử lý. Đây là chương trình Go độc lập, chỉ dùng standard library:

## 3. Mental model

OIDC login nối browser, ứng dụng và identity provider qua nhiều bước. State, nonce và PKCE bảo vệ những liên kết khác nhau trong flow, nên có một giá trị đúng không thay được kiểm tra các giá trị còn lại.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

func main() {
	pending := map[string]bool{"state-1": true}
	consume := func(state string) bool {
		found := pending[state]
		delete(pending, state)
		return found
	}
	fmt.Println(consume("state-1"), consume("state-1"))
}

// Output:
// true false
```

Chương trình trả true lần đầu rồi false vì state đã bị xóa, thể hiện ý tưởng một lần dùng trong trường hợp tuần tự. Lab thêm mutex để nhiều goroutine trong cùng process không cùng thắng, nhưng Redis giữa nhiều replica cần atomicity của chính Redis. Sau login, browser chỉ nên giữ mã session khó đoán, token giữ ở backend với vòng đời rõ ràng. Khi logout, xóa cookie chưa đủ nếu session server vẫn còn dùng được, và việc kết thúc SSO tại IdP cũng là bước riêng theo yêu cầu sản phẩm.

## 5. Why & Trade-offs

Keycloak phù hợp khi sản phẩm cần nơi đăng nhập tập trung và ứng dụng muốn dùng chuẩn OIDC. Session server-side giúp giữ token khỏi JavaScript, nhưng backend trở thành nơi chịu trách nhiệm cho store, refresh và logout. Khi có nhiều replica, pending login phải dùng một lần trên toàn hệ thống và flow với IdP phải được kiểm tra riêng với test mutex trong bộ nhớ.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết code:** hoàn thành `func(s *PendingStore) Consume(state string, now time.Time)(Pending,bool)` trong khung code bên dưới. Giữ nguyên tên hàm, tham số, kiểu trả về và tests. Consume chỉ được trả thành công một lần cho mỗi state; state thiếu, dùng lại hoặc đúng thời điểm now==Expires đều không hợp lệ. Khi hai goroutine tranh cùng state, chỉ một goroutine được nhận Pending.
2. **Giải thích:** Hai replica cùng GET state rồi DEL bằng hai lệnh riêng. Vì sao cả hai callback có thể được nhận? Cho một ví dụ cụ thể và cách kiểm tra.
3. **Đoán kết quả:** trước khi hoàn thiện và chạy chương trình ở khung code bài tập, dự đoán output của `main` trong source. Giải thích nhánh code tạo từng giá trị, không dựa vào tốc độ goroutine.
4. **Tìm lỗi:** Logout chỉ gọi `http.SetCookie` với MaxAge=-1 rồi trả 200. UI có thể đăng nhập lại qua SSO; session Redis cũ vẫn dùng được nếu giữ cookie. Còn phải kết thúc những phiên nào và kiểm tra ra sao? Chỉ rõ nơi cần sửa và một test ngăn lỗi quay lại.

### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

```go
package main

import (
	"fmt"
	"sync"
	"time"
)

type Pending struct {
	Verifier, Nonce string
	Expires         time.Time
}
type PendingStore struct {
	mu     sync.Mutex
	values map[string]Pending
}

func NewPendingStore() *PendingStore { return &PendingStore{values: map[string]Pending{}} }
func (s *PendingStore) Put(state string, p Pending) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.values[state] = p
}
func (s *PendingStore) Consume(state string, now time.Time) (Pending, bool) {
	panic("exercise not implemented")
}
func main() {
	s := NewPendingStore()
	now := time.Unix(0, 0)
	s.Put("opaque", Pending{Expires: now.Add(time.Minute)})
	_, a := s.Consume("opaque", now)
	_, b := s.Consume("opaque", now)
	fmt.Println(a, b)
}

var (
	_ = fmt.Sprint
	_ = sync.Mutex{}
	_ = time.Now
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

Hàm cần viết: `func(s *PendingStore) Consume(state string, now time.Time)(Pending,bool)`.

Bạn có thể đối chiếu với [code đầy đủ và tests](BAI-HOC.md#solutions); các kiểu và hàm phụ nằm cùng file để bạn xem chúng phối hợp ra sao. Đoạn hàm dưới cần đặt trong package của ví dụ, vì vậy không chạy độc lập như chương trình nhỏ ở phần lý thuyết:

```go
func (s *PendingStore) Consume(state string, now time.Time) (Pending, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.values[state]
	delete(s.values, state)
	if !ok || !now.Before(p.Expires) {
		return Pending{}, false
	}
	return p, true
}
```

Consume lấy và xóa entry dưới cùng mutex để hai goroutine không cùng nhận một pending login. Entry đã hết hạn cũng bị xóa, nhưng chỉ entry tồn tại với now còn trước Expires mới được trả thành công. Việc coi now==Expires là hết hạn giúp callback không dùng thêm một lần đúng ở mép thời gian. Hàm này chỉ bảo vệ dữ liệu pending, nên token vẫn cần được OIDC library kiểm tra sau đó.


### Đáp án bài tập 2

**Câu hỏi:** Hai replicas GET state rồi DEL riêng; tại sao cả hai callback có thể thành công?

Hai lệnh GET có thể đều chạy trước lệnh DEL đầu tiên, nên cả hai replica đọc được cùng pending state và tiếp tục callback. Lấy rồi xóa phải là một thao tác nguyên tử, chẳng hạn GETDEL với TTL phù hợp, để chỉ một bên nhận entry. Đồng thời cần kiểm tra thời hạn và gắn lần login với browser đã khởi tạo.

Dù consume chỉ thành công một lần, ứng dụng vẫn phải xác minh token bằng thư viện OIDC. State không thay chữ ký, issuer, audience hoặc nonce, còn PKCE verifier phải được dùng đúng lúc đổi code. Test hai callback tranh cùng state kiểm tra atomicity; kiểm tra flow với IdP thật mới chứng minh các phần login phối hợp đúng.

### Đáp án bài tập 3 — Đoán kết quả

```text
true false
```

Lần Consume đầu lấy entry còn hạn rồi xóa nó, nên trả true. Lần thứ hai không còn entry nên trả false.

### Đáp án bài tập 4 — Tìm lỗi

Xóa cookie chỉ khiến browser quên mã session. Cần xóa hoặc vô hiệu session trong Redis để cookie cũ không dùng lại được. Nếu yêu cầu logout khỏi SSO, thực hiện flow logout của IdP và xử lý token theo khả năng của IdP. Test cookie đã giữ lại bị từ chối sau logout; kiểm tra SSO riêng qua browser.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session077

go 1.25.0
```

#### `main.go`

```go
package main

import (
	"fmt"
	"sync"
	"time"
)

type Pending struct {
	Verifier, Nonce string
	Expires         time.Time
}
type PendingStore struct {
	mu     sync.Mutex
	values map[string]Pending
}

func NewPendingStore() *PendingStore { return &PendingStore{values: map[string]Pending{}} }
func (s *PendingStore) Put(state string, p Pending) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.values[state] = p
}
func (s *PendingStore) Consume(state string, now time.Time) (Pending, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.values[state]
	delete(s.values, state)
	if !ok || !now.Before(p.Expires) {
		return Pending{}, false
	}
	return p, true
}
func main() {
	s := NewPendingStore()
	now := time.Unix(0, 0)
	s.Put("opaque", Pending{Expires: now.Add(time.Minute)})
	_, a := s.Consume("opaque", now)
	_, b := s.Consume("opaque", now)
	fmt.Println(a, b)
}
```


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `main_test.go`

```go
package main

import (
	"sync"
	"testing"
	"time"
)

func TestConsume(t *testing.T) {
	s := NewPendingStore()
	if _, ok := s.Consume("missing", time.Unix(0, 0)); ok {
		t.Fatal("missing accepted")
	}
	now := time.Unix(0, 0)
	s.Put("a", Pending{Verifier: "v", Nonce: "n", Expires: now.Add(time.Minute)})
	p, ok := s.Consume("a", now)
	if !ok || p.Verifier != "v" {
		t.Fatal(p, ok)
	}
	if _, ok := s.Consume("a", now); ok {
		t.Fatal("replay")
	}
	s.Put("b", Pending{Expires: now})
	if _, ok := s.Consume("b", now); ok {
		t.Fatal("expiry boundary")
	}
}
func TestSingleWinner(t *testing.T) {
	s := NewPendingStore()
	s.Put("a", Pending{Expires: time.Unix(100, 0)})
	var wg sync.WaitGroup
	wins := make(chan bool, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); _, ok := s.Consume("a", time.Unix(0, 0)); wins <- ok }()
	}
	wg.Wait()
	close(wins)
	n := 0
	for ok := range wins {
		if ok {
			n++
		}
	}
	if n != 1 {
		t.Fatal(n)
	}
}
```


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
