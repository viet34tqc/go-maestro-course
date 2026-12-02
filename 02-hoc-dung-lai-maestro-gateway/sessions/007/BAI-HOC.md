# Buổi 07 — HTTP client ownership, timeout và giới hạn response body

> **Đặt bài này vào hệ thống:** [business/actors](../../hieu-he-thong/01-business.md) · [system context](../../hieu-he-thong/02-system-context.md) · [read flow](../../hieu-he-thong/03-read-flow.md) · [ownership và dữ liệu](../../hieu-he-thong/04-domain-data.md). Các bài này nối actor, kết quả nghiệp vụ và flow thực tế trước khi đi sâu kỹ thuật.

[Epic: E02 — Provider và độ tin cậy](../../epics/02-provider-va-do-tin-cay.md) · [Đề bài dự án](../../DE-BAI-DU-AN.md) · [Session trước](../006/BAI-HOC.md) · [Session tiếp](../008/BAI-HOC.md)

## 0. Từ requirement đến bước triển khai này

**Yêu cầu đang giải quyết:** Provider đứng hoặc trả response quá lớn không được giữ request và tài nguyên vô hạn.

**Người hướng dẫn phân tích:** Một lời gọi mạng phải có budget, giới hạn dữ liệu và owner đóng body; lỗi không chỉ nằm ở status code.

**Quyết định và trade-off:** Tạo client mỗi request đơn giản nhưng khó tái dùng connection/kiểm soát lifecycle; client dùng chung có owner hợp lý hơn, cần cấu hình thread-safe.

**Plan của bước này:** Tạo client/transport → gắn context/timeout → gọi request → kiểm status/body limit → đóng body → phân loại lỗi.

**Nghiệm thu và điều cần quan sát:** Quan sát timeout/cancel/oversized body và cleanup trong tests; không chỉ kiểm nhánh 200.

