# Session 023 — Lời giải: Custom serialization

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

UnmarshalJSON bỏ khoảng trắng ngoài dữ liệu rồi từ chối null trước. Nếu dữ liệu bắt đầu bằng dấu nháy, hàm đọc nó vào string; nếu không, nó thử đọc thành json.Number để giữ cách viết số. Cả hai đường đưa về một chuỗi raw để bước chuyển sang số nguyên dùng cùng một cách kiểm tra.

strconv.Atoi từ chối phần lẻ và dạng mũ; kiểm tra miền sau đó từ chối số nhỏ hơn 1 hoặc lớn hơn 65535. Chỉ sau khi đã qua mọi bước, hàm mới gán *p = Port(n). Nếu bất cứ bước nào lỗi, giá trị mà p đang trỏ tới vẫn được giữ nguyên; MarshalJSON ở mã đầy đủ cũng kiểm tra miền trước khi xuất dạng số.

Đoạn dưới tập trung vào function cần viết. Toàn bộ types, imports và tests có ở phần Code lời giải đầy đủ ngay trong file này.

```go
func (p *Port) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	if bytes.Equal(data, []byte("null")) {
		return errors.New("null port")
	}
	var raw string
	if len(data) > 0 && data[0] == '"' {
		if err := json.Unmarshal(data, &raw); err != nil {
			return err
		}
	} else {
		var number json.Number
		if err := json.Unmarshal(data, &number); err != nil {
			return err
		}
		raw = number.String()
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 || n > 65535 {
		return errors.New("invalid port")
	}
	*p = Port(n)
	return nil
}
```

## Đáp án bài tập 2

Đọc vào biến tạm giúp lỗi parse hoặc lỗi kiểm tra miền không thay đổi Port mà bên gọi đang giữ. Quy tắc đầu ra của bài là số JSON nên không cần nhớ đầu vào có dấu nháy hay không. Nếu ứng dụng muốn giữ nguyên cách viết cũ, nó phải lưu thêm thông tin về cách biểu diễn, chứ một giá trị Port int không tự chứa thông tin ấy.

json.Marshal(p) nhận ra p có MarshalJSON và gọi lại phương thức đó. Nếu chính MarshalJSON lại gọi json.Marshal(p), vòng gọi ấy không kết thúc. Chuyển sang một kiểu hoặc một cách tạo byte không gọi lại phương thức là cách tránh vòng lặp này.




## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session023

go 1.25.0
```

### `reference.go`

```go
package a15

import (
	"bytes"
	"encoding/json"
	"errors"
	"strconv"
)

type Port int

func (p Port) MarshalJSON() ([]byte, error) {
	if p < 1 || p > 65535 {
		return nil, errors.New("invalid port")
	}
	return []byte(strconv.Itoa(int(p))), nil
}
func (p *Port) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	if bytes.Equal(data, []byte("null")) {
		return errors.New("null port")
	}
	var raw string
	if len(data) > 0 && data[0] == '"' {
		if err := json.Unmarshal(data, &raw); err != nil {
			return err
		}
	} else {
		var number json.Number
		if err := json.Unmarshal(data, &number); err != nil {
			return err
		}
		raw = number.String()
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 || n > 65535 {
		return errors.New("invalid port")
	}
	*p = Port(n)
	return nil
}
```


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `reference_test.go`

```go
package a15

import (
	"encoding/json"
	"fmt"
	"testing"
)

func TestPortJSON(t *testing.T) {
	for _, s := range []string{"443", `"443"`, " 443 "} {
		var p Port
		if err := json.Unmarshal([]byte(s), &p); err != nil || p != 443 {
			t.Fatal(p, err)
		}
		b, err := json.Marshal(p)
		if err != nil || string(b) != "443" {
			t.Fatal(string(b), err)
		}
	}
	for _, s := range []string{"0", "65536", "-1", "1.5", "null", `""`, "true", "{}", "1e2"} {
		p := Port(80)
		if err := json.Unmarshal([]byte(s), &p); err == nil || p != 80 {
			t.Fatal("must reject without mutation", s, p, err)
		}
	}
	if _, err := json.Marshal(Port(0)); err == nil {
		t.Fatal("invalid output")
	}
}

func Example() {
	var p Port
	_ = json.Unmarshal([]byte(`"443"`), &p)
	b, _ := json.Marshal(p)
	fmt.Println(string(b))
	// Output:
	// 443
}
```


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
