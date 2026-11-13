# Session 039 — Lời giải: Automated quality gates

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Hàm cần giữ nguyên tên, tham số và kiểu trả về sau:

```go
func Check(results []Result)error
```

Trước hết từ chối danh sách rỗng, vì không có kết quả không chứng minh bước kiểm tra nào đã chạy. Duyệt từng Result và dùng strings.TrimSpace để phát hiện tên chỉ có khoảng trắng. Dùng map lưu tên đã gặp để từ chối tên trùng, thay vì để báo cáo đếm một bước nhiều lần.

Với mỗi Result có Err khác nil, thêm Name vào danh sách lỗi. Nếu danh sách này rỗng thì trả nil; nếu có lỗi, sắp tên rồi ghép đúng tiền tố failed gates: và dấu phân cách yêu cầu. Check chỉ xử lý dữ liệu đầu vào, không gọi shell để tự chạy lại các bước.

```sh
GOWORK=off GOTOOLCHAIN=local go test -tags exercise ./exercises/b08
```

## Đáp án bài tập 2

CI có thể xanh vì điều kiện cấu hình đã bỏ qua toàn bộ package test. Muốn đánh giá kết quả, cần đọc lệnh thực sự chạy và danh sách test được chọn, thay vì chỉ nhìn màu trạng thái.

go vet không thay race detector: nó phân tích mã mà không thực hiện mọi lịch chạy đồng thời. Ngược lại, -race chỉ phát hiện race trên những đường được chạy trong lần kiểm tra ấy. Vì vậy một lần -race xanh cũng không chứng minh mọi nhánh chưa chạy đều an toàn.

## Đáp án dự đoán output

Chương trình in các dòng sau:

```text
failed gates: tests, vet
```

sort.Strings đưa tests lên trước vet; strings.Join giữ đúng dấu phẩy và khoảng trắng giữa hai tên.

## Đáp án tìm và sửa lỗi

Danh sách rỗng không có bước nào để chứng minh đã kiểm tra, nên trả nil ở đây tạo báo cáo thành công sai. Sửa nhánh này thành trả lỗi. Kiểm tra cả nil và slice rỗng để không vô tình chỉ xử lý một dạng đầu vào rỗng.

Bạn có thể đối chiếu [bài học](../039/BAI-HOC.md) và [code đầy đủ và tests](LOI-GIAI.md) để chọn trường hợp kiểm tra tương ứng.


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session039

go 1.25.0
```

### `main.go`

```go
package main

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

type Result struct {
	Name string
	Err  error
}

func Check(results []Result) error {
	if len(results) == 0 {
		return errors.New("no gates executed")
	}
	seen := map[string]bool{}
	var failed []string
	for _, r := range results {
		if strings.TrimSpace(r.Name) == "" || seen[r.Name] {
			return errors.New("invalid or duplicate gate")
		}
		seen[r.Name] = true
		if r.Err != nil {
			failed = append(failed, r.Name)
		}
	}
	if len(failed) == 0 {
		return nil
	}
	sort.Strings(failed)
	return fmt.Errorf("failed gates: %s", strings.Join(failed, ", "))
}
func main() { fmt.Println(Check([]Result{{Name: "vet"}, {Name: "tests"}})) }
```


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `main_test.go`

```go
package main

import (
	"errors"
	"testing"
)

func TestCheck(t *testing.T) {
	if err := Check([]Result{{Name: "vet"}, {Name: "race"}}); err != nil {
		t.Fatal(err)
	}
	err := Check([]Result{{Name: "z", Err: errors.New("bad")}, {Name: "a", Err: errors.New("bad")}})
	if err == nil || err.Error() != "failed gates: a, z" {
		t.Fatalf("%v", err)
	}
	for _, rows := range [][]Result{nil, {{Name: " "}}, {{Name: "test"}, {Name: "test"}}} {
		if err := Check(rows); err == nil {
			t.Fatalf("accepted %v", rows)
		}
	}
}
```


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
