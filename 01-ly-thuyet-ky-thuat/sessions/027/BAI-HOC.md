# Session 027 — Package boundaries và import direction

**Nhóm:** Backend thường dùng. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Qua bài này, bạn sẽ viết được `Label` và giải thích vì sao các bước xử lý được đặt theo thứ tự đó. Bạn cũng sẽ dùng ví dụ và test để phân biệt kết quả đúng với những lỗi thường gặp khi áp dụng kỹ thuật này.

## 2. Fundamental concepts

Khi một chương trình còn nhỏ, đặt mọi thứ trong package main giúp viết nhanh. Nhưng nếu phần xử lý dữ liệu bắt đầu dùng cả kiểu HTTP, sau này đổi cách nhận request cũng có thể buộc ta sửa quy tắc dữ liệu. Chia package theo trách nhiệm giúp giảm mối liên hệ đó: handler lo giao tiếp, còn domain giữ các quy tắc của bài toán.

Package là nhóm tệp Go được biên dịch cùng nhau; module là tập package có chung go.mod. Trong ví dụ đầu, hàm label chỉ nhận một chuỗi và trả một chuỗi. Cách viết này giúp quan sát bước xử lý tên mà không cần dựng HTTP server.

## 3. Mental model

Package là ranh giới trách nhiệm và phụ thuộc. Vẽ mũi tên import để thấy phần nào biết phần nào; khi có vòng import, hãy xem lại nơi đặt quyết định thay vì chỉ chuyển code vào util.

## 4. Worked examples

```go
package main

import (
	"fmt"
	"strings"
)

func label(raw string) string {
	return "device:" + strings.TrimSpace(raw)
}
func main() {
	fmt.Println(label(" edge-1 "))
}

// Output:
// device:edge-1
```

Hàm `label` dùng `strings.TrimSpace(raw)` để bỏ khoảng trắng ở đầu và cuối tên. Sau đó nó ghép tiền tố `device:` vào chuỗi đã làm sạch. Khi main truyền `" edge-1 "`, khoảng trắng ngoài bị bỏ đi nên kết quả là `device:edge-1`.

Ví dụ này mới minh họa cách biến đổi chuỗi; nó chưa kiểm tra tên có rỗng sau khi trim hay không. Trong bài tập, bước kiểm tra đó thuộc hàm tạo `domain.NewName`. Nhờ dùng hàm tạo, Label không phải tự chép lại quy tắc tên hợp lệ ở nhiều nơi.

Ví dụ thứ hai: Nếu handler import domain, domain không thể import ngược handler để lấy mã HTTP, vì Go sẽ phát hiện import cycle. Hãy để domain trả lỗi dữ liệu còn handler chọn mã phản hồi. Thư mục internal thêm giới hạn import theo cây thư mục, nhưng không phải cơ chế kiểm tra quyền người dùng lúc chạy.

## 5. Why & Trade-offs

