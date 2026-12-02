# Buổi 09 — Error contract và retry có giới hạn cho thao tác đọc

> **Đặt bài này vào hệ thống:** [business/actors](../../hieu-he-thong/01-business.md) · [system context](../../hieu-he-thong/02-system-context.md) · [read flow](../../hieu-he-thong/03-read-flow.md) · [ownership và dữ liệu](../../hieu-he-thong/04-domain-data.md). Các bài này nối actor, kết quả nghiệp vụ và flow thực tế trước khi đi sâu kỹ thuật.

[Epic: E02 — Provider và độ tin cậy](../../epics/02-provider-va-do-tin-cay.md) · [Đề bài dự án](../../DE-BAI-DU-AN.md) · [Session trước](../008/BAI-HOC.md) · [Session tiếp](../010/BAI-HOC.md)

## 0. Từ requirement đến bước triển khai này

**Yêu cầu đang giải quyết:** Frontend cần phân biệt input sai, không có thiết bị và nguồn tạm lỗi.

**Người hướng dẫn phân tích:** Ta xác định error contract trước retry để không lặp yêu cầu sai hoặc che lỗi bằng dữ liệu rỗng.

**Quyết định và trade-off:** Retry mọi lỗi tăng tải và trễ; không retry mất cơ hội hồi phục tạm thời. Ta chọn retry có giới hạn cho loại lỗi đọc được cho phép.

**Plan của bước này:** Định nghĩa loại lỗi → map upstream → xác định retryable → giới hạn attempts/backoff theo context → map lỗi ra boundary.

**Nghiệm thu và điều cần quan sát:** Input invalid không bị retry; tổng request tôn trọng budget và giữ nguyên nghĩa lỗi cuối.

