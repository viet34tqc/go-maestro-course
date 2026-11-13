# Session 041 — Modules, workspaces và code generation

**Nhóm:** Backend thường dùng. Bạn nên đọc trước [Session 027](../027/BAI-HOC.md); [Session 040](../040/BAI-HOC.md). Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Qua bài này, bạn sẽ viết được `BuildPlan` và giải thích vì sao các bước xử lý được đặt theo thứ tự đó. Bạn cũng sẽ dùng ví dụ và test để phân biệt kết quả đúng với những lỗi thường gặp khi áp dụng kỹ thuật này.

## 2. Fundamental concepts

Một repo có thể chứa nhiều module được nối bằng workspace. Điều đó tiện khi sửa đồng thời nhiều phần, nhưng cũng có thể khiến máy cá nhân build được nhờ mã cục bộ chưa có trong môi trường CI. Trước khi chia sẻ một module, cần kiểm tra nó hoạt động với những phụ thuộc mà chính go.mod khai báo.

Toolchain là bộ công cụ Go dùng để build; workspace chọn các module cục bộ cùng tham gia. Ví dụ đầu minh họa quy tắc đơn giản của BuildPlan: bài chỉ chấp nhận không chỉ định workspace hoặc chủ động tắt nó bằng off.

## 3. Mental model

Module xác định đơn vị dependency và version; workspace nối nhiều modules khi phát triển. Generated code là đầu ra của một quy trình, nên cần biết source đầu vào, tool và lệnh tạo lại.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

func normalizeWorkspace(value string) (string, bool) {
	if value != "" && value != "off" {
		return "", false
	}
	return "off", true
}
func main() {
	fmt.Println(normalizeWorkspace(""))
	fmt.Println(normalizeWorkspace("/tmp/go.work"))
}

// Output:
// off true
//  false
```

normalizeWorkspace trả off cùng true khi đầu vào rỗng, vì bài muốn chuẩn hóa cách kiểm tra thành một chế độ duy nhất. Nếu nhận đường dẫn /tmp/go.work, hàm trả chuỗi rỗng cùng false để báo cấu hình không phù hợp. Dòng in thứ hai vì vậy có khoảng trắng trước false: giá trị chuỗi đầu tiên đang rỗng.

Đây chỉ là một policy của bài học, không có nghĩa Go cấm dùng workspace. Khi phát triển nhiều module, workspace vẫn hữu ích; vấn đề là cần có thêm lần kiểm tra độc lập để không vô tình phụ thuộc thư mục chỉ tồn tại trên máy tác giả.

Ví dụ thứ hai: Một replace trỏ tới ../shared có thể dùng được trên máy tác giả nhưng không tồn tại trong Docker build hoặc CI. Module nên phụ thuộc phiên bản được phát hành hoặc đường dẫn được cung cấp có chủ ý trong build context. go.sum chỉ lưu checksum, không đóng băng toàn bộ đồ thị phiên bản như một lockfile đầy đủ.

## 5. Why & Trade-offs

Workspace có ích khi sửa nhiều module cùng lúc, nhưng nên có thêm bước kiểm tra từng module với GOWORK=off. GOTOOLCHAIN=local dùng bộ Go đã cài thay vì tự tải bộ khác, nên phiên bản cài sẵn phải đáp ứng module. go mod verify kiểm tra nội dung cache; nó không build code và không thay vet hoặc test.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu chính thức 1](https://go.dev/ref/mod)
- [Tài liệu chính thức 2](https://go.dev/doc/toolchain)
- [Tài liệu chính thức 3](https://pkg.go.dev/cmd/go)

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

#### Bài tập 1 — Viết mã

Viết function theo tên, parameters và return types đã cho:

```go
func BuildPlan(goWork, localReplace string) (Plan, error)
```

Hãy giữ các hành vi sau khi triển khai:

- BuildPlan chỉ nhận goWork rỗng hoặc off rồi chuẩn hóa về off. Đường dẫn workspace cụ thể và localReplace khác rỗng đều phải trả lỗi.
- Plan hợp lệ phải có ba command verify, vet, test đúng thứ tự và đúng nội dung mà test yêu cầu.
- Hàm chỉ tạo dữ liệu kế hoạch, không phân tích go.mod, chạy shell hoặc sửa file.


#### Bài tập 2 — Giải thích

Máy cá nhân build được nhờ go.work dùng ../shared, nhưng CI chạy GOWORK=off lại lỗi import: vì sao? go.sum có cố định toàn bộ phiên bản đã chọn không?

Hãy giải thích bằng một tình huống cụ thể: dữ liệu hoặc công việc nào bị ảnh hưởng, rồi bạn sẽ kiểm tra điều gì để phát hiện vấn đề. So sánh với [đáp án](../041/BAI-HOC.md#solutions) sau khi tự trả lời.

#### Dự đoán output

Trước khi chạy đoạn dưới trong package của ví dụ, hãy viết ra từng dòng mà bạn nghĩ chương trình sẽ in. Giải thích kết quả dựa vào giá trị và thứ tự gọi hàm, thay vì đoán theo tốc độ chạy.

```go
p, err := BuildPlan("/tmp/dev.work", "")
fmt.Println(p.Work == "", len(p.Commands), err != nil)
```

#### Tìm và sửa lỗi

Đoạn sau cố ý có lỗi và chỉ là phần trích để bạn phân tích. Hãy tìm tình huống làm nó trả sai kết quả hoặc dùng tài nguyên sai, rồi đề xuất sửa ở đâu. Cuối cùng, nêu một test đủ cụ thể để lỗi đó không quay lại.

```sh
# Local shell
GOWORK=/tmp/dev.work go test ./...
# CI shell, cùng module checkout
GOWORK=off go test ./...
```

### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

```go
package main

