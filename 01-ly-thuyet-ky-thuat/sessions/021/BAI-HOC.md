# Session 021 — Deferred cleanup

**Nhóm:** Nền tảng. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Sau bài học này, bạn sẽ biết cách close tài nguyên đúng một lần và giữ cả lỗi xử lý lẫn lỗi đóng.

## 2. Fundamental concepts

defer đăng ký một lời gọi sẽ chạy khi hàm hiện tại kết thúc, kể cả khi hàm trả về sớm. Điều này phù hợp với việc đóng tài nguyên: sau khi nhận trách nhiệm quản lý reader, bạn đăng ký Close trước khi đi vào các nhánh đọc và xử lý. Nhờ vậy mỗi nhánh không phải tự nhớ đóng một lần riêng.

Công việc chính và thao tác Close đều có thể thất bại. Nếu chỉ gán lỗi Close vào err, bạn có thể làm mất lỗi đọc hoặc lỗi xử lý trước đó. errors.Join giữ nhiều nguyên nhân trong cùng kết quả, còn kết quả trả về có tên cho phép defer bổ sung lỗi Close ngay trước khi hàm thực sự trả cho bên gọi.

Ví dụ dưới không mở tài nguyên thật mà tạo hai lỗi để bạn theo dõi thứ tự ghép kết quả. Hàm work đặt lỗi công việc trước, rồi defer bổ sung lỗi đóng khi hàm kết thúc. Bạn có thể chạy chương trình độc lập để xem cả hai thông báo còn được giữ.

## 3. Mental model

Ai mở hoặc nhận ownership của resource thì phải biết ai đóng nó. Defer gắn việc đóng với lúc function kết thúc, nên defer trong vòng lặp dài có thể giữ nhiều resources lâu hơn bạn tưởng.

## 4. Worked examples

```go
package main

import (
	"errors"
	"fmt"
)

func work() (err error) {
	defer func() { err = errors.Join(err, errors.New("close failed")) }()
	return errors.New("read failed")
}

func main() {
	err := work()
	fmt.Println(err)
}

// Output:
// read failed
// close failed
```

Dòng read failed xuất phát từ kết quả của work trước khi defer chạy. Dòng close failed được thêm trong defer bằng errors.Join, nên lỗi đóng không ghi đè nguyên nhân ban đầu. Trong lab, bên gọi có thể dùng errors.Is để kiểm tra từng lỗi thay vì phải tách hai dòng thông báo.

Đối số của một lời gọi defer được tính ngay khi đăng ký lời gọi ấy. Trong đoạn bổ sung, số 1 đã được lưu cho Println trước khi n đổi thành 2, nên lúc hàm kết thúc nó vẫn in 1. Bạn đặt đoạn này trong main để nhìn rõ thời điểm defer chạy.

```go
n := 1
defer fmt.Println(n) // in 1 khi hàm kết thúc
n = 2
```

## 5. Why & Trade-offs

Nếu đặt defer trong vòng lặp mở nhiều file, các file chỉ được đóng khi hàm chứa vòng lặp kết thúc, không phải khi từng lượt xong. Bạn có thể tách công việc mỗi lượt thành hàm nhỏ để tài nguyên của lượt đó được đóng sớm. Khi cố ý dùng closure trong defer, hãy nhớ closure có thể đọc biến tại lúc chạy thay vì lưu sẵn đối số.

Defer chạy trên đường return và khi panic đang đi ngược qua các hàm, nhưng nó không tự bắt panic. os.Exit cũng không thực hiện các defer đang chờ, nên cần đặt quyết định kết thúc tiến trình ngoài các hàm đang chịu trách nhiệm dọn tài nguyên.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

[Go chính thức: Defer_statements](https://go.dev/ref/spec#Defer_statements); [Effective Go](https://go.dev/doc/effective_go).
