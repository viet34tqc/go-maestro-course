# Session 061 — Lời giải: TTL, LRU và shared cache

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Hàm cần viết: `func CacheGet(c *Cache, key Key, now time.Time) (string, bool)`.

Bạn có thể đối chiếu với [code đầy đủ và tests](LOI-GIAI.md); các kiểu và hàm phụ nằm cùng file để bạn xem chúng phối hợp ra sao. Đoạn hàm dưới cần đặt trong package của ví dụ, vì vậy không chạy độc lập như chương trình nhỏ ở phần lý thuyết:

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


## Đáp án bài tập 2

**Tình huống:** Một key được đọc mỗi giây với TTL một phút. Có nên tự động sống mãi? Cache theo URL đủ chưa nếu response phụ thuộc role?

Theo quy tắc của bài, đọc thường xuyên không làm entry sống mãi vì TTL tính từ lần ghi. Get chỉ cập nhật mức độ được dùng gần đây cho LRU, nên đúng một phút thì entry vẫn hết hạn dù vừa được đọc trước đó. Sliding TTL là một lựa chọn khác, nhưng phải ghi rõ vì nó thay đổi cách giữ dữ liệu cũ.

URL một mình cũng chưa đủ làm key khi response phụ thuộc role hoặc danh tính. Hai người gọi cùng URL có thể được phép nhìn những dữ liệu khác nhau, nên key cần chứa phạm vi tenant, identity và thông tin policy phù hợp. Test TTL equality, LRU eviction và tách subject riêng giúp biết một thay đổi đang ảnh hưởng độ mới, dung lượng hay phân quyền.


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session061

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


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
