# Session 004 — Structs và composite literals

**Nhóm:** Nền tảng. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Sau bài học này, bạn sẽ biết cách tạo struct bằng tên trường. Bạn cũng sẽ biết cách copy Tags để sửa bản mới mà không đổi bản gốc.

## 2. Fundamental concepts

Struct là kiểu dữ liệu giúp bạn gom những thông tin có liên quan vào một giá trị. Chẳng hạn, một thiết bị có tên và một danh sách nhãn; kiểu `Device` dưới đây đặt hai thông tin ấy vào các trường, còn gọi là fields, `Name` và `Tags`. Khi viết `Device{Name: "router"}`, bạn đang tạo một giá trị Device và ghi rõ tên trường nhận dữ liệu. Cách tạo giá trị bằng dấu ngoặc nhọn này được gọi là composite literal.

Khi tạo struct bằng literal có ghi tên trường, như `Device{Name: "router"}`, bạn không bắt buộc phải điền tất cả các trường. Trường nào được bỏ trống sẽ tự nhận giá trị mặc định của kiểu dữ liệu đó, gọi là zero value. Chẳng hạn, trường string chưa được điền sẽ là chuỗi rỗng `""`, còn trường slice chưa được điền sẽ là `nil`. Go cho phép tạo `Device{Name: ""}` vì chuỗi rỗng vẫn là một giá trị string hợp lệ; nếu ứng dụng yêu cầu thiết bị phải có tên, bạn cần tự viết bước kiểm tra yêu cầu ấy.

Khi bạn gán `b := a`, Go sao chép các trường của struct a sang struct b. Tuy nhiên, trường slice chỉ giữ thông tin về nơi chứa phần tử, độ dài và sức chứa, chứ không chứa trực tiếp toàn bộ phần tử. Vì vậy, a.Tags và b.Tags có thể vẫn dùng chung backing array, tức mảng chứa phần tử của slice. Muốn sửa nhãn của b mà không đổi nhãn của a, bạn cần tạo một slice có mảng riêng.

Trong chương trình sau, a ban đầu có tên router và nhãn edge. Sau khi gán a cho b, chương trình copy Tags trước rồi mới đổi nhãn của b thành core. Bạn có thể lưu toàn bộ đoạn này thành `main.go` và chạy `go run main.go`; phần `// Output:` ghi kết quả cần thấy.

## 3. Mental model

Hãy hình dung struct là một phiếu thông tin. Copy phiếu sẽ copy các field, nhưng nếu field ghi vị trí một mảng thì hai phiếu vẫn có thể chỉ đến cùng mảng ấy. Muốn biết có độc lập không, hãy lần theo dữ liệu thật nằm ở đâu.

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

func main() {
	a := Device{Name: "router", Tags: []string{"edge"}}
	b := a
	b.Tags = append([]string(nil), a.Tags...)
	b.Tags[0] = "core"
	fmt.Println(a.Name, a.Tags[0], b.Tags[0])
}

