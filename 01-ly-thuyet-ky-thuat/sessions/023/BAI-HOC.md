# Session 023 — Custom serialization

**Nhóm:** Nền tảng. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Sau bài học này, bạn sẽ biết cách đọc Port từ JSON, kiểm tra miền giá trị và luôn xuất dạng số.

## 2. Fundamental concepts

Một kiểu Go có thể tự quy định cách đọc và ghi JSON bằng hai phương thức UnmarshalJSON và MarshalJSON. Với Port trong bài, đầu vào có thể là số nguyên 80 hoặc chuỗi "80", nhưng đầu ra luôn là số JSON. Quy tắc định dạng gửi ra ngoài, thường gọi là wire format, nhờ vậy không đổi theo cách đầu vào được viết.

Kiểm tra cú pháp JSON chỉ là bước đầu. Port còn phải nằm trong miền 1..65535, và bài không nhận null, số có phần lẻ, số viết dạng mũ hay các kiểu bool/object. Khi đọc dữ liệu mới, bạn nên giữ nó trong biến tạm rồi chỉ gán Port sau khi mọi kiểm tra đạt; như vậy một lần đọc sai không phá giá trị cũ.

Chương trình sau chỉ minh họa phần ghi JSON. Khi Port hợp lệ, MarshalJSON tạo các byte biểu diễn số; khi Port bằng 0, nó trả lỗi thay vì ghi một cổng ngoài miền. Bạn chạy chương trình độc lập để đối chiếu hai đường xử lý ấy.

## 3. Mental model

Type trong chương trình và dữ liệu trên wire là hai cách biểu diễn khác nhau. Custom serialization là chỗ quyết định chuyển đổi giữa chúng; hãy kiểm tra chiều đi lẫn chiều về, nhất là dữ liệu thiếu hoặc không hợp lệ.

## 4. Worked examples

```go
package main

import (
	"encoding/json"
	"fmt"
	"strconv"
)

type Port int

func (p Port) MarshalJSON() ([]byte, error) {
	if p < 1 || p > 65535 {
		return nil, fmt.Errorf("invalid port")
	}
	return []byte(strconv.Itoa(int(p))), nil
}

func main() {
	b, err := json.Marshal(Port(80))
	fmt.Println(string(b), err)
	_, err = json.Marshal(Port(0))
	fmt.Println(err != nil)
}

// Output:
// 80 <nil>
// true
```

Dòng 80 <nil> cho biết kết quả JSON là số 80 và không có lỗi. Dòng true ở sau cho biết json.Marshal đã nhận lại lỗi từ MarshalJSON của Port(0). Bên ngoài vẫn gọi API json.Marshal như thường, nhưng quy tắc riêng của Port được áp dụng qua phương thức đã khai báo.

Đoạn bổ sung minh họa cách giữ một giá trị cũ bằng biến tạm. Chuỗi 70000 đổi được thành int, nhưng không qua kiểm tra miền cổng, nên old vẫn là 80. Bạn dùng lại Port và import strconv, fmt trong main để thử đoạn này.

```go
old := Port(80)
n, err := strconv.Atoi("70000")
if err == nil && n >= 1 && n <= 65535 { old = Port(n) }
fmt.Println(old) // 80: số mới ngoài miền nên giữ giá trị cũ
```

## 5. Why & Trade-offs

Không gọi json.Marshal(p) ngay bên trong p.MarshalJSON, vì json.Marshal lại chọn chính phương thức ấy và gọi lặp vô hạn. Với Port, chuyển sang int hoặc tạo chuỗi số bằng strconv đã đủ; các kiểu phức tạp hơn có thể dùng kiểu phụ không mang cùng phương thức. Cần phân biệt kiểu mới với alias để không vô tình giữ nguyên tập phương thức cần tránh.

Việc đọc vào biến tạm chỉ bảo đảm nếu dữ liệu mới không hợp lệ thì giá trị cũ không bị sửa dở. Nó không tạo khóa hay thao tác nguyên tử cho nhiều goroutine. Nếu nhiều bên cùng đọc/ghi Port, cách bảo vệ dữ liệu vẫn phải được thiết kế riêng.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

[Go chính thức: JSON](https://pkg.go.dev/encoding/json); [Effective Go](https://go.dev/doc/effective_go).

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết mã:** Bạn hãy hoàn thành MarshalJSON và UnmarshalJSON cho Port với miền hợp lệ từ 1 đến 65535. Đầu vào được phép là số nguyên JSON hoặc chuỗi chứa số nguyên thập phân, nhưng đầu ra phải luôn là số JSON. Hàm đọc phải từ chối null, số có phần lẻ, số dạng mũ, bool, object và số nằm ngoài miền. Nếu đọc dữ liệu mới thất bại, giá trị Port mà bên gọi đang giữ phải còn nguyên, không được bị gán dở trước khi kiểm tra xong.
2. **Giải thích:** Sau khi thử viết mã, hãy trả lời các câu hỏi sau và chỉ rõ điều gì trong cách hoạt động của Go dẫn đến kết quả đó. Vì sao đọc vào biến tạm rồi mới gán Port? Có nên nhớ và xuất lại dạng chuỗi nếu đầu vào là chuỗi? Gọi json.Marshal(p) bên trong p.MarshalJSON gây lặp vô hạn thế nào?



### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

```go
// Package a15 contains an intentionally unfinished student exercise.
package a15

type Port int

func (p Port) MarshalJSON() ([]byte, error)     { panic("exercise not implemented") }
func (p *Port) UnmarshalJSON(data []byte) error { panic("exercise not implemented") }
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

### Đáp án bài tập 2

Đọc vào biến tạm giúp lỗi parse hoặc lỗi kiểm tra miền không thay đổi Port mà bên gọi đang giữ. Quy tắc đầu ra của bài là số JSON nên không cần nhớ đầu vào có dấu nháy hay không. Nếu ứng dụng muốn giữ nguyên cách viết cũ, nó phải lưu thêm thông tin về cách biểu diễn, chứ một giá trị Port int không tự chứa thông tin ấy.

json.Marshal(p) nhận ra p có MarshalJSON và gọi lại phương thức đó. Nếu chính MarshalJSON lại gọi json.Marshal(p), vòng gọi ấy không kết thúc. Chuyển sang một kiểu hoặc một cách tạo byte không gọi lại phương thức là cách tránh vòng lặp này.




### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session023

go 1.25.0
```

#### `reference.go`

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


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `reference_test.go`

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


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
