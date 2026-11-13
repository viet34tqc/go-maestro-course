# Session 050 — Benchmarking, profiling và fuzzing

**Nhóm:** Backend thường dùng. Bạn nên đọc trước [Session 049](../049/BAI-HOC.md). Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Qua bài này, bạn sẽ viết được `Normalize` và giải thích vì sao các bước xử lý được đặt theo thứ tự đó. Bạn cũng sẽ dùng ví dụ và test để phân biệt kết quả đúng với những lỗi thường gặp khi áp dụng kỹ thuật này.

## 2. Fundamental concepts

Trước khi tối ưu một hàm, cần biết nó đang cho kết quả đúng và có thực sự chiếm nhiều thời gian hay không. Benchmark đo chi phí của một tác vụ lặp lại; profile giúp tìm nơi chương trình dành thời gian hoặc bộ nhớ. Fuzzing tạo nhiều đầu vào để thử những trường hợp ta chưa nghĩ tới.

Ví dụ đầu chuẩn hóa một chuỗi tên bằng cách bỏ khoảng trắng ngoài và đổi chữ thường. Nó còn kiểm tra một tính chất: áp dụng cùng phép chuẩn hóa lần nữa không làm thay đổi kết quả.

## 3. Mental model

Benchmark đo một workload cụ thể, còn profile cho biết chi phí tập trung ở đâu. Hãy đo trước khi tối ưu và kiểm tra workload có giống tình huống bạn muốn cải thiện không.

## 4. Worked examples

```go
package main

import (
	"fmt"
	"strings"
)

func normalize(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}
func main() {
	value := normalize("  ĐIỆN Thoại  ")
	fmt.Println(value)
	fmt.Println(normalize(value) == value)
}

// Output:
// điện thoại
// true
```

strings.TrimSpace bỏ khoảng trắng Unicode ở hai đầu, rồi strings.ToLower đổi chữ hoa thành chữ thường. Vì vậy đầu vào có ĐIỆN Thoại và khoảng trắng ngoài cho kết quả điện thoại, trong khi dấu cách giữa hai từ được giữ. Dòng so sánh tiếp theo in true vì value đã ở dạng mà normalize tạo ra.

Tính chất làm hai lần không đổi rất hữu ích cho fuzz, nhưng nó chưa đủ chứng minh hàm đúng. Một hàm luôn trả rỗng cũng thỏa tính chất đó. Vì vậy cần kết hợp các ví dụ có kết quả mong đợi cụ thể với test tính chất.

Ví dụ thứ hai: Một hàm luôn trả chuỗi rỗng vẫn thỏa tính chất làm hai lần không đổi. Test cụ thể như Normalize(" Go ") phải ra go sẽ phát hiện ngay việc mất dữ liệu đó. Unicode lowercasing cũng không có nghĩa hàm đã thực hiện chuẩn hóa NFC hoặc xử lý chữ theo mọi locale.

## 5. Why & Trade-offs

