# Session 043 — Lời giải: PostgreSQL, SQL và database/sql

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Hàm cần giữ nguyên tên, tham số và kiểu trả về sau:

```go
func TenantQuery(tenant string, after int64, limit int) (string, []any, error)
```

TenantQuery trước hết kiểm tra tenant không chỉ có khoảng trắng, after không âm và limit nằm trong 1..100. Có đầu vào sai thì trả query rỗng, args nil cùng lỗi. Nếu hợp lệ, trả đúng câu SELECT chứa tenant_id = $1, id > $2, ORDER BY id và LIMIT $3.

Args phải giữ nguyên tenant, rồi after kiểu int64 và limit kiểu int theo đúng thứ tự placeholder. Đừng thay tenant bằng chuỗi đã trim nếu yêu cầu chỉ dùng trim để kiểm tra. Builder này không mở DB, nên test của nó chỉ xác nhận hình dạng câu lệnh và tham số, không xác nhận kế hoạch truy vấn hoặc dữ liệu thực tế.

```sh
GOWORK=off GOTOOLCHAIN=local go test -tags exercise ./exercises/b20
```

## Đáp án bài tập 2

rows.Next trả false khi đã hết dòng nhưng cũng có thể do lỗi mạng hoặc context bị hủy giữa chừng. Nếu chỉ kiểm tra Scan bên trong vòng lặp, chương trình có thể trả một danh sách bị cắt ngắn như thể đã đọc đầy đủ. Sau vòng lặp phải xét rows.Err để phân biệt hai trường hợp đó.

Ngay khi QueryContext thành công, đặt defer rows.Close để kết nối được giải phóng kể cả khi Scan lỗi. Bỏ Close có thể giữ kết nối trong pool lâu hơn cần thiết, khiến request sau phải chờ và timeout. Đây là hành vi cần kiểm tra ở lớp thực thi DB; test SQL builder không tự bao phủ nó.

## Đáp án dự đoán output

Kết quả của đoạn trong bài tập là `false a' OR true -- <nil>`.

Tenant không xuất hiện trong văn bản SQL mà nằm ở args[0]. Vì vậy kiểm tra chứa OR true trả false, còn giá trị tham số vẫn in nguyên chuỗi đã cung cấp.

## Đáp án tìm và sửa lỗi

Ngay sau QueryContext thành công, đặt defer rows.Close để các nhánh Scan lỗi vẫn giải phóng tài nguyên. Sau vòng rows.Next, kiểm tra rows.Err rồi mới trả danh sách như một kết quả đầy đủ. Test cần mô phỏng lỗi trong lúc đọc, không chỉ lỗi ở lần gọi QueryContext ban đầu.

Bạn có thể đối chiếu [bài học](../043/BAI-HOC.md) và [code đầy đủ và tests](LOI-GIAI.md) để chọn trường hợp kiểm tra tương ứng.


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session043

go 1.25.0
```

### `main.go`

```go
package main

import (
	"errors"
	"fmt"
	"strings"
)

func TenantQuery(tenant string, after int64, limit int) (string, []any, error) {
	if strings.TrimSpace(tenant) == "" || after < 0 || limit < 1 || limit > 100 {
		return "", nil, errors.New("invalid tenant/cursor/limit")
	}
	return "SELECT id, name FROM course_devices WHERE tenant_id = $1 AND id > $2 ORDER BY id LIMIT $3", []any{tenant, after, limit}, nil
}

func main() { q, args, err := TenantQuery("acme", 10, 2); fmt.Println(q); fmt.Println(args, err) }
```


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `main_test.go`

```go
package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestTenantQuery(t *testing.T) {
	q, args, err := TenantQuery("a' OR true --", 5, 10)
	if err != nil || strings.Contains(q, "OR true") || !strings.Contains(q, "tenant_id = $1") || !strings.Contains(q, "id > $2") || !strings.Contains(q, "ORDER BY id LIMIT $3") || !reflect.DeepEqual(args, []any{"a' OR true --", int64(5), 10}) {
		t.Fatal(q, args, err)
	}
	for _, tc := range []struct {
		tenant string
		after  int64
		limit  int
	}{{"", 0, 1}, {"  ", 0, 1}, {"a", -1, 1}, {"a", 0, 0}, {"a", 0, 101}} {
		if _, _, err := TenantQuery(tc.tenant, tc.after, tc.limit); err == nil {
			t.Fatal(tc)
		}
	}
}
```


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
