# Session 039 — Automated quality gates

**Nhóm:** Backend thường dùng. Bạn nên đọc trước [Session 038](../038/BAI-HOC.md). Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Qua bài này, bạn sẽ viết được `Check` và giải thích vì sao các bước xử lý được đặt theo thứ tự đó. Bạn cũng sẽ dùng ví dụ và test để phân biệt kết quả đúng với những lỗi thường gặp khi áp dụng kỹ thuật này.

## 2. Fundamental concepts

Một pipeline xanh chỉ có ý nghĩa khi biết các bước nào đã thực sự chạy. go vet tìm một số lỗi đáng ngờ qua phân tích mã, go test chạy các test, còn go test -race quan sát việc truy cập bộ nhớ khi chạy. Chúng bổ sung cho nhau chứ không cùng chứng minh một điều.

Hàm Check của bài không chạy các công cụ ấy. Nó nhận kết quả đã có và tạo báo cáo ổn định, để người đọc dễ biết bước kiểm tra nào bị lỗi.

## 3. Mental model

Quality gates là các phép kiểm tra có phạm vi khác nhau. Compiler, unit tests và race detector tìm những loại lỗi khác nhau; một lệnh xanh không có nghĩa mọi thuộc tính của hệ thống đều đúng.

## 4. Worked examples

```go
package main

import (
	"fmt"
	"sort"
	"strings"
)

func main() {
	failed := []string{"vet", "tests"}
	sort.Strings(failed)
	fmt.Println("failed gates: " + strings.Join(failed, ", "))
}

// Output:
// failed gates: tests, vet
```

Biến failed chứa tên hai bước kiểm tra chưa đạt. sort.Strings sắp tên theo thứ tự tăng dần, còn strings.Join ghép các tên bằng dấu phẩy và một khoảng trắng. Nhờ sắp trước, báo cáo luôn là failed gates: tests, vet dù nơi thu thập kết quả đưa tên theo thứ tự khác.

Thứ tự ổn định làm test và việc so sánh báo cáo dễ hơn. Tuy nhiên, đoạn ví dụ chưa kiểm tra danh sách có rỗng, tên có hợp lệ hay bị trùng; những trường hợp đó là phần việc của Check.

Ví dụ thứ hai: Danh sách kết quả rỗng có thể là do cấu hình CI bỏ qua tất cả bước kiểm tra. Trả nil trong trường hợp đó sẽ làm người đọc tưởng chất lượng đã được xác minh. Check cần báo lỗi rõ, đồng thời từ chối tên rỗng hoặc trùng để báo cáo không gây nhầm lẫn.

## 5. Why & Trade-offs

Dùng Check khi cần tổng hợp kết quả đã chạy thành một báo cáo dễ so sánh. Trước khi tin một kết quả CI, hãy xem lệnh và phạm vi package thật sự được kiểm tra. Không coi vet, unit test và race detector là những bước thay thế hoàn toàn cho nhau, vì mỗi bước quan sát một loại vấn đề khác.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu Go về chủ đề này](https://go.dev/doc/articles/race_detector)
- [Các lệnh go](https://pkg.go.dev/cmd/go)

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

#### Bài tập 1 — Viết mã

Viết function theo tên, parameters và return types đã cho:

```go
func Check(results []Result) error
```

Hãy giữ các hành vi sau khi triển khai:

- Nếu không có Result nào, Check phải trả lỗi thay vì coi như mọi bước đã đạt. Tên rỗng, chỉ có khoảng trắng hoặc trùng nhau cũng phải bị từ chối.
- Nếu mọi Result đều có Err bằng nil, trả nil. Nếu có lỗi, báo failed gates: rồi tới các tên được sắp tăng dần, ngăn bằng dấu phẩy và một khoảng trắng.
- Check chỉ tổng hợp danh sách đã nhận; không chạy lệnh hệ thống để tạo hoặc kiểm tra lại các Result.


#### Bài tập 2 — Giải thích

CI xanh nhưng không có package test nào chạy đã đủ chưa? go vet có thay được race detector không?

Hãy giải thích bằng một tình huống cụ thể: dữ liệu hoặc công việc nào bị ảnh hưởng, rồi bạn sẽ kiểm tra điều gì để phát hiện vấn đề. So sánh với [đáp án](../039/BAI-HOC.md#solutions) sau khi tự trả lời.

#### Dự đoán output

Hãy quay lại chương trình độc lập trong mục Worked examples của bài học và tự viết ra các dòng kết quả trước khi chạy. Với mỗi dòng, chỉ rõ giá trị nào đã đi qua phép xử lý nào; sau đó mới chạy chương trình để đối chiếu.

#### Tìm và sửa lỗi

Đoạn sau cố ý có lỗi và chỉ là phần trích để bạn phân tích. Hãy tìm tình huống làm nó trả sai kết quả hoặc dùng tài nguyên sai, rồi đề xuất sửa ở đâu. Cuối cùng, nêu một test đủ cụ thể để lỗi đó không quay lại.

```go
if len(results) == 0 {
	return nil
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

type Result struct {
	Name string
	Err  error
}

func Check(results []Result) error { panic("exercise not implemented") }
func main()                        { fmt.Println(Check([]Result{{Name: "vet"}, {Name: "tests"}})) }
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
func Check(results []Result)error
```

Trước hết từ chối danh sách rỗng, vì không có kết quả không chứng minh bước kiểm tra nào đã chạy. Duyệt từng Result và dùng strings.TrimSpace để phát hiện tên chỉ có khoảng trắng. Dùng map lưu tên đã gặp để từ chối tên trùng, thay vì để báo cáo đếm một bước nhiều lần.

Với mỗi Result có Err khác nil, thêm Name vào danh sách lỗi. Nếu danh sách này rỗng thì trả nil; nếu có lỗi, sắp tên rồi ghép đúng tiền tố failed gates: và dấu phân cách yêu cầu. Check chỉ xử lý dữ liệu đầu vào, không gọi shell để tự chạy lại các bước.

```sh
GOWORK=off GOTOOLCHAIN=local go test -tags exercise ./exercises/b08
```

### Đáp án bài tập 2

CI có thể xanh vì điều kiện cấu hình đã bỏ qua toàn bộ package test. Muốn đánh giá kết quả, cần đọc lệnh thực sự chạy và danh sách test được chọn, thay vì chỉ nhìn màu trạng thái.

go vet không thay race detector: nó phân tích mã mà không thực hiện mọi lịch chạy đồng thời. Ngược lại, -race chỉ phát hiện race trên những đường được chạy trong lần kiểm tra ấy. Vì vậy một lần -race xanh cũng không chứng minh mọi nhánh chưa chạy đều an toàn.

### Đáp án dự đoán output

Chương trình in các dòng sau:

```text
failed gates: tests, vet
```

sort.Strings đưa tests lên trước vet; strings.Join giữ đúng dấu phẩy và khoảng trắng giữa hai tên.

### Đáp án tìm và sửa lỗi

Danh sách rỗng không có bước nào để chứng minh đã kiểm tra, nên trả nil ở đây tạo báo cáo thành công sai. Sửa nhánh này thành trả lỗi. Kiểm tra cả nil và slice rỗng để không vô tình chỉ xử lý một dạng đầu vào rỗng.

Bạn có thể đối chiếu [bài học](../039/BAI-HOC.md) và [code đầy đủ và tests](BAI-HOC.md#solutions) để chọn trường hợp kiểm tra tương ứng.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session039

go 1.25.0
```

#### `main.go`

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


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `main_test.go`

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


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
