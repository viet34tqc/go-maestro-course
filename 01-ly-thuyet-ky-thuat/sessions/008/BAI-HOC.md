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

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

[Go official: strings](https://go.dev/blog/strings); [Go official: strings@go1.25.0](https://pkg.go.dev/strings@go1.25.0); [Go official: strconv@go1.25.0](https://pkg.go.dev/strconv@go1.25.0); [Go official: regexp@go1.25.0](https://pkg.go.dev/regexp@go1.25.0).
