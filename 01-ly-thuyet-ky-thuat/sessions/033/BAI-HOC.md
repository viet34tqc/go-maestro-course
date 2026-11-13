# Session 033 — Synchronization primitives và memory model

**Nhóm:** Backend thường dùng. Bạn nên đọc trước [Session 032](../032/BAI-HOC.md). Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Qua bài này, bạn sẽ viết được `SumParallel` và giải thích vì sao các bước xử lý được đặt theo thứ tự đó. Bạn cũng sẽ dùng ví dụ và test để phân biệt kết quả đúng với những lỗi thường gặp khi áp dụng kỹ thuật này.

## 2. Fundamental concepts

Câu lệnh total += n trông ngắn nhưng gồm đọc giá trị cũ, cộng rồi ghi lại. Nếu hai goroutine làm cùng lúc mà không đồng bộ, một lần cập nhật có thể ghi đè lần kia. Data race là tình huống nhiều goroutine truy cập cùng vùng nhớ, có ít nhất một bên ghi và thiếu cơ chế đồng bộ phù hợp.

Mutex là khóa bảo vệ vùng mã chỉ cho một goroutine vào tại một thời điểm. Ví dụ đầu khóa thao tác cộng tổng; WaitGroup được dùng riêng để biết khi nào tất cả công việc đã xong.

## 3. Mental model

Mutex bảo vệ một điều kiện cần đúng trên shared state, không chỉ bảo vệ một dòng code. Đặt toàn bộ bước đọc–kiểm tra–ghi liên quan trong cùng critical section nếu chúng phải xảy ra như một thao tác.

## 4. Worked examples

```go
package main

import (
	"fmt"
	"sync"
)

func main() {
	var mu sync.Mutex
	var wg sync.WaitGroup
	total := 0
	for _, n := range []int{1, 2, 3} {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			mu.Lock()
			total += n
			mu.Unlock()
		}(n)
	}
	wg.Wait()
	fmt.Println(total)
}

// Output:
// 6
```

Mỗi goroutine khóa mu trước khi đọc và sửa total, nên không có hai phép cộng cùng dùng một giá trị cũ. defer wg.Done bảo đảm bộ đếm công việc giảm khi goroutine kết thúc. Main gọi wg.Wait rồi mới in tổng, vì vậy lúc đọc total không còn worker nào đang ghi và kết quả là 6.

Cần gọi wg.Add trước câu lệnh go. Nếu chuyển Add vào trong goroutine, main có thể chạy Wait khi bộ đếm vẫn bằng 0 và trả về quá sớm. WaitGroup chỉ tổ chức việc chờ; trong lúc worker còn chạy, các reader khác vẫn phải dùng cùng mutex khi đọc total.

Ví dụ thứ hai: Nếu reader đọc total trong khi worker vẫn ghi, reader phải lấy cùng mutex dù nó không sửa dữ liệu. Memory model của Go mô tả việc các goroutine nhìn thấy thay đổi qua những mốc đồng bộ như khóa và Wait. Chỉ đợi bằng sleep không tạo ra mốc đồng bộ đó.

## 5. Why & Trade-offs

