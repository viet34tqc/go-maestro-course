# Session 061 — TTL, LRU và shared cache

**Nhóm:** Architecture và nâng cao. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Bạn sẽ phân biệt TTL giữ độ mới với LRU giải phóng chỗ khi cache đầy. Qua CacheGet, bạn cần xử lý đúng thời điểm hết hạn, thứ tự sử dụng và phạm vi key để một lượt hit không trả dữ liệu của người khác.

## 2. Fundamental concepts

Cache giúp tránh lấy lại cùng dữ liệu liên tục, nhưng cần trả lời hai câu hỏi khác nhau: dữ liệu còn đủ mới không và còn bao nhiêu chỗ để giữ nó. TTL là thời gian sống của entry, dùng để quyết định độ mới. LRU là quy tắc bỏ entry lâu không được dùng khi capacity đầy. Một entry đọc rất thường xuyên vẫn có thể hết TTL, còn entry chưa hết TTL vẫn có thể bị LRU loại để nhường chỗ.

Giả sử ghi dữ liệu lúc 10:00 với TTL một phút. Theo quy tắc của lab, đọc lúc 10:00:59 còn hit, nhưng đúng 10:01 đã miss; Get không kéo dài expiry dù được gọi mỗi giây. Put dọn entry hết hạn trước khi loại entry còn sống theo LRU, để không bỏ dữ liệu dùng được trong khi entry cũ chiếm chỗ. Lab truyền thời gian vào từ caller giúp test đúng thời điểm mà không cần chờ đồng hồ thật.

Chương trình sau tách riêng cơ chế vừa giải thích để bạn theo dõi được dữ liệu trước và sau khi xử lý. Đây là chương trình Go độc lập, chỉ dùng standard library:

## 3. Mental model

TTL trả lời dữ liệu còn được xem là đủ mới không; LRU trả lời nên bỏ entry nào khi thiếu chỗ. Hai chính sách giải hai vấn đề khác nhau, và cả hai đều cần cache key đúng phạm vi dữ liệu.

## 4. Worked examples

```go
package main

import (
	"fmt"
	"time"
)

func main() {
	written := time.Unix(0, 0)
	expires := written.Add(time.Minute)
	for _, elapsed := range []time.Duration{59 * time.Second, time.Minute} {
		now := written.Add(elapsed)
		fmt.Println(now.Before(expires))
	}
}

// Output:
// true
// false
```

Hai dòng true và false trong chương trình đến từ việc so now có còn trước expires hay không. Ở thời điểm bằng expires, dữ liệu không còn hợp lệ; dùng dấu so sánh khác sẽ làm lệch quy tắc này. Key của cache cũng cần đủ tenant, subject, provider và device nếu dữ liệu phụ thuộc các phạm vi đó. Cache theo URL một mình có thể làm người dùng nhận kết quả của người khác, còn cache trong một pod không tự đồng bộ độ mới với các pod khác.

## 5. Why & Trade-offs