Bạn có thể đọc hướng dẫn và code ngay tại [mục 7](#solutions), cùng tests ở phần ví dụ. Mục 6 là phạm vi triển khai để theo dõi, không yêu cầu tự giải trước. Các quyết định mẫu ở đây phục vụ bản học; contract và chính sách production cần đối chiếu riêng.


> Session này thuộc chặng HTTP foundation 001–016. “Ứng dụng cuối” trong chặng này là snapshot HTTP; các tầng gRPC/xDS, identity/data và vận hành được học tiếp ở 017–040. Xem [lộ trình mở rộng](../../LO-TRINH-40-SESSION.md).

[Mục lục](../../README.md) · [Phạm vi triển khai](BAI-HOC.md#exercises) · [Hướng dẫn và code](BAI-HOC.md#solutions)

Thời lượng gợi ý: 75–110 phút. Đây là một focused implementation lab độc lập; module của buổi này không import file của buổi khác. Sau khi làm, dùng integration map để tìm cơ chế tương ứng trong gateway cuối.

## 1. Learning objectives

Bạn phân loại not found/unavailable/deadline, ánh xạ ra public HTTP status và chỉ retry 429/503 tối đa hai attempts. Bạn kiểm tra retry bằng wait inject thay vì chờ thời gian thật.

## 2. Fundamental concepts

Lỗi bên ngoài có nhiều tầng: kết nối, HTTP status, đọc body, JSON và dữ liệu không đúng invariant. Public response không nên gửi nguyên error text chứa URL hoặc chi tiết upstream. Adapter phân loại lỗi; handler map sang status và thông báo chung. errors.Is giúp giữ phân loại qua các lớp wrapping.

Retry là một quyết định nghiệp vụ và vận hành. Lab chỉ thực hiện read, tối đa hai attempts cho 429/503. 404 không có lợi khi thử lại ngay, JSON sai không tự sửa bằng việc lặp vô hạn, và write có thể tạo side effect trùng. Một timeout mạng cũng không tự biết server đã xử lý hay chưa; đừng áp cùng policy retry read cho mọi method.

Khoảng đợi được inject như một function nhận context để tests đếm số lần mà không Sleep. Production có thể cần Retry-After, jitter, budget tổng, circuit breaker và giới hạn concurrent requests. Thêm backoff mà quên deadline tổng vẫn có thể làm request chờ quá lâu.

PublicStatus của lab cho thấy mapping cơ bản. Snapshot còn xử lý ErrClosed và cancellation theo lifecycle. Khi client đã ngắt, thường không có ý nghĩa cố ghi thêm response; context cancellation của caller không nhất thiết là lỗi provider.

## 3. Mental model

Retry giống hỏi lại một lần khi quầy báo tạm quá tải, không phải liên tục nộp lại hồ sơ bất kể lỗi gì. Mỗi lần hỏi lại phải nằm trong một ngân sách đã biết.

## 4. Worked examples

Đoạn dưới là file `solution_test.go` đầy đủ, chạy cùng implementation của buổi này trong [lời giải](BAI-HOC.md#solutions). Đọc input và điều kiện lỗi cùng implementation để thấy từng yêu cầu được kiểm chứng thế nào. Đây cũng là bộ acceptance test cho bài tập; không cần tài khoản provider hoặc repository source.

```go
package solution

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestRetryPolicy(t *testing.T) {
	for _, status := range []int{200, 404, 429, 503, 500} {
		calls, waits := 0, 0
		e := ReadWithRetry(context.Background(), func(context.Context) (int, error) {
			calls++
			if calls == 1 {
				return status, nil
			}
			return 200, nil
		}, func(context.Context, time.Duration) error { waits++; return nil })
		expected := 1
		if status == 429 || status == 503 {
			expected = 2
		}
		if calls != expected || waits != expected-1 {
			t.Fatalf("status %d calls %d waits %d", status, calls, waits)
		}
		if status == 404 && !errors.Is(e, ErrNotFound) {
			t.Fatal(e)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	calls := 0
	e := ReadWithRetry(ctx, func(context.Context) (int, error) { calls++; return 200, nil }, func(context.Context, time.Duration) error { return nil })
	if !errors.Is(e, context.Canceled) || calls != 0 {
		t.Fatal(e, calls)
	}
	if PublicStatus(context.DeadlineExceeded) != 504 || PublicStatus(ErrUnavailable) != 502 {
		t.Fatal("mapping")
	}
}
```

Mỗi nhánh test thay đổi một điều kiện ở ranh giới đang học. `t.Fatal` làm test thất bại ngay nếu invariant bị vi phạm; không chỉ in log rồi vẫn báo pass. Phần giải thích cơ chế phía trên cho biết vì sao output đó đúng. Hãy đổi một input sau khi chạy thành công để chứng minh bạn hiểu điều kiện đang bảo vệ.

## 5. Why & Trade-offs

Policy hẹp dễ kiểm chứng nhưng chưa tối ưu availability với mọi upstream. Mở rộng cần contract idempotency và số liệu, không chỉ tăng số attempts. Test status/lần gọi quan trọng hơn kiểm tra chính xác đã đợi bao nhiêu millisecond trong môi trường test.

### Integration map vào gateway cuối

`HTTPProvider.Fetch/once` trong `provider.go` giới hạn attempts. `http.go` dùng errors.Is để map error. FetchTimeout của service là budget cho shared fetch gồm cả retry.

[Buổi trước](../008/BAI-HOC.md) · [Buổi sau](../010/BAI-HOC.md)

<a id="exercises"></a>

## 6. Phạm vi triển khai và tiêu chí nghiệm thu

### Sản phẩm cần hoàn thành

Một module Go riêng gồm `go.mod`, `solution.go` và `solution_test.go`. Không chép source của buổi trước vào module này. Các type lặp tên là chủ ý để từng lab có thể đọc và kiểm tra độc lập.

### Nội dung sẽ được hướng dẫn

Viết ErrorForStatus, PublicStatus và ReadWithRetry. Inject attempt/wait. Test 200/404/429/503/500, context canceled trước attempt và deadline mapping 504.

Dùng nguyên bộ acceptance test trong worked example của [bài học](BAI-HOC.md). Theo dõi implementation cùng bộ test; không thay assertion chỉ để có kết quả xanh. Nếu muốn tự viết lại sau khi đọc, dùng cùng tiêu chí nghiệm thu.

### Cách theo dõi hướng dẫn

1. Liệt kê input, output và invariant: trường hợp nào phải thành công, trường hợp nào phải lỗi, dữ liệu hoặc tài nguyên nào không được dùng chung.
2. Tìm đúng ranh giới đang học. Hãy giữ HTTP, identity, cache và context ở đúng nơi thay vì cho một function làm tất cả.
3. Đọc phần “Từng bước giải” ở mục 7, rồi theo từng function để nối requirement với code. Không cần tự viết trước khi xem hướng dẫn.

### Tiêu chí nghiệm thu

Code dùng standard library, `go test -count=1 -race -timeout 30s ./...` thành công trong module lab và bạn giải thích được từng case test. Nếu môi trường không cho mở socket ở buổi 14, ghi đúng giới hạn môi trường; không tuyên bố đã chạy HTTP integration.

Viết thêm ba câu: ranh giới nào được kiểm tra, lỗi nào chưa được kiểm tra, cơ chế này ở file nào trong snapshot cuối. Integration map trong bài học giúp đối chiếu nhưng không có nghĩa lab là một patch trực tiếp của snapshot.

<a id="solutions"></a>

## 7. Hướng dẫn triển khai và code đầy đủ

Mở phần dưới để theo dõi cách triển khai, code và tests ngay trong buổi học. Tự làm lại là tùy chọn; bạn không cần giải bài trước khi xem hướng dẫn.

<details>
<summary>Mở hướng dẫn triển khai và code đầy đủ</summary>

<!-- BEGIN SOLUTIONS -->

### Từng bước giải

Tách phân loại lỗi khỏi vòng retry. Kiểm ctx trước attempt, chỉ đợi khi còn lượt và status được phép. Return lỗi cuối khi hết budget; không che nó bằng một thành công rỗng.

Đây là toàn bộ code của lab, không có file ẩn hoặc import từ source Maestro. Chép ba khối dưới vào một thư mục thực hành trống. Tên package của lab là `solution`; snapshot cuối dùng package `gateway` và được lắp riêng.

#### `go.mod`

```text
module example.com/learn/maestro-lab/009

go 1.25.0
```

#### `solution.go`

```go
package solution

import (
	"context"
	"errors"
	"net/http"
	"time"
)

var ErrUnavailable = errors.New("unavailable")
var ErrNotFound = errors.New("not found")

func ErrorForStatus(status int) error {
	switch status {
	case 200:
		return nil
	case 404:
		return ErrNotFound
	default:
		return ErrUnavailable
	}
}
func PublicStatus(err error) int {
	switch {
	case err == nil:
		return 200
	case errors.Is(err, ErrNotFound):
		return 404
	case errors.Is(err, context.DeadlineExceeded):
		return 504
	default:
		return 502
	}
}

type Attempt func(context.Context) (int, error)
type Wait func(context.Context, time.Duration) error

func ReadWithRetry(ctx context.Context, attempt Attempt, wait Wait) error {
	for i := 0; i < 2; i++ {
		if e := ctx.Err(); e != nil {
			return e
		}
		status, e := attempt(ctx)
		if e != nil {
			return e
		}
		e = ErrorForStatus(status)
		retry := status == http.StatusTooManyRequests || status == http.StatusServiceUnavailable
		if !retry || i == 1 {
			return e
		}
		if e = wait(ctx, 10*time.Millisecond); e != nil {
			return e
		}
	}
	return ErrUnavailable
}
```

#### `solution_test.go`

```go
package solution

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestRetryPolicy(t *testing.T) {
	for _, status := range []int{200, 404, 429, 503, 500} {
		calls, waits := 0, 0
		e := ReadWithRetry(context.Background(), func(context.Context) (int, error) {
			calls++
			if calls == 1 {
				return status, nil
			}
			return 200, nil
		}, func(context.Context, time.Duration) error { waits++; return nil })
		expected := 1
		if status == 429 || status == 503 {
			expected = 2
		}
		if calls != expected || waits != expected-1 {
			t.Fatalf("status %d calls %d waits %d", status, calls, waits)
		}
		if status == 404 && !errors.Is(e, ErrNotFound) {
			t.Fatal(e)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	calls := 0
	e := ReadWithRetry(ctx, func(context.Context) (int, error) { calls++; return 200, nil }, func(context.Context, time.Duration) error { return nil })
	if !errors.Is(e, context.Canceled) || calls != 0 {
		t.Fatal(e, calls)
	}
	if PublicStatus(context.DeadlineExceeded) != 504 || PublicStatus(ErrUnavailable) != 502 {
		t.Fatal("mapping")
	}
}
```

### Chạy và đối chiếu

Từ thư mục lab đã chép file, dùng Go 1.25 trở lên. Không cần tải dependencies ngoài standard library:

```sh
GOWORK=off GOTOOLCHAIN=local go test -count=1 -race -timeout 30s ./...
```

Kết quả mong đợi: package có trạng thái `ok`, không có assertion failure hoặc báo cáo data race. Không so chính xác thời lượng chạy vì nó thay đổi theo máy. `-race` yêu cầu toolchain hỗ trợ race detector trên nền tảng đang dùng; nếu không hỗ trợ, chạy lại không có flag và ghi rõ chưa kiểm chứng data race.

### Đưa kiến thức vào ứng dụng cuối

`HTTPProvider.Fetch/once` trong `provider.go` giới hạn attempts. `http.go` dùng errors.Is để map error. FetchTimeout của service là budget cho shared fetch gồm cả retry.

Đọc [hướng dẫn lắp ghép](../../CHUAN-BI.md) trước khi chuyển lab thành thay đổi thật. Đừng nối các `solution.go` vào cùng package: chúng là các mô hình độc lập để làm lộ cơ chế, còn snapshot cuối đã hợp nhất các trách nhiệm một cách nhất quán.

<!-- END SOLUTIONS -->

</details>
