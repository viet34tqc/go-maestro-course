# Session 020 — Error wrapping, Is và As

**Nhóm:** Nền tảng. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Sau bài học này, bạn sẽ biết cách thêm ngữ cảnh lỗi mà vẫn dùng errors.Is/As tìm được nguyên nhân.

## 2. Fundamental concepts

Khi một thao tác gặp lỗi từ thành phần bên dưới, bạn thường muốn thêm thông tin như đang tải ID nào. Error wrapping, hay bọc lỗi, cho phép thêm ngữ cảnh mà vẫn giữ liên kết đến lỗi gốc. Với fmt.Errorf, định dạng %w giữ liên kết đó, còn %v chỉ đưa nội dung lỗi vào chuỗi thông báo.

errors.Is tìm một nguyên nhân lỗi cụ thể trong các lớp đã bọc. errors.As tìm lỗi có kiểu cụ thể để bên gọi đọc thêm thông tin của kiểu ấy. Hai cách này đáng tin cậy hơn so sánh thông báo, bởi thông báo có thể thay đổi khi thêm ID và hai lỗi khác nhau cũng có thể mang cùng một dòng chữ.

Ví dụ dưới bọc cùng một lỗi theo hai cách rồi dùng errors.Is để kiểm tra. Hãy tập trung vào sự khác nhau giữa việc còn giữ nguyên nhân và chỉ còn giữ chữ mô tả. Đây là chương trình hoàn chỉnh chỉ dùng errors và fmt của thư viện chuẩn.

## 3. Mental model

Error chain là các lớp thông tin: thao tác bên ngoài thất bại vì nguyên nhân bên trong. Wrapping giữ nguyên nguyên nhân để code kiểm tra, còn thông điệp thêm vào giúp con người biết lỗi xảy ra ở bước nào.

## 4. Worked examples

```go
package main

import (
	"errors"
	"fmt"
)

func main() {
	missing := errors.New("missing")
	wrapped := fmt.Errorf("load router: %w", missing)
	textOnly := fmt.Errorf("load router: %v", missing)
	fmt.Println(errors.Is(wrapped, missing), errors.Is(textOnly, missing))
}

// Output:
// true false
```

Kết quả true ở lần đầu cho thấy %w giữ được liên kết tới missing. Kết quả false ở lần sau cho thấy textOnly chỉ có chuỗi được tạo từ lỗi, dù người đọc thông báo vẫn nhìn thấy chữ missing. Vì vậy thêm ngữ cảnh không nên vô tình đổi sang %v nếu API còn hứa cho bên gọi nhận diện lỗi gốc.

Đoạn bổ sung dùng errors.As để nhận lỗi có kiểu *strconv.NumError do Atoi trả về. Bạn cần thêm import strconv khi thử đoạn này trong main. Kết quả true cho biết lỗi chứa thông tin kiểu mà biến target đang yêu cầu, chứ không chỉ là một chuỗi có chữ liên quan đến số.

```go
var target *strconv.NumError
_, err := strconv.Atoi("bad")
fmt.Println(errors.As(err, &target)) // true; cần import strconv
```

## 5. Why & Trade-offs

Hãy bọc lỗi khi ngữ cảnh mới giúp bên gọi hoặc người đọc log hiểu thao tác nào thất bại. Tuy nhiên, nguyên nhân được giữ lại cũng là thông tin mà bên gọi có thể phụ thuộc. Nếu muốn giấu chi tiết thư viện SQL, bạn nên chuyển lỗi sang lỗi của ứng dụng tại ranh giới phù hợp rồi mới thêm ngữ cảnh.

Không dùng nguyên thông báo lỗi làm hợp đồng giữa các tầng. Bạn cũng cần chọn thông tin an toàn khi đưa ID hoặc dữ liệu đầu vào vào lỗi; lời giải dùng ID giả để minh họa, không phải hướng dẫn đưa mọi thông tin bí mật vào log.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

