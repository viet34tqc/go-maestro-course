# Session 070 — Lời giải: Self-registration, descriptors và contracts

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Hàm cần viết: `func DescriptorOrder(root string, all map[string]Descriptor) ([]string, error)`.

Bạn có thể đối chiếu với [code đầy đủ và tests](LOI-GIAI.md); các kiểu và hàm phụ nằm cùng file để bạn xem chúng phối hợp ra sao. Đoạn hàm dưới cần đặt trong package của ví dụ, vì vậy không chạy độc lập như chương trình nhỏ ở phần lý thuyết:

```go
func DescriptorOrder(root string, all map[string]Descriptor) ([]string, error) {
	state := map[string]int{}
	out := []string{}
	var visit func(string) error
	visit = func(name string) error {
		if state[name] == 1 {
			return errors.New("dependency cycle")
		}
		if state[name] == 2 {
			return nil
		}
		d, ok := all[name]
		if !ok {
			return fmt.Errorf("missing descriptor %s", name)
		}
		state[name] = 1
		deps := append([]string(nil), d.Imports...)
		sort.Strings(deps)
		for _, dep := range deps {
			if err := visit(dep); err != nil {
				return err
			}
		}
		state[name] = 2
		out = append(out, name)
		return nil
	}
	if err := visit(root); err != nil {
		return nil, err
	}
	return out, nil
}
```

DescriptorOrder dùng visit để đi tới các file được import trước khi thêm file đang xét vào kết quả. Trạng thái đang đọc cho biết một nhánh còn chưa hoàn tất, nên gặp lại trạng thái này là vòng lặp; trạng thái hoàn tất lại cho phép bỏ qua file đã thêm. Nếu map không có file cần dùng, hàm trả lỗi thay vì tạo danh sách thiếu dependency. Việc sắp xếp imports trước khi duyệt giữ thứ tự ổn định cho cùng input.


## Đáp án bài tập 2

**Tình huống:** Backend đã bỏ service cũ nhưng persisted registry còn entry. Tại sao không xóa mọi entry có cùng proto service khi startup?

Không thể suy từ cùng tên proto service rằng mọi entry đều do backend hiện tại tạo ra. Một route có thể do operator cấu hình để phục vụ mục đích khác, nên xóa toàn bộ sẽ làm mất cấu hình vẫn cần dùng. Bước dọn chỉ được retire những entry cũ mà runtime được giao quản lý, đồng thời giữ các entry do cấu hình hoặc builtin tạo.

Sau khi xác định đúng entry cần bỏ, kiểm tra đủ imports, tên trùng và cách client cũ dùng service trước khi phát hành snapshot mới. Test graph trong lab phát hiện file thiếu hoặc vòng lặp, nhưng chưa chứng minh descriptor protobuf thật giải được message và HTTP binding. Cần kiểm tra descriptor và route thực tế nếu thay đổi ảnh hưởng transcoder.


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session070

go 1.25.0
```

### `main.go`

```go
// Educational standard-library model; see lesson for integration limits.
package main

import (
	"errors"
	"fmt"
	"sort"
)

var (
	_ = errors.New
	_ = fmt.Sprint
	_ = sort.Strings
)

type Descriptor struct {
	Name    string
	Imports []string
}

// DescriptorOrder models dependency closure, not protobuf parsing.
func DescriptorOrder(root string, all map[string]Descriptor) ([]string, error) {
	state := map[string]int{}
	out := []string{}
	var visit func(string) error
	visit = func(name string) error {
		if state[name] == 1 {
			return errors.New("dependency cycle")
		}
		if state[name] == 2 {
			return nil
		}
		d, ok := all[name]
		if !ok {
			return fmt.Errorf("missing descriptor %s", name)
		}
		state[name] = 1
		deps := append([]string(nil), d.Imports...)
		sort.Strings(deps)
		for _, dep := range deps {
			if err := visit(dep); err != nil {
				return err
			}
		}
		state[name] = 2
		out = append(out, name)
		return nil
	}
	if err := visit(root); err != nil {
		return nil, err
	}
	return out, nil
}

func main() {
	v, err := DescriptorOrder("api", map[string]Descriptor{"api": {Imports: []string{"base"}}, "base": {}})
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
	"sort"
)

var (
	_ = errors.New
	_ = fmt.Sprint
	_ = sort.Strings
)

func TestContracts(t *testing.T) {
	all := map[string]Descriptor{"api": {Imports: []string{"z", "base", "base"}}, "base": {}, "z": {Imports: []string{"base"}}}
	got, err := DescriptorOrder("api", all)
	if err != nil || fmt.Sprint(got) != "[base z api]" {
		t.Fatalf("%v %v", got, err)
	}
	if _, err = DescriptorOrder("missing", all); err == nil {
		t.Fatal("missing dependency accepted")
	}
	all["base"] = Descriptor{Imports: []string{"api"}}
	if _, err = DescriptorOrder("api", all); err == nil {
		t.Fatal("cycle accepted")
	}
}
```


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