// Output:
// router edge core
```

Dòng in cho thấy a vẫn có nhãn edge trong khi b đã có nhãn core. Điểm quyết định nằm ở lệnh gán b.Tags: lệnh này thay slice dùng chung bằng một slice chứa các phần tử đã được copy. Nếu bỏ lệnh đó, phép gán `b.Tags[0] = "core"` sẽ sửa mảng chung và nhãn của a cũng đổi theo.

Đoạn bổ sung sau chỉ điền Name và bỏ qua Tags. Vì Tags nhận giá trị mặc định là nil, phép kiểm tra nil cho kết quả true, còn len vẫn trả 0. Đây là đoạn đặt trong hàm main có sẵn kiểu Device và import fmt ở ví dụ trước, không phải một chương trình độc lập.

```go
d := Device{Name: "router"}
fmt.Println(d.Tags == nil, len(d.Tags)) // true 0
```

## 5. Why & Trade-offs

Bạn nên copy slice khi hàm trả một bản dữ liệu mà bên gọi được phép sửa mà không ảnh hưởng dữ liệu nguồn. Việc copy cần thêm bộ nhớ và thời gian theo số phần tử, nhưng đổi lại giúp quy tắc sửa dữ liệu trở nên rõ ràng. Nếu chủ động dùng chung slice để tránh copy, hãy nói rõ bên nào được phép sửa và trong khoảng thời gian nào.

Copy slice chỉ tách mảng chứa các phần tử. Nếu mỗi phần tử lại là con trỏ đến một đối tượng, các con trỏ được copy vẫn trỏ đến đối tượng cũ. Khi ấy, muốn có bản sao độc lập hoàn toàn, bạn còn phải quyết định có copy từng đối tượng được trỏ tới hay không.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

[Go chính thức: Composite_literals](https://go.dev/ref/spec#Composite_literals); [Effective Go](https://go.dev/doc/effective_go).

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết mã:** Bạn hãy viết hàm Snapshot(name, tags): giữ Name và copy Tags. Sửa dữ liệu vào không được làm đổi kết quả, và ngược lại. Tags nil hoặc rỗng đều cho độ dài 0.
2. **Giải thích:** Sau khi thử viết mã, hãy trả lời các câu hỏi sau và chỉ rõ điều gì trong cách hoạt động của Go dẫn đến kết quả đó. Vì sao b := a vẫn chia sẻ Tags dù đã copy struct Device? Ghi tên trường khi tạo struct giúp gì lúc thêm trường mới?



### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

```go
// Package a01 contains an intentionally unfinished student exercise.
package a01

type Device struct {
	Name string
	Tags []string
}

func Snapshot(name string, tags []string) Device {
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

Snapshot cần giữ nguyên name và tạo một danh sách Tags riêng trước khi trả Device. Biểu thức `[]string(nil)` tạo điểm bắt đầu là một slice string nil; dấu `tags...` đưa lần lượt các phần tử của tags vào append. Khi tags có phần tử, append tạo mảng mới để chứa chúng, nên việc sửa phần tử của kết quả không tác động đến slice đầu vào.

Nếu tags là nil hoặc không có phần tử, không có gì được thêm vào và kết quả vẫn có độ dài 0. Bài tập chỉ yêu cầu độ dài bằng 0 cho hai trường hợp này, không yêu cầu giữ lại sự khác nhau giữa slice nil và slice rỗng khác nil. Cuối cùng, literal có tên trường đặt name vào Name và slice đã copy vào Tags.

Đoạn dưới tập trung vào function cần viết. Toàn bộ types, imports và tests có ở phần Code lời giải đầy đủ ngay trong file này.

```go
func Snapshot(name string, tags []string) Device {
	return Device{Name: name, Tags: append([]string(nil), tags...)}
}
```

### Đáp án bài tập 2

Lệnh `b := a` sao chép thông tin của slice Tags, trong đó có địa chỉ mảng, độ dài và sức chứa. Nó không sao chép mảng chứa các phần tử. Vì hai slice còn giữ cùng địa chỉ mảng, sửa một phần tử qua b.Tags cũng có thể làm a.Tags nhìn thấy giá trị mới; muốn tránh điều đó, cần tạo slice mới như Snapshot đã làm.

Ghi tên trường trong literal giúp người đọc biết mỗi giá trị có ý nghĩa gì mà không phải nhớ thứ tự khai báo. Nếu struct có thêm trường, các literal đang ghi rõ Name và Tags vẫn diễn đạt đúng hai trường ấy. Riêng khi phần tử Tags là con trỏ, copy slice chưa đủ để tách các đối tượng được trỏ tới; mức độ copy cần dựa vào việc bên nhận có được sửa những đối tượng đó hay không.




### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session004

go 1.25.0
```

#### `reference.go`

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


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `reference_test.go`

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


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
