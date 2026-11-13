# Session 016 — Lời giải: Options struct

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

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

## Đáp án bài tập 2

Một trường int bằng 0 không cho biết bên gọi đã bỏ qua trường hay muốn chọn số 0. Bạn có thể dùng *int, trong đó nil nghĩa là chưa cung cấp, còn con trỏ tới 0 nghĩa là đã cung cấp 0; một struct có Value và Set cũng diễn đạt được sự khác nhau ấy. Khi chọn cách biểu thị, phải nói rõ ý nghĩa cho người dùng API.

Số âm trong bài phải báo lỗi vì yêu cầu đã quy định nó không hợp lệ. Tự đổi số âm thành mặc định sẽ che một lỗi nhập cấu hình. Nếu thêm trường map hoặc slice vào Options, cần xét lại cách sửa dữ liệu vì bản sao struct có thể còn chia sẻ nội dung của các trường đó.




## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session016

go 1.25.0
```

### `reference.go`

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


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `reference_test.go`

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


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
