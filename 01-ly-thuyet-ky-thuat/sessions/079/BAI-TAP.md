# Session 079 — Bài tập: Secrets, authenticated encryption và redaction

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết code:** hoàn thành `func Open(key, blob, aad []byte)([]byte,error)` trong khung code bên dưới. Giữ nguyên tên hàm, tham số, kiểu trả về và tests. Open phải đọc lại được ciphertext vừa tạo nhưng trả lỗi khi dữ liệu bị sửa, AAD khác, blob quá ngắn hoặc key không hợp lệ. Nếu authentication tag không khớp, caller không được nhận plaintext để sử dụng tiếp.
2. **Giải thích:** Refresh token đã mã hóa có còn an toàn nếu key được commit trong cùng repository không? Cho một ví dụ cụ thể và cách kiểm tra.
3. **Đoán kết quả:** trước khi hoàn thiện và chạy chương trình ở khung code bài tập, dự đoán output của `main` trong source. Giải thích nhánh code tạo từng giá trị, không dựa vào tốc độ goroutine.
4. **Tìm lỗi:** Open cắt `nonce:=blob[:nonceSize]` trước khi kiểm tra độ dài. Ciphertext ngắn khiến server panic. Cần kiểm tra gì trước khi cắt và trả lỗi thế nào? Chỉ rõ nơi cần sửa và một test ngăn lỗi quay lại.

## Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

### `exercise.go`

```go
package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"fmt"
)

func Seal(key, plaintext, aad []byte) ([]byte, error) {
	b, e := aes.NewCipher(key)
	if e != nil {
		return nil, e
	}
	a, e := cipher.NewGCM(b)
	if e != nil {
		return nil, e
	}
	nonce := make([]byte, a.NonceSize())
	if _, e = rand.Read(nonce); e != nil {
		return nil, e
	}
	return a.Seal(nonce, nonce, plaintext, aad), nil
}
func Open(key, blob, aad []byte) ([]byte, error) { panic("exercise not implemented") }
func main() {
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		panic(err)
	}
	blob, err := Seal(key, []byte("demo"), []byte("tenant:a"))
	if err != nil {
		panic(err)
	}
	plain, err := Open(key, blob, []byte("tenant:a"))
	fmt.Println(string(plain), err)
}

var (
	_ = aes.NewCipher
	_ = cipher.NewGCM
	_ = rand.Read
	_ = errors.New
	_ = fmt.Sprint
)
```


## Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](LOI-GIAI.md) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.