import (
	"errors"
	"fmt"
	"strings"
)

type Plan struct {
	Work     string
	Commands []string
}

func BuildPlan(goWork, localReplace string) (Plan, error) {
	panic("exercise not implemented")
}

func main() { p, err := BuildPlan("off", ""); fmt.Println(p.Work, len(p.Commands), err) }

// References keep the intentional starter compiling before implementation.
var (
	_ = errors.New
	_ = fmt.Sprint
	_ = strings.TrimSpace
)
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

Hàm cần giữ nguyên tên, tham số và kiểu trả về sau:

```go
func BuildPlan(goWork, localReplace string) (Plan, error)
```

BuildPlan kiểm tra goWork trước: chỉ nhận chuỗi rỗng hoặc off, còn đường dẫn cụ thể thì trả lỗi. Tiếp đó từ chối localReplace khác rỗng, vì bài muốn kế hoạch không dựa vào đường dẫn module cục bộ. Các kiểm tra này chỉ xét đầu vào được truyền tới hàm, không phân tích nội dung go.mod.

Khi hợp lệ, trả Plan với Work bằng off và Commands gồm đúng go mod verify, go vet ./... rồi go test ./.... Hàm không chạy lệnh, không sửa file và không tự tải dependency. Việc tách tạo kế hoạch khỏi thực thi giúp test kiểm tra được thứ tự cùng nội dung lệnh mà không khởi chạy shell.

```sh
GOWORK=off GOTOOLCHAIN=local go test -tags exercise ./exercises/b19
```

### Đáp án bài tập 2

go.work có thể cung cấp ../shared dưới dạng module cục bộ, nên import thành công trên máy bạn dù go.mod chưa đủ cho build độc lập. Khi CI đặt GOWORK=off, module cục bộ ấy không còn tham gia và lỗi import mới xuất hiện. Cần phát hành dependency hoặc cung cấp nó đúng cách trong build context, không dựa vào thư mục cá nhân.

go.mod tham gia chọn phiên bản dependency; go.sum lưu checksum để xác minh nội dung đã tải. Nó không phải lockfile cố định toàn bộ đồ thị đã chọn. Hãy kiểm tra module từ đúng thư mục gốc với workspace tắt để tìm nguyên nhân khác biệt.

### Đáp án dự đoán output

Kết quả của đoạn trong bài tập là `true 0 true`.

Đường dẫn workspace không được policy này chấp nhận. Hàm trả Plan rỗng, nên Work rỗng, Commands có độ dài 0 và err khác nil.

### Đáp án tìm và sửa lỗi

Hai lệnh đang chạy trong hai chế độ workspace khác nhau, nên chúng có thể dùng dependency khác nhau dù cùng checkout. Kiểm tra lại go.mod của module khi GOWORK=off và cung cấp dependency đúng phiên bản hoặc đúng build context. Không sửa bằng cách commit một đường dẫn tuyệt đối chỉ tồn tại trên máy cá nhân.

Bạn có thể đối chiếu [bài học](../041/BAI-HOC.md) và [code đầy đủ và tests](BAI-HOC.md#solutions) để chọn trường hợp kiểm tra tương ứng.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session041

go 1.25.0
```

#### `main.go`

```go
package main

import (
	"errors"
	"fmt"
	"strings"
)

type Plan struct {
	Work     string
	Commands []string
}

func BuildPlan(goWork, localReplace string) (Plan, error) {
	if goWork != "" && goWork != "off" {
		return Plan{}, errors.New("isolated verification requires GOWORK=off")
	}
	if strings.ContainsAny(localReplace, "\n\r") {
		return Plan{}, errors.New("invalid replace")
	}
	if localReplace != "" {
		return Plan{}, errors.New("local replace is not reproducible in isolated CI")
	}
	return Plan{Work: "off", Commands: []string{"go mod verify", "go vet ./...", "go test ./..."}}, nil
}

func main() { p, err := BuildPlan("off", ""); fmt.Println(p.Work, len(p.Commands), err) }
```


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `main_test.go`

```go
package main

import (
	"reflect"
	"testing"
)

func TestBuildPlan(t *testing.T) {
	for _, work := range []string{"", "off"} {
		p, err := BuildPlan(work, "")
		if err != nil || p.Work != "off" || !reflect.DeepEqual(p.Commands, []string{"go mod verify", "go vet ./...", "go test ./..."}) {
			t.Fatal(p, err)
		}
	}
	for _, tc := range [][2]string{{"/tmp/go.work", ""}, {"auto", ""}, {"off", "../pkg"}, {"off", "a\nb"}} {
		if _, err := BuildPlan(tc[0], tc[1]); err == nil {
			t.Fatal(tc)
		}
	}
}
```


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