Chia package hữu ích khi phần quy tắc dữ liệu cần được dùng từ nhiều kiểu handler. Tuy vậy, không cần tách mỗi struct thành một package riêng; nên tách theo trách nhiệm để hướng import dễ hiểu. Hàm tạo NewName giúp tập trung kiểm tra, nhưng kiểu chuỗi có tên vẫn có thể bị ép kiểu trực tiếp, nên nó không tạo ra sự đóng kín tuyệt đối.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu Go về chủ đề này](https://go.dev/doc/code)
- [Các lệnh go](https://pkg.go.dev/cmd/go)

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

#### Bài tập 1 — Viết mã

Viết function theo tên, parameters và return types đã cho:

```go
func Label(raw string) (string, error)
```

Hãy giữ các hành vi sau khi triển khai:

- Khi nhận raw, hãy bỏ khoảng trắng đầu và cuối trước khi tạo tên trong domain. Nếu tên còn rỗng, Label phải trả chuỗi rỗng cùng lỗi.
- Với tên hợp lệ, trả chuỗi theo dạng device:NAME. Phần kiểm tra tên phải đi qua hàm tạo của domain, không tự bỏ qua hàm này.
- Import phải tuân theo hướng phụ thuộc và quy tắc internal của Go. Bài này chỉ xử lý dữ liệu trong bộ nhớ, không cần gọi mạng.


#### Bài tập 2 — Giải thích

Vì sao domain không import handler để trả HTTP 400? Nếu hai package import nhau, nên chuyển interface đi đâu?

Hãy giải thích bằng một tình huống cụ thể: dữ liệu hoặc công việc nào bị ảnh hưởng, rồi bạn sẽ kiểm tra điều gì để phát hiện vấn đề. So sánh với [đáp án](../027/BAI-HOC.md#solutions) sau khi tự trả lời.

#### Dự đoán output

Hãy quay lại chương trình độc lập trong mục Worked examples của bài học và tự viết ra các dòng kết quả trước khi chạy. Với mỗi dòng, chỉ rõ giá trị nào đã đi qua phép xử lý nào; sau đó mới chạy chương trình để đối chiếu.

#### Tìm và sửa lỗi

Đoạn sau cố ý có lỗi và chỉ là phần trích để bạn phân tích. Hãy tìm tình huống làm nó trả sai kết quả hoặc dùng tài nguyên sai, rồi đề xuất sửa ở đâu. Cuối cùng, nêu một test đủ cụ thể để lỗi đó không quay lại.

```go
name := "   "
return "device:" + name, nil
```

### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

```go
// Starter: implement the target function; supporting code is provided.
package main

import (
	"fmt"
)

func Label(raw string) (string, error) { panic("exercise not implemented") }
func main()                            { v, err := Label(" edge-1 "); fmt.Println(v, err) }
```

#### `internal/domain/name.go`

```go
// Package domain owns name invariants, without transport imports.
package domain

import "errors"

type Name string

func NewName(raw string) (Name, error) {
	if raw == "" {
		return "", errors.New("empty name")
	}
	return Name(raw), nil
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

Hàm cần giữ nguyên tên, tham số và kiểu trả về sau:

```go
func Label(raw string) (string,error)
```

Trong Label, trước hết bỏ khoảng trắng ngoài bằng strings.TrimSpace rồi chuyển kết quả cho domain.NewName. Nếu hàm tạo báo lỗi, trả chuỗi rỗng cùng lỗi đó để bên gọi không dùng nhầm một nhãn chưa hợp lệ. Nếu tên được chấp nhận, đổi giá trị Name về string rồi ghép với tiền tố device:.

```sh
GOWORK=off GOTOOLCHAIN=local go test -tags exercise ./exercises/b01
```

### Đáp án bài tập 2

Domain nên trả lỗi mô tả dữ liệu không hợp lệ; handler mới quyết định đổi lỗi ấy thành HTTP 400 hoặc mã gRPC tương ứng. Nếu domain import handler trong khi handler đã import domain, Go sẽ báo import cycle và không biên dịch được.

Để tháo vòng phụ thuộc, xác định package nào thực sự cần hành vi rồi đặt interface ở đó. Khi có nhóm kiểu ổn định được nhiều bên dùng, có thể tách chúng thành package nhỏ. Đừng chuyển toàn bộ mã vào một package util chỉ để làm compiler hết báo lỗi: lúc đó trách nhiệm vẫn còn trộn lẫn.

### Đáp án dự đoán output

Chương trình in các dòng sau:

```text
device:edge-1
```

label bỏ khoảng trắng ngoài edge-1 rồi ghép tiền tố, nên không còn dấu cách trước hoặc sau tên trong kết quả.

### Đáp án tìm và sửa lỗi

Đoạn sai ghép nhãn ngay từ name chưa được làm sạch, nên tên chỉ có khoảng trắng vẫn được coi là hợp lệ. Hãy trim rồi gọi hàm tạo của domain trước khi ghép tiền tố. Test đầu vào chỉ gồm dấu cách cần nhận chuỗi rỗng và lỗi.

Bạn có thể đối chiếu [bài học](../027/BAI-HOC.md) và [code đầy đủ và tests](BAI-HOC.md#solutions) để chọn trường hợp kiểm tra tương ứng.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/project/labs/b01

go 1.25.0
```

#### `internal/domain/name.go`

```go
// Package domain owns name invariants, without transport imports.
package domain

import "errors"

type Name string

func NewName(raw string) (Name, error) {
	if raw == "" {
		return "", errors.New("empty name")
	}
	return Name(raw), nil
}
```

#### `main.go`

```go
package main

import (
	"example.com/study/project/labs/b01/internal/domain"
	"fmt"
	"strings"
)

func Label(raw string) (string, error) {
	name, err := domain.NewName(strings.TrimSpace(raw))
	if err != nil {
		return "", err
	}
	return "device:" + string(name), nil
}
func main() { v, err := Label(" edge-1 "); fmt.Println(v, err) }
```


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `internal/domain/name_test.go`

```go
package domain

import "testing"

func TestNewName(t *testing.T) {
	if _, err := NewName(""); err == nil {
		t.Fatal("empty accepted")
	}
	if n, err := NewName("edge"); err != nil || n != "edge" {
		t.Fatalf("%q %v", n, err)
	}
}
```

#### `main_test.go`

```go
package main

import "testing"

func TestLabel(t *testing.T) {
	for _, tc := range []struct {
		in, want string
		bad      bool
	}{{" edge-1 ", "device:edge-1", false}, {"", "", true}, {"  ", "", true}} {
		got, err := Label(tc.in)
		if (err != nil) != tc.bad || got != tc.want {
			t.Fatalf("%q: got %q, %v", tc.in, got, err)
		}
	}
}
```


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
