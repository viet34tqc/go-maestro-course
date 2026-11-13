# Session 040 — Dependencies và repeatable builds

**Nhóm:** Backend thường dùng. Bạn nên đọc trước [Session 039](../039/BAI-HOC.md). Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Qua bài này, bạn sẽ viết được `Digest` và giải thích vì sao các bước xử lý được đặt theo thứ tự đó. Bạn cũng sẽ dùng ví dụ và test để phân biệt kết quả đúng với những lỗi thường gặp khi áp dụng kỹ thuật này.

## 2. Fundamental concepts

Muốn so sánh hai bộ tệp, ta có thể tính digest, tức dấu kiểm tra đại diện cho nội dung. Nhưng map Go không bảo đảm thứ tự duyệt, nên ghép nội dung theo thứ tự range có thể làm cùng dữ liệu cho kết quả khác. Trước khi băm, ta cần biến dữ liệu thành một chuỗi có thứ tự và cách phân tách rõ ràng.

Ví dụ đầu sắp tên tệp rồi ghi độ dài trước mỗi phần. Bước chuẩn bị này quan trọng không kém việc chọn hàm băm.

## 3. Mental model

Build là một phép biến đổi từ source cùng dependencies và toolchain thành artifact. Muốn lặp lại kết quả, bạn cần biết chính xác các đầu vào ấy, thay vì chỉ giữ lại source của ứng dụng.

## 4. Worked examples

```go
package main

import (
	"fmt"
	"sort"
)

func main() {
	files := map[string]string{"b": "two", "a": "one"}
	keys := make([]string, 0, len(files))
	for key := range files {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		fmt.Printf("%d:%s%d:%s;", len(key), key, len(files[key]), files[key])
	}
	fmt.Println()
}

// Output:
// 1:a3:one;1:b3:two;
```

Vòng range đầu chỉ thu tên vào keys; sort.Strings mới quyết định thứ tự a rồi b. Khi in mỗi cặp, chương trình ghi độ dài của key, key, độ dài của value và value. Vì vậy kết quả bắt đầu bằng 1:a3:one, cho biết key a dài một byte và nội dung one dài ba byte.

Ghi độ dài giúp phân biệt các phần dù chúng có chứa ký tự phân cách. Sau khi đã có chuỗi ổn định này, lab tính SHA-256 rồi định dạng thành 64 ký tự hex. Một digest giống nhau chỉ phản ánh dữ liệu được đưa vào băm, không chứng minh môi trường build cũng giống nhau.

Ví dụ thứ hai: Ghép ab với c và ghép a với bc đều tạo abc nếu không ghi ranh giới. Đặt độ dài trước từng phần giúp phân biệt hai bộ dữ liệu này trước khi tính SHA-256. Kết quả băm chỉ đáng tin cho mục đích so sánh khi cách tạo chuỗi đầu vào cũng đã được xác định rõ.

## 5. Why & Trade-offs

