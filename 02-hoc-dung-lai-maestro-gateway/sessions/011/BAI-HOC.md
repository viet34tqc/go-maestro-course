# Buổi 11 — Scoped TTL cache, bounded capacity và defensive copy

> **Đặt bài này vào hệ thống:** [business/actors](../../hieu-he-thong/01-business.md) · [system context](../../hieu-he-thong/02-system-context.md) · [read flow](../../hieu-he-thong/03-read-flow.md) · [ownership và dữ liệu](../../hieu-he-thong/04-domain-data.md). Các bài này nối actor, kết quả nghiệp vụ và flow thực tế trước khi đi sâu kỹ thuật.

[Epic: E02 — Provider và độ tin cậy](../../epics/02-provider-va-do-tin-cay.md) · [Đề bài dự án](../../DE-BAI-DU-AN.md) · [Session trước](../010/BAI-HOC.md) · [Session tiếp](../012/BAI-HOC.md)

## 0. Từ requirement đến bước triển khai này

**Yêu cầu đang giải quyết:** Lookup được phép dùng dữ liệu gần đây để giảm gọi nguồn, nhưng không lẫn tenant.

**Người hướng dẫn phân tích:** Trước cache phải xác định dữ liệu có được stale, key gồm scope nào và ai có quyền sửa object.

**Quyết định và trade-off:** Không cache đơn giản và fresh hơn nhưng tốn nguồn; TTL cache giảm tải, đổi lại stale/capacity/ownership. Ta chỉ áp cho lookup phù hợp.

**Plan của bước này:** Chốt cache key/policy → đặt TTL/capacity → copy khi lưu/đọc → kiểm miss/expired → ghép fetch ở service.

**Nghiệm thu và điều cần quan sát:** Cùng ID khác scope không dùng chung entry; hết hạn không trả như fresh; caller không sửa được cache chung.

