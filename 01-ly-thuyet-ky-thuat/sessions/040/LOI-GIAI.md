# Session 040 — Lời giải: Dependencies và repeatable builds

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Hàm cần giữ nguyên tên, tham số và kiểu trả về sau:

```go
func Digest(files map[string]string)string
```

Lấy các key của files vào một slice và sắp tăng dần. Tạo strings.Builder, rồi với từng key ghi độ dài key, key, độ dài value và value theo đúng định dạng đề bài. Đừng duyệt trực tiếp map để tạo chuỗi cuối vì thứ tự không ổn định.

Tính sha256.Sum256 trên chuỗi đã dựng và dùng %x để trả dạng hex. Với map nil, danh sách key và chuỗi đều rỗng nên vẫn tính được digest hợp lệ. Hàm chỉ đọc input, không đổi tên tệp hoặc nội dung mà bên gọi đang giữ.

```sh
GOWORK=off GOTOOLCHAIN=local go test -tags exercise ./exercises/b09
```

## Đáp án bài tập 2

Workspace có thể đưa một module cục bộ vào build, khiến máy bạn dùng được dependency chưa được khai báo hoặc phát hành đầy đủ. Khi tắt workspace bằng GOWORK=off, Go phải dựa vào go.mod riêng của module nên vấn đề mới lộ ra.

go.sum chứa checksum để kiểm tra nội dung module và go.mod đã cần xác minh; nó không phải lockfile đóng băng toàn bộ đồ thị phụ thuộc. Khi điều tra khác biệt build, hãy xem cả go.mod, workspace và toolchain, không chỉ so sánh go.sum.

## Đáp án dự đoán output

Chương trình in các dòng sau:

```text
1:a3:one;1:b3:two;
```

Các key được sắp thành a rồi b, còn độ dài key/value được ghi trước nội dung. Vì vậy kết quả không phụ thuộc thứ tự range map.

## Đáp án tìm và sửa lỗi

Range map không có thứ tự cố định, còn ghép key/value không ghi độ dài có thể tạo chuỗi nhập nhằng. Thu và sort key trước, rồi ghi độ dài từng phần vào buffer. Test hai map cùng dữ liệu nhưng khác thứ tự thêm phần tử phải cho cùng digest; thêm trường hợp ghép nhập nhằng để kiểm tra cách phân tách.

Bạn có thể đối chiếu [bài học](../040/BAI-HOC.md) và [code đầy đủ và tests](LOI-GIAI.md) để chọn trường hợp kiểm tra tương ứng.


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session040

go 1.25.0
```

### `main.go`

```go
package main

import (
	"crypto/sha256"
	"fmt"
	"sort"
	"strings"
)

func Digest(files map[string]string) string {
	keys := make([]string, 0, len(files))
	for k := range files {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	for _, k := range keys {
		fmt.Fprintf(&b, "%d:%s%d:%s", len(k), k, len(files[k]), files[k])
	}
	return fmt.Sprintf("%x", sha256.Sum256([]byte(b.String())))
}
func main() { fmt.Println(Digest(map[string]string{"go.mod": "go 1.25.0", "main.go": "package main"})) }
```


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `main_test.go`

```go
package main

import "testing"

func TestDigest(t *testing.T) {
	if got := Digest(nil); got != "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855" {
		t.Fatalf("empty SHA-256: %s", got)
	}

	a := map[string]string{"a": "bc", "d": "e"}
	b := map[string]string{"d": "e", "a": "bc"}
	if Digest(a) != Digest(b) {
		t.Fatal("insertion order changed digest")
	}
	before := Digest(a)
	if a["a"] != "bc" || len(a) != 2 {
		t.Fatal("input mutated")
	}
	a["a"] = "changed"
	if Digest(a) == before {
		t.Fatal("content change invisible")
	}
	if Digest(map[string]string{"ab": "c"}) == Digest(map[string]string{"a": "bc"}) {
		t.Fatal("ambiguous serialization")
	}
	if len(Digest(nil)) != 64 {
		t.Fatal("empty manifest hash missing")
	}
}
```


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
