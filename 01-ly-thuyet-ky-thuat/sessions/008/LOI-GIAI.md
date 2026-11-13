# Session 008 — Lời giải: Strings, bytes, runes và Unicode

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

PrefixRunes từ chối n âm và chuỗi UTF-8 không hợp lệ trước khi tìm vị trí cắt. Trong vòng range, mỗi chỉ số i là đầu một rune, nên khi đã đếm đủ n rune, s[:i] cắt đúng trước rune tiếp theo. Nếu chuỗi có ít hơn hoặc đúng n rune, vòng lặp kết thúc và hàm trả nguyên chuỗi.

Cách này không cần chuyển toàn bộ chuỗi sang []rune, nhưng chỉ bảo đảm ranh giới mã Unicode. ParseLabel trong mã đầy đủ kiểm tra UTF-8, tách tên/cổng, kiểm tra mẫu ASCII và từng chữ số của cổng, rồi dùng ParseUint để kiểm tra miền số. Chỉ sau các bước đó nó mới trả tên viết thường và uint16.

Đoạn dưới tập trung vào function cần viết. Toàn bộ types, imports và tests có ở phần Code lời giải đầy đủ ngay trong file này.

```go
func PrefixRunes(s string, n int) (string, error) {
	if n < 0 || !utf8.ValidString(s) {
		return "", fmt.Errorf("invalid prefix input")
	}
	count := 0
	for i := range s {
		if count == n {
			return s[:i], nil
		}
		count++
	}
	return s, nil
}
```

## Đáp án bài tập 2

Một chữ người dùng nhìn thấy có thể gồm nhiều rune, ví dụ e đi cùng dấu sắc ghép hoặc một chuỗi emoji. PrefixRunes lấy một rune trong ví dụ e cộng dấu sắc có thể chỉ trả e và bỏ dấu. Nếu yêu cầu là không cắt dở ký tự hiển thị, cần thêm cách phân chia cụm ký tự và quy tắc chuẩn hóa phù hợp.

Với dấu : cố định, strings.Cut làm rõ thao tác tách mà không cần diễn đạt nó bằng regex. Regex vẫn hữu ích khi kiểm tra toàn bộ phần tên theo một mẫu cho phép. Hai công cụ giải hai phần khác nhau của bài; chọn công cụ đơn giản cho từng phần giúp người đọc theo dõi quy tắc dễ hơn.


## Đáp án bài tập 3 (đoán kết quả)

Hai dòng kết quả là `3 2` và `0:U+0041 1:U+00E9 `; dòng thứ hai có một khoảng trắng cuối. Len đếm ba byte của Aé, còn RuneCountInString đếm hai mã Unicode. Chữ A dùng một byte, còn é dùng hai byte.

Các chỉ số 0 và 1 mà range trả về là vị trí byte nơi mỗi rune bắt đầu, không phải một phép đếm mới theo số rune. Printf còn in dấu cách sau từng mục nên dòng đó có khoảng trắng cuối trước khi Println xuống dòng. Sự khác nhau giữa byte và rune quyết định nơi cắt chuỗi an toàn.

## Đáp án bài tập 4 (tìm lỗi)

Đoạn sai in false vì byte đầu tiên của ệ chưa đủ tạo mã UTF-8 hoàn chỉnh. S[:1] cắt theo byte, không theo rune, nên nó lấy dở một mã Unicode. Chuỗi tạo ra vẫn là một string Go nhưng không còn là UTF-8 hợp lệ.

Hãy tìm vị trí bắt đầu rune kế tiếp rồi cắt, như PrefixRunes đã làm, hoặc chuyển sang []rune nếu chấp nhận cấp phát bộ nhớ. Dù kết quả đã hợp lệ UTF-8, cắt đúng một rune vẫn có thể tách dấu ghép khỏi chữ. Nếu giao diện cần giữ nguyên ký tự nhìn thấy, yêu cầu phải rộng hơn PrefixRunes.

Một cách sửa cụ thể là:

```go
s := "ệx"
head, err := PrefixRunes(s, 1)
fmt.Println(head, err, utf8.ValidString(head)) // ệ <nil> true
```

Bạn có thể chạy các test trong phần tests của [bài học](../008/BAI-HOC.md) để đối chiếu kết quả.


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session008

go 1.25.0
```

### `reference.go`

```go
// Package a23 demonstrates Strings, byte, rune, UTF-8 và parsing.
package a23

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

var labelPattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]*$`)

func ParseLabel(raw string) (string, uint16, error) {
	if !utf8.ValidString(raw) {
		return "", 0, fmt.Errorf("invalid UTF-8")
	}
	name, port, ok := strings.Cut(strings.TrimSpace(raw), ":")
	if !ok || !labelPattern.MatchString(name) {
		return "", 0, fmt.Errorf("invalid label")
	}
	for _, c := range port {
		if c < '0' || c > '9' {
			return "", 0, fmt.Errorf("invalid decimal port")
		}
	}
	n, err := strconv.ParseUint(port, 10, 16)
	if err != nil || n == 0 {
		return "", 0, fmt.Errorf("invalid port %q", port)
	}
	return strings.ToLower(name), uint16(n), nil
}
func PrefixRunes(s string, n int) (string, error) {
	if n < 0 || !utf8.ValidString(s) {
		return "", fmt.Errorf("invalid prefix input")
	}
	count := 0
	for i := range s {
		if count == n {
			return s[:i], nil
		}
		count++
	}
	return s, nil
}
```


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `reference_test.go`

```go
package a23

import (
	"fmt"
	"testing"
	"unicode/utf8"
)

func TestText(t *testing.T) {
	name, port, err := ParseLabel("  Edge_1:00443\n")
	if err != nil || name != "edge_1" || port != 443 {
		t.Fatal(name, port, err)
	}
	for _, s := range []string{"a:0", "a:65536", "a:+80", "a: 80", "a:80:x", "1a:80", "é:80", "a:", string([]byte{255}) + ":80"} {
		if _, _, err := ParseLabel(s); err == nil {
			t.Errorf("accepted %q", s)
		}
	}
	for _, tc := range []struct {
		s    string
		n    int
		want string
	}{{"Việt", 2, "Vi"}, {"éx", 1, "é"}, {"abc", 0, ""}, {"abc", 9, "abc"}, {"", 2, ""}, {"e\u0301", 1, "e"}} {
		got, err := PrefixRunes(tc.s, tc.n)
		if err != nil || got != tc.want {
			t.Fatal(tc, got, err)
		}
	}
	for _, tc := range []struct {
		s string
		n int
	}{{"a", -1}, {string([]byte{255}), 1}} {
		if _, err := PrefixRunes(tc.s, tc.n); err == nil {
			t.Fatal(tc)
		}
	}
}

func Example() {
	name, port, _ := ParseLabel(" Edge_1:443 ")
	head, _ := PrefixRunes("Việt Nam", 4)
	fmt.Println(name, port, head)
	fmt.Println(len("ệ"), utf8.RuneCountInString("ệ"))
	// Output:
	// edge_1 443 Việt
	// 3 1
}
```


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
