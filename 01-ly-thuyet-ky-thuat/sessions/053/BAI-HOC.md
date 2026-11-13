# Session 053 — Functional core, imperative shell và legacy semantics

**Nhóm:** Architecture và nâng cao. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Bạn sẽ tách quyết định PATCH khỏi việc đọc và lưu dữ liệu mà vẫn giữ hành vi endpoint cũ. Qua ApplyLegacy, bạn cần phân biệt kiểm tra một quy tắc thuần với kiểm tra việc ghi đồng thời ở storage.

## 2. Fundamental concepts

Khi refactor một handler cũ, phần khó thường là giữ những quy tắc nhỏ mà client đang dựa vào. Chẳng hạn PATCH thiếu limit có thể nghĩa là giữ nguyên, còn gửi limit=0 mới nghĩa là bỏ giới hạn. Functional core là phần tính quyết định từ input mà không gọi mạng, database hay đồng hồ. Imperative shell là phần thu thập dữ liệu, gọi core rồi thực hiện việc ghi hoặc những tác dụng phụ cần thiết.

Lab tách quy tắc PATCH để có thể kiểm tra trực tiếp: missing giữ current, null xóa về 0, explicit zero cũng cập nhật thành 0 và số âm bị từ chối. Đây là cách hiểu của bài, không phải quy tắc mặc định cho mọi API. Nếu bỏ thông tin field có mặt rồi biến cả missing và zero thành 0, refactor đã đổi hành vi của client. Những test ghi lại hành vi đang có giúp phát hiện thay đổi đó trước khi thay implementation.

Chương trình sau tách riêng cơ chế vừa giải thích để bạn theo dõi được dữ liệu trước và sau khi xử lý. Đây là chương trình Go độc lập, chỉ dùng standard library:

## 3. Mental model

Functional core nhận dữ liệu và tính kết quả; imperative shell thực hiện IO và quản lý lifecycle. Hãy tách quyết định có thể test bằng input/output khỏi thao tác phải tương tác với thế giới bên ngoài.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

func main() {
	current := 10
	apply := func(present, null bool, value int) int {
		if !present {
			return current
		}
		if null {
			return 0
		}
		return value
	}
	fmt.Println(apply(false, false, 0))
	fmt.Println(apply(true, true, 0))
	fmt.Println(apply(true, false, 0))
}

// Output:
// 10
// 0
// 0
```

Chương trình bắt đầu từ current=10 và in 10 cho missing, nhưng in 0 cho cả null lẫn explicit zero. Dù hai trường hợp cuối ra cùng số, thông tin input vẫn cần giữ để core áp dụng đúng quy tắc. Shell có thể bỏ save khi giá trị không đổi và giữ lỗi store để phía trên nhận diện được. Tuy nhiên, đọc current rồi save vẫn có thể ghi đè thay đổi của caller khác; pure function không thay transaction hoặc kiểm tra version tại database.

## 5. Why & Trade-offs

Tách core khỏi I/O giúp refactor những handler có nhiều quyết định nhỏ mà không phải dựng mọi dependency để kiểm tra từng nhánh. Lợi ích này cần đi cùng test ghi lại hành vi cũ, vì code gọn hơn nhưng đổi missing thành zero vẫn làm client bị ảnh hưởng. Những bảo đảm về ghi đồng thời và độ bền dữ liệu vẫn thuộc shell cùng storage, nên cần kiểm tra riêng thay vì suy ra từ test pure function.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu gốc cho khái niệm của bài](https://go.dev/doc/effective_go#errors).
- [Go standard library](https://pkg.go.dev/std) cho các hàm dùng trong ví dụ.

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết code:** hoàn thành `func ApplyLegacy(current int, p Patch) (int, error)` trong khung code bên dưới. Giữ nguyên tên hàm, tham số, kiểu trả về và tests. ApplyLegacy cần giữ current khi thiếu field, nhận null hoặc explicit zero như cập nhật thành 0 và từ chối số âm. Shell không được save khi kết quả không đổi và phải giữ chuỗi lỗi store để caller còn nhận diện nguyên nhân.
2. **Giải thích:** Refactor đổi missing thành zero vì cả hai có zero value trong Go. Vì sao đây không còn là refactor? Shell read-then-save có race nào? Cho một ví dụ cụ thể và cách kiểm tra.

### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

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
	panic("exercise not implemented")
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

Hàm cần viết: `func ApplyLegacy(current int, p Patch) (int, error)`.

Bạn có thể đối chiếu với [code đầy đủ và tests](BAI-HOC.md#solutions); các kiểu và hàm phụ nằm cùng file để bạn xem chúng phối hợp ra sao. Đoạn hàm dưới cần đặt trong package của ví dụ, vì vậy không chạy độc lập như chương trình nhỏ ở phần lý thuyết:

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


### Đáp án bài tập 2

**Tình huống:** Refactor đổi missing thành zero vì cả hai có zero value trong Go. Vì sao đây không còn là refactor? Shell read-then-save có race nào?

Đổi missing thành zero làm request trước đây giữ dữ liệu nay xóa nó, nên đây là đổi hành vi chứ không phải refactor giữ nguyên kết quả. Cần giữ thông tin thuộc tính có mặt và ghi lại các trường hợp cũ bằng test trước khi đổi cấu trúc code. Bằng cách đó, pure core vẫn có thể được viết lại mà không thay điều client đang dựa vào.

Shell read-then-save còn có nguy cơ mất cập nhật: A đọc 10, B ghi 20, rồi A ghi từ dữ liệu cũ mà không biết B vừa thay đổi. Cần transaction hoặc expected version được nơi lưu kiểm tra để chặn lần ghi cũ. Test core chỉ chứng minh quyết định từ input, chưa chứng minh ghi database là nguyên tử hoặc bền vững.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session053

go 1.25.0
```

#### `main.go`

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


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `main_test.go`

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


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
