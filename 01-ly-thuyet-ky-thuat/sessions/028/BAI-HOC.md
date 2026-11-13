# Session 028 — Dependency injection và composition root

**Nhóm:** Backend thường dùng. Bạn nên đọc trước [Session 027](../027/BAI-HOC.md). Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Qua bài này, bạn sẽ viết được `Build` và giải thích vì sao các bước xử lý được đặt theo thứ tự đó. Bạn cũng sẽ dùng ví dụ và test để phân biệt kết quả đúng với những lỗi thường gặp khi áp dụng kỹ thuật này.

## 2. Fundamental concepts

Giả sử handler cần tra tên thiết bị từ một dịch vụ bên ngoài. Nếu handler tự đọc biến môi trường và tự mở client, test cũng phải chuẩn bị môi trường đó. Việc truyền hàm lookup từ ngoài vào giúp handler chỉ tập trung vào cách nhận yêu cầu và trả kết quả.

Dependency injection là cách cung cấp thành phần phụ thuộc cho nơi cần dùng nó. Nơi đầu chương trình tạo client rồi ghép vào handler thường được gọi là composition root. Ví dụ dưới dùng một hàm lookup đơn giản để thấy rõ cách ghép hai phần này.

## 3. Mental model

Composition root là nơi lắp các bộ phận trước khi service chạy. Business code nhận dependency đã chuẩn bị sẵn, giống nhận dụng cụ cần dùng, thay vì tự tìm cấu hình và tự tạo mọi thứ giữa một request.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

type Lookup func(string) string

func build(lookup Lookup) func(string) string {
	return func(id string) string { return lookup(id) }
}
func main() {
	handler := build(func(id string) string { return "device:" + id })
	fmt.Println(handler("a1"))
}

// Output:
// device:a1
```

Kiểu Lookup mô tả một hàm nhận ID và trả chuỗi. Hàm build nhận lookup rồi trả một hàm khác; hàm được trả về vẫn dùng đúng lookup đã truyền vào. Trong main, lookup giả ghép device: với ID, nên gọi handler với a1 sẽ in device:a1.

Điều cần chú ý là build không tự quyết định lookup đọc từ mạng hay từ dữ liệu trong bộ nhớ. Khi viết test, bạn có thể thay lookup bằng hàm ghi lại ID và số lần được gọi. Khi chạy thật, nơi khởi tạo truyền một hàm gọi client vào cùng vị trí đó.

Ví dụ thứ hai: Một lookup giả có thể ghi lại id nhận được và tăng bộ đếm mỗi lần chạy. Sau khi gửi request với id=a1, test kiểm tra cả giá trị a1 lẫn số lần gọi bằng 1. Nếu lookup trả lỗi có thông tin bí mật, handler vẫn phải trả thông báo công khai cố định thay vì chép lỗi đó ra response.

## 5. Why & Trade-offs

Cách truyền dependency phù hợp khi handler cần được test độc lập hoặc khi chương trình có nhiều cách khởi tạo client. Cần thống nhất nơi tạo và nơi đóng từng tài nguyên, nhất là khi startup thất bại giữa chừng. Build nên phát hiện lookup nil sớm để lỗi xuất hiện lúc khởi tạo thay vì lúc có request.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu Go về chủ đề này](https://go.dev/doc/effective_go#interfaces)
- [Các lệnh go](https://pkg.go.dev/cmd/go)

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

#### Bài tập 1 — Viết mã

Viết function theo tên, parameters và return types đã cho:

```go
func Build(lookup Lookup) (http.Handler, error)
```

Hãy giữ các hành vi sau khi triển khai:

- Nếu lookup là nil, Build phải trả lỗi ngay thay vì tạo một handler sẽ panic khi được gọi.
- Khi handler nhận request, đọc query id và gọi lookup đúng một lần với giá trị đó. Nếu thành công, trả status 200 cùng nguyên body mà lookup cung cấp.
- Nếu lookup thất bại, trả 502 và body lookup failed có ký tự xuống dòng. Nội dung lỗi riêng tư của lookup không được xuất hiện trong phản hồi.


#### Bài tập 2 — Giải thích

Nếu Build tự mở client từ biến môi trường, test và việc đóng tài nguyên khi khởi tạo thất bại bị ảnh hưởng thế nào?

Hãy giải thích bằng một tình huống cụ thể: dữ liệu hoặc công việc nào bị ảnh hưởng, rồi bạn sẽ kiểm tra điều gì để phát hiện vấn đề. So sánh với [đáp án](../028/BAI-HOC.md#solutions) sau khi tự trả lời.

#### Dự đoán output

Hãy quay lại chương trình độc lập trong mục Worked examples của bài học và tự viết ra các dòng kết quả trước khi chạy. Với mỗi dòng, chỉ rõ giá trị nào đã đi qua phép xử lý nào; sau đó mới chạy chương trình để đối chiếu.

#### Tìm và sửa lỗi

Đoạn sau cố ý có lỗi và chỉ là phần trích để bạn phân tích. Hãy tìm tình huống làm nó trả sai kết quả hoặc dùng tài nguyên sai, rồi đề xuất sửa ở đâu. Cuối cùng, nêu một test đủ cụ thể để lỗi đó không quay lại.

```go
value, err := lookup(id)
if err != nil {
	http.Error(w, err.Error(), 502)
}
fmt.Fprint(w, value)
```

### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

```go
// Starter: implement the target function; supporting code is provided.
package main

