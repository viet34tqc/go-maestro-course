# Session 060 — Lời giải: Shared resource loader và projection

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Hàm cần viết: `func LoadViews(tenant, device string, fetch Fetch) (Summary, int, error)`.

Bạn có thể đối chiếu với [code đầy đủ và tests](LOI-GIAI.md); các kiểu và hàm phụ nằm cùng file để bạn xem chúng phối hợp ra sao. Đoạn hàm dưới cần đặt trong package của ví dụ, vì vậy không chạy độc lập như chương trình nhỏ ở phần lý thuyết:

```go
func LoadViews(tenant, device string, fetch Fetch) (Summary, int, error) {
	if tenant == "" || device == "" {
		return Summary{}, 0, errors.New("scope required")
	}
	raw, err := fetch(tenant, device)
	if err != nil {
		return Summary{}, 0, err
	}
	return Summary{Name: raw.Name, Tags: append([]string(nil), raw.Tags...)}, raw.Rate, nil
}
```

LoadViews kiểm tra tenant và device trước để không gọi upstream khi chưa xác định đủ phạm vi dữ liệu. Hàm dùng một lần fetch rồi tạo cả Summary lẫn rate từ bản nhận về, vì vậy hai kết quả nhìn cùng thời điểm. Tags được copy trước khi trả Summary để caller đổi kết quả không sửa ngược dữ liệu raw. Nếu fetch lỗi, lỗi đó được giữ để phía gọi không nhầm thành một summary rỗng thành công.


## Đáp án bài tập 2

**Tình huống:** Hai projections dùng cùng pointer vào raw map rồi một projection normalize tên bằng cách sửa map. Vì sao unit test từng projection có thể xanh nhưng cache bị lỗi?

Test từng projection thường tạo input riêng cho mỗi lần chạy, nên không thấy việc hai projection dùng chung một map trong request thật. Khi projection đầu sửa map để normalize tên, projection sau hoặc cache cũng nhìn thấy tên đã bị đổi. Vì thế cả hai unit test riêng có thể xanh trong khi thứ tự gọi thật lại làm kết quả thay đổi.

Hãy test input còn nguyên sau projection và chạy hai projection theo cả hai thứ tự trên cùng bản dữ liệu. Nếu consumer được phép sửa, copy map hoặc slice tại nơi trao dữ liệu; nếu dùng chung để chỉ đọc, phải giữ quy tắc đó trong toàn bộ đường gọi. Loader chung không có nghĩa dữ liệu cùng ID được chia sẻ giữa tenant hoặc người dùng có quyền khác nhau.


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session060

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

type Snapshot struct {
	Name string
	Tags []string
	Rate int
}
type Summary struct {
	Name string
	Tags []string
}
type Fetch func(tenant, device string) (Snapshot, error)

func LoadViews(tenant, device string, fetch Fetch) (Summary, int, error) {
	if tenant == "" || device == "" {
		return Summary{}, 0, errors.New("scope required")
	}
	raw, err := fetch(tenant, device)
	if err != nil {
		return Summary{}, 0, err
	}
	return Summary{Name: raw.Name, Tags: append([]string(nil), raw.Tags...)}, raw.Rate, nil
}

func main() {
	s, n, err := LoadViews("t", "d", func(string, string) (Snapshot, error) { return Snapshot{"router", []string{"online"}, 100}, nil })
	fmt.Println(s, n, err)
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
	raw := Snapshot{"r", []string{"original"}, 7}
	calls := 0
	fetch := func(tenant, device string) (Snapshot, error) {
		calls++
		if tenant != "t" || device != "d" {
			t.Fatal("scope lost")
		}
		return raw, nil
	}
	s, n, err := LoadViews("t", "d", fetch)
	if err != nil || s.Name != "r" || n != 7 || calls != 1 {
		t.Fatal(s, n, err, calls)
	}
	s.Tags[0] = "changed"
	if raw.Tags[0] != "original" {
		t.Fatal("projection aliases raw snapshot")
	}
	if _, _, err = LoadViews("", "d", fetch); err == nil || calls != 1 {
		t.Fatal("invalid scope fetched")
	}
	boom := errors.New("upstream")
	if _, _, err = LoadViews("t", "d", func(string, string) (Snapshot, error) { return Snapshot{}, boom }); !errors.Is(err, boom) {
		t.Fatal(err)
	}
}
```


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
