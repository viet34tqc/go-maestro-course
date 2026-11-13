# Session 046 — Bài tập: Embedded resources, locales và fallback

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

### Bài tập 1 — Viết mã

Viết function theo tên, parameters và return types đã cho:

```go
func Translate(lang, key, name string) (string, error)
```

Hãy giữ các hành vi sau khi triển khai:

- Đóng gói assets/*.json bằng embed khi build. Chỉ chọn en hoặc vi; ngôn ngữ khác dùng en, không được dùng đầu vào tùy ý làm đường dẫn tệp.
- Nếu vi thiếu một key, thử key đó trong en. Nếu cả hai đều thiếu thì trả lỗi bọc ErrMissing; nếu tìm thấy thì thay mọi {name} bằng tên được truyền vào.
- Không đọc tệp theo thư mục chạy của tiến trình. Khi chép mã sang nơi khác để build, cần giữ cả thư mục assets cạnh mã nguồn.


### Bài tập 2 — Giải thích

Vì sao os.ReadFile("locales/en.json") chạy được trên máy dev nhưng lỗi khi chạy binary từ /tmp? Sửa JSON cạnh binary có cập nhật dữ liệu đã embed không?

Hãy giải thích bằng một tình huống cụ thể: dữ liệu hoặc công việc nào bị ảnh hưởng, rồi bạn sẽ kiểm tra điều gì để phát hiện vấn đề. So sánh với [đáp án](../046/LOI-GIAI.md) sau khi tự trả lời.

### Dự đoán output

Trước khi chạy đoạn dưới trong package của ví dụ, hãy viết ra từng dòng mà bạn nghĩ chương trình sẽ in. Giải thích kết quả dựa vào giá trị và thứ tự gọi hàm, thay vì đoán theo tốc độ chạy.

```go
text, err := Translate("fr", "hello", "An")
fmt.Println(text, err)
_, err = Translate("vi", "absent", "")
fmt.Println(errors.Is(err, ErrMissing))
```

### Tìm và sửa lỗi

Đoạn sau cố ý có lỗi và chỉ là phần trích để bạn phân tích. Hãy tìm tình huống làm nó trả sai kết quả hoặc dùng tài nguyên sai, rồi đề xuất sửa ở đâu. Cuối cùng, nêu một test đủ cụ thể để lỗi đó không quay lại.

```go
data, err := os.ReadFile("locales/en.json")
if err != nil {
	return err
}
return json.Unmarshal(data, &messages)
```

## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `assets/en.json`

```json
{"hello":"Hello {name}","ready":"Ready"}
```

### `assets/vi.json`

```json
{"hello":"Xin chào {name}"}
```

### `exercise.go`

```go
package main

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

//go:embed assets/*.json
var localeFiles embed.FS
var ErrMissing = errors.New("translation missing")

func loadLocale(lang string) (map[string]string, error) {
	data, err := localeFiles.ReadFile("assets/" + lang + ".json")
	if err != nil {
		return nil, err
	}
	var messages map[string]string
	err = json.Unmarshal(data, &messages)
	return messages, err
}

func Translate(lang, key, name string) (string, error) {
	panic("exercise not implemented")
}

func main() {
	greeting, err := Translate("vi", "hello", "Lan")
	fmt.Println(greeting, err)
	fallback, err := Translate("vi", "ready", "")
	fmt.Println(fallback, err)
}

// References keep the intentional starter compiling before implementation.
var (
	_ = embed.FS{}
	_ = json.Valid
	_ = errors.New
	_ = fmt.Sprint
	_ = strings.TrimSpace
)
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
