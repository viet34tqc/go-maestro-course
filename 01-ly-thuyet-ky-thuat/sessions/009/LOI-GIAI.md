# Session 009 — Lời giải: Pointers, receivers và ownership

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Clone nhận Device bằng giá trị, nên d.Name ban đầu đã là trường của bản sao riêng. Phần cần tách tiếp là d.Tags, bởi bản sao slice ấy vẫn dùng chung mảng với Tags của đầu vào. Hàm gán lại d.Tags bằng append từ một slice nil, đưa lần lượt các phần tử cũ sang mảng mới, rồi trả d đã được tách dữ liệu.

Sau khi Clone trả về, Rename có thể đổi tên của bản mới mà tên nguồn không đổi. Tương tự, sửa một nhãn trong bản mới sẽ không sửa nhãn của nguồn. Với Tags nil hoặc không có phần tử, kết quả có độ dài 0 và không cần tạo các phần tử thừa.

Đoạn dưới tập trung vào function cần viết. Toàn bộ types, imports và tests có ở phần Code lời giải đầy đủ ngay trong file này.

```go
func Clone(d Device) Device {
	d.Tags = append([]string(nil), d.Tags...)
	return d
}
```

## Đáp án bài tập 2

Pointer receiver không quyết định một mình dữ liệu nằm trên stack hay heap; việc ấy thuộc phân tích của trình biên dịch. Nó chủ yếu cho người đọc biết phương thức nhận địa chỉ và có thể sửa giá trị được trỏ tới. Còn value receiver copy struct nhưng chưa copy mảng của slice, nên vẫn có thể làm thay đổi một phần tử được chia sẻ.

Nếu muốn lời gọi chỉ thay đổi bản mới, hãy tách Tags trước như Clone đã làm. Nếu muốn nhiều goroutine cùng sửa một thiết bị, bạn còn cần khóa hoặc quy tắc chỉ một bên quản lý; đổi receiver sang con trỏ không tạo ra sự bảo vệ ấy.




## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session009

go 1.25.0
```

### `reference.go`

```go
package a02

type Device struct {
	Name string
	Tags []string
}

func (d *Device) Rename(name string) { d.Name = name }

func Clone(d Device) Device {
	d.Tags = append([]string(nil), d.Tags...)
	return d
}
```


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `reference_test.go`

```go
package a02

import (
	"fmt"
	"testing"
)

func TestClone(t *testing.T) {
	d := Device{Name: "old", Tags: []string{"a"}}
	c := Clone(d)
	c.Rename("new")
	c.Tags[0] = "b"
	if d.Name != "old" || d.Tags[0] != "a" || c.Name != "new" {
		t.Fatal(d, c)
	}
	if c := Clone(Device{}); c.Name != "" || len(c.Tags) != 0 {
		t.Fatal(c)
	}
}

func Example() {
	d := Device{Name: "old"}
	c := Clone(d)
	c.Rename("new")
	fmt.Println(d.Name, c.Name)
	// Output:
	// old new
}
```


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
