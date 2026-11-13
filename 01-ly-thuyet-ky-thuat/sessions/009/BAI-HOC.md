# Session 009 — Pointers, receivers và ownership

**Nhóm:** Nền tảng. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Sau bài học này, bạn sẽ biết cách chọn receiver con trỏ khi cần sửa thiết bị. Bạn cũng sẽ biết cách viết Clone tách Tags khỏi bản gốc.

## 2. Fundamental concepts

Con trỏ, hay pointer, là giá trị giữ địa chỉ của một giá trị khác. Khi bạn viết `p := &d`, p trỏ đến biến d; sửa dữ liệu qua p cũng là sửa dữ liệu của d. Trong khai báo phương thức, receiver là biến đứng trước tên phương thức và cho biết phương thức đang làm việc với giá trị nào. Receiver có kiểu *Device nhận con trỏ, nên Rename có thể đổi trực tiếp Name của thiết bị mà bên gọi đang giữ.

Receiver có kiểu Device nhận một bản sao của struct. Tuy vậy, nếu struct chứa slice, bản sao ấy vẫn giữ địa chỉ của cùng mảng phần tử; sửa Tags[0] qua bản sao vẫn có thể sửa dữ liệu nguồn. Bởi vậy, việc nhận struct bằng giá trị không đồng nghĩa hàm sẽ không làm thay đổi bất cứ dữ liệu nào liên quan đến struct ấy.

Trong ví dụ sau, chương trình tạo b từ a, tách riêng Tags của b, rồi mới đổi tên và nhãn. Bạn hãy theo dõi riêng hai phần: Rename đổi Name qua con trỏ, còn lệnh append trước đó giúp nhãn của b không dùng chung mảng với a. Đây là chương trình hoàn chỉnh, có thể lưu thành main.go để chạy.

## 3. Mental model

Con trỏ cho bạn một đường tới giá trị đang nằm ở nơi khác. Trước mỗi phép sửa, hãy hỏi còn ai giữ đường tới cùng giá trị đó; pointer receiver giúp sửa receiver nhưng không tự tạo ra quy tắc ownership hoặc thread safety.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

type Device struct {
	Name string
	Tags []string
}

func (d *Device) Rename(s string) { d.Name = s }

func main() {
	a := Device{Name: "old", Tags: []string{"edge"}}
	b := a
	b.Tags = append([]string(nil), a.Tags...)
	b.Rename("new")
	b.Tags[0] = "core"
	fmt.Println(a.Name, a.Tags[0], b.Name)
}

// Output:
// old edge new
```

Kết quả cho thấy a vẫn mang tên old và nhãn edge, còn b đã có tên new. Go cho phép gọi b.Rename dù biến b có kiểu Device, vì b là biến có thể lấy địa chỉ và Go tự dùng địa chỉ ấy cho lời gọi phương thức. Sự thuận tiện khi gọi này không làm thay đổi tập phương thức dùng để kiểm tra interface ở bài sau.

Đoạn bổ sung lấy địa chỉ của d rồi gọi Rename qua p. Sau lời gọi, d.Name trở thành new vì p và d đang chỉ cùng một thiết bị. Bạn đặt đoạn này trong main và dùng lại khai báo Device cùng phương thức Rename ở trên.

```go
d := Device{Name: "old"}
p := &d
p.Rename("new")
fmt.Println(d.Name) // new
```

## 5. Why & Trade-offs

Hãy dùng receiver con trỏ khi phương thức cần thay đổi chính giá trị của bên gọi, như Rename. Việc truyền con trỏ không bắt buộc dữ liệu luôn nằm trên heap, tức vùng nhớ có thể giữ dữ liệu sau khi hàm tạo nó kết thúc; trình biên dịch lựa chọn chỗ lưu dựa trên cách dùng thực tế. Một goroutine là một luồng công việc nhẹ do Go quản lý, và con trỏ không tự ngăn hai goroutine sửa cùng dữ liệu.

Khi viết Clone, bạn cần xét từng trường nào đang chia sẻ dữ liệu với nguồn. Không áp dụng cách copy struct này máy móc cho kiểu chứa sync.Mutex: một mutex đã được dùng không được copy sang giá trị mới.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

[Go chính thức: Method_sets](https://go.dev/ref/spec#Method_sets); [Effective Go](https://go.dev/doc/effective_go).

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết mã:** Bạn hãy viết Clone(Device) Device để trả một bản giữ đủ các trường của thiết bị nguồn. Tags của bản mới cần có mảng riêng: khi sửa một nhãn của bản mới, nhãn trong bản nguồn không được thay đổi, và ngược lại. Sau khi Clone trả về, bạn có thể dùng Rename đã có để đổi tên bản mới; tên của thiết bị nguồn vẫn phải được giữ nguyên.
2. **Giải thích:** Sau khi thử viết mã, hãy trả lời các câu hỏi sau và chỉ rõ điều gì trong cách hoạt động của Go dẫn đến kết quả đó. Phương thức nhận con trỏ có bắt buộc dữ liệu nằm trên heap không? Vì sao phương thức nhận bản sao vẫn có thể sửa phần tử slice của bản gốc?



### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

```go
// Package a02 contains an intentionally unfinished student exercise.
package a02

type Device struct {
	Name string
	Tags []string
}

func (d *Device) Rename(name string) { d.Name = name }

func Clone(d Device) Device {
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

Clone nhận Device bằng giá trị, nên d.Name ban đầu đã là trường của bản sao riêng. Phần cần tách tiếp là d.Tags, bởi bản sao slice ấy vẫn dùng chung mảng với Tags của đầu vào. Hàm gán lại d.Tags bằng append từ một slice nil, đưa lần lượt các phần tử cũ sang mảng mới, rồi trả d đã được tách dữ liệu.

Sau khi Clone trả về, Rename có thể đổi tên của bản mới mà tên nguồn không đổi. Tương tự, sửa một nhãn trong bản mới sẽ không sửa nhãn của nguồn. Với Tags nil hoặc không có phần tử, kết quả có độ dài 0 và không cần tạo các phần tử thừa.

Đoạn dưới tập trung vào function cần viết. Toàn bộ types, imports và tests có ở phần Code lời giải đầy đủ ngay trong file này.

```go
func Clone(d Device) Device {
	d.Tags = append([]string(nil), d.Tags...)
	return d
}
```

### Đáp án bài tập 2

Pointer receiver không quyết định một mình dữ liệu nằm trên stack hay heap; việc ấy thuộc phân tích của trình biên dịch. Nó chủ yếu cho người đọc biết phương thức nhận địa chỉ và có thể sửa giá trị được trỏ tới. Còn value receiver copy struct nhưng chưa copy mảng của slice, nên vẫn có thể làm thay đổi một phần tử được chia sẻ.

Nếu muốn lời gọi chỉ thay đổi bản mới, hãy tách Tags trước như Clone đã làm. Nếu muốn nhiều goroutine cùng sửa một thiết bị, bạn còn cần khóa hoặc quy tắc chỉ một bên quản lý; đổi receiver sang con trỏ không tạo ra sự bảo vệ ấy.




### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session009

go 1.25.0
```

#### `reference.go`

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


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `reference_test.go`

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


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
