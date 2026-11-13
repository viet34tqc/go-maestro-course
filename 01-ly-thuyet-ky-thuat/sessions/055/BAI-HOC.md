# Session 055 — Trust boundary, AuthN và AuthZ

**Nhóm:** Architecture và nâng cao. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Bạn sẽ nối danh tính đã xác minh với quyết định quyền trên một tài nguyên cụ thể. Khi viết Authorize, bạn cần chỉ ra vì sao token hợp lệ hoặc role đúng vẫn chưa đủ nếu tenant của tài nguyên khác tenant người gọi.

## 2. Fundamental concepts

Giả sử người dùng đăng nhập vào tenant ordinary nhưng tự thêm header x-tenant-id=admin trước khi gọi API. Nếu backend coi header đó là bằng chứng, người dùng có thể đọc nhầm dữ liệu của nhóm khác. Authentication, thường viết AuthN, xác minh người gọi là ai từ credential. Authorization, hay AuthZ, dùng danh tính đã xác minh để quyết định người đó được làm gì với tài nguyên cụ thể.

Quyết định quyền cần có thứ tự rõ: xác minh token, kiểm tra danh tính đủ thông tin, so tenant của danh tính với tài nguyên, rồi xét role cần có. Role đúng không tự cho phép bỏ qua bước so tenant, và quyền cấp tenant cũng chưa nhất thiết cho phép mọi object trong tenant. Việc decode JWT chỉ đọc nội dung token; xác thực thật còn cần chữ ký, issuer, audience, thời hạn và những kiểm tra của flow đăng nhập. Verifier trong lab được tiêm vào để kiểm tra thứ tự xử lý, không phải một trình xác minh token.

Chương trình sau tách riêng cơ chế vừa giải thích để bạn theo dõi được dữ liệu trước và sau khi xử lý. Đây là chương trình Go độc lập, chỉ dùng standard library:

## 3. Mental model

Trust boundary là nơi dữ liệu từ phía chưa tin được chuyển thành danh tính đã xác minh. Một header tự khai tên tenant chưa phải bằng chứng; authorization phải dùng identity đáng tin và resource cụ thể.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

func main() {
	verifiedTenant := "a"
	clientHeader := "b"
	resourceTenant := "b"
	fmt.Println("header:", clientHeader)
	fmt.Println("allowed:", verifiedTenant == resourceTenant)
}

// Output:
// header: b
// allowed: false
```

Chương trình vẫn thấy client gửi header b, nhưng quyết định allowed là false vì danh tính đã xác minh thuộc a còn tài nguyên thuộc b. Header tự khai không được dùng để thay tenant đã xác minh. Gateway cần bỏ hoặc ghi đè những header nhận diện do client gửi, và backend chỉ tin metadata khi xác thực được kênh gọi từ gateway. Nếu backend còn đường truy cập trực tiếp bỏ qua gateway thì chỉ đổi tên header chưa giải quyết được vấn đề.

## 5. Why & Trade-offs

Mọi API có dữ liệu riêng theo khách hàng đều cần nối xác thực danh tính với kiểm tra quyền trên tài nguyên. Khi credential hợp lệ nhưng tenant tài nguyên khác tenant người dùng, backend vẫn phải từ chối; đó là tình huống mà chỉ kiểm tra đăng nhập không đủ. Cấu hình gateway, kênh gọi tới backend và test header giả cần phối hợp để danh tính được xác minh không bị dữ liệu tự khai thay thế.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu gốc cho khái niệm của bài](https://openid.net/specs/openid-connect-core-1_0.html#IDTokenValidation).
- [Go standard library](https://pkg.go.dev/std) cho các hàm dùng trong ví dụ.

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết code:** hoàn thành `func Authorize(token, resourceTenant, role string, verify Verifier) (Identity, error)` trong khung code bên dưới. Giữ nguyên tên hàm, tham số, kiểu trả về và tests. Authorize phải từ chối khi Verifier báo token lỗi, danh tính khác tenant tài nguyên hoặc thiếu role cần có. Hàm chỉ được nhận danh tính đã xác minh có đúng tenant và đủ role, không dùng dữ liệu client tự khai để bù cho điều kiện thiếu.
2. **Giải thích:** Client gửi x-tenant-id=admin cùng session của tenant ordinary. Backend nên chọn header nào? Khi nào incoming metadata mới đáng tin? Cho một ví dụ cụ thể và cách kiểm tra.

### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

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
	panic("exercise not implemented")
}

func main() {
	id, err := Authorize("opaque", "t1", "read", func(string) (Identity, error) { return Identity{"u1", "t1", []string{"read"}}, nil })
	fmt.Println(id.Subject, err)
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

Hàm cần viết: `func Authorize(token, resourceTenant, role string, verify Verifier) (Identity, error)`.

Bạn có thể đối chiếu với [code đầy đủ và tests](BAI-HOC.md#solutions); các kiểu và hàm phụ nằm cùng file để bạn xem chúng phối hợp ra sao. Đoạn hàm dưới cần đặt trong package của ví dụ, vì vậy không chạy độc lập như chương trình nhỏ ở phần lý thuyết:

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


### Đáp án bài tập 2

**Tình huống:** Client gửi x-tenant-id=admin cùng session của tenant ordinary. Backend nên chọn header nào? Khi nào incoming metadata mới đáng tin?

Backend phải dùng tenant ordinary từ session đã xác minh, không dùng admin do client tự ghi trong header. Nếu hệ thống cho phép header tự khai thay danh tính, một credential bình thường có thể bị dùng để yêu cầu dữ liệu tenant khác. Gateway cần loại bỏ hoặc ghi đè header đó, rồi backend kiểm tra quyền trên tài nguyên bằng danh tính đáng tin.

Metadata chỉ đáng tin khi backend biết caller là gateway đã xác thực và không có đường đi vòng bỏ qua bước kiểm tra. Vì vậy ngoài test hàm Authorize, cần thử request có header giả qua gateway và kiểm tra cách truy cập trực tiếp backend trong môi trường kiểm thử. Verifier giả của lab chỉ giúp mô phỏng danh tính, chưa xác minh chữ ký hay cấu hình mạng.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session055

go 1.25.0
```

#### `main.go`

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


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `main_test.go`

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


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