Digest hữu ích để so sánh nội dung hoặc phát hiện thay đổi, với điều kiện cách tạo chuỗi đầu vào được xác định rõ. Build tái lập còn phụ thuộc toolchain, biến môi trường và dependency, nên chỉ băm vài tệp chưa bảo đảm hai binary giống nhau. Khi kiểm tra module độc lập, tắt workspace để không vô tình dùng dependency cục bộ.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu Go về chủ đề này](https://go.dev/ref/mod)
- [Các lệnh go](https://pkg.go.dev/cmd/go)

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

#### Bài tập 1 — Viết mã

Viết function theo tên, parameters và return types đã cho:

```go
func Digest(files map[string]string) string
```

Hãy giữ các hành vi sau khi triển khai:

- Hai map có cùng key và nội dung phải tạo cùng digest dù được thêm phần tử theo thứ tự khác. Digest trả về là SHA-256 dạng hex 64 ký tự.
- Thay key hoặc nội dung phải làm thay digest trong những trường hợp test. Hãy sắp key và ghi độ dài trước từng phần để tránh ghép chuỗi nhập nhằng.
- Không sửa input. Map nil được xem là bộ tệp rỗng hợp lệ, không phải lỗi.


#### Bài tập 2 — Giải thích

Vì sao chạy trong workspace thành công nhưng GOWORK=off thất bại? go.sum có phải lockfile giống package-lock không?

Hãy giải thích bằng một tình huống cụ thể: dữ liệu hoặc công việc nào bị ảnh hưởng, rồi bạn sẽ kiểm tra điều gì để phát hiện vấn đề. So sánh với [đáp án](../040/BAI-HOC.md#solutions) sau khi tự trả lời.

#### Dự đoán output

Hãy quay lại chương trình độc lập trong mục Worked examples của bài học và tự viết ra các dòng kết quả trước khi chạy. Với mỗi dòng, chỉ rõ giá trị nào đã đi qua phép xử lý nào; sau đó mới chạy chương trình để đối chiếu.

#### Tìm và sửa lỗi

Đoạn sau cố ý có lỗi và chỉ là phần trích để bạn phân tích. Hãy tìm tình huống làm nó trả sai kết quả hoặc dùng tài nguyên sai, rồi đề xuất sửa ở đâu. Cuối cùng, nêu một test đủ cụ thể để lỗi đó không quay lại.

```go
for name, value := range files {
	fmt.Fprint(&buffer, name, value)
}
```

### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

```go
// Starter: implement the target function; supporting code is provided.
package main

import (
	"fmt"
)

func Digest(files map[string]string) string { panic("exercise not implemented") }
func main()                                 { fmt.Println(Digest(map[string]string{"go.mod": "go 1.25.0", "main.go": "package main"})) }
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

Hàm cần giữ nguyên tên, tham số và kiểu trả về sau:

```go
func Digest(files map[string]string)string
```

Lấy các key của files vào một slice và sắp tăng dần. Tạo strings.Builder, rồi với từng key ghi độ dài key, key, độ dài value và value theo đúng định dạng đề bài. Đừng duyệt trực tiếp map để tạo chuỗi cuối vì thứ tự không ổn định.

Tính sha256.Sum256 trên chuỗi đã dựng và dùng %x để trả dạng hex. Với map nil, danh sách key và chuỗi đều rỗng nên vẫn tính được digest hợp lệ. Hàm chỉ đọc input, không đổi tên tệp hoặc nội dung mà bên gọi đang giữ.

```sh
GOWORK=off GOTOOLCHAIN=local go test -tags exercise ./exercises/b09
```

### Đáp án bài tập 2

Workspace có thể đưa một module cục bộ vào build, khiến máy bạn dùng được dependency chưa được khai báo hoặc phát hành đầy đủ. Khi tắt workspace bằng GOWORK=off, Go phải dựa vào go.mod riêng của module nên vấn đề mới lộ ra.

go.sum chứa checksum để kiểm tra nội dung module và go.mod đã cần xác minh; nó không phải lockfile đóng băng toàn bộ đồ thị phụ thuộc. Khi điều tra khác biệt build, hãy xem cả go.mod, workspace và toolchain, không chỉ so sánh go.sum.

### Đáp án dự đoán output

Chương trình in các dòng sau:

```text
1:a3:one;1:b3:two;
```

Các key được sắp thành a rồi b, còn độ dài key/value được ghi trước nội dung. Vì vậy kết quả không phụ thuộc thứ tự range map.

### Đáp án tìm và sửa lỗi

Range map không có thứ tự cố định, còn ghép key/value không ghi độ dài có thể tạo chuỗi nhập nhằng. Thu và sort key trước, rồi ghi độ dài từng phần vào buffer. Test hai map cùng dữ liệu nhưng khác thứ tự thêm phần tử phải cho cùng digest; thêm trường hợp ghép nhập nhằng để kiểm tra cách phân tách.

Bạn có thể đối chiếu [bài học](../040/BAI-HOC.md) và [code đầy đủ và tests](BAI-HOC.md#solutions) để chọn trường hợp kiểm tra tương ứng.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session040

go 1.25.0
```

#### `main.go`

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


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `main_test.go`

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


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
