# Session 071 — Lời giải: Cách đọc và định hướng một Go repository

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Hàm cần viết: `func Owner(path string) string`.

Bạn có thể đối chiếu với [code đầy đủ và tests](LOI-GIAI.md); các kiểu và hàm phụ nằm cùng file để bạn xem chúng phối hợp ra sao. Đoạn hàm dưới cần đặt trong package của ví dụ, vì vậy không chạy độc lập như chương trình nhỏ ở phần lý thuyết:

```go
func Owner(path string) string {
	p := strings.TrimPrefix(path, "./")
	if strings.Contains(p, "..") {
		return "unknown"
	}
	parts := strings.Split(p, "/")
	if len(parts) < 3 || parts[0] != "modules" {
		return "unknown"
	}
	if parts[1] == "infra" {
		return "infra"
	}
	if parts[1] != "core" {
		return "unknown"
	}
	switch parts[2] {
	case "devices", "access", "reporting", "dashboard", "jobs":
		return parts[2]
	case "pkg":
		return "shared"
	}
	return "unknown"
}
```

Owner chỉ chấp nhận các segment có trong cấu trúc của bài sau khi loại đường dẫn parent theo quy tắc đã chọn. Với modules/infra, kết quả là infra; với modules/core, segment tiếp theo quyết định module hoặc shared nếu là pkg. Những tên ngoài danh sách trả unknown thay vì được nhận theo một phần tên giống nhau. Nhờ vậy accessory không bị xếp vào access chỉ vì chúng có cùng đầu chuỗi.


## Đáp án bài tập 2

**Câu hỏi:** Một lỗi trả tenant sai ở devices có nên chuyển ngay vào infra/pkg chỉ vì nhiều service dùng helper không?

Không nên chọn nơi sửa chỉ vì nhiều service đang gọi cùng helper. Lỗi tenant có thể nằm ở cách handler đọc danh tính hoặc chọn provider, nên cần lần từ request qua từng bước để tìm nơi đã quyết định sai. Nếu đưa quy tắc riêng của devices vào shared package, các caller khác có thể bị đổi hành vi dù không có cùng yêu cầu.

Test nên dùng danh tính tenant a và tài nguyên tenant b, rồi kiểm tra provider nào thực sự được gọi và dữ liệu nào được trả. Chỉ chuyển logic vào helper chung khi các caller cùng cần một quy tắc và test chứng minh chúng vẫn đúng. Bản đồ thư mục giúp tìm đường, còn nguồn danh tính và dữ liệu đi qua handler mới giúp xác định nguyên nhân.

## Đáp án bài tập 3 — Đoán kết quả

```text
reporting
```

Đường dẫn được tách thành các segment. Segment sau modules/core là reporting, nên Owner trả reporting. Hàm chỉ đọc chuỗi đường dẫn, không mở file.

## Đáp án bài tập 4 — Tìm lỗi

HasPrefix chỉ so đầu chuỗi nên access cũng khớp accessory. Tách đường dẫn bằng slash rồi so nguyên segment với access. Test cả access/a.go và accessory/a.go; trường hợp sau phải là unknown.


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session071

go 1.25.0
```

### `main.go`

```go
package main

import (
	"fmt"
	"strings"
)

func Owner(path string) string {
	p := strings.TrimPrefix(path, "./")
	if strings.Contains(p, "..") {
		return "unknown"
	}
	parts := strings.Split(p, "/")
	if len(parts) < 3 || parts[0] != "modules" {
		return "unknown"
	}
	if parts[1] == "infra" {
		return "infra"
	}
	if parts[1] != "core" {
		return "unknown"
	}
	switch parts[2] {
	case "devices", "access", "reporting", "dashboard", "jobs":
		return parts[2]
	case "pkg":
		return "shared"
	}
	return "unknown"
}
func main() { fmt.Println(Owner("modules/core/reporting/pb/reporting.proto")) }
```


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `main_test.go`

```go
package main

import (
	"testing"
)

func TestOwner(t *testing.T) {
	for _, x := range []struct{ p, w string }{{"modules/core/access/pb/status.proto", "access"}, {"modules/core/pkg/client.go", "shared"}, {"modules/infra/control/server.go", "infra"}, {"modules/core/accessory/a.go", "unknown"}, {"../modules/core/access/a.go", "unknown"}, {"apiSpecs/src/a.yaml", "unknown"}} {
		if got := Owner(x.p); got != x.w {
			t.Errorf("%q: %q want %q", x.p, got, x.w)
		}
	}
}
```


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
