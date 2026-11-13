# Session 004 — Lời giải: Structs và composite literals

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Snapshot cần giữ nguyên name và tạo một danh sách Tags riêng trước khi trả Device. Biểu thức `[]string(nil)` tạo điểm bắt đầu là một slice string nil; dấu `tags...` đưa lần lượt các phần tử của tags vào append. Khi tags có phần tử, append tạo mảng mới để chứa chúng, nên việc sửa phần tử của kết quả không tác động đến slice đầu vào.

Nếu tags là nil hoặc không có phần tử, không có gì được thêm vào và kết quả vẫn có độ dài 0. Bài tập chỉ yêu cầu độ dài bằng 0 cho hai trường hợp này, không yêu cầu giữ lại sự khác nhau giữa slice nil và slice rỗng khác nil. Cuối cùng, literal có tên trường đặt name vào Name và slice đã copy vào Tags.

Đoạn dưới tập trung vào function cần viết. Toàn bộ types, imports và tests có ở phần Code lời giải đầy đủ ngay trong file này.

```go
func Snapshot(name string, tags []string) Device {
	return Device{Name: name, Tags: append([]string(nil), tags...)}
}
```

## Đáp án bài tập 2

Lệnh `b := a` sao chép thông tin của slice Tags, trong đó có địa chỉ mảng, độ dài và sức chứa. Nó không sao chép mảng chứa các phần tử. Vì hai slice còn giữ cùng địa chỉ mảng, sửa một phần tử qua b.Tags cũng có thể làm a.Tags nhìn thấy giá trị mới; muốn tránh điều đó, cần tạo slice mới như Snapshot đã làm.

Ghi tên trường trong literal giúp người đọc biết mỗi giá trị có ý nghĩa gì mà không phải nhớ thứ tự khai báo. Nếu struct có thêm trường, các literal đang ghi rõ Name và Tags vẫn diễn đạt đúng hai trường ấy. Riêng khi phần tử Tags là con trỏ, copy slice chưa đủ để tách các đối tượng được trỏ tới; mức độ copy cần dựa vào việc bên nhận có được sửa những đối tượng đó hay không.




## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session004

go 1.25.0
```

### `reference.go`

```go
package a01

type Device struct {
	Name string
	Tags []string
}

func Snapshot(name string, tags []string) Device {
	return Device{Name: name, Tags: append([]string(nil), tags...)}
}
```


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `reference_test.go`

```go
package a01

import (
	"fmt"
	"testing"
)

func TestSnapshot(t *testing.T) {
	tags := []string{"edge"}
	d := Snapshot("router", tags)
	tags[0] = "changed"
	if d.Name != "router" || d.Tags[0] != "edge" {
		t.Fatal("snapshot must own a copy", d)
	}
	d.Tags[0] = "private"
	if tags[0] != "changed" {
		t.Fatal("alias to caller")
	}
	if x := Snapshot("", nil); x.Name != "" || len(x.Tags) != 0 {
		t.Fatal(x)
	}
}

func Example() {
	d := Snapshot("router", []string{"edge"})
	fmt.Println(d.Name, d.Tags[0])
	// Output:
	// router edge
}
```


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
