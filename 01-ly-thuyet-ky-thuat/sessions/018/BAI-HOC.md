# Session 018 — Struct embedding

**Nhóm:** Nền tảng. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Sau bài học này, bạn sẽ biết cách tạo struct có Metadata nhúng và gọi đúng phương thức của từng kiểu.

## 2. Fundamental concepts

Nhúng struct, gọi là embedding, nghĩa là đưa một kiểu vào struct khác dưới dạng trường không ghi tên riêng. Request trong ví dụ nhúng Metadata, nên r.Tenant là cách viết ngắn của r.Metadata.Tenant. Go gọi việc đưa trường hoặc phương thức ra cách truy cập ngắn như vậy là promotion; dữ liệu Metadata vẫn nằm trong trường nhúng của Request.

Nếu Request tự có Label, lời gọi r.Label sẽ chọn phương thức của Request. Phương thức Metadata.Label vẫn tồn tại và gọi được qua r.Metadata.Label. Metadata không tự biết nó được đặt trong Request, nên cách nhúng này không tạo cơ chế phương thức lớp cha tự chuyển sang phương thức lớp con.

Chương trình sau tạo Request bằng literal lồng nhau để điền Tenant vào Metadata, rồi điền Path của Request. Sau đó, nó gọi cả hai phiên bản Label để bạn thấy chúng làm việc với hai receiver khác nhau. Đây là chương trình hoàn chỉnh có thể chạy riêng.

## 3. Mental model

Embedding giúp một type đưa methods của field được embed ra cách gọi thuận tiện hơn. Nó không biến hai types thành quan hệ kế thừa, và methods được promote vẫn thực hiện trên receiver vốn có của chúng.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

type Metadata struct{ Tenant string }

func (m Metadata) Label() string { return "meta/" + m.Tenant }

type Request struct {
	Metadata
	Path string
}

func (r Request) Label() string { return "request/" + r.Tenant + r.Path }

func main() {
	r := Request{Metadata: Metadata{Tenant: "a"}, Path: "/devices"}
	fmt.Println(r.Tenant)
	fmt.Println(r.Label(), r.Metadata.Label())
}

// Output:
// a
// request/a/devices meta/a
```

r.Tenant đọc được giá trị a nhờ đường truy cập được rút ngắn từ r.Metadata.Tenant. Nhưng hai lời gọi Label cho hai chuỗi khác nhau: Request dùng cả tenant và path, còn Metadata chỉ dùng tenant. Phương thức ngoài không xóa hay thay nội dung của phương thức thuộc Metadata.

Đoạn bổ sung ghi đầy đủ đường đi r.Metadata.Tenant thay vì dùng cách gọi ngắn. Khi tạo literal, bạn cũng phải viết Metadata: Metadata{...} vì Tenant không được khai báo trực tiếp trong Request. Bạn đặt đoạn này trong main với các kiểu đã có.

```go
r := Request{Metadata: Metadata{Tenant: "b"}}
fmt.Println(r.Metadata.Tenant) // b
```

## 5. Why & Trade-offs

Embedding phù hợp khi một kiểu thật sự muốn công bố các trường hoặc phương thức của kiểu chứa bên trong. Nếu chỉ muốn giữ một thành phần để tự ủy quyền vài lời gọi, trường có tên thường giúp API dễ kiểm soát hơn. Khi hai trường nhúng đưa ra cùng tên ở cùng mức, bạn cần viết đường dẫn đầy đủ thay vì dựa vào cách truy cập ngắn bị mơ hồ.

Literal chỉ được ghi tên các trường khai báo trực tiếp trong struct đang tạo. Vì vậy Request{Tenant:"x"} không hợp lệ dù r.Tenant là phép đọc hợp lệ sau khi đã có r. Hãy phân biệt cú pháp tạo giá trị với cú pháp truy cập giá trị đã tạo.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

[Go chính thức: Struct_types](https://go.dev/ref/spec#Struct_types); [Effective Go](https://go.dev/doc/effective_go).
