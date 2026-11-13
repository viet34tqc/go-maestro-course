# Session 070 — Self-registration, descriptors và contracts

**Nhóm:** Architecture và nâng cao. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Bạn sẽ hiểu vì sao gateway cần cả các descriptor được import, thay vì chỉ một file mô tả service. Qua DescriptorOrder, bạn sẽ tạo thứ tự nạp đầy đủ và nhận ra file thiếu hoặc vòng lặp trước khi cấu hình được sử dụng.

## 2. Fundamental concepts

Khi một backend mới tham gia gateway, nó cần cho gateway biết service tên gì, nằm ở đâu và nhận những message nào. Self-registration là việc backend tự gửi các thông tin đăng ký đó. Descriptor là mô tả cấu trúc protobuf để bên nhận hiểu message, method và những file được import. Ví dụ device.proto dùng một kiểu trong common.proto thì gateway cần cả hai, chứ không chỉ tên method của device.

Lab thu nhỏ công việc này thành một graph phụ thuộc giữa các tên file. Khi đang đọc device mà gặp common, hàm đọc common trước rồi mới thêm device vào kết quả. Mỗi file có trạng thái chưa đọc, đang đọc hoặc đã đọc xong; gặp lại file đang đọc nghĩa là có vòng lặp, còn file đã đọc xong không cần thêm lần nữa. Sắp xếp danh sách import trước khi duyệt giúp cùng dữ liệu đầu vào luôn cho cùng thứ tự kết quả.

Chương trình sau tách riêng cơ chế vừa giải thích để bạn theo dõi được dữ liệu trước và sau khi xử lý. Đây là chương trình Go độc lập, chỉ dùng standard library:

## 3. Mental model

Descriptor là dữ liệu mô tả một service cần được hệ thống biết tới. Registration cần kiểm tra tính hợp lệ và trùng lặp trước khi công bố; mô tả service và khả năng service đang sống là hai thông tin khác nhau.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

func main() {
	deps := map[string][]string{"device": {"common"}}
	seen := map[string]bool{}
	var visit func(string)
	visit = func(name string) {
		if seen[name] {
			return
		}
		seen[name] = true
		for _, dep := range deps[name] {
			visit(dep)
		}
		fmt.Println(name)
	}
	visit("device")
}

// Output:
// common
// device
```

Kết quả common rồi device cho thấy file được dùng xuất hiện trước file dùng nó. Chương trình nhỏ chỉ minh họa graph không có vòng lặp; hàm bài tập phải kiểm tra thêm file thiếu và vòng lặp để không trả một danh sách tưởng như hợp lệ. Với protobuf thật, còn phải đọc descriptor nhị phân và kiểm tra HTTP annotations nếu dùng transcoding. Khi bỏ API cũ, cũng cần biết entry nào do runtime quản lý và entry nào operator tạo, để không xóa nhầm cấu hình vẫn cần dùng.

## 5. Why & Trade-offs

Self-registration có ích khi các backend được triển khai độc lập và cần tự khai báo API với gateway. Nó cũng tạo ra việc phải quản lý entry cũ sau khi backend dừng hoặc bỏ method, nên người thiết kế cần ghi rõ phần nào được phép tạo và xóa từng entry. Nếu client cũ vẫn đang dùng schema trước, thay đổi descriptor phải được kiểm tra tương thích trước khi đưa cấu hình mới vào phục vụ.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu gốc cho khái niệm của bài](https://protobuf.dev/programming-guides/proto3/).
- [Go standard library](https://pkg.go.dev/std) cho các hàm dùng trong ví dụ.

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết code:** hoàn thành `func DescriptorOrder(root string, all map[string]Descriptor) ([]string, error)` trong khung code bên dưới. Giữ nguyên tên hàm, tham số, kiểu trả về và tests. Kết quả cần đặt mỗi dependency trước file dùng nó, chỉ chứa mỗi file một lần và có thứ tự ổn định với cùng input. Nếu thiếu dependency hoặc gặp vòng lặp, DescriptorOrder phải trả lỗi thay vì trả một danh sách đọc dở.
2. **Giải thích:** Backend đã bỏ service cũ nhưng persisted registry còn entry. Tại sao không xóa mọi entry có cùng proto service khi startup? Cho một ví dụ cụ thể và cách kiểm tra.

### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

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
	panic("exercise not implemented")
}

func main() {
	v, err := DescriptorOrder("api", map[string]Descriptor{"api": {Imports: []string{"base"}}, "base": {}})
	fmt.Println(v, err)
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

Hàm cần viết: `func DescriptorOrder(root string, all map[string]Descriptor) ([]string, error)`.

Bạn có thể đối chiếu với [code đầy đủ và tests](BAI-HOC.md#solutions); các kiểu và hàm phụ nằm cùng file để bạn xem chúng phối hợp ra sao. Đoạn hàm dưới cần đặt trong package của ví dụ, vì vậy không chạy độc lập như chương trình nhỏ ở phần lý thuyết:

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


### Đáp án bài tập 2

**Tình huống:** Backend đã bỏ service cũ nhưng persisted registry còn entry. Tại sao không xóa mọi entry có cùng proto service khi startup?

Không thể suy từ cùng tên proto service rằng mọi entry đều do backend hiện tại tạo ra. Một route có thể do operator cấu hình để phục vụ mục đích khác, nên xóa toàn bộ sẽ làm mất cấu hình vẫn cần dùng. Bước dọn chỉ được retire những entry cũ mà runtime được giao quản lý, đồng thời giữ các entry do cấu hình hoặc builtin tạo.

Sau khi xác định đúng entry cần bỏ, kiểm tra đủ imports, tên trùng và cách client cũ dùng service trước khi phát hành snapshot mới. Test graph trong lab phát hiện file thiếu hoặc vòng lặp, nhưng chưa chứng minh descriptor protobuf thật giải được message và HTTP binding. Cần kiểm tra descriptor và route thực tế nếu thay đổi ảnh hưởng transcoder.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session070

go 1.25.0
```

#### `main.go`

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


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `main_test.go`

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


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
