# Session 008 — Strings, bytes, runes và Unicode

**Nhóm:** Nền tảng. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Sau bài học này, bạn sẽ biết cách phân biệt byte với rune. Bạn cũng sẽ biết cách kiểm tra nhãn và cắt chuỗi mà không làm hỏng UTF-8.

## 2. Fundamental concepts

String trong Go là dãy byte và không được sửa trực tiếp từng byte. Khi dãy byte ấy dùng UTF-8, một mã Unicode có thể cần một hoặc nhiều byte để biểu diễn. Rune là tên kiểu thường dùng cho một mã Unicode, nên len(string) đếm byte còn các hàm đếm rune trả một con số có ý nghĩa khác.

Range trên string trả vị trí tính bằng byte và rune đã được giải mã tại vị trí ấy. Vì vậy chỉ số của range không nhất thiết tăng đều từng 1 nếu chuỗi có chữ nhiều byte. Cắt string ở một vị trí byte bất kỳ có thể lấy một phần dở dang của rune và tạo chuỗi UTF-8 không hợp lệ.

Ngay cả khi cắt đúng rune, bạn vẫn có thể tách một ký tự mà người dùng nhìn thấy. Chẳng hạn chữ e và dấu sắc ghép là hai mã Unicode nhưng có thể hiển thị như một chữ. PrefixRunes chỉ hứa cắt theo số mã Unicode, không hứa xử lý trọn mọi cụm chữ hay chuỗi emoji trên giao diện.

Chương trình sau dùng Aé để so số byte với số rune và in chỉ số mà range trả về. Sau đó nó cố ý lấy một byte đầu của chữ ệ để kiểm tra UTF-8. Bạn hãy theo dõi nơi bắt đầu từng rune thay vì giả định mỗi chữ đều dài một byte.

## 3. Mental model

Một chuỗi UTF-8 có thể có số bytes khác số runes. Hãy chọn đơn vị cần xử lý trước: truyền qua mạng thường quan tâm bytes, còn duyệt code points dùng runes; một ký tự người dùng nhìn thấy vẫn có thể gồm nhiều runes.

## 4. Worked examples

```go
package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	s := "Aé"
	fmt.Println(len(s), utf8.RuneCountInString(s))
	for i, r := range s {
		if i > 0 {
			fmt.Print(" ")
		}
		fmt.Printf("%d:%U", i, r)
	}
	fmt.Println()
	fmt.Println(utf8.ValidString("ệx"[:1]))
}

// Output:
// 3 2
// 0:U+0041 1:U+00E9
// false
```

Aé có ba byte nhưng chỉ hai rune: A dùng một byte còn é dùng hai byte. Range trả vị trí 0 và 1 vì đó là các vị trí byte bắt đầu hai rune. Chuỗi "ệx"[:1] chỉ giữ một phần mã hóa của ệ nên utf8.ValidString trả false, cho thấy cắt theo byte có thể phá dữ liệu.

Đoạn bổ sung dùng chữ e kèm một dấu sắc ghép bằng mã Unicode riêng. RuneCountInString trả 2 dù khi hiển thị người đọc có thể thấy một chữ có dấu. Bạn đặt đoạn này trong main với import fmt và unicode/utf8 để hiểu giới hạn của việc đếm rune.

```go
s := "e\u0301"
fmt.Println(utf8.RuneCountInString(s)) // 2 dù nhìn như một chữ có dấu
```

## 5. Why & Trade-offs

ParseLabel có quy tắc tên ASCII riêng, không phải quy tắc chung cho mọi tên Unicode. Nó chỉ bỏ khoảng trắng ngoài cùng, kiểm tra tên bắt đầu bằng chữ rồi theo sau bằng chữ/số/_/-, sau đó kiểm tra dấu : và cổng chỉ gồm chữ số. Việc chuẩn hóa tên về chữ thường diễn ra sau khi dữ liệu đã qua kiểm tra.

Strings.Cut phù hợp khi muốn tách tại một dấu ngăn cố định và nhìn rõ hai phần của chuỗi. Regex hữu ích để kiểm tra một mẫu như toàn bộ tên ASCII, nhưng cần neo đầu/cuối và tránh nhận nhầm một đoạn con. Với giao diện cần giữ nguyên ký tự nhìn thấy, bạn còn cần quy tắc tách cụm ký tự ngoài khả năng của PrefixRunes.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

