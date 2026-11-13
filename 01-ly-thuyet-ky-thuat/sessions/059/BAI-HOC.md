# Session 059 — Telemetry, queues và backpressure

**Nhóm:** Architecture và nâng cao. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Bạn sẽ viết Admit để queue không vượt capacity khi nhiều goroutine cùng thêm event. Quan trọng hơn, bạn cần giải thích queue đầy nên dẫn tới bỏ, chờ hay từ chối trong từng loại dữ liệu, thay vì áp một chính sách cho cả telemetry và audit.

## 2. Fundamental concepts

Giả sử handler tạo event nhanh hơn tốc độ worker ghi event ra nơi nhận. Queue giúp hấp thụ một đợt tải ngắn, nhưng nếu cứ thêm mãi thì bộ nhớ cuối cùng sẽ đầy. Backpressure là cách hệ thống phản ứng khi bên nhận không theo kịp, chẳng hạn từ chối việc mới hoặc chờ trong thời gian hữu hạn. Chọn phản ứng nào phụ thuộc loại dữ liệu, không chỉ phụ thuộc việc dùng channel hay slice.

Lab dùng queue có capacity và bỏ item mới khi đã đầy, đồng thời đếm accepted và dropped. Cách này có thể phù hợp cho một số telemetry cho phép mất dữ liệu, nhưng không mặc nhiên phù hợp với audit bắt buộc phải lưu. Nếu thao tác chỉ được coi là thành công khi audit đã được giao bền vững, trả 200 rồi âm thầm bỏ audit sẽ vi phạm yêu cầu. Khi đó cần durable handoff hoặc báo lỗi theo quy tắc của thao tác.

Chương trình sau tách riêng cơ chế vừa giải thích để bạn theo dõi được dữ liệu trước và sau khi xử lý. Đây là chương trình Go độc lập, chỉ dùng standard library:

## 3. Mental model

Queue là nơi công việc chờ, không phải nơi làm biến mất quá tải. Nếu tốc độ vào liên tục lớn hơn tốc độ xử lý, queue tăng mãi trừ khi có giới hạn, từ chối hoặc giảm dữ liệu.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

func main() {
	queue := make(chan string, 1)
	for _, event := range []string{"a", "b"} {
		select {
		case queue <- event:
			fmt.Println("accepted", event)
		default:
			fmt.Println("dropped", event)
		}
	}
}

// Output:
// accepted a
// dropped b
```

Event a lấp chỗ duy nhất trong queue, nên event b bị từ chối ngay thay vì làm chương trình chờ người đọc. Hàm bài tập thêm mutex để hai goroutine không cùng thấy còn chỗ rồi làm queue vượt capacity. Metrics nên ghi độ dài queue và số event bị bỏ với các label có ít giá trị ổn định. Không dùng request ID hoặc device ID làm label nếu số giá trị có thể tăng không giới hạn; chi tiết từng request phù hợp hơn với log.

## 5. Why & Trade-offs

Queue giúp tách tốc độ tạo event khỏi tốc độ xử lý trong một đợt tải ngắn. Khi tải vượt sức xử lý lâu hơn, giới hạn queue buộc hệ thống bộc lộ lựa chọn chờ, từ chối hoặc bỏ dữ liệu thay vì âm thầm dùng hết bộ nhớ. Chính sách cho log có thể mất không nên được áp nguyên cho audit bắt buộc, vì người gọi hai loại dữ liệu đang cần những bảo đảm khác nhau.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu gốc cho khái niệm của bài](https://opentelemetry.io/docs/concepts/signals/).
- [Go standard library](https://pkg.go.dev/std) cho các hàm dùng trong ví dụ.

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết code:** hoàn thành `func Admit(q *Queue, item string) bool` trong khung code bên dưới. Giữ nguyên tên hàm, tham số, kiểu trả về và tests. Admit không được làm số item vượt capacity và phải đếm chính xác Accepted cùng Dropped. Capacity bằng 0 phải từ chối, và điều kiện giới hạn vẫn phải đúng khi nhiều goroutine gọi cùng lúc.
2. **Giải thích:** Queue ghi audit đầy. Có nên drop rồi trả 200 để user flow không bị ảnh hưởng? Labels nào nên đưa vào metric? Cho một ví dụ cụ thể và cách kiểm tra.

### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

```go
// Educational standard-library model; see lesson for integration limits.
package main

import (
	"fmt"
	"sync"
)