[Go chính thức: Errors](https://pkg.go.dev/errors); [Effective Go](https://go.dev/doc/effective_go).

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết mã:** Bạn hãy viết Load để gọi fetch với ID đúng một lần. Nếu fetch thành công, hàm trả lại giá trị nhận được; nếu fetch lỗi, hàm trả chuỗi rỗng và thêm tên thao tác cùng ID vào lỗi. Hãy bọc bằng %w để errors.Is và errors.As vẫn tìm được nguyên nhân hoặc kiểu lỗi gốc. Nếu fetch nil, Load cần trả lỗi trước khi thử gọi nó.
2. **Giải thích:** Sau khi thử viết mã, hãy trả lời các câu hỏi sau và chỉ rõ điều gì trong cách hoạt động của Go dẫn đến kết quả đó. Vì sao %v không giữ được lỗi gốc cho errors.Is như %w? Trả nguyên lỗi SQL ra ngoài có khiến người gọi phụ thuộc vào cách lưu dữ liệu không?



### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

```go
// Package a13 contains an intentionally unfinished student exercise.
package a13

import (
	"errors"
)

var ErrMissing = errors.New("missing")

type SourceError struct{ Source string }

func (e *SourceError) Error() string { return "source: " + e.Source }

func Load(id string, fetch func(string) (string, error)) (string, error) {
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

Load kiểm tra fetch khác nil trước khi gọi để tránh panic vì thiếu thành phần đọc dữ liệu. Sau đó, nó gọi fetch(id) đúng một lần. Khi thành công, hàm trả lại giá trị đã lấy được và nil error.

Nếu fetch trả lỗi, Load bỏ giá trị kết quả và trả chuỗi rỗng cùng lỗi mới có tên thao tác và ID. Phần %w trong fmt.Errorf giữ lỗi gốc, nên errors.Is vẫn tìm được sentinel và errors.As vẫn tìm được kiểu lỗi cụ thể bên trong. Bên gọi vì thế có cả ngữ cảnh mới lẫn khả năng chọn cách xử lý theo nguyên nhân.

Đoạn dưới tập trung vào function cần viết. Toàn bộ types, imports và tests có ở phần Code lời giải đầy đủ ngay trong file này.

```go
func Load(id string, fetch func(string) (string, error)) (string, error) {
	if fetch == nil {
		return "", errors.New("fetch required")
	}
	v, err := fetch(id)
	if err != nil {
		return "", fmt.Errorf("load %q: %w", id, err)
	}
	return v, nil
}
```

### Đáp án bài tập 2

%v chỉ định dạng lỗi thành chữ, còn %w tạo liên kết để các thao tác errors.Is và errors.As đi qua. Hai lỗi in giống nhau vẫn có thể là hai giá trị khác nhau; so thông báo sẽ không thay được việc nhận diện nguyên nhân. Dùng %w khi bên gọi được phép biết và xử lý lỗi gốc.

Nếu lỗi gốc là kiểu của SQL driver, trả nguyên nó ra ngoài có thể khiến mã bên gọi phụ thuộc driver ấy. Muốn giữ ranh giới ứng dụng ổn định hơn, bạn có thể nhận diện lỗi lưu trữ rồi đổi sang lỗi nghiệp vụ phù hợp. Đây là quyết định API, không chỉ là chọn một cách viết thông báo.




### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session020

go 1.25.0
```

#### `reference.go`

```go
package a13

import (
	"errors"
	"fmt"
)

var ErrMissing = errors.New("missing")

type SourceError struct{ Source string }

func (e *SourceError) Error() string { return "source: " + e.Source }

func Load(id string, fetch func(string) (string, error)) (string, error) {
	if fetch == nil {
		return "", errors.New("fetch required")
	}
	v, err := fetch(id)
	if err != nil {
		return "", fmt.Errorf("load %q: %w", id, err)
	}
	return v, nil
}
```


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `reference_test.go`

```go
package a13

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestWrapping(t *testing.T) {
	v, err := Load("1", func(string) (string, error) { return "ok", nil })
	if err != nil || v != "ok" {
		t.Fatal(v, err)
	}
	_, err = Load("1", func(string) (string, error) { return "", ErrMissing })
	if !errors.Is(err, ErrMissing) || !strings.Contains(err.Error(), "load") {
		t.Fatal(err)
	}
	root := &SourceError{Source: "db"}
	_, err = Load("2", func(string) (string, error) { return "partial", root })
	var target *SourceError
	if !errors.As(err, &target) || target != root {
		t.Fatal(err)
	}
	if _, err = Load("1", nil); err == nil {
		t.Fatal("nil fetch")
	}
}

func Example() {
	_, err := Load("1", func(string) (string, error) { return "", ErrMissing })
	fmt.Println(errors.Is(err, ErrMissing))
	// Output:
	// true
}
```


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
