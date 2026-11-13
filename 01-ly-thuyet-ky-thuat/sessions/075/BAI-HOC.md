# Session 075 — Async jobs, action tracking và polling

**Nhóm:** Architecture và nâng cao. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Bạn sẽ mô tả một tác vụ dài bằng các trạng thái để client biết việc đã nhận hay đã hoàn tất. Khi viết Advance, bạn cần giữ trạng thái cuối khỏi callback muộn và biểu diễn đúng batch có cả thành công lẫn lỗi.

## 2. Fundamental concepts

Một lệnh reboot hàng trăm thiết bị có thể lâu hơn thời gian HTTP client nên chờ. Thay vì giữ request mở, API nhận việc và trả operation ID để client polling, tức hỏi trạng thái định kỳ. Cần phân biệt accepted là đã nhận việc với succeeded là đã thực hiện xong. Nếu chỉ trả một mã 202 mà không lưu cách tìm kết quả, client sẽ không biết việc đang chạy, đã lỗi hay chỉ bị mất liên lạc.

Lab dùng state machine, tức danh sách trạng thái cùng các bước chuyển được phép. Job bắt đầu queued, chuyển sang running rồi tới succeeded, failed hoặc partial; đã kết thúc thì không quay lại running chỉ vì callback cũ tới muộn. Với batch, partial phải có cả số thành công lẫn số lỗi để không biến một kết quả thiếu thành thành công toàn bộ. Việc chuyển trạng thái và kiểm tra version ở storage còn phải nguyên tử nếu nhiều worker có thể cập nhật cùng job.

Chương trình sau tách riêng cơ chế vừa giải thích để bạn theo dõi được dữ liệu trước và sau khi xử lý. Đây là chương trình Go độc lập, chỉ dùng standard library:

## 3. Mental model

Job là công việc có vòng đời dài hơn request khởi tạo nó. HTTP response nhận việc và kết quả thực thi là hai thời điểm khác nhau; job state phải cho caller biết đang ở thời điểm nào.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

func main() {
	allowed := func(from, to string) bool {
		return from == "queued" && to == "running" ||
			from == "running" && (to == "succeeded" || to == "failed" || to == "partial")
	}
	fmt.Println(allowed("running", "partial"))
	fmt.Println(allowed("succeeded", "running"))
}

// Output:
// true
// false
```

Chương trình nhận running tới partial và từ chối succeeded quay lại running, thể hiện rằng trạng thái cuối không bị callback muộn làm mở lại. Một tình huống khó hơn xảy ra khi worker gửi reboot xong rồi crash trước khi lưu succeeded. Queue bền vẫn có thể giao lại việc đó, nên cần idempotency hoặc operation ID để hỏi lại upstream thay vì retry toàn batch. Test state machine chưa chứng minh được tính bền vững hoặc hành vi crash giữa hai hệ thống.

## 5. Why & Trade-offs

Job bất đồng bộ phù hợp khi tác vụ lâu hoặc cần theo dõi kết quả từng item trong batch. API phải giữ được trạng thái, thời gian lưu kết quả và cách polling để người dùng không nhầm đã nhận việc với đã thực hiện xong. Khi worker có thể chạy lại sau crash, idempotency và đối chiếu operation quan trọng hơn việc chỉ chọn một queue lưu bền.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết code:** hoàn thành `func Advance(current State, next State, result Result) (State,error)` trong khung code bên dưới. Giữ nguyên tên hàm, tham số, kiểu trả về và tests. Advance chỉ được nhận queued tới running và running tới trạng thái cuối, không cho trạng thái cuối quay lại. Counts không được âm và partial phải có cả thành công lẫn lỗi; nếu update sai, hàm trả trạng thái cũ cùng lỗi.
2. **Giải thích:** Worker crash sau khi upstream nhận lệnh reboot nhưng trước khi lưu succeeded. Thử lại có an toàn không? Cho một ví dụ cụ thể và cách kiểm tra.
3. **Đoán kết quả:** trước khi hoàn thiện và chạy chương trình ở khung code bài tập, dự đoán output của `main` trong source. Giải thích nhánh code tạo từng giá trị, không dựa vào tốc độ goroutine.
4. **Tìm lỗi:** Job đã succeeded nhưng callback muộn ghi thẳng `state=running`, khiến UI lại hiện đang chạy. Cần kiểm tra chuyển trạng thái và version ở đâu trước khi ghi? Chỉ rõ nơi cần sửa và một test ngăn lỗi quay lại.

### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

```go
package main

import (
	"errors"
	"fmt"
)

type State string

const (
	Queued    State = "queued"
	Running   State = "running"
	Succeeded State = "succeeded"
	Failed    State = "failed"
	Partial   State = "partial"
)

type Result struct{ Succeeded, Failed int }

func Advance(current State, next State, result Result) (State, error) {
	panic("exercise not implemented")
}
func main() { s, _ := Advance(Running, Partial, Result{2, 1}); fmt.Println(s) }