Bạn có thể đọc hướng dẫn và code ngay tại [mục 7](#solutions), cùng tests ở phần ví dụ. Mục 6 là phạm vi triển khai để theo dõi, không yêu cầu tự giải trước. Các quyết định mẫu ở đây phục vụ bản học; contract và chính sách production cần đối chiếu riêng.


> Session này thuộc chặng HTTP foundation 001–016. “Ứng dụng cuối” trong chặng này là snapshot HTTP; các tầng gRPC/xDS, identity/data và vận hành được học tiếp ở 017–040. Xem [lộ trình mở rộng](../../LO-TRINH-40-SESSION.md).

[Mục lục](../../README.md) · [Phạm vi triển khai](BAI-HOC.md#exercises) · [Hướng dẫn và code](BAI-HOC.md#solutions)

Thời lượng gợi ý: 75–110 phút. Đây là một focused implementation lab độc lập; module của buổi này không import file của buổi khác. Sau khi làm, dùng integration map để tìm cơ chế tương ứng trong gateway cuối.

## 1. Learning objectives

Bạn cache theo tenant/provider/device, dùng clock inject để test TTL và giới hạn capacity. Bạn trả bản clone để caller không sửa dữ liệu cache.

## 2. Fundamental concepts

Cache chỉ đúng khi key bao gồm mọi chiều làm thay đổi ý nghĩa dữ liệu. Device x của tenant a không tương đương x của tenant b; cùng tenant nhưng provider/account thay đổi cũng có thể là dữ liệu khác. Key dạng struct tránh ghép string mơ hồ và thể hiện rõ ba phần tenant/provider/device.

TTL kiểm tra bằng now.Before(expires), nên tại đúng mốc expires entry đã hết hạn. Inject clock giúp kiểm tra boundary bằng cộng thời gian giả, không Sleep. Độ chính xác của policy cần được nói rõ: đây là TTL từ lúc ghi, không phải sliding expiry mỗi lần đọc.

Capacity ngăn cache tăng vô hạn theo số entry. Lab xóa expired trước, sau đó bỏ một entry bất kỳ nếu vẫn đầy; đó không phải LRU. Do thứ tự lặp map của Go không ổn định, test chỉ kiểm capacity và isolation, không dự đoán entry nào sẽ bị đẩy. Muốn LRU cần data structure và invariant khác.

Mutex bảo vệ map và thao tác nhiều bước. Clone khi Put lẫn Get tách ownership của pointer khỏi producer/caller. Nếu chỉ clone lúc trả, producer vẫn có thể sửa bool đã đưa vào cache; nếu chỉ clone lúc ghi, caller vẫn sửa nội bộ cache qua kết quả đọc.

## 3. Mental model

Cache là tủ lưu bản sao có nhãn đầy đủ và ngày hết hạn. Hai khách có cùng số thiết bị cần ngăn kéo khác; người mượn bản sao không được cầm luôn tờ gốc của tủ.

## 4. Worked examples

Đoạn dưới là file `solution_test.go` đầy đủ, chạy cùng implementation của buổi này trong [lời giải](BAI-HOC.md#solutions). Đọc input và điều kiện lỗi cùng implementation để thấy từng yêu cầu được kiểm chứng thế nào. Đây cũng là bộ acceptance test cho bài tập; không cần tài khoản provider hoặc repository source.

```go
package solution

import (
	"testing"
	"time"
)

func TestScopedCache(t *testing.T) {
	now := time.Unix(0, 0)
	c, e := NewCache(time.Second, 2, func() time.Time { return now })
	if e != nil {
		t.Fatal(e)
	}
	online := true
	a := Key{"a", "ao", "x"}
	b := Key{"b", "ao", "x"}
	c.Put(a, Device{ID: "x", Online: &online})
	if _, ok := c.Get(b); ok {
		t.Fatal("tenant leaked")
	}
	copy, ok := c.Get(a)
	if !ok {
		t.Fatal("miss")
	}
	*copy.Online = false
	again, _ := c.Get(a)
	if !*again.Online {
		t.Fatal("pointer escaped")
	}
	now = now.Add(time.Second)
	if _, ok := c.Get(a); ok {
		t.Fatal("TTL boundary not expired")
	}
	for _, id := range []string{"1", "2", "3"} {
		c.Put(Key{"a", "ao", id}, Device{ID: id})
	}
	if len(c.items) > 2 {
		t.Fatal("unbounded cache")
	}
}
```

Mỗi nhánh test thay đổi một điều kiện ở ranh giới đang học. `t.Fatal` làm test thất bại ngay nếu invariant bị vi phạm; không chỉ in log rồi vẫn báo pass. Phần giải thích cơ chế phía trên cho biết vì sao output đó đúng. Hãy đổi một input sau khi chạy thành công để chứng minh bạn hiểu điều kiện đang bảo vệ.

## 5. Why & Trade-offs

TTL/capacity cục bộ đơn giản nhưng cache nằm trong mỗi process và chưa có coherent invalidation giữa replicas. Eviction tùy ý có thể giảm hit rate nhưng được chấp nhận trong slice học. Redis là một bước mở rộng, không phải thay thế việc xác định scope của key.

### Integration map vào gateway cuối

`service.go` có key/cached và logic cache trong Get/load; `domain.go` có clone. Snapshot dùng cùng cơ chế TTL và eviction tùy ý, không có Redis hay LRU.

[Buổi trước](../010/BAI-HOC.md) · [Buổi sau](../012/BAI-HOC.md)

<a id="exercises"></a>

## 6. Phạm vi triển khai và tiêu chí nghiệm thu

### Sản phẩm cần hoàn thành

Một module Go riêng gồm `go.mod`, `solution.go` và `solution_test.go`. Không chép source của buổi trước vào module này. Các type lặp tên là chủ ý để từng lab có thể đọc và kiểm tra độc lập.

### Nội dung sẽ được hướng dẫn

Viết Key, Cache và NewCache. Get kiểm expiry, Put giới hạn capacity, cả hai clone pointer. Test tenant isolation, pointer mutation, đúng boundary TTL và tổng entry không vượt capacity.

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

Chốt key trước rồi viết clone. Dùng clock cố định trong test. Sau cùng thêm eviction; không viết test dựa vào thứ tự map.

Đây là toàn bộ code của lab, không có file ẩn hoặc import từ source Maestro. Chép ba khối dưới vào một thư mục thực hành trống. Tên package của lab là `solution`; snapshot cuối dùng package `gateway` và được lắp riêng.

#### `go.mod`

```text
module example.com/learn/maestro-lab/011

go 1.25.0
```

#### `solution.go`

```go
package solution

import (
	"errors"
	"sync"
	"time"
)

type Key struct{ Tenant, Provider, Device string }
type Device struct {
	ID     string
	Online *bool
}

func clone(d Device) Device {
	if d.Online != nil {
		v := *d.Online
		d.Online = &v
	}
	return d
}

type entry struct {
	device  Device
	expires time.Time
}
type Cache struct {
	mu       sync.Mutex
	items    map[Key]entry
	ttl      time.Duration
	capacity int
	now      func() time.Time
}

func NewCache(ttl time.Duration, capacity int, now func() time.Time) (*Cache, error) {
	if ttl <= 0 || capacity < 1 || now == nil {
		return nil, errors.New("invalid cache config")
	}
	return &Cache{items: map[Key]entry{}, ttl: ttl, capacity: capacity, now: now}, nil
}
func (c *Cache) Get(k Key) (Device, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.items[k]
	if !ok {
		return Device{}, false
	}
	if !c.now().Before(e.expires) {
		delete(c.items, k)
		return Device{}, false
	}
	return clone(e.device), true
}
func (c *Cache) Put(k Key, d Device) {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.now()
	for old, e := range c.items {
		if !now.Before(e.expires) {
			delete(c.items, old)
		}
	}
	if _, ok := c.items[k]; !ok && len(c.items) >= c.capacity {
		for old := range c.items {
			delete(c.items, old)
			break
		}
	}
	c.items[k] = entry{clone(d), now.Add(c.ttl)}
}
```

#### `solution_test.go`

```go
package solution

import (
	"testing"
	"time"
)

func TestScopedCache(t *testing.T) {
	now := time.Unix(0, 0)
	c, e := NewCache(time.Second, 2, func() time.Time { return now })
	if e != nil {
		t.Fatal(e)
	}
	online := true
	a := Key{"a", "ao", "x"}
	b := Key{"b", "ao", "x"}
	c.Put(a, Device{ID: "x", Online: &online})
	if _, ok := c.Get(b); ok {
		t.Fatal("tenant leaked")
	}
	copy, ok := c.Get(a)
	if !ok {
		t.Fatal("miss")
	}
	*copy.Online = false
	again, _ := c.Get(a)
	if !*again.Online {
		t.Fatal("pointer escaped")
	}
	now = now.Add(time.Second)
	if _, ok := c.Get(a); ok {
		t.Fatal("TTL boundary not expired")
	}
	for _, id := range []string{"1", "2", "3"} {
		c.Put(Key{"a", "ao", id}, Device{ID: id})
	}
	if len(c.items) > 2 {
		t.Fatal("unbounded cache")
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

`service.go` có key/cached và logic cache trong Get/load; `domain.go` có clone. Snapshot dùng cùng cơ chế TTL và eviction tùy ý, không có Redis hay LRU.

Đọc [hướng dẫn lắp ghép](../../CHUAN-BI.md) trước khi chuyển lab thành thay đổi thật. Đừng nối các `solution.go` vào cùng package: chúng là các mô hình độc lập để làm lộ cơ chế, còn snapshot cuối đã hợp nhất các trách nhiệm một cách nhất quán.

<!-- END SOLUTIONS -->

</details>