Dùng mutex khi nhiều thao tác cần nhìn thấy cùng một trạng thái được bảo vệ. Atomic phù hợp cho thao tác đơn lẻ, nhưng không tự ghép nhiều biến thành một snapshot chung. Không copy Counter hay mutex sau khi dùng; và đừng xem một lần -race xanh là bằng chứng cho các lịch chạy chưa được thực hiện.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu chính thức 1](https://go.dev/ref/mem)
- [Tài liệu chính thức 2](https://pkg.go.dev/sync)
- [Tài liệu chính thức 3](https://pkg.go.dev/sync/atomic)

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

#### Bài tập 1 — Viết mã

Viết function theo tên, parameters và return types đã cho:

```go
func SumParallel(values []int, workers int) (int, error)
```

Hãy giữ các hành vi sau khi triển khai:

- SumParallel yêu cầu workers dương và chia input theo bước nhảy workers. Kết quả phải đúng với số âm lẫn input rỗng.
- Phải gọi Add trước khi tạo goroutine, bảo đảm Done chạy ở mọi đường kết thúc và Wait trước khi đọc kết quả cuối.
- Không copy Counter sau khi đã dùng. Khi có truy cập đồng thời, mọi lần đọc hoặc ghi total phải theo cùng cơ chế khóa.


#### Bài tập 2 — Giải thích

Đặt WaitGroup.Add bên trong goroutine có thể gây lỗi gì? Reader chỉ đọc total mà không khóa có an toàn không?

Hãy giải thích bằng một tình huống cụ thể: dữ liệu hoặc công việc nào bị ảnh hưởng, rồi bạn sẽ kiểm tra điều gì để phát hiện vấn đề. So sánh với [đáp án](../033/BAI-HOC.md#solutions) sau khi tự trả lời.

#### Dự đoán output

Trước khi chạy đoạn dưới trong package của ví dụ, hãy viết ra từng dòng mà bạn nghĩ chương trình sẽ in. Giải thích kết quả dựa vào giá trị và thứ tự gọi hàm, thay vì đoán theo tốc độ chạy.

```go
total, err := SumParallel([]int{5, -8, 3}, 9)
fmt.Println(total, err)
_, err = SumParallel(nil, 0)
fmt.Println(err != nil)
```

#### Tìm và sửa lỗi

Đoạn sau cố ý có lỗi và chỉ là phần trích để bạn phân tích. Hãy tìm tình huống làm nó trả sai kết quả hoặc dùng tài nguyên sai, rồi đề xuất sửa ở đâu. Cuối cùng, nêu một test đủ cụ thể để lỗi đó không quay lại.

```go
go func() {
	wg.Add(1)
	defer wg.Done()
	counter.Add(1)
}()
wg.Wait()
fmt.Println(counter.Snapshot())
```

### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

```go
package main

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
)

type Counter struct {
	mu       sync.RWMutex
	total    int
	observed atomic.Int64
	init     sync.Once
	label    string
}

func (c *Counter) Add(n int) {
	c.init.Do(func() { c.label = "requests" })
	c.mu.Lock()
	c.total += n
	c.mu.Unlock()
	c.observed.Add(1)
}
func (c *Counter) Snapshot() (int, int64) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.total, c.observed.Load()
}

func SumParallel(values []int, workers int) (int, error) {
	panic("exercise not implemented")
}

func main() { sum, err := SumParallel([]int{1, 2, 3, 4}, 3); fmt.Println(sum, err) }

// References keep the intentional starter compiling before implementation.
var (
	_ = errors.New
	_ = fmt.Sprint
	_ = sync.Once{}
	_ = atomic.Int64{}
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

Hàm cần giữ nguyên tên, tham số và kiểu trả về sau:

```go
func SumParallel(values []int, workers int) (int, error)
```

Từ chối workers không dương, rồi chia input cho worker theo bước nhảy bằng số worker. Mỗi worker cộng phần dữ liệu của mình vào biến cục bộ trước, sau đó gọi phương thức Counter có khóa để cộng vào tổng chung. Cách này không để nhiều worker trực tiếp sửa total cùng lúc.

Gọi Add trước khi khởi chạy và đặt defer Done trong từng goroutine. Chỉ đọc kết quả cuối sau Wait. Không copy Counter sau khi nó đã được dùng, vì mutex và các giá trị atomic bên trong phải giữ nguyên đối tượng đồng bộ. Nếu đọc observed và total trong lúc còn ghi, hai lần đọc riêng không tạo thành một snapshot chung, dù từng lần đọc đều an toàn.

```sh
GOWORK=off GOTOOLCHAIN=local go test -tags exercise ./exercises/b16
```

### Đáp án bài tập 2

Đặt Add trong goroutine tạo ra khoảng thời gian mà công việc đã được lên lịch nhưng Wait chưa biết nó tồn tại. Wait có thể thấy bộ đếm 0 rồi trả sớm. Chuyển Add ra trước go để việc đăng ký luôn xảy ra trước khi bên gọi bắt đầu chờ.

Reader không ghi dữ liệu vẫn có thể gây race với writer, nên nó cần dùng cùng mutex hoặc cơ chế atomic được thiết kế nhất quán. Atomic bảo vệ từng thao tác, không tự khiến nhiều biến thành một ảnh chụp chung. Một lần -race xanh chỉ cho biết lần chạy ấy chưa phát hiện race, không thay cho việc xác định đúng điểm đồng bộ.

### Đáp án dự đoán output

Kết quả của đoạn trong bài tập là Hai dòng `0 <nil>` và `true`.

Input rỗng có tổng 0 và không gây lỗi khi workers hợp lệ. Lời gọi có workers bằng 0 bị từ chối nên phép kiểm tra err khác nil in true.

### Đáp án tìm và sửa lỗi

Chuyển wg.Add ra trước câu lệnh go để main biết công việc tồn tại trước khi có thể chạy Wait. Mọi reader của total trong lúc worker hoạt động cần dùng cùng mutex. Test không nên dùng sleep để đoán worker đã chạy; hãy dùng channel hoặc WaitGroup làm mốc đồng bộ.

Bạn có thể đối chiếu [bài học](../033/BAI-HOC.md) và [code đầy đủ và tests](BAI-HOC.md#solutions) để chọn trường hợp kiểm tra tương ứng.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session033

go 1.25.0
```

#### `main.go`

```go
package main

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
)

type Counter struct {
	mu       sync.RWMutex
	total    int
	observed atomic.Int64
	init     sync.Once
	label    string
}

func (c *Counter) Add(n int) {
	c.init.Do(func() { c.label = "requests" })
	c.mu.Lock()
	c.total += n
	c.mu.Unlock()
	c.observed.Add(1)
}
func (c *Counter) Snapshot() (int, int64) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.total, c.observed.Load()
}

func SumParallel(values []int, workers int) (int, error) {
	if workers < 1 {
		return 0, errors.New("workers must be positive")
	}
	var c Counter
	var wg sync.WaitGroup
	for worker := 0; worker < workers; worker++ {
		wg.Add(1)
		go func(offset int) {
			defer wg.Done()
			for i := offset; i < len(values); i += workers {
				c.Add(values[i])
			}
		}(worker)
	}
	wg.Wait()
	total, _ := c.Snapshot()
	return total, nil
}

func main() { sum, err := SumParallel([]int{1, 2, 3, 4}, 3); fmt.Println(sum, err) }
```


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `main_test.go`

```go
package main

import (
	"sync"
	"testing"
)

func TestSumParallel(t *testing.T) {
	for _, workers := range []int{1, 2, 7} {
		got, err := SumParallel([]int{2, -5, 8, 0}, workers)
		if got != 5 || err != nil {
			t.Fatal(got, err)
		}
	}
	if _, err := SumParallel(nil, 0); err == nil {
		t.Fatal("workers")
	}
	var c Counter
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); c.Add(2); c.Snapshot() }()
	}
	wg.Wait()
	total, count := c.Snapshot()
	if total != 40 || count != 20 || c.label != "requests" {
		t.Fatal(total, count, c.label)
	}
}
```


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
