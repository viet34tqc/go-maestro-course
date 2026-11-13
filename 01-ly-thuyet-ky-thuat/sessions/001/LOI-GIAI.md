# Session 001 — Lời giải: Syntax, scope và control flow

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Summarize tạo Summary với FirstUp=-1 trước khi duyệt input. Mỗi chuỗi đi qua switch để tăng đúng một bộ đếm: Up cho "up", Down cho "down", còn lại là Unknown. Khi gặp "up", hàm chỉ lưu chỉ số nếu FirstUp vẫn bằng -1, nên lần xuất hiện đầu không bị ghi đè.

Vòng lặp chỉ đọc statuses và cập nhật result, không gán lại phần tử đầu vào. Với slice nil hoặc rỗng, không có lượt lặp nào nên các bộ đếm giữ 0 và FirstUp giữ -1. Như vậy cùng một khởi tạo đã mô tả đúng cả trường hợp chưa có dữ liệu lẫn chưa tìm thấy up.

Đoạn dưới tập trung vào function cần viết. Toàn bộ types, imports và tests có ở phần Code lời giải đầy đủ ngay trong file này.

```go
func Summarize(statuses []string) Summary {
	result := Summary{FirstUp: -1}
	for i, state := range statuses {
		switch state {
		case "up":
			result.Up++
			if result.FirstUp == -1 {
				result.FirstUp = i
			}
		case "down":
			result.Down++
		default:
			result.Unknown++
		}
	}
	return result
}
```

## Đáp án bài tập 2

Gọi ToLower ngay trong Summarize sẽ làm "UP" được tính như "up", khác quy tắc mà bài đang yêu cầu. Nếu hệ thống sau này cho phép nhiều cách viết cùng nghĩa, bạn có thể thêm bước chuẩn hóa riêng với test diễn tả thay đổi đó. Không nên để một hàm đếm âm thầm thay ý nghĩa dữ liệu.

Switch phù hợp với ba nhóm đã biết vì nhánh mặc định thể hiện rõ Unknown. Map phù hợp hơn khi nhóm có thể thay đổi, nhưng không tự loại bỏ việc kiểm tra dữ liệu. FirstUp dùng -1 để bên gọi không nhầm chưa tìm được với kết quả ở vị trí 0.


## Đáp án bài tập 3 (đoán kết quả)

Chương trình in hai dòng là `2` và `02 7`. Trong if, cú pháp x := 2 tạo một biến x riêng chỉ dùng trong khối ấy, nên dòng Println đầu in 2. Biến x bên ngoài không bị gán lại và vẫn giữ 7.

Trong vòng lặp, continue bỏ lượt i=1 trước khi tới Print. Hai lượt còn lại gọi Print với 0 rồi 2 nên tạo phần chữ 02 trên cùng dòng; Println cuối mới thêm khoảng trắng và số 7. Vì vậy không có một dòng riêng cho từng chỉ số.

## Đáp án bài tập 4 (tìm lỗi)

Đoạn sai in -1 vì first := i trong if khai báo một biến first mới ở khối con. Biến first bên ngoài, là biến được Println sử dụng, chưa từng được gán lại nên vẫn giữ -1. Để sửa, bạn cần dùng first = i nhằm cập nhật biến đã có.

Nếu mục tiêu là vị trí up đầu tiên, còn cần điều kiện first == -1 trước khi gán; nếu không, một up xuất hiện sau có thể ghi đè vị trí cũ. Sau khi đổi sang phép gán, dòng _ = first dùng để tránh lỗi biến không dùng trong đoạn sai không còn cần thiết.

Một cách sửa cụ thể là:

```go
first := -1
for i, state := range []string{"up", "down"} {
    if state == "up" && first == -1 { first = i }
}
fmt.Println(first) // 0
```

Bạn có thể chạy các test trong phần tests của [bài học](../001/BAI-HOC.md) để đối chiếu kết quả.


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session001

go 1.25.0
```

### `reference.go`

```go
// Package a17 demonstrates Syntax, variables, scope và control flow.
package a17

type Summary struct {
	Up, Down, Unknown int
	FirstUp           int
}

func Summarize(statuses []string) Summary {
	result := Summary{FirstUp: -1}
	for i, state := range statuses {
		switch state {
		case "up":
			result.Up++
			if result.FirstUp == -1 {
				result.FirstUp = i
			}
		case "down":
			result.Down++
		default:
			result.Unknown++
		}
	}
	return result
}
```


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `reference_test.go`

```go
package a17

import (
	"fmt"
	"testing"
)

func TestSummary(t *testing.T) {
	cases := []struct {
		in   []string
		want Summary
	}{
		{nil, Summary{FirstUp: -1}}, {[]string{}, Summary{FirstUp: -1}},
		{[]string{"down", "up", "UP", "up", ""}, Summary{Up: 2, Down: 1, Unknown: 2, FirstUp: 1}},
		{[]string{"up"}, Summary{Up: 1, FirstUp: 0}},
	}
	for _, tc := range cases {
		if got := Summarize(tc.in); got != tc.want {
			t.Errorf("%v: got %+v want %+v", tc.in, got, tc.want)
		}
	}
}

func Example() {
	s := Summarize([]string{"down", "up", "unknown", "up"})
	fmt.Println(s.Up, s.Down, s.Unknown, s.FirstUp)
	// Output:
	// 2 1 1 1
}

func TestDoesNotMutateInput(t *testing.T) {
	in := []string{"UP", "up", "down"}
	Summarize(in)
	if in[0] != "UP" || in[1] != "up" || in[2] != "down" {
		t.Fatal("input changed", in)
	}
}
```


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
