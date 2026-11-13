# Session 016 — Options struct

**Nhóm:** Nền tảng. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Sau bài học này, bạn sẽ biết cách điền cấu hình mặc định mà không nhầm số 0 với giá trị chưa cung cấp.

## 2. Fundamental concepts

Struct cấu hình giúp bạn đặt tên cho từng lựa chọn thay vì truyền một danh sách số dễ nhầm. Với Options{Limit: 5}, người đọc thấy ngay số 5 là giới hạn số mục. Hàm Normalize nhận cấu hình thô, kiểm tra giá trị rồi điền mặc định để phần xử lý phía sau không phải lặp các bước ấy.

Bạn cần quy định ý nghĩa của số 0 trước khi viết Normalize. Go chỉ lưu giá trị int hiện tại, không lưu việc bên gọi đã bỏ qua trường Limit hay chủ động viết Limit: 0. Trong bài, số 0 có nghĩa là dùng mặc định; số âm được xem là lỗi và không được âm thầm thay bằng một cấu hình có vẻ hợp lệ.

Ví dụ dưới tạo input chỉ có Limit bằng 5 rồi chuẩn hóa một bản sao out. Khi đọc chương trình, hãy theo dõi Timeout ở input và out riêng biệt để thấy hàm có thể điền mặc định mà không sửa cấu hình bên gọi đang giữ. Đây là chương trình chạy độc lập.

## 3. Mental model

Options struct giống một phiếu cấu hình có tên cho từng ô. Bạn đọc được ý nghĩa ngay tại call site, nhưng vẫn cần quy tắc rõ cho field bị bỏ trống và giá trị 0 được truyền có chủ ý.

## 4. Worked examples

```go
package main

import (
	"fmt"
	"time"
)

type Options struct {
	Timeout time.Duration
	Limit   int
}

func main() {
	input := Options{Limit: 5}
	out := input
	if out.Timeout == 0 {
		out.Timeout = time.Second
	}
	if out.Limit == 0 {
		out.Limit = 20
	}
	fmt.Println(input.Timeout, out.Timeout, out.Limit)
}

// Output:
// 0s 1s 5
```

Input vẫn có Timeout bằng 0s, còn out có Timeout bằng 1s. Limit của out vẫn là 5 vì đó là giá trị dương đã được cung cấp. Việc copy struct ở đây đủ để giữ input nguyên vẹn vì cả hai trường đều là giá trị đơn giản, không chứa map hoặc slice dùng chung.

Nếu sau này cần phân biệt chưa cung cấp Limit với chủ động đặt Limit bằng 0, bạn có thể dùng *int. Đoạn bổ sung tạo một pointer nil để biểu thị chưa có giá trị; pointer trỏ tới số 0 sẽ là trường hợp khác. Đoạn này dùng trong main với import fmt.

```go
var limit *int
fmt.Println(limit == nil) // true: chưa cung cấp giá trị
```

## 5. Why & Trade-offs

Hãy tập trung việc đặt mặc định và kiểm tra cấu hình vào một bước có kết quả rõ ràng. Nếu Limit=0 phải đổi nghĩa thành không giới hạn, API cần thêm cách biểu thị chưa cung cấp, chẳng hạn pointer hoặc cặp Value/Set. Không thể lấy lại thông tin đã mất từ một int thường.

Nếu Options sau này có map hoặc slice, nhận struct bằng giá trị chỉ copy lớp ngoài. Khi Normalize được phép sửa các phần tử bên trong, bạn cần copy thêm chúng hoặc quy định rằng hàm chỉ đọc dữ liệu được chia sẻ.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

