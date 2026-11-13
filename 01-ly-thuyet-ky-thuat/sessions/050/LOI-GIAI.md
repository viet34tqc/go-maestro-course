# Session 050 — Lời giải: Benchmarking, profiling và fuzzing

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Hàm cần giữ nguyên tên, tham số và kiểu trả về sau:

```go
func Normalize(s string)string
```

Normalize chỉ cần ghép strings.TrimSpace và strings.ToLower theo thứ tự đó. Không xóa khoảng trắng ở giữa và không tự thêm bước kiểm tra ID, vì các việc ấy nằm ngoài yêu cầu. Chuỗi rỗng đi qua hai hàm vẫn rỗng.

Khi kiểm tra, giữ ví dụ cụ thể cho chuỗi thường, Unicode và khoảng trắng ở giữa. Fuzz kiểm tra các tính chất như áp dụng hai lần không đổi, còn benchmark đo trên dữ liệu cố định và ghi số lần cấp phát bằng ReportAllocs. Kết quả benchmark giúp so sánh cách viết, không tự trở thành cam kết độ trễ của toàn service.

```sh
GOWORK=off GOTOOLCHAIN=local go test -tags exercise ./exercises/b12
```

## Đáp án bài tập 2

Một hàm nhanh gấp đôi chỉ cải thiện phần thời gian mà hàm đó thực sự chiếm. Nếu phần lớn request đang chờ mạng hoặc DB, tốc độ endpoint có thể thay đổi rất ít. Cần profile workload thực tế trước khi kết luận hiệu quả tối ưu.

Fuzz kiểm tra làm hai lần không đổi sẽ không phát hiện được một implementation luôn trả rỗng. Test cố định như đầu vào Go phải cho go mới bắt lỗi đó. Đây là lý do cần cả test ví dụ và test tính chất, thay vì coi một trong hai là đủ.

## Đáp án dự đoán output

Chương trình in các dòng sau:

```text
điện thoại
true
```

TrimSpace bỏ khoảng trắng ngoài, ToLower đổi chữ thường và vẫn giữ dấu cách giữa hai từ. Áp dụng lại lên value không thay kết quả nên dòng so sánh là true.

## Đáp án tìm và sửa lỗi

Implementation luôn trả rỗng có thể qua test làm hai lần không đổi nhưng không giữ đúng dữ liệu. Thay bằng TrimSpace rồi ToLower. Một test với đầu vào có chữ và kết quả mong đợi cụ thể sẽ bắt lỗi này, bên cạnh các tính chất fuzz.

Bạn có thể đối chiếu [bài học](../050/BAI-HOC.md) và [code đầy đủ và tests](LOI-GIAI.md) để chọn trường hợp kiểm tra tương ứng.


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session050

go 1.25.0
```

### `main.go`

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


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `main_test.go`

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


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
