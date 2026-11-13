# Session 020 — Lời giải: Error wrapping, Is và As

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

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

## Đáp án bài tập 2

%v chỉ định dạng lỗi thành chữ, còn %w tạo liên kết để các thao tác errors.Is và errors.As đi qua. Hai lỗi in giống nhau vẫn có thể là hai giá trị khác nhau; so thông báo sẽ không thay được việc nhận diện nguyên nhân. Dùng %w khi bên gọi được phép biết và xử lý lỗi gốc.

Nếu lỗi gốc là kiểu của SQL driver, trả nguyên nó ra ngoài có thể khiến mã bên gọi phụ thuộc driver ấy. Muốn giữ ranh giới ứng dụng ổn định hơn, bạn có thể nhận diện lỗi lưu trữ rồi đổi sang lỗi nghiệp vụ phù hợp. Đây là quyết định API, không chỉ là chọn một cách viết thông báo.




## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session020

go 1.25.0
```

### `reference.go`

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


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `reference_test.go`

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


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