Chỉ tối ưu sau khi có test bảo vệ kết quả và profile cho thấy phần mã đáng quan tâm. Benchmark cục bộ không thay load test và không tự trở thành cam kết thời gian phản hồi. Hãy giữ workload đo cố định, quan sát cấp phát và tránh đặt ngưỡng tốc độ khiến test thất bại chỉ vì tải máy thay đổi.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu Go về chủ đề này](https://go.dev/doc/security/fuzz/)
- [Các lệnh go](https://pkg.go.dev/cmd/go)

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

#### Bài tập 1 — Viết mã

Viết function theo tên, parameters và return types đã cho:

```go
func Normalize(s string) string
```

Hãy giữ các hành vi sau khi triển khai:

- Normalize phải bỏ khoảng trắng Unicode ở đầu/cuối rồi đổi chữ thường Unicode. Khoảng trắng giữa các từ phải được giữ, còn chuỗi rỗng vẫn là rỗng.
- Không tự bổ sung chuẩn hóa NFC hoặc kiểm tra ID vì đây không phải yêu cầu của hàm.
- Giữ các test kết quả cụ thể, các tính chất fuzz và benchmark ở trạng thái chạy được để kiểm tra đúng hành vi và đo chi phí.


#### Bài tập 2 — Giải thích

Tối ưu một hàm nhanh gấp đôi có làm cả dịch vụ nhanh gấp đôi không? Fuzz kiểm tra làm hai lần cho cùng kết quả có phát hiện được hàm luôn trả chuỗi rỗng không?

Hãy giải thích bằng một tình huống cụ thể: dữ liệu hoặc công việc nào bị ảnh hưởng, rồi bạn sẽ kiểm tra điều gì để phát hiện vấn đề. So sánh với [đáp án](../050/BAI-HOC.md#solutions) sau khi tự trả lời.

#### Dự đoán output

Hãy quay lại chương trình độc lập trong mục Worked examples của bài học và tự viết ra các dòng kết quả trước khi chạy. Với mỗi dòng, chỉ rõ giá trị nào đã đi qua phép xử lý nào; sau đó mới chạy chương trình để đối chiếu.

#### Tìm và sửa lỗi

Đoạn sau cố ý có lỗi và chỉ là phần trích để bạn phân tích. Hãy tìm tình huống làm nó trả sai kết quả hoặc dùng tài nguyên sai, rồi đề xuất sửa ở đâu. Cuối cùng, nêu một test đủ cụ thể để lỗi đó không quay lại.

```go
func Normalize(s string) string { return "" }
```

### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

```go
// Starter: implement the target function; supporting code is provided.
package main

import (
	"fmt"
)

// Normalize lowercases Unicode and trims surrounding Unicode whitespace.
func Normalize(s string) string { panic("exercise not implemented") }
func main()                     { fmt.Printf("%q\n", Normalize(" Device-A ")) }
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

Hàm cần giữ nguyên tên, tham số và kiểu trả về sau:

```go
func Normalize(s string)string
```

Normalize chỉ cần ghép strings.TrimSpace và strings.ToLower theo thứ tự đó. Không xóa khoảng trắng ở giữa và không tự thêm bước kiểm tra ID, vì các việc ấy nằm ngoài yêu cầu. Chuỗi rỗng đi qua hai hàm vẫn rỗng.

Khi kiểm tra, giữ ví dụ cụ thể cho chuỗi thường, Unicode và khoảng trắng ở giữa. Fuzz kiểm tra các tính chất như áp dụng hai lần không đổi, còn benchmark đo trên dữ liệu cố định và ghi số lần cấp phát bằng ReportAllocs. Kết quả benchmark giúp so sánh cách viết, không tự trở thành cam kết độ trễ của toàn service.

```sh
GOWORK=off GOTOOLCHAIN=local go test -tags exercise ./exercises/b12
```

### Đáp án bài tập 2

Một hàm nhanh gấp đôi chỉ cải thiện phần thời gian mà hàm đó thực sự chiếm. Nếu phần lớn request đang chờ mạng hoặc DB, tốc độ endpoint có thể thay đổi rất ít. Cần profile workload thực tế trước khi kết luận hiệu quả tối ưu.

Fuzz kiểm tra làm hai lần không đổi sẽ không phát hiện được một implementation luôn trả rỗng. Test cố định như đầu vào Go phải cho go mới bắt lỗi đó. Đây là lý do cần cả test ví dụ và test tính chất, thay vì coi một trong hai là đủ.

### Đáp án dự đoán output

Chương trình in các dòng sau:

```text
điện thoại
true
```

TrimSpace bỏ khoảng trắng ngoài, ToLower đổi chữ thường và vẫn giữ dấu cách giữa hai từ. Áp dụng lại lên value không thay kết quả nên dòng so sánh là true.

### Đáp án tìm và sửa lỗi

Implementation luôn trả rỗng có thể qua test làm hai lần không đổi nhưng không giữ đúng dữ liệu. Thay bằng TrimSpace rồi ToLower. Một test với đầu vào có chữ và kết quả mong đợi cụ thể sẽ bắt lỗi này, bên cạnh các tính chất fuzz.

Bạn có thể đối chiếu [bài học](../050/BAI-HOC.md) và [code đầy đủ và tests](BAI-HOC.md#solutions) để chọn trường hợp kiểm tra tương ứng.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session050

go 1.25.0
```

#### `main.go`

```go
package main

import (
	"fmt"
	"strings"
)

// Normalize lowercases Unicode and trims surrounding Unicode whitespace.
func Normalize(s string) string { return strings.TrimSpace(strings.ToLower(s)) }
func main()                     { fmt.Printf("%q\n", Normalize(" Device-A ")) }
```


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `main_test.go`

```go
package main

import (
	"strings"
	"testing"
)

func TestNormalize(t *testing.T) {
	for _, tc := range []struct{ in, want string }{{" Device-A ", "device-a"}, {"", ""}, {"\tABC\n", "abc"}, {"  ĐIỆN ", "điện"}, {"a b", "a b"}} {
		if got := Normalize(tc.in); got != tc.want {
			t.Fatalf("%q got %q", tc.in, got)
		}
	}
}

var result string

func BenchmarkNormalize(b *testing.B) {
	s := " Device-" + strings.Repeat("A", 128) + " "
	b.ReportAllocs()
	for b.Loop() {
		result = Normalize(s)
	}
}
func FuzzNormalize(f *testing.F) {
	for _, s := range []string{" Device-A ", "", "ĐIỆN", "\xff"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		got := Normalize(s)
		if Normalize(got) != got {
			t.Fatalf("not idempotent %q", got)
		}
		if strings.TrimSpace(got) != got {
			t.Fatalf("not trimmed %q", got)
		}
	})
}
```


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
