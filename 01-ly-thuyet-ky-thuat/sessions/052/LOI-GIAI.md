# Session 052 — Lời giải: Ports, adapters và anti-corruption layer

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Hàm cần viết: `func MapDevice(raw UpstreamDevice) (Device, error)`.

Bạn có thể đối chiếu với [code đầy đủ và tests](LOI-GIAI.md); các kiểu và hàm phụ nằm cùng file để bạn xem chúng phối hợp ra sao. Đoạn hàm dưới cần đặt trong package của ví dụ, vì vậy không chạy độc lập như chương trình nhỏ ở phần lý thuyết:

```go
func MapDevice(raw UpstreamDevice) (Device, error) {
	if raw.ID == "" {
		return Device{}, errors.New("missing ID")
	}
	n, err := strconv.Atoi(raw.Rate)
	if err != nil || n < 0 {
		return Device{}, errors.New("invalid rate")
	}
	return Device{ID: raw.ID, RateMbps: n}, nil
}
```

MapDevice kiểm tra ID trước vì một tốc độ hợp lệ vẫn chưa đủ tạo Device nếu không biết thiết bị nào. Sau đó hàm đọc chuỗi rate bằng strconv.Atoi và chỉ tạo Device khi số đọc được không âm. Nhờ kiểm tra lỗi parse riêng, unknown không bị biến thành số 0 mặc định; số 0 thật vẫn được giữ như một giá trị hợp lệ.


## Đáp án bài tập 2

**Tình huống:** Provider A trả rate="unknown", provider B trả 0. Có được normalize cả hai thành zero để UI đơn giản hơn?

Không nên gộp hai kết quả chỉ để UI đỡ xử lý, vì chúng nói hai điều khác nhau về thiết bị. Rate bằng 0 là một giá trị đã biết, còn unknown cho biết provider chưa cung cấp được giá trị đáng tin. Nếu đổi unknown thành 0, UI có thể kết luận đường truyền không có tốc độ dù thực tế chỉ là chưa có dữ liệu.

Mapper của bài vì thế nhận chuỗi 0 và trả lỗi với unknown. Nếu sản phẩm muốn hiển thị cả hai trường hợp mà không báo lỗi cả response, hãy bổ sung giá trị tùy chọn hoặc trạng thái chưa biết rồi thống nhất với client. Test riêng 0, unknown, số âm và ID thiếu để tránh một lần đơn giản hóa mapping làm mất khác biệt này.


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session052

go 1.25.0
```

### `main.go`

```go
// Educational standard-library model; see lesson for integration limits.
package main

import (
	"errors"
	"fmt"
	"strconv"
)

var (
	_ = errors.New
	_ = fmt.Sprint
	_ = strconv.Atoi
)

type UpstreamDevice struct {
	ID   string
	Rate string
}
type Device struct {
	ID       string
	RateMbps int
}

func MapDevice(raw UpstreamDevice) (Device, error) {
	if raw.ID == "" {
		return Device{}, errors.New("missing ID")
	}
	n, err := strconv.Atoi(raw.Rate)
	if err != nil || n < 0 {
		return Device{}, errors.New("invalid rate")
	}
	return Device{ID: raw.ID, RateMbps: n}, nil
}

func main() { d, err := MapDevice(UpstreamDevice{"r1", "100"}); fmt.Println(d, err) }
```


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `main_test.go`

```go
package main

import "testing"
import (
	"errors"
	"fmt"
	"strconv"
)

var (
	_ = errors.New
	_ = fmt.Sprint
	_ = strconv.Atoi
)

func TestContracts(t *testing.T) {
	d, err := MapDevice(UpstreamDevice{"d", "0"})
	if err != nil || d.RateMbps != 0 || d.ID != "d" {
		t.Fatalf("%v %v", d, err)
	}
	for _, r := range []UpstreamDevice{{"", "10"}, {"d", "-1"}, {"d", "oops"}} {
		if _, err := MapDevice(r); err == nil {
			t.Fatalf("accepted %#v", r)
		}
	}
}
```


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
