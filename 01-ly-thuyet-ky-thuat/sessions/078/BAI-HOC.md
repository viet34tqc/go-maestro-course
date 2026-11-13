# Session 078 — Authorino, API keys và RBAC

**Nhóm:** Architecture và nâng cao. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Bạn sẽ phân biệt xác minh credential với kiểm tra quyền trên tài nguyên trong đúng tenant. Khi viết Authorize, bạn cần giữ bước so tenant trước nhánh cho phép theo role để operator không vượt sang dữ liệu khách hàng khác.

## 2. Fundamental concepts

Giả sử một operator của tenant a được phép reboot thiết bị nhưng gửi request tới thiết bị thuộc tenant b. Role operator hợp lệ không có nghĩa người đó được chạm vào mọi thiết bị trong hệ thống. AuthN xác minh credential để biết danh tính, còn AuthZ so danh tính và quyền với tài nguyên cụ thể. Authorino có thể tham gia các quyết định này ở gateway, nhưng backend vẫn cần hiểu nguồn metadata nào được phép tin.

Thứ tự kiểm tra trong lab là có tenant đã xác minh, tenant đó khớp tài nguyên, rồi mới xét role và permission. Viewer chỉ read, operator read hoặc reboot trong cùng tenant, còn role hoặc permission lạ bị từ chối mặc định. Tenant thật của tài nguyên phải lấy từ dữ liệu đáng tin, không dùng lại tenant do client tự ghi vào body. Header x-tenant-id=b cũng không được thay tenant a mà credential đã xác minh.

Chương trình sau tách riêng cơ chế vừa giải thích để bạn theo dõi được dữ liệu trước và sau khi xử lý. Đây là chương trình Go độc lập, chỉ dùng standard library:

## 3. Mental model

Authentication cho biết ai đang gọi; authorization quyết định người đó được làm gì với resource nào. Policy engine chỉ đáng tin khi identity và thuộc tính resource đầu vào đã được xác minh đúng boundary.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

func main() {
	allow := func(userTenant, resourceTenant, role, action string) bool {
		if userTenant == "" || userTenant != resourceTenant {
			return false
		}
		return role == "viewer" && action == "read" ||
			role == "operator" && (action == "read" || action == "reboot")
	}
	fmt.Println(allow("a", "b", "operator", "reboot"))
	fmt.Println(allow("a", "a", "operator", "reboot"))
}

// Output:
// false
// true
```

Chương trình từ chối operator a trên tài nguyên b trước khi cho phép cùng thao tác trên tài nguyên a. Kết quả này cho thấy bước so tenant áp dụng cho cả role có quyền cao, không chỉ viewer. Trong hệ thống thật, gateway cần bỏ header giả và backend cần xác thực kênh gọi để không có đường đi vòng qua policy. Credential được AuthN chấp nhận chỉ là điểm bắt đầu cho quyết định quyền, chưa phải lý do trả mọi dữ liệu.

## 5. Why & Trade-offs

Authorino có thể gom việc kiểm tra credential và policy ở gateway để nhiều service dùng chung cách vào hệ thống. Điều này không bỏ được nhu cầu biết tenant thật của tài nguyên và bảo vệ đường gọi từ gateway tới backend. Nếu credential hợp lệ bị hiểu thành có mọi quyền, một người dùng đã đăng nhập vẫn có thể truy cập ngoài phạm vi được cấp.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết code:** hoàn thành `func Authorize(id Identity, resource Resource, permission string) error` trong khung code bên dưới. Giữ nguyên tên hàm, tham số, kiểu trả về và tests. Authorize chỉ được xét quyền khi tenant đã xác minh có giá trị và khớp tenant của tài nguyên. Viewer chỉ read, operator read hoặc reboot trong cùng tenant, còn role hoặc permission lạ phải bị từ chối mặc định.
2. **Giải thích:** Operator tenant a gửi header tenant b để truy cập tài nguyên b. Policy phải dùng tenant nào, và vì sao? Cho một ví dụ cụ thể và cách kiểm tra.
3. **Đoán kết quả:** trước khi hoàn thiện và chạy chương trình ở khung code bài tập, dự đoán output của `main` trong source. Giải thích nhánh code tạo từng giá trị, không dựa vào tốc độ goroutine.
4. **Tìm lỗi:** Policy có `if role=="operator" {return nil}` trước bước so tenant. Operator a đọc được tài nguyên b. Cần đổi thứ tự kiểm tra thế nào để mọi role đều bị giới hạn trong tenant? Chỉ rõ nơi cần sửa và một test ngăn lỗi quay lại.

### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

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
	panic("exercise not implemented")
}
func main() { fmt.Println(Authorize(Identity{"a", []string{"viewer"}}, Resource{"a"}, "reboot")) }

var (
	_ = errors.New
	_ = fmt.Sprint
)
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

Hàm cần viết: `func Authorize(id Identity, resource Resource, permission string) error`.

Bạn có thể đối chiếu với [code đầy đủ và tests](BAI-HOC.md#solutions); các kiểu và hàm phụ nằm cùng file để bạn xem chúng phối hợp ra sao. Đoạn hàm dưới cần đặt trong package của ví dụ, vì vậy không chạy độc lập như chương trình nhỏ ở phần lý thuyết:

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


### Đáp án bài tập 2

**Câu hỏi:** Operator của tenant a gửi header tenant b và resource b; policy nên dùng tenant nào?

Policy phải dùng tenant a từ credential đã xác minh, vì header b là dữ liệu người gọi tự đưa vào. Resource thuộc b phải bị từ chối trước khi xét role operator; quyền reboot trong tenant a không mở rộng thành quyền trên mọi tenant. Nếu cho header đổi tenant thì việc AuthN đã xác minh danh tính không còn bảo vệ được dữ liệu.

Gateway cần bỏ header giả và backend cần xác thực kênh gọi để không bị truy cập trực tiếp bỏ qua bước đó. Test operator a reboot resource a được phép, rồi giữ nguyên role nhưng đổi resource sang b và xác nhận bị từ chối. Trường hợp này bắt được lỗi cho role cao đi qua quá sớm mà test chỉ dùng viewer dễ bỏ sót.

### Đáp án bài tập 3 — Đoán kết quả

```text
forbidden
```

Tenant đều là a, nhưng viewer chỉ có quyền read. Yêu cầu reboot bị từ chối và lỗi in ra là forbidden.

### Đáp án bài tập 4 — Tìm lỗi

So tenant trước mọi nhánh cho phép theo role. Operator cũng phải thuộc cùng tenant với tài nguyên. Test operator a reboot resource a được nhận, còn resource b bị từ chối; không chỉ test viewer.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session078

go 1.25.0
```

#### `main.go`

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


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `main_test.go`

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


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
