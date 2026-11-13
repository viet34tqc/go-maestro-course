# Session 060 — Shared resource loader và projection

**Nhóm:** Architecture và nâng cao. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Bạn sẽ dùng một lần fetch để tạo nhiều góc nhìn từ cùng dữ liệu upstream. Khi viết LoadViews, bạn cần giữ dữ liệu dùng chung không bị một projection hoặc caller sửa làm ảnh hưởng phần khác.

## 2. Fundamental concepts

Một trang có thể hiển thị tên thiết bị, tốc độ và các tags từ cùng một response lớn của upstream. Nếu summary và chart tự fetch riêng, chúng vừa tốn hai cuộc gọi vừa có thể nhìn hai thời điểm khác nhau. Shared loader là phần lấy một bản dữ liệu rồi tạo nhiều góc nhìn từ bản đó. Projection là bước chọn hoặc đổi một phần dữ liệu đã có, chẳng hạn chỉ lấy tên và tags để làm summary.

Dùng chung dữ liệu cần đi cùng quy tắc ai được sửa nó. Nếu summary giữ cùng slice tags với bản raw rồi đổi phần tử đầu, chart hoặc cache cũng có thể thấy thay đổi đó. Copy struct không tự copy vùng nhớ mà slice, map hoặc pointer trỏ tới. Lab copy tags trước khi trả để người nhận có thể sửa mà không làm biến đổi bản upstream đã dùng cho các projection khác.

Chương trình sau tách riêng cơ chế vừa giải thích để bạn theo dõi được dữ liệu trước và sau khi xử lý. Đây là chương trình Go độc lập, chỉ dùng standard library:

## 3. Mental model

Một resource có thể được fetch một lần rồi tạo nhiều projections. Phân biệt identity của dữ liệu gốc với hình dạng caller muốn nhận để tránh gọi upstream lặp lại chỉ vì hai màn hình dùng khác fields.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

func main() {
	raw := []string{"online"}
	summary := append([]string(nil), raw...)
	summary[0] = "offline"
	fmt.Println(raw[0], summary[0])
}

// Output:
// online offline
```

Chương trình in raw vẫn là online trong khi summary đã thành offline, vì hai slice có backing array riêng. Nếu bỏ bước copy, cả hai có thể cùng thành offline và một unit test chỉ chạy từng projection với input riêng sẽ không phát hiện. Shared loader chưa phải cache: request sau vẫn có thể fetch lại, còn coalescing chỉ gom những lần fetch đang cùng chạy. Nếu thêm hai cơ chế này, key phải bao gồm tenant và các thông tin quyền khiến kết quả thay đổi.

## 5. Why & Trade-offs

Shared loader có ích khi nhiều phần của cùng response cần nhìn một bản dữ liệu upstream. Lợi ích chỉ được giữ nếu projection không âm thầm sửa bản chung rồi làm phần khác nhận dữ liệu đã đổi. Vì vậy, trước khi trả map hoặc slice, nhóm phát triển cần chọn rõ người nhận chỉ được đọc hay được sửa trên bản copy của mình.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu gốc cho khái niệm của bài](https://go.dev/blog/slices-intro).
- [Go standard library](https://pkg.go.dev/std) cho các hàm dùng trong ví dụ.

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết code:** hoàn thành `func LoadViews(tenant, device string, fetch Fetch) (Summary, int, error)` trong khung code bên dưới. Giữ nguyên tên hàm, tham số, kiểu trả về và tests. LoadViews phải truyền đúng tenant/device và chỉ gọi fetch một lần cho cả hai góc nhìn. Kết quả cần copy tags, giữ lỗi upstream, đồng thời từ chối phạm vi rỗng trước khi gọi fetch.
2. **Giải thích:** Hai projections dùng cùng pointer vào raw map rồi một projection normalize tên bằng cách sửa map. Vì sao unit test từng projection có thể xanh nhưng cache bị lỗi? Cho một ví dụ cụ thể và cách kiểm tra.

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
	panic("exercise not implemented")
}

func main() {
	s, n, err := LoadViews("t", "d", func(string, string) (Snapshot, error) { return Snapshot{"router", []string{"online"}, 100}, nil })
	fmt.Println(s, n, err)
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

Hàm cần viết: `func LoadViews(tenant, device string, fetch Fetch) (Summary, int, error)`.

Bạn có thể đối chiếu với [code đầy đủ và tests](BAI-HOC.md#solutions); các kiểu và hàm phụ nằm cùng file để bạn xem chúng phối hợp ra sao. Đoạn hàm dưới cần đặt trong package của ví dụ, vì vậy không chạy độc lập như chương trình nhỏ ở phần lý thuyết:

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


### Đáp án bài tập 2

**Tình huống:** Hai projections dùng cùng pointer vào raw map rồi một projection normalize tên bằng cách sửa map. Vì sao unit test từng projection có thể xanh nhưng cache bị lỗi?

Test từng projection thường tạo input riêng cho mỗi lần chạy, nên không thấy việc hai projection dùng chung một map trong request thật. Khi projection đầu sửa map để normalize tên, projection sau hoặc cache cũng nhìn thấy tên đã bị đổi. Vì thế cả hai unit test riêng có thể xanh trong khi thứ tự gọi thật lại làm kết quả thay đổi.

Hãy test input còn nguyên sau projection và chạy hai projection theo cả hai thứ tự trên cùng bản dữ liệu. Nếu consumer được phép sửa, copy map hoặc slice tại nơi trao dữ liệu; nếu dùng chung để chỉ đọc, phải giữ quy tắc đó trong toàn bộ đường gọi. Loader chung không có nghĩa dữ liệu cùng ID được chia sẻ giữa tenant hoặc người dùng có quyền khác nhau.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session060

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


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
