# Session 011 — Lời giải: Comma-ok idiom

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Lookup thực hiện phép tra v, ok := c[key] rồi trả cả hai kết quả cho bên gọi. Go đã cung cấp đúng thông tin cần thiết nên hàm không cần tự kiểm tra v có khác 0 hay không. Với map nil hoặc key thiếu, kết quả tự nhiên là 0,false.

Nếu key có lưu số 0, ok vẫn là true vì phép tra xét sự tồn tại của key chứ không xét giá trị có rỗng hay không. Đây là phần yêu cầu mà một lời giải chỉ trả c[key] != 0 sẽ không đáp ứng được.

Đoạn dưới tập trung vào function cần viết. Toàn bộ types, imports và tests có ở phần Code lời giải đầy đủ ngay trong file này.

```go
func Lookup(c Config, key string) (int, bool) { v, ok := c[key]; return v, ok }
```

## Đáp án bài tập 2

Comma-ok có cùng hình thức nhưng bool được định nghĩa bởi từng thao tác. Trong map, nó nói key có tồn tại; trong assertion, nó nói kiểu có phù hợp; trong channel, nó chỉ false khi channel đã đóng và không còn dữ liệu đã gửi nào để nhận. Vì vậy bạn cần giải thích ok theo ngữ cảnh cụ thể.

Đóng channel không xóa phần dữ liệu còn trong bộ đệm. Các giá trị ấy vẫn được nhận với true, kể cả khi chính giá trị là 0. Khi chúng đã hết, nhận tiếp mới cho giá trị mặc định và false; nil channel lại là trường hợp chờ, không phải channel đã đóng.




## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session011

go 1.25.0
```

### `reference.go`

```go
package a12

type Config map[string]int

func Lookup(c Config, key string) (int, bool) { v, ok := c[key]; return v, ok }
```


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `reference_test.go`

```go
package a12

import (
	"fmt"
	"testing"
)

func TestLookup(t *testing.T) {
	c := Config{"disabled": 0, "workers": 4}
	if v, ok := Lookup(c, "disabled"); !ok || v != 0 {
		t.Fatal(v, ok)
	}
	if v, ok := Lookup(c, "workers"); !ok || v != 4 {
		t.Fatal(v, ok)
	}
	for _, c := range []Config{nil, {}, c} {
		if v, ok := Lookup(c, "missing"); ok || v != 0 {
			t.Fatal(v, ok)
		}
	}
}

func Example() {
	v, ok := Lookup(Config{"disabled": 0}, "disabled")
	fmt.Println(v, ok)
	// Output:
	// 0 true
}
```


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
