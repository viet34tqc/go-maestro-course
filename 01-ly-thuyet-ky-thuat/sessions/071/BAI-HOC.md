# Session 071 — Cách đọc và định hướng một Go repository

**Nhóm:** Architecture và nâng cao. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Bạn sẽ tìm nơi bắt đầu đọc một API từ cấu trúc thư mục backend service rồi lần theo request tới phần ra quyết định. Hàm Owner giúp luyện cách so segment chính xác, còn việc chọn nơi sửa thật vẫn cần nhìn cả caller và test.

## 2. Fundamental concepts

Khi gặp một endpoint trả dữ liệu tenant sai, bạn cần tìm nơi đưa ra quyết định trước khi sửa. Trong repository giả lập của bài này, `modules/core` chứa các module nghiệp vụ như devices, access và reporting; `modules/infra` chứa phần hạ tầng. Cấu trúc này chỉ là một ví dụ, không phải quy chuẩn bắt buộc cho Go. Code dùng chung về kỹ thuật không nhất thiết nên chứa cả quy tắc riêng của từng domain.

Bài tập dùng đường dẫn để luyện cách đọc cấu trúc repository mà không cần chạy toàn bộ hệ thống. Đường dẫn được tách thành segment, tức từng phần giữa hai dấu slash, rồi so các phần như modules, core và access. Điều này khác với so đầu chuỗi: access là đầu của accessory nhưng hai tên thư mục không có cùng ý nghĩa. Hàm Owner chỉ phân loại theo cấu trúc đã biết, không đọc nội dung file hoặc tự suy ra nơi sửa nghiệp vụ.

Chương trình sau tách riêng cơ chế vừa giải thích để bạn theo dõi được dữ liệu trước và sau khi xử lý. Đây là chương trình Go độc lập, chỉ dùng standard library:

## 3. Mental model

Đọc repository theo đường đi của một request giúp nối cấu trúc thư mục với trách nhiệm thật. Tên folder chỉ gợi ý; hãy lần theo caller, dependency và tests trước khi chọn nơi sửa.

## 4. Worked examples

```go
package main

import (
	"fmt"
	"strings"
)

func main() {
	for _, path := range []string{"modules/core/access/a.go", "modules/core/accessory/a.go"} {
		parts := strings.Split(path, "/")
		fmt.Println(parts[2] == "access")
	}
}

// Output:
// true
// false
```

Chương trình trả true cho segment access và false cho accessory, nên không gán nhầm một tên gần giống vào module đã biết. Khi đọc source thật, kết quả phân loại chỉ là điểm bắt đầu: bạn còn cần lần theo handler, dữ liệu danh tính, router tenant và provider để tìm nơi quy tắc bị sai. Một thay đổi ở helper chung có thể ảnh hưởng caller ngoài endpoint đang sửa. Vì vậy, hãy nối đường đi của request với test của phần ra quyết định thay vì quyết định chỉ từ tên thư mục.

## 5. Why & Trade-offs

Bản đồ repository hữu ích khi mới đọc một module hoặc theo dấu request qua nhiều service. Nó giúp tìm nơi bắt đầu, nhưng có thể cũ khi source chuyển chỗ và không thay việc đọc caller cùng test. Trước khi đưa một sửa đổi vào package chung, cần kiểm tra các caller có thật sự dùng cùng quy tắc nghiệp vụ hay chỉ tình cờ dùng chung thao tác kỹ thuật.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết code:** hoàn thành `func Owner(path string) string` trong khung code bên dưới. Giữ nguyên tên hàm, tham số, kiểu trả về và tests. Owner phải so nguyên segment để phân biệt core/pkg, infra và các core module đã biết. Đường dẫn lạ hoặc chứa parent path phải trả unknown, còn accessory không được nhận nhầm là access.
2. **Giải thích:** Broadband trả dữ liệu của tenant sai. Có nên chuyển ngay phần sửa vào infra/pkg chỉ vì nhiều service cùng dùng helper đó không? Cho một ví dụ cụ thể và cách kiểm tra.
3. **Đoán kết quả:** trước khi hoàn thiện và chạy chương trình ở khung code bài tập, dự đoán output của `main` trong source. Giải thích nhánh code tạo từng giá trị, không dựa vào tốc độ goroutine.
4. **Tìm lỗi:** Hàm phân loại dùng `strings.HasPrefix(path,"modules/core/access")`. Đường dẫn `modules/core/accessory/a.go` cũng bị coi là access. Vì sao sai, và cần đổi điều kiện thế nào? Chỉ rõ nơi cần sửa và một test ngăn lỗi quay lại.

### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

```go
package main

import (
	"fmt"
	"strings"
)

func Owner(path string) string { panic("exercise not implemented") }
func main()                    { fmt.Println(Owner("modules/core/reporting/pb/reporting.proto")) }

var (
	_ = fmt.Sprint
	_ = strings.Split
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

Hàm cần viết: `func Owner(path string) string`.

Bạn có thể đối chiếu với [code đầy đủ và tests](BAI-HOC.md#solutions); các kiểu và hàm phụ nằm cùng file để bạn xem chúng phối hợp ra sao. Đoạn hàm dưới cần đặt trong package của ví dụ, vì vậy không chạy độc lập như chương trình nhỏ ở phần lý thuyết:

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


### Đáp án bài tập 2

**Câu hỏi:** Một lỗi trả tenant sai ở devices có nên chuyển ngay vào infra/pkg chỉ vì nhiều service dùng helper không?

Không nên chọn nơi sửa chỉ vì nhiều service đang gọi cùng helper. Lỗi tenant có thể nằm ở cách handler đọc danh tính hoặc chọn provider, nên cần lần từ request qua từng bước để tìm nơi đã quyết định sai. Nếu đưa quy tắc riêng của devices vào shared package, các caller khác có thể bị đổi hành vi dù không có cùng yêu cầu.

Test nên dùng danh tính tenant a và tài nguyên tenant b, rồi kiểm tra provider nào thực sự được gọi và dữ liệu nào được trả. Chỉ chuyển logic vào helper chung khi các caller cùng cần một quy tắc và test chứng minh chúng vẫn đúng. Bản đồ thư mục giúp tìm đường, còn nguồn danh tính và dữ liệu đi qua handler mới giúp xác định nguyên nhân.

### Đáp án bài tập 3 — Đoán kết quả

```text
reporting
```

Đường dẫn được tách thành các segment. Segment sau modules/core là reporting, nên Owner trả reporting. Hàm chỉ đọc chuỗi đường dẫn, không mở file.

### Đáp án bài tập 4 — Tìm lỗi

HasPrefix chỉ so đầu chuỗi nên access cũng khớp accessory. Tách đường dẫn bằng slash rồi so nguyên segment với access. Test cả access/a.go và accessory/a.go; trường hợp sau phải là unknown.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session071

go 1.25.0
```

#### `main.go`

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


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `main_test.go`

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


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