Cache phù hợp khi endpoint chấp nhận dữ liệu cũ trong khoảng thời gian đã chọn và chi phí fetch đủ đáng kể. TTL giúp thực hiện yêu cầu độ mới, còn LRU giúp giữ giới hạn số entry; thay cơ chế này không tự thay được cơ chế kia. Khi dữ liệu phụ thuộc quyền người dùng, key còn phải tách đủ phạm vi để một lượt hit không làm lộ response của người khác.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu gốc cho khái niệm của bài](https://redis.io/docs/latest/develop/reference/eviction/).
- [Go standard library](https://pkg.go.dev/std) cho các hàm dùng trong ví dụ.

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết code:** hoàn thành `func CacheGet(c *Cache, key Key, now time.Time) (string, bool)` trong khung code bên dưới. Giữ nguyên tên hàm, tham số, kiểu trả về và tests. CacheGet phải coi đúng thời điểm hết TTL là miss, còn một lần hit chỉ cập nhật thứ tự LRU chứ không đổi expiry. Capacity cần loại đúng entry lâu không dùng, subject khác không được nhận nhầm kết quả và capacity bằng 0 phải tắt cache.
2. **Giải thích:** Một key được đọc mỗi giây với TTL một phút. Có nên tự động sống mãi? Cache theo URL đủ chưa nếu response phụ thuộc role? Cho một ví dụ cụ thể và cách kiểm tra.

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

type Key struct{ Tenant, Subject, Provider, Device string }
type Entry struct {
	Value   string
	Expires time.Time
	Used    uint64
}
type Cache struct {
	mu       sync.Mutex
	entries  map[Key]Entry
	capacity int
	tick     uint64
}

func NewCache(capacity int) *Cache { return &Cache{entries: map[Key]Entry{}, capacity: capacity} }
func (c *Cache) Put(key Key, value string, ttl time.Duration, now time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.capacity <= 0 || ttl <= 0 {
		return
	}
	for k, e := range c.entries {
		if !now.Before(e.Expires) {
			delete(c.entries, k)
		}
	}
	if _, ok := c.entries[key]; !ok && len(c.entries) >= c.capacity {
		var victim Key
		oldest := ^uint64(0)
		for k, e := range c.entries {
			if e.Used < oldest {
				victim = k
				oldest = e.Used
			}
		}
		delete(c.entries, victim)
	}
	c.tick++
	c.entries[key] = Entry{value, now.Add(ttl), c.tick}
}
func CacheGet(c *Cache, key Key, now time.Time) (string, bool) {
	panic("exercise not implemented")
}

func main() {
	c := NewCache(2)
	now := time.Unix(0, 0)
	k := Key{Tenant: "t", Subject: "u", Device: "d"}
	c.Put(k, "v", time.Minute, now)
	v, ok := CacheGet(c, k, now)
	fmt.Println(v, ok)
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

Hàm cần viết: `func CacheGet(c *Cache, key Key, now time.Time) (string, bool)`.

Bạn có thể đối chiếu với [code đầy đủ và tests](BAI-HOC.md#solutions); các kiểu và hàm phụ nằm cùng file để bạn xem chúng phối hợp ra sao. Đoạn hàm dưới cần đặt trong package của ví dụ, vì vậy không chạy độc lập như chương trình nhỏ ở phần lý thuyết:

```go
func CacheGet(c *Cache, key Key, now time.Time) (string, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.entries[key]
	if !ok {
		return "", false
	}
	if !now.Before(e.Expires) {
		delete(c.entries, key)
		return "", false
	}
	c.tick++
	e.Used = c.tick
	c.entries[key] = e
	return e.Value, true
}
```

CacheGet chỉ coi entry là hit khi capacity cho phép, key có tồn tại và now vẫn còn trước Expires. Đúng thời điểm bằng Expires, hàm trả miss theo quy tắc TTL thay vì gia hạn vì vừa có lượt đọc. Khi hit, nó chỉ cập nhật mốc được dùng gần đây cho LRU, giúp Put biết entry nào ít được dùng. Như vậy việc giữ độ mới và việc chọn chỗ cần giải phóng vẫn là hai quyết định tách biệt.


### Đáp án bài tập 2

**Tình huống:** Một key được đọc mỗi giây với TTL một phút. Có nên tự động sống mãi? Cache theo URL đủ chưa nếu response phụ thuộc role?

Theo quy tắc của bài, đọc thường xuyên không làm entry sống mãi vì TTL tính từ lần ghi. Get chỉ cập nhật mức độ được dùng gần đây cho LRU, nên đúng một phút thì entry vẫn hết hạn dù vừa được đọc trước đó. Sliding TTL là một lựa chọn khác, nhưng phải ghi rõ vì nó thay đổi cách giữ dữ liệu cũ.

URL một mình cũng chưa đủ làm key khi response phụ thuộc role hoặc danh tính. Hai người gọi cùng URL có thể được phép nhìn những dữ liệu khác nhau, nên key cần chứa phạm vi tenant, identity và thông tin policy phù hợp. Test TTL equality, LRU eviction và tách subject riêng giúp biết một thay đổi đang ảnh hưởng độ mới, dung lượng hay phân quyền.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session061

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

type Key struct{ Tenant, Subject, Provider, Device string }
type Entry struct {
	Value   string
	Expires time.Time
	Used    uint64
}
type Cache struct {
	mu       sync.Mutex
	entries  map[Key]Entry
	capacity int
	tick     uint64
}

func NewCache(capacity int) *Cache { return &Cache{entries: map[Key]Entry{}, capacity: capacity} }
func (c *Cache) Put(key Key, value string, ttl time.Duration, now time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.capacity <= 0 || ttl <= 0 {
		return
	}
	for k, e := range c.entries {
		if !now.Before(e.Expires) {
			delete(c.entries, k)
		}
	}
	if _, ok := c.entries[key]; !ok && len(c.entries) >= c.capacity {
		var victim Key
		oldest := ^uint64(0)
		for k, e := range c.entries {
			if e.Used < oldest {
				victim = k
				oldest = e.Used
			}
		}
		delete(c.entries, victim)
	}
	c.tick++
	c.entries[key] = Entry{value, now.Add(ttl), c.tick}
}
func CacheGet(c *Cache, key Key, now time.Time) (string, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.entries[key]
	if !ok {
		return "", false
	}
	if !now.Before(e.Expires) {
		delete(c.entries, key)
		return "", false
	}
	c.tick++
	e.Used = c.tick
	c.entries[key] = e
	return e.Value, true
}

func main() {
	c := NewCache(2)
	now := time.Unix(0, 0)
	k := Key{Tenant: "t", Subject: "u", Device: "d"}
	c.Put(k, "v", time.Minute, now)
	v, ok := CacheGet(c, k, now)
	fmt.Println(v, ok)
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
	now := time.Unix(1, 0)
	c := NewCache(2)
	a := Key{Tenant: "t", Subject: "u", Device: "a"}
	b := Key{Tenant: "t", Subject: "u", Device: "b"}
	d := Key{Tenant: "t", Subject: "u", Device: "d"}
	c.Put(a, "A", time.Minute, now)
	c.Put(b, "B", time.Minute, now)
	if v, ok := CacheGet(c, a, now); !ok || v != "A" {
		t.Fatal(v, ok)
	}
	c.Put(d, "D", time.Minute, now)
	if _, ok := CacheGet(c, b, now); ok {
		t.Fatal("LRU not evicted")
	}
	if _, ok := CacheGet(c, a, now.Add(time.Minute)); ok {
		t.Fatal("TTL boundary accepted")
	}
	other := d
	other.Subject = "other"
	if _, ok := CacheGet(c, other, now); ok {
		t.Fatal("identity isolation")
	}
	z := NewCache(0)
	z.Put(a, "x", time.Minute, now)
	if _, ok := CacheGet(z, a, now); ok {
		t.Fatal("disabled cache")
	}
}
```


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
