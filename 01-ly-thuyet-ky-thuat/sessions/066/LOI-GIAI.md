# Session 066 — Lời giải: Strangler migration và compatibility

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Hàm cần viết: `func RouteMigration(tenant, key string, enabled map[string]bool, legacy, modern Backend) (string, error)`.

Bạn có thể đối chiếu với [code đầy đủ và tests](LOI-GIAI.md); các kiểu và hàm phụ nằm cùng file để bạn xem chúng phối hợp ra sao. Đoạn hàm dưới cần đặt trong package của ví dụ, vì vậy không chạy độc lập như chương trình nhỏ ở phần lý thuyết:

```go
func RouteMigration(tenant, key string, enabled map[string]bool, legacy, modern Backend) (string, error) {
	if tenant == "" {
		return "", errors.New("tenant required")
	}
	if enabled[tenant] {
		return modern(key)
	}
	return legacy(key)
}
```

RouteMigration từ chối tenant rỗng trước khi gọi bất kỳ backend nào vì chưa có phạm vi để chọn đường đi. Với tenant hợp lệ, flag quyết định một trong hai backend và hàm trả nguyên kết quả của nơi được chọn. Nhánh modern lỗi không gọi thêm legacy, nên một request không âm thầm trở thành hai thao tác. Test đếm lời gọi ở cả hai backend giúp kiểm tra điều này rõ hơn chỉ so chuỗi kết quả.


## Đáp án bài tập 2

**Tình huống:** Có thể fallback sang legacy khi modern POST timeout để bảo đảm availability không? Rollback flag có phục hồi data chưa?

Không nên fallback POST sang legacy chỉ để lấy được một response thành công. Modern có thể đã thực hiện thao tác trước khi timeout, nên lần gọi legacy trở thành một tác dụng phụ thứ hai. Lab giữ lỗi modern để caller còn biết kết quả chưa xác định thay vì che nó bằng một lần gọi khác.

Tắt flag chỉ chuyển những request tiếp theo về legacy, không xóa hoặc khôi phục dữ liệu modern đã ghi. Kế hoạch rollback cần theo dõi operation và đối chiếu dữ liệu còn chưa rõ. Với read, có thể thiết kế fallback riêng nhưng phải kiểm tra quyền, độ mới và cách hiểu dữ liệu của hai hệ thống trước khi dùng.


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session066

go 1.25.0
```

### `main.go`

```go
// Educational standard-library model; see lesson for integration limits.
package main

import (
	"errors"
	"fmt"
)

var (
	_ = errors.New
	_ = fmt.Sprint
)

type Backend func(string) (string, error)

func RouteMigration(tenant, key string, enabled map[string]bool, legacy, modern Backend) (string, error) {
	if tenant == "" {
		return "", errors.New("tenant required")
	}
	if enabled[tenant] {
		return modern(key)
	}
	return legacy(key)
}

func main() {
	v, err := RouteMigration("pilot", "device", map[string]bool{"pilot": true}, func(string) (string, error) { return "old", nil }, func(string) (string, error) { return "new", nil })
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
	"errors"
	"fmt"
)

var (
	_ = errors.New
	_ = fmt.Sprint
)

func TestContracts(t *testing.T) {
	oldCalls, newCalls := 0, 0
	boom := errors.New("modern down")
	old := func(string) (string, error) { oldCalls++; return "old", nil }
	new := func(string) (string, error) { newCalls++; return "", boom }
	if v, err := RouteMigration("other", "x", map[string]bool{"pilot": true}, old, new); err != nil || v != "old" {
		t.Fatal(v, err)
	}
	if _, err := RouteMigration("pilot", "x", map[string]bool{"pilot": true}, old, new); !errors.Is(err, boom) {
		t.Fatal(err)
	}
	if oldCalls != 1 || newCalls != 1 {
		t.Fatal("implicit fallback", oldCalls, newCalls)
	}
	if _, err := RouteMigration("", "x", nil, old, new); err == nil {
		t.Fatal("empty tenant accepted")
	}
}
```


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
