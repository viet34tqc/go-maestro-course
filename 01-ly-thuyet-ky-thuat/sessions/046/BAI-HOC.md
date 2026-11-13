# Session 046 — Embedded resources, locales và fallback

**Nhóm:** Backend thường dùng. Bạn nên đọc trước [Session 027](../027/BAI-HOC.md). Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Qua bài này, bạn sẽ viết được `Translate` và giải thích vì sao các bước xử lý được đặt theo thứ tự đó. Bạn cũng sẽ dùng ví dụ và test để phân biệt kết quả đúng với những lỗi thường gặp khi áp dụng kỹ thuật này.

## 2. Fundamental concepts

Một chương trình đọc locales/en.json bằng đường dẫn tương đối sẽ phụ thuộc thư mục mà người dùng đứng khi chạy. Build thành công không bảo đảm tệp đó có mặt ở nơi chạy binary. go:embed giải quyết tình huống này bằng cách đóng gói nội dung tệp vào binary ngay lúc build.

Locale là lựa chọn ngôn ngữ; fallback là cách dùng bản dịch dự phòng khi thiếu dữ liệu. Ví dụ đầu dùng map để giải thích quy tắc fallback từng key trước khi xem cách lab đọc tệp đã embed.

## 3. Mental model

Embedded assets đi theo binary như một phần của artifact. Fallback là chuỗi lựa chọn có thứ tự; thiếu locale mong muốn phải dẫn tới lựa chọn đã định, không phải kết quả phụ thuộc thứ tự duyệt map.

## 4. Worked examples

```go
package main

import (
	"fmt"
	"strings"
)

func main() {
	vi := map[string]string{"hello": "Chào {name}"}
	en := map[string]string{"hello": "Hello {name}", "ready": "Ready"}
	text, ok := vi["ready"]
	if !ok {
		text = en["ready"]
	}
	fmt.Println(text)
	fmt.Println(strings.ReplaceAll(vi["hello"], "{name}", "An"))
}

// Output:
// Ready
// Chào An
```

Map vi có hello nhưng không có ready, nên phép tìm ready trả ok bằng false. Nhánh if lấy riêng key đó từ en và chương trình in Ready. Dòng sau dùng strings.ReplaceAll để thay placeholder {name} trong lời chào tiếng Việt bằng An, cho kết quả Chào An.

Điểm đáng chú ý là thiếu một key không buộc ta bỏ cả ngôn ngữ vi. Lab áp dụng cùng quy tắc trên dữ liệu JSON đã đóng gói: chọn ngôn ngữ hợp lệ, tìm key tại đó rồi chỉ dự phòng key còn thiếu bằng en.

Ví dụ thứ hai: Nếu người dùng chọn fr ngoài danh sách en/vi, lab dùng en ngay từ đầu. Nếu chọn vi và chỉ thiếu ready, chỉ key ready được lấy từ en còn hello vẫn là tiếng Việt. Giữ assets bên cạnh mã khi build, vì go:embed cần tìm thấy tệp lúc biên dịch chứ không phải lúc binary đã chạy.

## 5. Why & Trade-offs