var (
	_ = fmt.Sprint
	_ = sync.Mutex{}
)

type Queue struct {
	mu                sync.Mutex
	Items             []string
	Capacity          int
	Accepted, Dropped int
}

func Admit(q *Queue, item string) bool {
	panic("exercise not implemented")
}

func main() { q := &Queue{Capacity: 1}; fmt.Println(Admit(q, "a"), Admit(q, "b"), q.Dropped) }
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

Hàm cần viết: `func Admit(q *Queue, item string) bool`.

Bạn có thể đối chiếu với [code đầy đủ và tests](BAI-HOC.md#solutions); các kiểu và hàm phụ nằm cùng file để bạn xem chúng phối hợp ra sao. Đoạn hàm dưới cần đặt trong package của ví dụ, vì vậy không chạy độc lập như chương trình nhỏ ở phần lý thuyết:

```go
func Admit(q *Queue, item string) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.Capacity <= 0 || len(q.Items) >= q.Capacity {
		q.Dropped++
		return false
	}
	q.Items = append(q.Items, item)
	q.Accepted++
	return true
}
```

Admit giữ mutex trong toàn bộ bước kiểm tra chỗ trống và cập nhật queue để hai caller không cùng chiếm một chỗ còn lại. Nếu capacity không dương hoặc queue đã đầy, hàm tăng Dropped rồi trả false mà không thêm item. Nếu còn chỗ, nó thêm đúng một item và tăng Accepted trước khi nhả khóa. Nhờ vậy bộ đếm và độ dài queue mô tả cùng một quyết định nhận việc.


### Đáp án bài tập 2

**Tình huống:** Queue ghi audit đầy. Có nên drop rồi trả 200 để user flow không bị ảnh hưởng? Labels nào nên đưa vào metric?

Câu trả lời phụ thuộc yêu cầu của audit, nhưng không nên tự giả định mất audit là chấp nhận được. Nếu thao tác chỉ được thành công khi audit đã được ghi hoặc giao bền vững, queue đầy phải dẫn tới durable handoff hoặc lỗi rõ ràng. Trả 200 rồi âm thầm bỏ event sẽ làm phía gọi tin rằng yêu cầu đã hoàn tất dù bằng chứng bắt buộc đã mất.

Nếu loại telemetry này cho phép bỏ, cần đếm dropped và theo dõi queue để người vận hành biết đang mất bao nhiêu dữ liệu. Labels dùng route template, provider hoặc nhóm lỗi hữu hạn để số series không tăng theo từng request. Request ID và chi tiết người dùng nên ở log có quyền truy cập và thời gian giữ phù hợp, không ở label metric.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session059

go 1.25.0
```

#### `main.go`

```go
// Educational standard-library model; see lesson for integration limits.
package main

import (
	"fmt"
	"sync"
)

var (
	_ = fmt.Sprint
	_ = sync.Mutex{}
)

type Queue struct {
	mu                sync.Mutex
	Items             []string
	Capacity          int
	Accepted, Dropped int
}

func Admit(q *Queue, item string) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.Capacity <= 0 || len(q.Items) >= q.Capacity {
		q.Dropped++
		return false
	}
	q.Items = append(q.Items, item)
	q.Accepted++
	return true
}

func main() { q := &Queue{Capacity: 1}; fmt.Println(Admit(q, "a"), Admit(q, "b"), q.Dropped) }
```


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `main_test.go`

```go
package main

import "testing"
import (
	"fmt"
	"sync"
)

var (
	_ = fmt.Sprint
	_ = sync.Mutex{}
)

func TestContracts(t *testing.T) {
	q := &Queue{Capacity: 2}
	if !Admit(q, "a") || !Admit(q, "b") || Admit(q, "c") {
		t.Fatal("capacity policy")
	}
	if q.Accepted != 2 || q.Dropped != 1 || fmt.Sprint(q.Items) != "[a b]" {
		t.Fatal(q)
	}
	zero := &Queue{}
	if Admit(zero, "x") || zero.Dropped != 1 {
		t.Fatal("zero capacity must reject")
	}
	q2 := &Queue{Capacity: 3}
	var wg sync.WaitGroup
	for range 20 {
		wg.Add(1)
		go func() { defer wg.Done(); Admit(q2, "event") }()
	}
	wg.Wait()
	if q2.Accepted != 3 || q2.Dropped != 17 {
		t.Fatal(q2)
	}
}
```


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
