# Session 079 — Lời giải: Secrets, authenticated encryption và redaction

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Hàm cần viết: `func Open(key, blob, aad []byte)([]byte,error)`.

Bạn có thể đối chiếu với [code đầy đủ và tests](LOI-GIAI.md); các kiểu và hàm phụ nằm cùng file để bạn xem chúng phối hợp ra sao. Đoạn hàm dưới cần đặt trong package của ví dụ, vì vậy không chạy độc lập như chương trình nhỏ ở phần lý thuyết:

```go
func Open(key, blob, aad []byte) ([]byte, error) {
	b, err := aes.NewCipher(key)
	if err != nil {
		return nil, errors.New("invalid key")
	}
	a, err := cipher.NewGCM(b)
	if err != nil {
		return nil, errors.New("cipher unavailable")
	}
	if len(blob) < a.NonceSize()+a.Overhead() {
		return nil, errors.New("invalid ciphertext")
	}
	plain, err := a.Open(nil, blob[:a.NonceSize()], blob[a.NonceSize():], aad)
	if err != nil {
		return nil, errors.New("authentication failed")
	}
	return plain, nil
}
```

Open khởi tạo cipher và GCM từ key rồi xử lý lỗi bằng giá trị trả về. Trước khi slice nonce, nó kiểm tra blob đủ nonce cùng authentication tag, nên input ngắn không làm server panic. GCM chỉ trả plaintext khi ciphertext và AAD qua xác thực; nếu sai, hàm trả lỗi an toàn mà không giao dữ liệu chưa được tin cho caller. Test cần bao gồm cả sai key và sửa một phần blob để kiểm tra những đường từ chối này.


## Đáp án bài tập 2

**Câu hỏi:** Encrypted refresh token có an toàn nếu key được commit trong cùng repository không?

Không, vì người có repository và ciphertext có thể dùng key trong repo để giải mã token. Mã hóa vẫn hoạt động đúng về thuật toán, nhưng nơi giữ key đã làm mất mục tiêu bảo vệ bí mật khi dữ liệu bị lộ. Cần tách key khỏi code, giới hạn quyền đọc và thay key đã bị lộ theo kế hoạch xử lý dữ liệu cũ.

Envelope lưu dữ liệu nên có key ID để biết bản ghi đang dùng key nào trong giai đoạn rotation. Test sai key, AAD khác, ciphertext bị sửa và blob quá ngắn đều phải trả lỗi mà không trả plaintext. Khi debug cũng không in token hoặc key ra log, vì log có thể làm lộ bí mật dù store đã mã hóa.

## Đáp án bài tập 3 — Đoán kết quả

```text
demo <nil>
```

Seal và Open dùng cùng key và AAD nên đọc lại được demo, không có lỗi. Key và nonce ngẫu nhiên nhưng không được in; output vẫn là demo <nil>.

## Đáp án bài tập 4 — Tìm lỗi

Trước khi cắt blob, kiểm tra đủ nonce và authentication tag. Blob ngắn phải trả lỗi an toàn, không panic. Test byte rỗng, ngắn hơn nonce, thiếu tag và dữ liệu bị sửa; không trường hợp lỗi nào được trả plaintext.


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session079

go 1.25.0
```

### `main.go`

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
func Open(key, blob, aad []byte) ([]byte, error) {
	b, err := aes.NewCipher(key)
	if err != nil {
		return nil, errors.New("invalid key")
	}
	a, err := cipher.NewGCM(b)
	if err != nil {
		return nil, errors.New("cipher unavailable")
	}
	if len(blob) < a.NonceSize()+a.Overhead() {
		return nil, errors.New("invalid ciphertext")
	}
	plain, err := a.Open(nil, blob[:a.NonceSize()], blob[a.NonceSize():], aad)
	if err != nil {
		return nil, errors.New("authentication failed")
	}
	return plain, nil
}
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
```


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `main_test.go`

```go
package main

import (
	"testing"
)

func TestAEAD(t *testing.T) {
	key := make([]byte, 32)
	blob, e := Seal(key, []byte("refresh-secret"), []byte("a"))
	if e != nil {
		t.Fatal(e)
	}
	p, e := Open(key, blob, []byte("a"))
	if e != nil || string(p) != "refresh-secret" {
		t.Fatal(e)
	}
	if _, e = Open(key, blob, []byte("b")); e == nil {
		t.Fatal("wrong tenant accepted")
	}
	blob[len(blob)-1] ^= 1
	if _, e = Open(key, blob, []byte("a")); e == nil {
		t.Fatal("tamper accepted")
	}
	if _, e = Open(key, []byte("short"), nil); e == nil {
		t.Fatal("short accepted")
	}
	if _, e = Open([]byte("bad"), blob, nil); e == nil {
		t.Fatal("bad key accepted")
	}
}
```


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