[Go chính thức: Struct_types](https://go.dev/ref/spec#Struct_types); [Effective Go](https://go.dev/doc/effective_go).

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết mã:** Bạn hãy viết Normalize để kiểm tra và điền mặc định cho Options mà không sửa cấu hình của bên gọi. Nếu Timeout bằng 0, kết quả cần dùng 1s; nếu Limit bằng 0, kết quả cần dùng 20. Giá trị dương đã được cung cấp phải được giữ nguyên. Nếu bất kỳ trường nào âm, hàm cần trả lỗi thay vì đổi giá trị ấy thành mặc định.
2. **Giải thích:** Sau khi thử viết mã, hãy trả lời các câu hỏi sau và chỉ rõ điều gì trong cách hoạt động của Go dẫn đến kết quả đó. Nếu Limit=0 phải nghĩa là không giới hạn, làm sao phân biệt với việc chưa cung cấp Limit? Có nên tự đổi số âm thành mặc định?



### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

```go
// Package a05 contains an intentionally unfinished student exercise.
package a05

import (
	"time"
)

type Options struct {
	Timeout time.Duration
	Limit   int
}

func Normalize(o Options) (Options, error) {
	panic("exercise not implemented")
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

Normalize kiểm tra số âm trước, vì đây là dữ liệu không hợp lệ cần được báo cho bên gọi. Nếu không có số âm, hàm thay Timeout bằng 1s khi nó đang bằng 0 và thay Limit bằng 20 khi nó đang bằng 0. Những giá trị dương không đi vào các nhánh ấy nên được giữ nguyên.

Tham số o là bản sao của Options đầu vào, vì vậy các phép gán vào o không sửa hai trường của cấu hình nguồn. Cuối cùng, lời giải trả bản o đã chuẩn hóa cùng nil error. Nếu kiểm tra ban đầu thất bại, nó trả Options rỗng và lỗi thay vì một cấu hình đã sửa dở.

Đoạn dưới tập trung vào function cần viết. Toàn bộ types, imports và tests có ở phần Code lời giải đầy đủ ngay trong file này.

```go
func Normalize(o Options) (Options, error) {
	if o.Timeout < 0 || o.Limit < 0 {
		return Options{}, errors.New("negative option")
	}
	if o.Timeout == 0 {
		o.Timeout = time.Second
	}
	if o.Limit == 0 {
		o.Limit = 20
	}
	return o, nil
}
```

### Đáp án bài tập 2

Một trường int bằng 0 không cho biết bên gọi đã bỏ qua trường hay muốn chọn số 0. Bạn có thể dùng *int, trong đó nil nghĩa là chưa cung cấp, còn con trỏ tới 0 nghĩa là đã cung cấp 0; một struct có Value và Set cũng diễn đạt được sự khác nhau ấy. Khi chọn cách biểu thị, phải nói rõ ý nghĩa cho người dùng API.

Số âm trong bài phải báo lỗi vì yêu cầu đã quy định nó không hợp lệ. Tự đổi số âm thành mặc định sẽ che một lỗi nhập cấu hình. Nếu thêm trường map hoặc slice vào Options, cần xét lại cách sửa dữ liệu vì bản sao struct có thể còn chia sẻ nội dung của các trường đó.




### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session016

go 1.25.0
```

#### `reference.go`

```go
package a05

import (
	"errors"
	"time"
)

type Options struct {
	Timeout time.Duration
	Limit   int
}

func Normalize(o Options) (Options, error) {
	if o.Timeout < 0 || o.Limit < 0 {
		return Options{}, errors.New("negative option")
	}
	if o.Timeout == 0 {
		o.Timeout = time.Second
	}
	if o.Limit == 0 {
		o.Limit = 20
	}
	return o, nil
}
```


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `reference_test.go`

```go
package a05

import (
	"fmt"
	"testing"
	"time"
)

func TestNormalize(t *testing.T) {
	d, err := Normalize(Options{})
	if err != nil || d.Timeout != time.Second || d.Limit != 20 {
		t.Fatal(d, err)
	}
	o := Options{Timeout: 2 * time.Second, Limit: 5}
	got, err := Normalize(o)
	if err != nil || got != o {
		t.Fatal(got, err)
	}
	for _, o := range []Options{{Timeout: -1}, {Limit: -1}} {
		if _, err := Normalize(o); err == nil {
			t.Fatal("negative accepted")
		}
	}
}

func Example() {
	o, _ := Normalize(Options{Limit: 5})
	fmt.Println(o.Timeout, o.Limit)
	// Output:
	// 1s 5
}
```


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
