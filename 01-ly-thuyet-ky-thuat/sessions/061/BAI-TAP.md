# Session 061 — Bài tập: TTL, LRU và shared cache

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết code:** hoàn thành `func CacheGet(c *Cache, key Key, now time.Time) (string, bool)` trong khung code bên dưới. Giữ nguyên tên hàm, tham số, kiểu trả về và tests. CacheGet phải coi đúng thời điểm hết TTL là miss, còn một lần hit chỉ cập nhật thứ tự LRU chứ không đổi expiry. Capacity cần loại đúng entry lâu không dùng, subject khác không được nhận nhầm kết quả và capacity bằng 0 phải tắt cache.
2. **Giải thích:** Một key được đọc mỗi giây với TTL một phút. Có nên tự động sống mãi? Cache theo URL đủ chưa nếu response phụ thuộc role? Cho một ví dụ cụ thể và cách kiểm tra.

## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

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


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
