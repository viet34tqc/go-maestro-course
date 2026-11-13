# Session 042 — Database pools, migrations và transactions

**Nhóm:** Backend thường dùng. Bạn nên đọc trước [Session 040](../040/BAI-HOC.md). Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Qua bài này, bạn sẽ viết được `Transfer` và giải thích vì sao các bước xử lý được đặt theo thứ tự đó. Bạn cũng sẽ dùng ví dụ và test để phân biệt kết quả đúng với những lỗi thường gặp khi áp dụng kỹ thuật này.

## 2. Fundamental concepts

Chuyển tiền cần trừ tài khoản này và cộng tài khoản kia như một công việc chung. Nếu chương trình chỉ thực hiện được một nửa, tổng tiền sẽ sai. Transaction là giao dịch bảo đảm các thay đổi cùng được ghi hoặc cùng bị hủy; connection pool là nhóm kết nối DB được dùng lại giữa nhiều yêu cầu.

Ví dụ đầu dùng hai biến trong bộ nhớ để thấy thứ tự kiểm tra trước khi thay đổi. Nó chưa mở PostgreSQL và cũng chưa thay cho transaction thực sự.

## 3. Mental model

Transaction gom nhiều thay đổi thành một đơn vị commit hoặc rollback. Connection pool giới hạn số đường tới DB; giữ transaction chờ quá lâu cũng là giữ một phần capacity của pool.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

func transfer(a, b, amount int64) (int64, int64, bool) {
	if amount <= 0 || a < amount {
		return a, b, false
	}
	return a - amount, b + amount, true
}
func main() {
	a, b, ok := transfer(100, 0, 25)
	fmt.Println(a, b, ok)
	a, b, ok = transfer(a, b, 200)
	fmt.Println(a, b, ok)
}

// Output:
// 75 25 true
// 75 25 false
```

Hàm transfer từ chối số tiền không dương hoặc lớn hơn số dư a. Trong nhánh này, nó trả lại nguyên a và b cùng false, nên lời gọi chuyển 200 không làm mất số dư đã có. Khi đủ tiền, hàm trả a trừ amount và b cộng amount cùng true; sau lần chuyển 25, hai số dư trở thành 75 và 25.

Lab bổ sung những kiểm tra mà ví dụ ngắn chưa có: tài khoản phải tồn tại, hai tài khoản phải khác nhau và phép cộng không được vượt int64. Lab còn dùng mutex để nhiều goroutine không cùng đọc số dư cũ rồi ghi đè kết quả của nhau.

Ví dụ thứ hai: Migration là bước đổi schema, tức cấu trúc bảng, theo phiên bản, chẳng hạn đi từ 0 lên 1 rồi mới lên 2. Lab không cho nhảy từ 0 lên 2 và không thay đổi gì khi chạy lại cùng version. Trong Transfer, cùng một mutex bao trùm đọc, kiểm tra và ghi số dư, nên lần chuyển khác không thể chen vào giữa.

## 5. Why & Trade-offs

Ledger chỉ là mô hình trong bộ nhớ; mutex của nó không kiểm chứng transaction, pool hoặc migration trên PostgreSQL. Khi dùng DB thật, tránh giữ SQL transaction đang mở trong lúc chờ API từ xa, vì kết nối và khóa có thể bị giữ lâu. Nếu mất kết nối lúc Commit, kết quả có thể chưa rõ: không được coi timeout là bằng chứng chắc chắn chưa ghi rồi thử lại mù quáng.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu Go về chủ đề này](https://go.dev/doc/database/execute-transactions)
- [Các lệnh go](https://pkg.go.dev/cmd/go)