import (
	"fmt"
	"net/http"
)

type Lookup func(string) (string, error)

func Build(lookup Lookup) (http.Handler, error) { panic("exercise not implemented") }
func main() {
	h, err := Build(func(id string) (string, error) { return "device:" + id, nil })
	fmt.Printf("handler=%t error=%v\n", h != nil, err)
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
func Build(lookup Lookup)(http.Handler,error)
```

Build nên kiểm tra lookup khác nil ngay từ lúc tạo handler. Sau đó trả một http.HandlerFunc đọc id từ query của request và gọi lookup đúng một lần. Nếu lookup thành công, ghi nguyên chuỗi nhận được ra body; lần ghi đầu tiên sẽ dùng status 200.

Nếu lookup trả lỗi, dùng http.Error với thông báo công khai lookup failed và status 502, rồi return để không ghi tiếp. Đừng gửi err.Error() cho client, vì lỗi bên trong có thể chứa địa chỉ hoặc thông tin riêng tư. http.Error tự thêm dấu xuống dòng, nên test body cần tính cả ký tự đó.

```sh
GOWORK=off GOTOOLCHAIN=local go test -tags exercise ./exercises/b02
```

### Đáp án bài tập 2

Nếu Build tự mở client, test khó kiểm soát nó sẽ gọi đâu và có thể vô tình truy cập mạng. Khi client được tạo bên ngoài, test truyền hàm giả còn chương trình thật truyền client thật; cả hai dùng cùng handler.

Nơi lắp ghép cũng biết tài nguyên nào đã được tạo. Nếu tạo thành phần sau thất bại, nơi đó có thể đóng các client đã mở trước đó. Cần thống nhất quyền sở hữu này; việc handler nhận một client không tự có nghĩa handler được quyền đóng nó.

### Đáp án dự đoán output

Chương trình in các dòng sau:

```text
device:a1
```

build giữ hàm lookup được truyền vào; khi gọi với a1, hàm giả trả đúng device:a1.

### Đáp án tìm và sửa lỗi

Dòng http.Error đang gửi err.Error() ra client, có thể làm lộ thông tin nội bộ. Sau đó thiếu return nên handler còn ghi thêm value. Sửa bằng thông báo lookup failed cố định rồi return; test cần so sánh toàn bộ body và bảo đảm không chứa lỗi riêng tư.

Bạn có thể đối chiếu [bài học](../028/BAI-HOC.md) và [code đầy đủ và tests](BAI-HOC.md#solutions) để chọn trường hợp kiểm tra tương ứng.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session028

go 1.25.0
```

#### `main.go`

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


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `main_test.go`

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


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
