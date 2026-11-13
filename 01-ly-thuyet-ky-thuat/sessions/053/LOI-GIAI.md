# Session 053 — Lời giải: Functional core, imperative shell và legacy semantics

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Hàm cần viết: `func ApplyLegacy(current int, p Patch) (int, error)`.

Bạn có thể đối chiếu với [code đầy đủ và tests](LOI-GIAI.md); các kiểu và hàm phụ nằm cùng file để bạn xem chúng phối hợp ra sao. Đoạn hàm dưới cần đặt trong package của ví dụ, vì vậy không chạy độc lập như chương trình nhỏ ở phần lý thuyết:

```go
func ApplyLegacy(current int, p Patch) (int, error) {
	if !p.Present {
		return current, nil
	}
	if p.Null {
		return 0, nil
	}
	if p.Value < 0 {
		return current, errors.New("negative value")
	}
	return p.Value, nil
}
```

ApplyLegacy xét Present trước vì thiếu field có nghĩa là giữ current, không phải cập nhật bằng zero value của Go. Nếu client có gửi field, Null đưa giá trị về 0 còn số âm bị trả lỗi; explicit zero được giữ như yêu cầu cập nhật hợp lệ. Shell chỉ save khi kết quả thực sự khác current và giữ lỗi store để caller nhận diện được. Quy tắc thuần này chưa chặn writer khác đổi database giữa read và save, nên storage vẫn cần transaction hoặc version nếu có ghi đồng thời.


## Đáp án bài tập 2

**Tình huống:** Refactor đổi missing thành zero vì cả hai có zero value trong Go. Vì sao đây không còn là refactor? Shell read-then-save có race nào?

Đổi missing thành zero làm request trước đây giữ dữ liệu nay xóa nó, nên đây là đổi hành vi chứ không phải refactor giữ nguyên kết quả. Cần giữ thông tin thuộc tính có mặt và ghi lại các trường hợp cũ bằng test trước khi đổi cấu trúc code. Bằng cách đó, pure core vẫn có thể được viết lại mà không thay điều client đang dựa vào.

Shell read-then-save còn có nguy cơ mất cập nhật: A đọc 10, B ghi 20, rồi A ghi từ dữ liệu cũ mà không biết B vừa thay đổi. Cần transaction hoặc expected version được nơi lưu kiểm tra để chặn lần ghi cũ. Test core chỉ chứng minh quyết định từ input, chưa chứng minh ghi database là nguyên tử hoặc bền vững.


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session053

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

type Patch struct {
	Present, Null bool
	Value         int
}

// ApplyLegacy encodes an explicit migration contract: missing keeps, null clears.
func ApplyLegacy(current int, p Patch) (int, error) {
	if !p.Present {
		return current, nil
	}
	if p.Null {
		return 0, nil
	}
	if p.Value < 0 {
		return current, errors.New("negative value")
	}
	return p.Value, nil
}

type Save func(int) error

func Update(current int, p Patch, save Save) error {
	next, err := ApplyLegacy(current, p)
	if err != nil {
		return err
	}
	if next == current {
		return nil
	}
	return save(next)
}

func main() { n, err := ApplyLegacy(7, Patch{Present: true, Value: 0}); fmt.Println(n, err) }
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
	for _, c := range []struct {
		patch Patch
		want  int
	}{{Patch{}, 7}, {Patch{Present: true, Null: true}, 0}, {Patch{Present: true, Value: 0}, 0}, {Patch{Present: true, Value: 9}, 9}} {
		got, err := ApplyLegacy(7, c.patch)
		if err != nil || got != c.want {
			t.Fatal(c, got, err)
		}
	}
	if n, err := ApplyLegacy(7, Patch{Present: true, Value: -1}); err == nil || n != 7 {
		t.Fatal("invalid mutation", n, err)
	}
	calls := 0
	save := func(int) error { calls++; return nil }
	if err := Update(7, Patch{}, save); err != nil || calls != 0 {
		t.Fatal("no-op caused I/O")
	}
	if err := Update(7, Patch{Present: true, Value: 9}, save); err != nil || calls != 1 {
		t.Fatal("changed value not saved")
	}
	boom := errors.New("store down")
	if err := Update(7, Patch{Present: true, Value: 8}, func(int) error { return boom }); !errors.Is(err, boom) {
		t.Fatal(err)
	}
}
```


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
