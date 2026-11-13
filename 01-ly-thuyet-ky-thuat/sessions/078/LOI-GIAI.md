# Session 078 — Lời giải: Authorino, API keys và RBAC

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Hàm cần viết: `func Authorize(id Identity, resource Resource, permission string) error`.

Bạn có thể đối chiếu với [code đầy đủ và tests](LOI-GIAI.md); các kiểu và hàm phụ nằm cùng file để bạn xem chúng phối hợp ra sao. Đoạn hàm dưới cần đặt trong package của ví dụ, vì vậy không chạy độc lập như chương trình nhỏ ở phần lý thuyết:

```go
func Authorize(id Identity, resource Resource, permission string) error {
	if id.Tenant == "" {
		return errors.New("unauthenticated")
	}
	if id.Tenant != resource.Tenant {
		return errors.New("forbidden")
	}
	allowed := map[string]map[string]bool{"viewer": {"read": true}, "operator": {"read": true, "reboot": true}}
	for _, role := range id.Roles {
		if allowed[role][permission] {
			return nil
		}
	}
	return errors.New("forbidden")
}
```

Authorize từ chối Identity thiếu tenant trước vì chưa đủ danh tính đã xác minh để xét tài nguyên. Khi có tenant, hàm so với Resource trước mọi nhánh role, rồi mới tìm cặp role và permission được cho phép. Không tìm được cặp đó thì request bị forbidden, kể cả một role quen thuộc nhưng permission lạ. Nhờ vậy operator không có đường đi vòng bước tách tenant.


## Đáp án bài tập 2

**Câu hỏi:** Operator của tenant a gửi header tenant b và resource b; policy nên dùng tenant nào?

Policy phải dùng tenant a từ credential đã xác minh, vì header b là dữ liệu người gọi tự đưa vào. Resource thuộc b phải bị từ chối trước khi xét role operator; quyền reboot trong tenant a không mở rộng thành quyền trên mọi tenant. Nếu cho header đổi tenant thì việc AuthN đã xác minh danh tính không còn bảo vệ được dữ liệu.

Gateway cần bỏ header giả và backend cần xác thực kênh gọi để không bị truy cập trực tiếp bỏ qua bước đó. Test operator a reboot resource a được phép, rồi giữ nguyên role nhưng đổi resource sang b và xác nhận bị từ chối. Trường hợp này bắt được lỗi cho role cao đi qua quá sớm mà test chỉ dùng viewer dễ bỏ sót.

## Đáp án bài tập 3 — Đoán kết quả

```text
forbidden
```

Tenant đều là a, nhưng viewer chỉ có quyền read. Yêu cầu reboot bị từ chối và lỗi in ra là forbidden.

## Đáp án bài tập 4 — Tìm lỗi

So tenant trước mọi nhánh cho phép theo role. Operator cũng phải thuộc cùng tenant với tài nguyên. Test operator a reboot resource a được nhận, còn resource b bị từ chối; không chỉ test viewer.


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session078

go 1.25.0
```

### `main.go`

```go
package main

import (
	"errors"
	"fmt"
)

type Identity struct {
	Tenant string
	Roles  []string
}
type Resource struct{ Tenant string }

func Authorize(id Identity, resource Resource, permission string) error {
	if id.Tenant == "" {
		return errors.New("unauthenticated")
	}
	if id.Tenant != resource.Tenant {
		return errors.New("forbidden")
	}
	allowed := map[string]map[string]bool{"viewer": {"read": true}, "operator": {"read": true, "reboot": true}}
	for _, role := range id.Roles {
		if allowed[role][permission] {
			return nil
		}
	}
	return errors.New("forbidden")
}
func main() { fmt.Println(Authorize(Identity{"a", []string{"viewer"}}, Resource{"a"}, "reboot")) }
```


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `main_test.go`

```go
package main

import (
	"testing"
)

func TestPolicy(t *testing.T) {
	if e := Authorize(Identity{"a", []string{"operator"}}, Resource{"a"}, "reboot"); e != nil {
		t.Fatal(e)
	}
	for _, x := range []struct {
		i Identity
		r Resource
		p string
	}{{Identity{"a", []string{"operator"}}, Resource{"b"}, "read"}, {Identity{"a", []string{"viewer"}}, Resource{"a"}, "reboot"}, {Identity{"a", []string{"admin-typo"}}, Resource{"a"}, "read"}, {Identity{}, Resource{}, "read"}} {
		if Authorize(x.i, x.r, x.p) == nil {
			t.Fatal(x)
		}
	}
}
```


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