var (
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

Hàm cần viết: `func Advance(current State, next State, result Result) (State,error)`.

Bạn có thể đối chiếu với [code đầy đủ và tests](BAI-HOC.md#solutions); các kiểu và hàm phụ nằm cùng file để bạn xem chúng phối hợp ra sao. Đoạn hàm dưới cần đặt trong package của ví dụ, vì vậy không chạy độc lập như chương trình nhỏ ở phần lý thuyết:

```go
func Advance(current State, next State, result Result) (State, error) {
	valid := current == Queued && next == Running || current == Running && (next == Succeeded || next == Failed || next == Partial)
	if !valid {
		return current, errors.New("invalid transition")
	}
	if result.Succeeded < 0 || result.Failed < 0 {
		return current, errors.New("negative count")
	}
	if next == Succeeded && (result.Succeeded == 0 || result.Failed != 0) || next == Failed && (result.Failed == 0 || result.Succeeded != 0) || next == Partial && (result.Succeeded == 0 || result.Failed == 0) {
		return current, errors.New("inconsistent result")
	}
	return next, nil
}
```

Advance xét cặp current và next trước vì một callback muộn không được đưa job đã kết thúc về running. Các số lượng cũng phải không âm và khớp trạng thái cuối: partial có cả thành công và lỗi, còn succeeded hoặc failed không mâu thuẫn với counts. Nếu điều kiện sai, hàm trả current cùng lỗi nên caller còn giữ trạng thái tốt trước đó. Storage thật cần áp điều kiện tương đương cùng expected version trong một lần ghi để nhiều callback không vượt qua nhau.


### Đáp án bài tập 2

**Câu hỏi:** Worker crash sau khi upstream nhận reboot nhưng trước khi lưu succeeded: retry có an toàn không?

Chưa thể coi retry an toàn vì upstream có thể đã reboot dù worker chưa kịp lưu succeeded. Queue bền giúp giữ việc qua restart, nhưng chính vì giao lại việc mà tác dụng phụ có thể lặp nếu không có cơ chế nhận diện. Cần idempotency được upstream thực thi hoặc operation ID để hỏi lại kết quả.

Khi chưa có bằng chứng, ghi nhận attempt và trạng thái chưa xác định thay vì tự coi là thất bại chắc chắn. Với batch, chỉ retry item đã biết cần thử lại, không chạy lại những item đã thành công. Test crash sau khi upstream nhận nhưng trước khi lưu giúp bộc lộ khoảng trống mà state machine thuần không kiểm tra được.

### Đáp án bài tập 3 — Đoán kết quả

```text
partial
```

Job đang running được chuyển sang partial. Hai việc thành công và một việc lỗi đều lớn hơn 0, nên Advance trả partial.

### Đáp án bài tập 4 — Tìm lỗi

Callback không được ghi thẳng running lên job đã kết thúc. Kiểm tra chuyển trạng thái và expected version trong cùng lần ghi storage. Test lưu succeeded trước, gửi callback running cũ sau và kiểm tra job vẫn succeeded.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session075

go 1.25.0
```

#### `main.go`

```go
package main

import (
	"errors"
	"fmt"
)

type State string

const (
	Queued    State = "queued"
	Running   State = "running"
	Succeeded State = "succeeded"
	Failed    State = "failed"
	Partial   State = "partial"
)

type Result struct{ Succeeded, Failed int }

func Advance(current State, next State, result Result) (State, error) {
	valid := current == Queued && next == Running || current == Running && (next == Succeeded || next == Failed || next == Partial)
	if !valid {
		return current, errors.New("invalid transition")
	}
	if result.Succeeded < 0 || result.Failed < 0 {
		return current, errors.New("negative count")
	}
	if next == Succeeded && (result.Succeeded == 0 || result.Failed != 0) || next == Failed && (result.Failed == 0 || result.Succeeded != 0) || next == Partial && (result.Succeeded == 0 || result.Failed == 0) {
		return current, errors.New("inconsistent result")
	}
	return next, nil
}
func main() { s, _ := Advance(Running, Partial, Result{2, 1}); fmt.Println(s) }
```


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `main_test.go`

```go
package main

import (
	"testing"
)

func TestTransitions(t *testing.T) {
	if s, e := Advance(Running, Partial, Result{2, 1}); e != nil || s != Partial {
		t.Fatal(s, e)
	}
	for _, x := range []struct {
		a, b State
		r    Result
	}{{Queued, Succeeded, Result{1, 0}}, {Succeeded, Running, Result{}}, {Running, Partial, Result{1, 0}}, {Running, Succeeded, Result{1, 1}}, {Running, Failed, Result{-1, 1}}} {
		s, e := Advance(x.a, x.b, x.r)
		if e == nil || s != x.a {
			t.Fatal(s, e)
		}
	}
}
```


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
