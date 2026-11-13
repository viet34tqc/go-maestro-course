# Session 046 — Lời giải: Embedded resources, locales và fallback

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Hàm cần giữ nguyên tên, tham số và kiểu trả về sau:

```go
func Translate(lang, key, name string) (string, error)
```

Translate chỉ dùng vi hoặc en; ngôn ngữ khác được đổi thành en trước khi tạo tên tệp. Đọc dữ liệu từ embed.FS và decode JSON thành map. Nếu key không có ở ngôn ngữ chọn, thử lại key đó trong en khi cần.

Nếu cả hai nơi đều thiếu, trả lỗi bọc ErrMissing để errors.Is vẫn nhận ra nguyên nhân. Nếu đã tìm thấy chuỗi, thay mọi {name} bằng name rồi trả kết quả. Khi chép lời giải, cần giữ assets cạnh mã nguồn để go:embed tìm thấy chúng lúc build; chỉ chép file Go sẽ không đủ.

```sh
GOWORK=off GOTOOLCHAIN=local go test -tags exercise ./exercises/b22
```

## Đáp án bài tập 2

os.ReadFile với đường dẫn tương đối lấy mốc là thư mục hiện tại của tiến trình, không phải thư mục chứa binary. Chạy từ /tmp vì thế có thể không tìm được locales/en.json dù chạy từ repo vẫn được. Dùng embed.FS giúp chương trình đọc nội dung đã nằm trong binary thay vì phụ thuộc thư mục đó.

Dữ liệu embed cố định từ lúc build nên sửa JSON cạnh binary không hot reload được. Muốn cập nhật cần build lại hoặc thiết kế một nguồn cấu hình ngoài riêng. Test có thể build binary rồi chạy từ một thư mục tạm để phát hiện phụ thuộc đường dẫn ngoài ý muốn.

## Đáp án dự đoán output

Kết quả của đoạn trong bài tập là Hai dòng `Hello An <nil>` và `true`.

fr nằm ngoài danh sách cho phép nên Translate lấy lời chào tiếng Anh rồi thay An vào {name}. Key absent không có trong vi lẫn en, nên errors.Is nhận ra ErrMissing.

## Đáp án tìm và sửa lỗi

Đường dẫn locales/en.json đang được đọc theo thư mục hiện tại. Dùng tệp đã embed qua embed.FS thay cho os.ReadFile nếu bản dịch phải đi cùng binary. Để kiểm tra, build chương trình rồi chạy từ thư mục tạm; dữ liệu phải vẫn đọc được mà không cần chép locales ra đó.

Bạn có thể đối chiếu [bài học](../046/BAI-HOC.md) và [code đầy đủ và tests](LOI-GIAI.md) để chọn trường hợp kiểm tra tương ứng.


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session046

go 1.25.0
```

### `assets/en.json`

```json
{"hello":"Hello {name}","ready":"Ready"}
```

### `assets/vi.json`

```json
{"hello":"Xin chào {name}"}
```

### `main.go`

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
	// An allowlist prevents treating user language input as a filesystem path.
	if lang != "vi" && lang != "en" {
		lang = "en"
	}
	messages, err := loadLocale(lang)
	if err != nil {
		return "", err
	}
	text, ok := messages[key]
	if !ok && lang != "en" {
		messages, err = loadLocale("en")
		if err != nil {
			return "", err
		}
		text, ok = messages[key]
	}
	if !ok {
		return "", fmt.Errorf("%w: %s", ErrMissing, key)
	}
	return strings.ReplaceAll(text, "{name}", name), nil
}

func main() {
	greeting, err := Translate("vi", "hello", "Lan")
	fmt.Println(greeting, err)
	fallback, err := Translate("vi", "ready", "")
	fmt.Println(fallback, err)
}
```


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `main_test.go`

```go
package main

import (
	"errors"
	"testing"
)

func TestTranslate(t *testing.T) {
	for _, tc := range []struct{ lang, key, name, want string }{{"vi", "hello", "Lan", "Xin chào Lan"}, {"en", "hello", "Go", "Hello Go"}, {"vi", "ready", "", "Ready"}, {"fr", "ready", "", "Ready"}, {"../../etc", "hello", "X", "Hello X"}} {
		got, err := Translate(tc.lang, tc.key, tc.name)
		if got != tc.want || err != nil {
			t.Fatal(tc, got, err)
		}
	}
	if _, err := Translate("vi", "unknown", ""); !errors.Is(err, ErrMissing) {
		t.Fatal(err)
	}
}
```


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
