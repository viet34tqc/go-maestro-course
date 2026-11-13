# Session 075 — Lời giải: Async jobs, action tracking và polling

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Hàm cần viết: `func Advance(current State, next State, result Result) (State,error)`.

Bạn có thể đối chiếu với [code đầy đủ và tests](LOI-GIAI.md); các kiểu và hàm phụ nằm cùng file để bạn xem chúng phối hợp ra sao. Đoạn hàm dưới cần đặt trong package của ví dụ, vì vậy không chạy độc lập như chương trình nhỏ ở phần lý thuyết:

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


## Đáp án bài tập 2

**Câu hỏi:** Worker crash sau khi upstream nhận reboot nhưng trước khi lưu succeeded: retry có an toàn không?

Chưa thể coi retry an toàn vì upstream có thể đã reboot dù worker chưa kịp lưu succeeded. Queue bền giúp giữ việc qua restart, nhưng chính vì giao lại việc mà tác dụng phụ có thể lặp nếu không có cơ chế nhận diện. Cần idempotency được upstream thực thi hoặc operation ID để hỏi lại kết quả.

Khi chưa có bằng chứng, ghi nhận attempt và trạng thái chưa xác định thay vì tự coi là thất bại chắc chắn. Với batch, chỉ retry item đã biết cần thử lại, không chạy lại những item đã thành công. Test crash sau khi upstream nhận nhưng trước khi lưu giúp bộc lộ khoảng trống mà state machine thuần không kiểm tra được.

## Đáp án bài tập 3 — Đoán kết quả

```text
partial
```

Job đang running được chuyển sang partial. Hai việc thành công và một việc lỗi đều lớn hơn 0, nên Advance trả partial.

## Đáp án bài tập 4 — Tìm lỗi

Callback không được ghi thẳng running lên job đã kết thúc. Kiểm tra chuyển trạng thái và expected version trong cùng lần ghi storage. Test lưu succeeded trước, gửi callback running cũ sau và kiểm tra job vẫn succeeded.


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session075

go 1.25.0
```

### `main.go`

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


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `main_test.go`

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


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
