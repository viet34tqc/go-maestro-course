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

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

[Go chính thức: Composite_literals](https://go.dev/ref/spec#Composite_literals); [Effective Go](https://go.dev/doc/effective_go).
