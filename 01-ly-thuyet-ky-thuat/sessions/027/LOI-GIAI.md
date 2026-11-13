# Session 027 — Lời giải: Package boundaries và import direction

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Hàm cần giữ nguyên tên, tham số và kiểu trả về sau:

```go
func Label(raw string) (string,error)
```

Trong Label, trước hết bỏ khoảng trắng ngoài bằng strings.TrimSpace rồi chuyển kết quả cho domain.NewName. Nếu hàm tạo báo lỗi, trả chuỗi rỗng cùng lỗi đó để bên gọi không dùng nhầm một nhãn chưa hợp lệ. Nếu tên được chấp nhận, đổi giá trị Name về string rồi ghép với tiền tố device:.

```sh
GOWORK=off GOTOOLCHAIN=local go test -tags exercise ./exercises/b01
```

## Đáp án bài tập 2

Domain nên trả lỗi mô tả dữ liệu không hợp lệ; handler mới quyết định đổi lỗi ấy thành HTTP 400 hoặc mã gRPC tương ứng. Nếu domain import handler trong khi handler đã import domain, Go sẽ báo import cycle và không biên dịch được.

Để tháo vòng phụ thuộc, xác định package nào thực sự cần hành vi rồi đặt interface ở đó. Khi có nhóm kiểu ổn định được nhiều bên dùng, có thể tách chúng thành package nhỏ. Đừng chuyển toàn bộ mã vào một package util chỉ để làm compiler hết báo lỗi: lúc đó trách nhiệm vẫn còn trộn lẫn.

## Đáp án dự đoán output

Chương trình in các dòng sau:

```text
device:edge-1
```

label bỏ khoảng trắng ngoài edge-1 rồi ghép tiền tố, nên không còn dấu cách trước hoặc sau tên trong kết quả.

## Đáp án tìm và sửa lỗi

Đoạn sai ghép nhãn ngay từ name chưa được làm sạch, nên tên chỉ có khoảng trắng vẫn được coi là hợp lệ. Hãy trim rồi gọi hàm tạo của domain trước khi ghép tiền tố. Test đầu vào chỉ gồm dấu cách cần nhận chuỗi rỗng và lỗi.

Bạn có thể đối chiếu [bài học](../027/BAI-HOC.md) và [code đầy đủ và tests](LOI-GIAI.md) để chọn trường hợp kiểm tra tương ứng.


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/project/labs/b01

go 1.25.0
```

### `internal/domain/name.go`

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

### `main.go`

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


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `internal/domain/name_test.go`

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

### `main_test.go`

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


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
