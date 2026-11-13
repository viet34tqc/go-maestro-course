# Session 010 — Defined types và aliases

**Nhóm:** Nền tảng. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Sau bài học này, bạn sẽ biết cách phân biệt kiểu có tên mới với alias. Bạn cũng sẽ biết cách đọc và kiểm tra TenantID.

## 2. Fundamental concepts

Khai báo type TenantID string tạo một kiểu có tên riêng, gọi là defined type, dù dữ liệu bên dưới vẫn biểu diễn bằng string. Nhờ kiểu riêng, các API có thể diễn đạt rõ tham số đang cần là tenant ID thay vì một chuỗi bất kỳ. Nếu đã có một biến string, bạn thường phải chuyển kiểu rõ ràng khi đưa nó thành TenantID.

Khai báo có dấu bằng lại có ý nghĩa khác: type LegacyTenantID = TenantID chỉ đặt thêm tên cho cùng kiểu, gọi là alias. Một LegacyTenantID vẫn chính là TenantID, nên hai tên dùng được với nhau mà không cần chuyển kiểu. Alias hữu ích khi đổi tên API nhưng muốn mã dùng tên cũ tiếp tục hoạt động.

Chương trình sau bỏ khoảng trắng của chuỗi rồi chuyển thành TenantID. Biến old dùng tên LegacyTenantID nhưng nhận trực tiếp id, bởi hai tên cùng chỉ một kiểu. Bạn hãy theo dõi phép gán và phép so sánh để thấy alias không tạo một lớp dữ liệu mới.

## 3. Mental model

Defined type giống một nhãn phân biệt ý nghĩa, dù dữ liệu bên dưới vẫn là string hoặc số. Alias chỉ là tên khác của cùng type. Chọn theo việc compiler có cần ngăn bạn truyền nhầm hai loại giá trị hay không.

## 4. Worked examples

```go
package main

import (
	"fmt"
	"strings"
)

type TenantID string
type LegacyTenantID = TenantID

func main() {
	raw := " tenant-a "
	id := TenantID(strings.TrimSpace(raw))
	var old LegacyTenantID = id
	fmt.Println(id, old, id == old)
}

// Output:
// tenant-a tenant-a true
```

Cả hai biến in cùng nội dung tenant-a và so sánh bằng nhau. Việc bỏ khoảng trắng do strings.TrimSpace thực hiện trước khi chuyển kiểu; bản thân TenantID không tự thêm bước kiểm tra hoặc chuẩn hóa nào. Trong lab, ParseTenantID gom các bước đọc và kiểm tra ấy vào một hàm.

Đoạn bổ sung chuyển một biến string thành TenantID rồi chuyển lại thành string khi in. Các phép chuyển kiểu này làm rõ nơi dữ liệu đi qua ranh giới kiểu, nhưng không tự chứng minh chuỗi là ID hợp lệ. Bạn dùng lại các khai báo kiểu và import fmt ở trên.

```go
var raw string = "a"
id := TenantID(raw)
fmt.Println(string(id)) // a: chuyển kiểu rõ ràng
```

## 5. Why & Trade-offs

Kiểu có tên riêng giúp giảm nhầm lẫn giữa các chuỗi có mục đích khác nhau và cho phép khai báo phương thức riêng trong package tạo kiểu. Tuy nhiên, người gọi vẫn có thể tự viết TenantID("") và tạo giá trị không đạt quy tắc của ParseTenantID. Hàm parse là đường kiểm tra nên dùng, không phải một hàng rào mà ngôn ngữ bắt mọi giá trị đều đi qua.

Nếu muốn hạn chế cách tạo dữ liệu hơn, bạn có thể dùng struct có trường string riêng và chỉ công bố phương thức đọc. Khi làm vậy, vẫn cần quyết định giá trị mặc định rỗng của struct có dùng được hay không.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

[Go chính thức: Type_declarations](https://go.dev/ref/spec#Type_declarations); [Effective Go](https://go.dev/doc/effective_go).

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết mã:** Bạn hãy viết ParseTenantID để bỏ khoảng trắng ở hai đầu đầu vào rồi kiểm tra phần còn lại. Nếu sau khi bỏ khoảng trắng không còn nội dung, hàm cần trả lỗi. Khi có nội dung, hàm trả giá trị thuộc kiểu có tên mới TenantID. LegacyTenantID phải là alias của TenantID để tên cũ và tên mới cùng chỉ một kiểu, chứ không tạo hai kiểu cần chuyển đổi.
2. **Giải thích:** Sau khi thử viết mã, hãy trả lời các câu hỏi sau và chỉ rõ điều gì trong cách hoạt động của Go dẫn đến kết quả đó. So sánh type TenantID string với type TenantID = string. ParseTenantID có ngăn người gọi tự viết TenantID("") không? Alias giúp gì khi đổi tên kiểu trong API?



### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

```go
// Package a09 contains an intentionally unfinished student exercise.
package a09

type TenantID string
type LegacyTenantID = TenantID

func (id TenantID) String() string { return string(id) }

func ParseTenantID(raw string) (TenantID, error) {
	panic("exercise not implemented")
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

### Đáp án bài tập 2

type TenantID string tạo một kiểu mới có tập phương thức riêng. type TenantID = string chỉ đặt tên khác cho string, nên không tạo sự phân biệt giữa tenant ID và các chuỗi khác. Alias LegacyTenantID = TenantID trong bài giúp đổi tên mà vẫn giữ hai cách viết tương thích.

ParseTenantID không thể ngăn TenantID("") vì phép chuyển kiểu ấy được Go cho phép. Nếu cần kiểm soát chặt hơn, dùng struct chứa trường riêng có thể giảm các cách gán tùy ý. Dù vậy, thiết kế vẫn phải xử lý giá trị mặc định của struct thay vì giả định mọi giá trị đều đã đi qua constructor.




### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session010

go 1.25.0
```

#### `reference.go`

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


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `reference_test.go`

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


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
