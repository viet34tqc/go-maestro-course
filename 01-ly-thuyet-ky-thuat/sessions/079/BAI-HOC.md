# Session 079 — Secrets, authenticated encryption và redaction

**Nhóm:** Architecture và nâng cao. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Bạn sẽ đọc lại dữ liệu đã mã hóa khi key, nonce và AAD khớp, đồng thời từ chối dữ liệu bị sửa. Hàm Open giúp luyện cách kiểm tra độ dài và xác thực trước khi giao plaintext cho caller.

## 2. Fundamental concepts

Backend có thể cần giữ refresh token để dùng lại, nhưng không muốn người đọc được database thấy token dưới dạng rõ. Authenticated encryption vừa che nội dung vừa giúp phát hiện dữ liệu bị sửa trước khi giải mã được chấp nhận. AES-GCM là một cách làm cần key bí mật và nonce, tức giá trị không được lặp với cùng key. Nonce có thể lưu cùng ciphertext; thứ phải được giữ kín và kiểm soát quyền truy cập riêng là key.

Lab tạo nonce bằng crypto/rand cho mỗi lần mã hóa và gắn thêm AAD, tức dữ liệu được xác thực kèm ciphertext nhưng không bị che nội dung. Ví dụ AAD tenant:a giúp một blob của tenant a không được chấp nhận khi mang sang nơi yêu cầu tenant:b. Bên giải mã cần kiểm tra độ dài blob trước khi cắt nonce và kiểm tra authentication tag trước khi trả plaintext. Nếu key sai, tag sai hoặc AAD khác thì không được trả một phần plaintext để caller tiếp tục sử dụng.

Chương trình sau tách riêng cơ chế vừa giải thích để bạn theo dõi được dữ liệu trước và sau khi xử lý. Đây là chương trình Go độc lập, chỉ dùng standard library:

## 3. Mental model

Encryption giữ nội dung bí mật, authentication của ciphertext giúp phát hiện thay đổi. Key và nonce có quy tắc sử dụng riêng; một ví dụ encrypt/decrypt đúng chưa giải quyết key storage, rotation hoặc quyền truy cập secrets.

## 4. Worked examples

```go
package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"fmt"
)

func main() {
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		panic(err)
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		panic(err)
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		panic(err)
	}
	nonce := make([]byte, aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		panic(err)
	}
	blob := aead.Seal(nil, nonce, []byte("token"), []byte("tenant:a"))
	plain, err := aead.Open(nil, nonce, blob, []byte("tenant:a"))
	fmt.Println(string(plain), err == nil)
	_, err = aead.Open(nil, nonce, blob, []byte("tenant:b"))
	fmt.Println(err != nil)
}

// Output:
// token true
// true
```

Chương trình đọc lại được token khi key, nonce và AAD khớp, nhưng báo lỗi khi chỉ thay AAD sang tenant:b. Hai kết quả cho thấy ciphertext không chỉ được giải mã bằng key: nó còn phải được dùng đúng với dữ liệu xác thực đi kèm. Key và nonce ngẫu nhiên không được in, nên output kiểm tra vẫn ổn định giữa các lần chạy.

Ví dụ tạo key tạm cho một lần chạy. Nếu lưu ciphertext để đọc về sau, bạn phải giữ key đúng cách; mất key thì không giải mã lại được. Production cần cách nạp, thay và nhận diện key để vẫn đọc được bản ghi cũ, còn commit key cùng repository làm mất mục tiêu bảo vệ khi repository bị lộ.

Cookie của session cũng cần được bảo vệ vì mã hóa token trong store không tự bảo vệ cách browser gửi mã session. Secure giới hạn việc gửi cookie qua HTTPS, HttpOnly ngăn JavaScript đọc cookie qua API thông thường, còn SameSite giúp kiểm soát việc gửi cookie trong những request từ website khác. Những thuộc tính này cần được chọn theo flow đăng nhập thực tế, cùng các biện pháp CSRF phù hợp, thay vì coi mã hóa là đủ cho toàn bộ session.

## 5. Why & Trade-offs

AES-GCM phù hợp khi backend cần giữ bí mật nhưng vẫn phải giải mã lại, như refresh token để gọi IdP. Việc chọn thuật toán đúng chưa đủ nếu key được lưu cùng nơi dễ bị lộ hoặc nonce được dùng lại với cùng key. Mật khẩu người dùng có mục tiêu khác và cần password hashing phù hợp, không nên áp cách mã hóa có thể giải ngược này để lưu mật khẩu.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional