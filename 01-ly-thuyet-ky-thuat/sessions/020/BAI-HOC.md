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

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

[Go chính thức: Errors](https://pkg.go.dev/errors); [Effective Go](https://go.dev/doc/effective_go).