[Go official: strings](https://go.dev/blog/strings); [Go official: strings@go1.25.0](https://pkg.go.dev/strings@go1.25.0); [Go official: strconv@go1.25.0](https://pkg.go.dev/strconv@go1.25.0); [Go official: regexp@go1.25.0](https://pkg.go.dev/regexp@go1.25.0).

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết mã:** Bạn hãy viết ParseLabel theo quy tắc sau: bỏ khoảng trắng ngoài cùng, nhận tên ASCII bắt đầu bằng chữ, sau đó chỉ có chữ/số/_/-, rồi đến dấu : và cổng chỉ gồm chữ số trong miền 1..65535. Khi thành công, tên được chuyển thành chữ thường. Nếu đầu vào có UTF-8 không hợp lệ, hàm cần trả lỗi thay vì tiếp tục phân tích dữ liệu.

   PrefixRunes cần trả tối đa n mã Unicode của chuỗi. Nếu n âm hoặc chuỗi không phải UTF-8 hợp lệ, hàm phải báo lỗi. Bài chỉ yêu cầu cắt theo rune; bạn không cần hứa rằng kết quả giữ trọn mọi cụm ký tự nhìn thấy trên màn hình.
2. **Giải thích:** Sau khi thử viết mã, hãy trả lời các câu hỏi sau và chỉ rõ điều gì trong cách hoạt động của Go dẫn đến kết quả đó. Vì sao cắt theo rune vẫn có thể tách một ký tự nhìn thấy? Khi nào strings.Cut dễ hiểu hơn regex?
3. **Đoán kết quả:** Trước khi chạy, bạn hãy ghi từng dòng mà đoạn mã sẽ in ra và giải thích vì sao. Đoạn này sử dụng các import và kiểu dữ liệu của bài, nên cần đặt trong ngữ cảnh đã có những khai báo ấy.

```go
s := "Aé"
fmt.Println(len(s), utf8.RuneCountInString(s))
for i, r := range s { fmt.Printf("%d:%U ",i,r) }
fmt.Println()
```

4. **Tìm lỗi:** Đoạn dưới được viết sai có chủ ý. Bạn hãy nêu một đầu vào làm lỗi xuất hiện, giải thích câu lệnh nào gây lỗi, rồi đề xuất cách sửa vẫn giữ đúng yêu cầu của bài.

```go
s := "ệx"
head := s[:1]
fmt.Println(utf8.ValidString(head))
```



### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

```go
// Package a23 contains the student exercise.
package a23

func ParseLabel(raw string) (string, uint16, error) {
	panic("exercise not implemented")
}
func PrefixRunes(s string, n int) (string, error) {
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

### Đáp án bài tập 2

Một chữ người dùng nhìn thấy có thể gồm nhiều rune, ví dụ e đi cùng dấu sắc ghép hoặc một chuỗi emoji. PrefixRunes lấy một rune trong ví dụ e cộng dấu sắc có thể chỉ trả e và bỏ dấu. Nếu yêu cầu là không cắt dở ký tự hiển thị, cần thêm cách phân chia cụm ký tự và quy tắc chuẩn hóa phù hợp.

Với dấu : cố định, strings.Cut làm rõ thao tác tách mà không cần diễn đạt nó bằng regex. Regex vẫn hữu ích khi kiểm tra toàn bộ phần tên theo một mẫu cho phép. Hai công cụ giải hai phần khác nhau của bài; chọn công cụ đơn giản cho từng phần giúp người đọc theo dõi quy tắc dễ hơn.


### Đáp án bài tập 3 (đoán kết quả)

Hai dòng kết quả là `3 2` và `0:U+0041 1:U+00E9 `; dòng thứ hai có một khoảng trắng cuối. Len đếm ba byte của Aé, còn RuneCountInString đếm hai mã Unicode. Chữ A dùng một byte, còn é dùng hai byte.

Các chỉ số 0 và 1 mà range trả về là vị trí byte nơi mỗi rune bắt đầu, không phải một phép đếm mới theo số rune. Printf còn in dấu cách sau từng mục nên dòng đó có khoảng trắng cuối trước khi Println xuống dòng. Sự khác nhau giữa byte và rune quyết định nơi cắt chuỗi an toàn.

### Đáp án bài tập 4 (tìm lỗi)

Đoạn sai in false vì byte đầu tiên của ệ chưa đủ tạo mã UTF-8 hoàn chỉnh. S[:1] cắt theo byte, không theo rune, nên nó lấy dở một mã Unicode. Chuỗi tạo ra vẫn là một string Go nhưng không còn là UTF-8 hợp lệ.

Hãy tìm vị trí bắt đầu rune kế tiếp rồi cắt, như PrefixRunes đã làm, hoặc chuyển sang []rune nếu chấp nhận cấp phát bộ nhớ. Dù kết quả đã hợp lệ UTF-8, cắt đúng một rune vẫn có thể tách dấu ghép khỏi chữ. Nếu giao diện cần giữ nguyên ký tự nhìn thấy, yêu cầu phải rộng hơn PrefixRunes.

Một cách sửa cụ thể là:

```go
s := "ệx"
head, err := PrefixRunes(s, 1)
fmt.Println(head, err, utf8.ValidString(head)) // ệ <nil> true
```

Bạn có thể chạy các test trong phần tests của [bài học](../008/BAI-HOC.md) để đối chiếu kết quả.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session008

go 1.25.0
```

#### `reference.go`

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


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `reference_test.go`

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


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
