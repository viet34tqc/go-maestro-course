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

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết code:** hoàn thành `func Open(key, blob, aad []byte)([]byte,error)` trong khung code bên dưới. Giữ nguyên tên hàm, tham số, kiểu trả về và tests. Open phải đọc lại được ciphertext vừa tạo nhưng trả lỗi khi dữ liệu bị sửa, AAD khác, blob quá ngắn hoặc key không hợp lệ. Nếu authentication tag không khớp, caller không được nhận plaintext để sử dụng tiếp.
2. **Giải thích:** Refresh token đã mã hóa có còn an toàn nếu key được commit trong cùng repository không? Cho một ví dụ cụ thể và cách kiểm tra.
3. **Đoán kết quả:** trước khi hoàn thiện và chạy chương trình ở khung code bài tập, dự đoán output của `main` trong source. Giải thích nhánh code tạo từng giá trị, không dựa vào tốc độ goroutine.
4. **Tìm lỗi:** Open cắt `nonce:=blob[:nonceSize]` trước khi kiểm tra độ dài. Ciphertext ngắn khiến server panic. Cần kiểm tra gì trước khi cắt và trả lỗi thế nào? Chỉ rõ nơi cần sửa và một test ngăn lỗi quay lại.

### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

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

Hàm cần viết: `func Open(key, blob, aad []byte)([]byte,error)`.

Bạn có thể đối chiếu với [code đầy đủ và tests](BAI-HOC.md#solutions); các kiểu và hàm phụ nằm cùng file để bạn xem chúng phối hợp ra sao. Đoạn hàm dưới cần đặt trong package của ví dụ, vì vậy không chạy độc lập như chương trình nhỏ ở phần lý thuyết:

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


### Đáp án bài tập 2

**Câu hỏi:** Encrypted refresh token có an toàn nếu key được commit trong cùng repository không?

Không, vì người có repository và ciphertext có thể dùng key trong repo để giải mã token. Mã hóa vẫn hoạt động đúng về thuật toán, nhưng nơi giữ key đã làm mất mục tiêu bảo vệ bí mật khi dữ liệu bị lộ. Cần tách key khỏi code, giới hạn quyền đọc và thay key đã bị lộ theo kế hoạch xử lý dữ liệu cũ.

Envelope lưu dữ liệu nên có key ID để biết bản ghi đang dùng key nào trong giai đoạn rotation. Test sai key, AAD khác, ciphertext bị sửa và blob quá ngắn đều phải trả lỗi mà không trả plaintext. Khi debug cũng không in token hoặc key ra log, vì log có thể làm lộ bí mật dù store đã mã hóa.

### Đáp án bài tập 3 — Đoán kết quả

```text
demo <nil>
```

Seal và Open dùng cùng key và AAD nên đọc lại được demo, không có lỗi. Key và nonce ngẫu nhiên nhưng không được in; output vẫn là demo <nil>.

### Đáp án bài tập 4 — Tìm lỗi

Trước khi cắt blob, kiểm tra đủ nonce và authentication tag. Blob ngắn phải trả lỗi an toàn, không panic. Test byte rỗng, ngắn hơn nonce, thiếu tag và dữ liệu bị sửa; không trường hợp lỗi nào được trả plaintext.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session079

go 1.25.0
```

#### `main.go`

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


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `main_test.go`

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


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
