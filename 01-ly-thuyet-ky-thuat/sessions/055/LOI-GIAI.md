# Session 055 — Lời giải: Trust boundary, AuthN và AuthZ

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Hàm cần viết: `func Authorize(token, resourceTenant, role string, verify Verifier) (Identity, error)`.

Bạn có thể đối chiếu với [code đầy đủ và tests](LOI-GIAI.md); các kiểu và hàm phụ nằm cùng file để bạn xem chúng phối hợp ra sao. Đoạn hàm dưới cần đặt trong package của ví dụ, vì vậy không chạy độc lập như chương trình nhỏ ở phần lý thuyết:

```go
func Authorize(token, resourceTenant, role string, verify Verifier) (Identity, error) {
	id, err := verify(token)
	if err != nil {
		return Identity{}, fmt.Errorf("authentication: %w", err)
	}
	if id.Subject == "" || id.Tenant == "" {
		return Identity{}, errors.New("incomplete identity")
	}
	if id.Tenant != resourceTenant {
		return Identity{}, errors.New("tenant denied")
	}
	for _, r := range id.Roles {
		if r == role {
			return id, nil
		}
	}
	return Identity{}, errors.New("role denied")
}
```

Authorize gọi Verifier trước vì các bước kiểm tra tenant và role chỉ có ý nghĩa trên danh tính đã xác minh. Nếu verify lỗi hoặc Identity thiếu thông tin cần có, hàm từ chối thay vì lấy header client làm phương án thay thế. Chỉ sau khi tenant khớp tài nguyên và role đủ quyền, nó mới trả Identity cho phần xử lý tiếp. Thứ tự đó ngăn credential hợp lệ nhưng sai phạm vi được coi là yêu cầu hợp lệ.


## Đáp án bài tập 2

**Tình huống:** Client gửi x-tenant-id=admin cùng session của tenant ordinary. Backend nên chọn header nào? Khi nào incoming metadata mới đáng tin?

Backend phải dùng tenant ordinary từ session đã xác minh, không dùng admin do client tự ghi trong header. Nếu hệ thống cho phép header tự khai thay danh tính, một credential bình thường có thể bị dùng để yêu cầu dữ liệu tenant khác. Gateway cần loại bỏ hoặc ghi đè header đó, rồi backend kiểm tra quyền trên tài nguyên bằng danh tính đáng tin.

Metadata chỉ đáng tin khi backend biết caller là gateway đã xác thực và không có đường đi vòng bỏ qua bước kiểm tra. Vì vậy ngoài test hàm Authorize, cần thử request có header giả qua gateway và kiểm tra cách truy cập trực tiếp backend trong môi trường kiểm thử. Verifier giả của lab chỉ giúp mô phỏng danh tính, chưa xác minh chữ ký hay cấu hình mạng.


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session055

go 1.25.0
```

### `main.go`

```go
// Educational standard-library model; see lesson for integration limits.
package main

import (
	"errors"
	"fmt"
)

var (
	_ = errors.New
	_ = fmt.Sprint
)

type Identity struct {
	Subject, Tenant string
	Roles           []string
}
type Verifier func(string) (Identity, error)

func Authorize(token, resourceTenant, role string, verify Verifier) (Identity, error) {
	id, err := verify(token)
	if err != nil {
		return Identity{}, fmt.Errorf("authentication: %w", err)
	}
	if id.Subject == "" || id.Tenant == "" {
		return Identity{}, errors.New("incomplete identity")
	}
	if id.Tenant != resourceTenant {
		return Identity{}, errors.New("tenant denied")
	}
	for _, r := range id.Roles {
		if r == role {
			return id, nil
		}
	}
	return Identity{}, errors.New("role denied")
}

func main() {
	id, err := Authorize("opaque", "t1", "read", func(string) (Identity, error) { return Identity{"u1", "t1", []string{"read"}}, nil })
	fmt.Println(id.Subject, err)
}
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
)

var (
	_ = errors.New
	_ = fmt.Sprint
)

func TestContracts(t *testing.T) {
	verify := func(token string) (Identity, error) {
		if token != "valid" {
			return Identity{}, errors.New("invalid token")
		}
		return Identity{"u", "t", []string{"read"}}, nil
	}
	if _, err := Authorize("valid", "t", "read", verify); err != nil {
		t.Fatal(err)
	}
	for _, c := range [][3]string{{"forged", "t", "read"}, {"valid", "other", "read"}, {"valid", "t", "write"}} {
		if _, err := Authorize(c[0], c[1], c[2], verify); err == nil {
			t.Fatal("authorization accepted", c)
		}
	}
}
```


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