Bạn có thể đọc hướng dẫn và code ngay tại [mục 7](#solutions), cùng tests ở phần ví dụ. Mục 6 là phạm vi triển khai để theo dõi, không yêu cầu tự giải trước. Các quyết định mẫu ở đây phục vụ bản học; contract và chính sách production cần đối chiếu riêng.


> Session này thuộc chặng HTTP foundation 001–016. “Ứng dụng cuối” trong chặng này là snapshot HTTP; các tầng gRPC/xDS, identity/data và vận hành được học tiếp ở 017–040. Xem [lộ trình mở rộng](../../LO-TRINH-40-SESSION.md).

[Mục lục](../../README.md) · [Phạm vi triển khai](BAI-HOC.md#exercises) · [Hướng dẫn và code](BAI-HOC.md#solutions)

Thời lượng gợi ý: 75–110 phút. Đây là một focused implementation lab độc lập; module của buổi này không import file của buổi khác. Sau khi làm, dùng integration map để tìm cơ chế tương ứng trong gateway cuối.

## 1. Learning objectives

Bạn dùng lại http.Client, gắn request context, luôn đóng response body và đọc tối đa N+1 byte để phát hiện vượt giới hạn. Bạn phân biệt timeout của request với lifetime của client.

## 2. Fundamental concepts

http.Client và http.Transport được thiết kế để tái sử dụng giữa nhiều request. Connection pooling thuộc http.Transport: nhiều client có Transport=nil vẫn dùng chung http.DefaultTransport, nên tạo một client rỗng mới không tự động làm mất pooling. Chính việc tạo Transport mới cho từng request mới làm mất khả năng tái dùng pool giữa các request. Dùng lại một client đã cấu hình còn giữ policy timeout/redirect nhất quán. Composition root tạo transport/client; provider giữ tham chiếu; request chỉ sở hữu body của response mà nó nhận.

Context của request đưa cancellation/deadline tới HTTP transport. Client.Timeout là giới hạn bao phủ toàn request theo cấu hình client, còn service có thể áp FetchTimeout cho shared work. Các giới hạn cần có quan hệ rõ, để một dependency treo không giữ tài nguyên vô hạn. Trong lab, client được inject nên tests không cần network.

Sau client.Do thành công, body phải được đóng trên mọi đường return. LimitReader với max+1 cho phép phân biệt body vừa bằng giới hạn và body thực sự lớn hơn. Chỉ đọc max byte rồi decode có thể vô tình chấp nhận phần đầu hợp lệ và bỏ phần dư. Body limit bảo vệ dung lượng input, không thay thế giới hạn header, thời gian hay tổng số request.

Test dùng custom RoundTripper trả body có cờ closed. Đây là kiểm tra ownership ở ranh giới HTTP client, không cần socket hay time.Sleep. Sự kiện timeout/cancel thật được kiểm tra thêm trong snapshot cuối và các fixtures.

## 3. Mental model

Client là đường giao thông dùng chung; response body là kiện hàng của từng chuyến. Dùng chung đường nhưng chuyến nào mở kiện thì chuyến đó phải đóng, và phải từ chối kiện quá lớn trước khi đưa vào xử lý.

## 4. Worked examples

Đoạn dưới là file `solution_test.go` đầy đủ, chạy cùng implementation của buổi này trong [lời giải](BAI-HOC.md#solutions). Đọc input và điều kiện lỗi cùng implementation để thấy từng yêu cầu được kiểm chứng thế nào. Đây cũng là bộ acceptance test cho bài tập; không cần tài khoản provider hoặc repository source.

```go
package solution

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

type tracked struct {
	io.Reader
	closed bool
}

func (b *tracked) Close() error { b.closed = true; return nil }
func TestBodyOwnership(t *testing.T) {
	for _, size := range []int{2, MaxBody + 1} {
		b := &tracked{Reader: strings.NewReader(strings.Repeat("x", size))}
		client := &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: 200, Body: b, Header: make(http.Header)}, nil
		})}
		raw, e := ReadBody(context.Background(), client, "http://fixture/devices/x")
		if !b.closed {
			t.Fatal("body not closed")
		}
		if size == 2 && (e != nil || len(raw) != 2) {
			t.Fatal(e)
		}
		if size > MaxBody && e == nil {
			t.Fatal("oversized body accepted")
		}
	}
}
```

Mỗi nhánh test thay đổi một điều kiện ở ranh giới đang học. `t.Fatal` làm test thất bại ngay nếu invariant bị vi phạm; không chỉ in log rồi vẫn báo pass. Phần giải thích cơ chế phía trên cho biết vì sao output đó đúng. Hãy đổi một input sau khi chạy thành công để chứng minh bạn hiểu điều kiện đang bảo vệ.

## 5. Why & Trade-offs

Đọc body nhỏ vào memory đơn giản cho JSON device; payload lớn cần streaming decoder với policy kiểm tra phần dư và giới hạn tương ứng. Không để URL bất kỳ từ người dùng đi thẳng vào provider: URL được cấu hình đáng tin ở startup, còn path ID được encode đúng.

### Integration map vào gateway cuối

`provider.go` thực hiện request, body limit, close và URL escaping. `cmd/gateway/main.go` tạo client/transport dùng chung, chặn redirect và đóng idle connections khi kết thúc. Lab ReadBody chỉ tách riêng cơ chế đọc để test.

[Buổi trước](../006/BAI-HOC.md) · [Buổi sau](../008/BAI-HOC.md)

<a id="exercises"></a>

## 6. Phạm vi triển khai và tiêu chí nghiệm thu

### Sản phẩm cần hoàn thành

Một module Go riêng gồm `go.mod`, `solution.go` và `solution_test.go`. Không chép source của buổi trước vào module này. Các type lặp tên là chủ ý để từng lab có thể đọc và kiểm tra độc lập.

### Nội dung sẽ được hướng dẫn

Viết ReadBody với client/context inject, GET, status check, defer Close, LimitReader 64 KiB+1. Test body nhỏ thành công, body lớn bị từ chối và Close luôn được gọi.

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

Xác định ownership trước: client bên ngoài, body trong function. Đặt defer ngay sau khi có response hợp lệ. Sau đó thêm giới hạn đọc và kiểm tra size trước khi decode.

Đây là toàn bộ code của lab, không có file ẩn hoặc import từ source Maestro. Chép ba khối dưới vào một thư mục thực hành trống. Tên package của lab là `solution`; snapshot cuối dùng package `gateway` và được lắp riêng.

#### `go.mod`

```text
module example.com/learn/maestro-lab/007

go 1.25.0
```

#### `solution.go`

```go
package solution

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
)

const MaxBody = 64 << 10

func ReadBody(ctx context.Context, client *http.Client, address string) ([]byte, error) {
	if client == nil {
		return nil, errors.New("nil client")
	}
	req, e := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if e != nil {
		return nil, e
	}
	resp, e := client.Do(req)
	if e != nil {
		return nil, e
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("upstream status %d", resp.StatusCode)
	}
	raw, e := io.ReadAll(io.LimitReader(resp.Body, MaxBody+1))
	if e != nil {
		return nil, e
	}
	if len(raw) > MaxBody {
		return nil, errors.New("body too large")
	}
	return raw, nil
}
```

#### `solution_test.go`

```go
package solution

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

type tracked struct {
	io.Reader
	closed bool
}

func (b *tracked) Close() error { b.closed = true; return nil }
func TestBodyOwnership(t *testing.T) {
	for _, size := range []int{2, MaxBody + 1} {
		b := &tracked{Reader: strings.NewReader(strings.Repeat("x", size))}
		client := &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: 200, Body: b, Header: make(http.Header)}, nil
		})}
		raw, e := ReadBody(context.Background(), client, "http://fixture/devices/x")
		if !b.closed {
			t.Fatal("body not closed")
		}
		if size == 2 && (e != nil || len(raw) != 2) {
			t.Fatal(e)
		}
		if size > MaxBody && e == nil {
			t.Fatal("oversized body accepted")
		}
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

`provider.go` thực hiện request, body limit, close và URL escaping. `cmd/gateway/main.go` tạo client/transport dùng chung, chặn redirect và đóng idle connections khi kết thúc. Lab ReadBody chỉ tách riêng cơ chế đọc để test.

Đọc [hướng dẫn lắp ghép](../../CHUAN-BI.md) trước khi chuyển lab thành thay đổi thật. Đừng nối các `solution.go` vào cùng package: chúng là các mô hình độc lập để làm lộ cơ chế, còn snapshot cuối đã hợp nhất các trách nhiệm một cách nhất quán.

<!-- END SOLUTIONS -->

</details>
