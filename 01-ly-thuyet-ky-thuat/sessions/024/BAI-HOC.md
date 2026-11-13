# Session 024 — Panic, recover và error boundaries

**Nhóm:** Nền tảng. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Sau bài học này, bạn sẽ biết cách bắt panic đúng nơi, trả lỗi rõ ràng và vẫn đóng tài nguyên đúng một lần.

## 2. Fundamental concepts

Error phù hợp với lỗi mà luồng chương trình có thể dự kiến và xử lý, chẳng hạn dữ liệu nhập sai hoặc file không tồn tại. Panic dừng đường chạy bình thường của hàm rồi đi ngược qua các hàm đang gọi để chạy defer. Bạn không nên dùng panic thay mọi error, vì bên gọi sẽ khó biết thao tác nào có thể thất bại theo cách thông thường.

Recover chỉ bắt được panic khi nó được gọi trực tiếp trong hàm defer của cùng goroutine đang panic. Khi bắt được, hàm chứa defer kết thúc; chương trình không quay lại câu lệnh ngay sau panic để làm tiếp. Nếu cần báo kết quả lỗi sau khi bắt, một kết quả trả về có tên giúp defer đặt lỗi mà bên gọi sẽ nhận.

Việc bắt panic không tự sửa dữ liệu đã bị thay đổi một phần trước đó. Một nơi nhận callback chỉ nên cho phép tiếp tục khi biết có thể bỏ kết quả của công việc lỗi và giữ dữ liệu còn đáng tin. Panic từ goroutine mới không nằm trong đường defer của goroutine tạo nó, nên cần cách báo lỗi và dọn tài nguyên riêng nếu muốn quản lý.

Hàm run dưới đây bắt panic đồng bộ và chuyển thành error, để main nhìn thấy trạng thái thất bại. Hàm trace bên cạnh dùng hai defer để bạn theo dõi thứ tự chạy ngược khi return. Cả hai nằm trong một chương trình độc lập và không cần chủ động gây lỗi cho tiến trình khác.

## 3. Mental model

Error là kết quả mà caller được kỳ vọng xử lý; panic làm gián đoạn đường chạy hiện tại. Recover chỉ có tác dụng trong goroutine đang panic và tại vị trí defer phù hợp, nên nó không thay cho error handling thông thường.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

func run() (err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("panic: %v", p)
		}
	}()
	panic("boom")
}

func main() {
	fmt.Println(run())
	trace := func() (n int) {
		defer func() { n++ }()
		defer func() { n *= 2 }()
		return 3
	}
	fmt.Println(trace())
}

// Output:
// panic: boom
// 7
```

Run trả lỗi có nội dung panic: boom sau khi defer bắt giá trị "boom". Với trace, return gán n=3 trước, sau đó defer đăng ký sau nhân đôi thành 6, rồi defer đăng ký trước cộng một thành 7. Dòng kết quả 7 vì vậy đến từ thứ tự thực thi cụ thể, không phải vì các defer chạy ngay lúc được đăng ký.

Đoạn bổ sung gọi recover khi chưa có quá trình panic đang đi qua một deferred function. Nó trả nil và không đăng ký bất cứ bộ bắt panic nào cho tương lai. Bạn đặt đoạn này trong main để thấy gọi recover trước một đoạn nguy hiểm không có tác dụng như defer.

```go
// Trong hàm thường, trước panic:
p := recover()
fmt.Println(p == nil) // true; không đăng ký bắt panic sau này
```

## 5. Why & Trade-offs

RunOwned nhận trách nhiệm đóng resource, nên phải Close đúng một lần cả khi callback trả lỗi, callback nil hoặc callback panic. Lỗi công việc, lỗi chuyển từ panic và lỗi Close có thể cùng tồn tại; errors.Join giúp giữ những nguyên nhân ấy. Nếu panic chứa error, dùng %w để errors.Is vẫn nhận diện được nguyên nhân gốc.

Bài không bắt panic của Close và không hứa hỗ trợ con trỏ nil bên trong interface. Với Go 1.25 mặc định, panic(nil) được recover dưới dạng lỗi khác nil, nên không được báo nhầm rằng callback thành công. Defer chạy khi return hoặc panic, nhưng không được chạy bởi os.Exit hay khi tiến trình bị kết thúc từ bên ngoài.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

[Go official: spec#Handling_panics](https://go.dev/ref/spec#Handling_panics); [Go official: defer-panic-and-recover](https://go.dev/blog/defer-panic-and-recover); [Go official: errors@go1.25.0#Join](https://pkg.go.dev/errors@go1.25.0#Join).
