# Session 052 — Ports, adapters và anti-corruption layer

**Nhóm:** Architecture và nâng cao. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Bạn sẽ viết một mapper chuyển dữ liệu provider thành Device mà không làm mất khác biệt giữa tốc độ bằng 0 và tốc độ không đọc được. Từ đó, bạn có thể giải thích adapter đang bảo vệ phần nghiệp vụ khỏi những cách biểu diễn riêng của upstream như thế nào.

## 2. Fundamental concepts

Giả sử một màn hình cần tốc độ đường truyền, nhưng provider A trả chuỗi "100" còn provider B dùng tên field và đơn vị khác. Nếu handler xử lý trực tiếp từng payload, mỗi lần upstream đổi cách trả dữ liệu sẽ làm nhiều nơi phải sửa. Port là interface nhỏ diễn tả việc ứng dụng cần, chẳng hạn đọc một Device. Adapter là phần gọi provider rồi đổi dữ liệu về kiểu mà ứng dụng đã chọn.

Lớp chuyển đổi này cần giữ ý nghĩa dữ liệu, không chỉ đổi tên field cho khớp. Trong lab, rate là chuỗi số nguyên theo Mbps và Device giữ nó thành số nguyên không âm. Chuỗi "0" nghĩa là tốc độ đã biết bằng 0, còn "unknown" nghĩa là không đọc được tốc độ; biến cả hai thành 0 sẽ làm UI đưa ra kết luận sai. Nếu upstream dùng Kbps, adapter phải đổi đơn vị theo tài liệu, kiểm tra làm tròn và tràn số thay vì đoán từ độ lớn con số.

Chương trình sau tách riêng cơ chế vừa giải thích để bạn theo dõi được dữ liệu trước và sau khi xử lý. Đây là chương trình Go độc lập, chỉ dùng standard library:

## 3. Mental model

Port mô tả điều ứng dụng cần; adapter chuyển nhu cầu đó thành lời gọi tới hệ thống bên ngoài. Mapping giữ định dạng hoặc lỗi đặc thù của provider khỏi lan khắp business code.

## 4. Worked examples

```go
package main

import (
	"fmt"
	"strconv"
)

func main() {
	for _, raw := range []string{"100", "0", "unknown"} {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 0 {
			fmt.Println("invalid")
			continue
		}
		fmt.Println(n)
	}
}

// Output:
// 100
// 0
// invalid
```

Chương trình in 100 và 0 vì hai chuỗi đầu đọc được thành số hợp lệ. Với unknown, nó in invalid thay vì trả số 0 mặc định, nhờ vậy người gọi còn phân biệt được dữ liệu bằng không với dữ liệu bị lỗi. Bài tập còn kiểm tra ID, vì một tốc độ đúng nhưng không biết thuộc thiết bị nào vẫn chưa tạo được Device hợp lệ. Interface dùng chung chỉ thống nhất cách gọi; vẫn cần test mẫu dữ liệu của từng provider để biết chúng giữ cùng cách hiểu hay không.

## 5. Why & Trade-offs

Adapter đặc biệt có ích khi sản phẩm dùng nhiều provider hoặc đang thay upstream. Nhóm phát triển phải duy trì mapping và dữ liệu mẫu cho từng nguồn, nhưng đổi lại handler không phải hiểu mọi tên field, đơn vị và lỗi riêng. Khi một quy tắc chuyển đổi chưa rõ, cần đối chiếu API và người dùng dữ liệu trước; đoán cho ra một giá trị có thể nguy hiểm hơn báo rằng dữ liệu chưa hợp lệ.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu gốc cho khái niệm của bài](https://go.dev/doc/effective_go#interfaces_and_types).
- [Go standard library](https://pkg.go.dev/std) cho các hàm dùng trong ví dụ.

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết code:** hoàn thành `func MapDevice(raw UpstreamDevice) (Device, error)` trong khung code bên dưới. Giữ nguyên tên hàm, tham số, kiểu trả về và tests. MapDevice chỉ tạo Device khi ID có giá trị và rate đọc được thành số nguyên không âm. Số 0 vẫn hợp lệ; số âm, chuỗi không phải số hoặc ID thiếu đều phải dẫn tới lỗi.
2. **Giải thích:** Provider A trả rate="unknown", provider B trả 0. Có được normalize cả hai thành zero để UI đơn giản hơn? Cho một ví dụ cụ thể và cách kiểm tra.

### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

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
	panic("exercise not implemented")
}

func main() { d, err := MapDevice(UpstreamDevice{"r1", "100"}); fmt.Println(d, err) }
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

Hàm cần viết: `func MapDevice(raw UpstreamDevice) (Device, error)`.

Bạn có thể đối chiếu với [code đầy đủ và tests](BAI-HOC.md#solutions); các kiểu và hàm phụ nằm cùng file để bạn xem chúng phối hợp ra sao. Đoạn hàm dưới cần đặt trong package của ví dụ, vì vậy không chạy độc lập như chương trình nhỏ ở phần lý thuyết:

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


### Đáp án bài tập 2

**Tình huống:** Provider A trả rate="unknown", provider B trả 0. Có được normalize cả hai thành zero để UI đơn giản hơn?

Không nên gộp hai kết quả chỉ để UI đỡ xử lý, vì chúng nói hai điều khác nhau về thiết bị. Rate bằng 0 là một giá trị đã biết, còn unknown cho biết provider chưa cung cấp được giá trị đáng tin. Nếu đổi unknown thành 0, UI có thể kết luận đường truyền không có tốc độ dù thực tế chỉ là chưa có dữ liệu.

Mapper của bài vì thế nhận chuỗi 0 và trả lỗi với unknown. Nếu sản phẩm muốn hiển thị cả hai trường hợp mà không báo lỗi cả response, hãy bổ sung giá trị tùy chọn hoặc trạng thái chưa biết rồi thống nhất với client. Test riêng 0, unknown, số âm và ID thiếu để tránh một lần đơn giản hóa mapping làm mất khác biệt này.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session052

go 1.25.0
```

#### `main.go`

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


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `main_test.go`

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


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