Embed phù hợp với tài nguyên đi cùng phiên bản binary, như bản dịch mặc định. Nếu cần chỉnh dữ liệu khi chương trình đang chạy, phải thiết kế nguồn đọc ngoài riêng; sửa tệp cạnh binary không đổi phần đã embed. Danh sách ngôn ngữ cho phép còn ngăn đầu vào tùy ý trở thành đường dẫn tệp.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu chính thức 1](https://pkg.go.dev/embed)
- [Tài liệu chính thức 2](https://go.dev/blog/strings)

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

#### Bài tập 1 — Viết mã

Viết function theo tên, parameters và return types đã cho:

```go
func Translate(lang, key, name string) (string, error)
```

Hãy giữ các hành vi sau khi triển khai:

- Đóng gói assets/*.json bằng embed khi build. Chỉ chọn en hoặc vi; ngôn ngữ khác dùng en, không được dùng đầu vào tùy ý làm đường dẫn tệp.
- Nếu vi thiếu một key, thử key đó trong en. Nếu cả hai đều thiếu thì trả lỗi bọc ErrMissing; nếu tìm thấy thì thay mọi {name} bằng tên được truyền vào.
- Không đọc tệp theo thư mục chạy của tiến trình. Khi chép mã sang nơi khác để build, cần giữ cả thư mục assets cạnh mã nguồn.


#### Bài tập 2 — Giải thích

Vì sao os.ReadFile("locales/en.json") chạy được trên máy dev nhưng lỗi khi chạy binary từ /tmp? Sửa JSON cạnh binary có cập nhật dữ liệu đã embed không?

Hãy giải thích bằng một tình huống cụ thể: dữ liệu hoặc công việc nào bị ảnh hưởng, rồi bạn sẽ kiểm tra điều gì để phát hiện vấn đề. So sánh với [đáp án](../046/BAI-HOC.md#solutions) sau khi tự trả lời.

#### Dự đoán output

Trước khi chạy đoạn dưới trong package của ví dụ, hãy viết ra từng dòng mà bạn nghĩ chương trình sẽ in. Giải thích kết quả dựa vào giá trị và thứ tự gọi hàm, thay vì đoán theo tốc độ chạy.

```go
text, err := Translate("fr", "hello", "An")
fmt.Println(text, err)
_, err = Translate("vi", "absent", "")
fmt.Println(errors.Is(err, ErrMissing))
```

#### Tìm và sửa lỗi

Đoạn sau cố ý có lỗi và chỉ là phần trích để bạn phân tích. Hãy tìm tình huống làm nó trả sai kết quả hoặc dùng tài nguyên sai, rồi đề xuất sửa ở đâu. Cuối cùng, nêu một test đủ cụ thể để lỗi đó không quay lại.

```go
data, err := os.ReadFile("locales/en.json")
if err != nil {
	return err
}
return json.Unmarshal(data, &messages)
```

### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `assets/en.json`

```json
{"hello":"Hello {name}","ready":"Ready"}
```

#### `assets/vi.json`

```json
{"hello":"Xin chào {name}"}
```

#### `exercise.go`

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
func Translate(lang, key, name string) (string, error)
```

Translate chỉ dùng vi hoặc en; ngôn ngữ khác được đổi thành en trước khi tạo tên tệp. Đọc dữ liệu từ embed.FS và decode JSON thành map. Nếu key không có ở ngôn ngữ chọn, thử lại key đó trong en khi cần.

Nếu cả hai nơi đều thiếu, trả lỗi bọc ErrMissing để errors.Is vẫn nhận ra nguyên nhân. Nếu đã tìm thấy chuỗi, thay mọi {name} bằng name rồi trả kết quả. Khi chép lời giải, cần giữ assets cạnh mã nguồn để go:embed tìm thấy chúng lúc build; chỉ chép file Go sẽ không đủ.

```sh
GOWORK=off GOTOOLCHAIN=local go test -tags exercise ./exercises/b22
```

### Đáp án bài tập 2

os.ReadFile với đường dẫn tương đối lấy mốc là thư mục hiện tại của tiến trình, không phải thư mục chứa binary. Chạy từ /tmp vì thế có thể không tìm được locales/en.json dù chạy từ repo vẫn được. Dùng embed.FS giúp chương trình đọc nội dung đã nằm trong binary thay vì phụ thuộc thư mục đó.

Dữ liệu embed cố định từ lúc build nên sửa JSON cạnh binary không hot reload được. Muốn cập nhật cần build lại hoặc thiết kế một nguồn cấu hình ngoài riêng. Test có thể build binary rồi chạy từ một thư mục tạm để phát hiện phụ thuộc đường dẫn ngoài ý muốn.

### Đáp án dự đoán output

Kết quả của đoạn trong bài tập là Hai dòng `Hello An <nil>` và `true`.

fr nằm ngoài danh sách cho phép nên Translate lấy lời chào tiếng Anh rồi thay An vào {name}. Key absent không có trong vi lẫn en, nên errors.Is nhận ra ErrMissing.

### Đáp án tìm và sửa lỗi

Đường dẫn locales/en.json đang được đọc theo thư mục hiện tại. Dùng tệp đã embed qua embed.FS thay cho os.ReadFile nếu bản dịch phải đi cùng binary. Để kiểm tra, build chương trình rồi chạy từ thư mục tạm; dữ liệu phải vẫn đọc được mà không cần chép locales ra đó.

Bạn có thể đối chiếu [bài học](../046/BAI-HOC.md) và [code đầy đủ và tests](BAI-HOC.md#solutions) để chọn trường hợp kiểm tra tương ứng.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session046

go 1.25.0
```

#### `assets/en.json`

```json
{"hello":"Hello {name}","ready":"Ready"}
```

#### `assets/vi.json`

```json
{"hello":"Xin chào {name}"}
```

#### `main.go`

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


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `main_test.go`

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


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
