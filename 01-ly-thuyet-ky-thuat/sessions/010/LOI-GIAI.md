# Session 010 — Lời giải: Defined types và aliases

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

ParseTenantID trước hết dùng strings.TrimSpace để bỏ khoảng trắng ở hai đầu chuỗi. Nếu phần còn lại rỗng, hàm trả giá trị TenantID rỗng cùng lỗi để không coi một tên chỉ có khoảng trắng là ID hợp lệ. Nếu còn dữ liệu, hàm chuyển chuỗi ấy thành TenantID và trả nil error.

LegacyTenantID không cần hàm chuyển đổi riêng vì nó là alias của TenantID. Phương thức String trong mã đầy đủ chuyển TenantID về string để sử dụng ở nơi cần chuỗi. Những bước này không chặn người dùng tự chuyển kiểu, nên các API vẫn phải thống nhất nơi thực hiện kiểm tra dữ liệu đầu vào.

Đoạn dưới tập trung vào function cần viết. Toàn bộ types, imports và tests có ở phần Code lời giải đầy đủ ngay trong file này.

```go
func ParseTenantID(raw string) (TenantID, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", errors.New("tenant required")
	}
	return TenantID(raw), nil
}
```

## Đáp án bài tập 2

type TenantID string tạo một kiểu mới có tập phương thức riêng. type TenantID = string chỉ đặt tên khác cho string, nên không tạo sự phân biệt giữa tenant ID và các chuỗi khác. Alias LegacyTenantID = TenantID trong bài giúp đổi tên mà vẫn giữ hai cách viết tương thích.

ParseTenantID không thể ngăn TenantID("") vì phép chuyển kiểu ấy được Go cho phép. Nếu cần kiểm soát chặt hơn, dùng struct chứa trường riêng có thể giảm các cách gán tùy ý. Dù vậy, thiết kế vẫn phải xử lý giá trị mặc định của struct thay vì giả định mọi giá trị đều đã đi qua constructor.




## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session010

go 1.25.0
```

### `reference.go`

```go
package a09

import (
	"errors"
	"strings"
)

type TenantID string
type LegacyTenantID = TenantID

func (id TenantID) String() string { return string(id) }

func ParseTenantID(raw string) (TenantID, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", errors.New("tenant required")
	}
	return TenantID(raw), nil
}
```


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `reference_test.go`

```go
package a09

import (
	"fmt"
	"testing"
)

func TestTenantID(t *testing.T) {
	id, err := ParseTenantID("  acme  ")
	if err != nil || id.String() != "acme" {
		t.Fatal(id, err)
	}
	var legacy LegacyTenantID = id
	if legacy != id {
		t.Fatal("alias identity")
	}
	for _, s := range []string{"", "  ", "\t\n"} {
		if _, err := ParseTenantID(s); err == nil {
			t.Fatal("blank accepted")
		}
	}
}

func Example() {
	id, _ := ParseTenantID(" acme ")
	var old LegacyTenantID = id
	fmt.Println(old.String())
	// Output:
	// acme
}
```


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
