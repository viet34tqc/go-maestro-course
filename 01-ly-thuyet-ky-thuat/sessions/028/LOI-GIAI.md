# Session 028 — Lời giải: Dependency injection và composition root

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Hàm cần giữ nguyên tên, tham số và kiểu trả về sau:

```go
func Build(lookup Lookup)(http.Handler,error)
```

Build nên kiểm tra lookup khác nil ngay từ lúc tạo handler. Sau đó trả một http.HandlerFunc đọc id từ query của request và gọi lookup đúng một lần. Nếu lookup thành công, ghi nguyên chuỗi nhận được ra body; lần ghi đầu tiên sẽ dùng status 200.

Nếu lookup trả lỗi, dùng http.Error với thông báo công khai lookup failed và status 502, rồi return để không ghi tiếp. Đừng gửi err.Error() cho client, vì lỗi bên trong có thể chứa địa chỉ hoặc thông tin riêng tư. http.Error tự thêm dấu xuống dòng, nên test body cần tính cả ký tự đó.

```sh
GOWORK=off GOTOOLCHAIN=local go test -tags exercise ./exercises/b02
```

## Đáp án bài tập 2

Nếu Build tự mở client, test khó kiểm soát nó sẽ gọi đâu và có thể vô tình truy cập mạng. Khi client được tạo bên ngoài, test truyền hàm giả còn chương trình thật truyền client thật; cả hai dùng cùng handler.

Nơi lắp ghép cũng biết tài nguyên nào đã được tạo. Nếu tạo thành phần sau thất bại, nơi đó có thể đóng các client đã mở trước đó. Cần thống nhất quyền sở hữu này; việc handler nhận một client không tự có nghĩa handler được quyền đóng nó.

## Đáp án dự đoán output

Chương trình in các dòng sau:

```text
device:a1
```

build giữ hàm lookup được truyền vào; khi gọi với a1, hàm giả trả đúng device:a1.

## Đáp án tìm và sửa lỗi

Dòng http.Error đang gửi err.Error() ra client, có thể làm lộ thông tin nội bộ. Sau đó thiếu return nên handler còn ghi thêm value. Sửa bằng thông báo lookup failed cố định rồi return; test cần so sánh toàn bộ body và bảo đảm không chứa lỗi riêng tư.

Bạn có thể đối chiếu [bài học](../028/BAI-HOC.md) và [code đầy đủ và tests](LOI-GIAI.md) để chọn trường hợp kiểm tra tương ứng.


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session028

go 1.25.0
```

### `main.go`

```go
package main

import (
	"errors"
	"fmt"
	"net/http"
)

type Lookup func(string) (string, error)

func Build(lookup Lookup) (http.Handler, error) {
	if lookup == nil {
		return nil, errors.New("missing lookup")
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		value, err := lookup(r.URL.Query().Get("id"))
		if err != nil {
			http.Error(w, "lookup failed", http.StatusBadGateway)
			return
		}
		fmt.Fprint(w, value)
	}), nil
}
func main() {
	h, err := Build(func(id string) (string, error) { return "device:" + id, nil })
	fmt.Printf("handler=%t error=%v\n", h != nil, err)
}
```


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `main_test.go`

```go
package main

import (
	"errors"
	"net/http/httptest"
	"testing"
)

func TestBuild(t *testing.T) {
	if _, err := Build(nil); err == nil {
		t.Fatal("nil dependency accepted")
	}
	calls := 0
	h, err := Build(func(id string) (string, error) {
		calls++
		if id == "bad" {
			return "", errors.New("private token")
		}
		return "device:" + id, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		id, body string
		status   int
	}{{"x", "device:x", 200}, {"bad", "lookup failed\n", 502}} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/?id="+tc.id, nil))
		if w.Code != tc.status || w.Body.String() != tc.body {
			t.Fatalf("got %d %q", w.Code, w.Body.String())
		}
	}
	if calls != 2 {
		t.Fatalf("calls %d", calls)
	}
}
```


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
