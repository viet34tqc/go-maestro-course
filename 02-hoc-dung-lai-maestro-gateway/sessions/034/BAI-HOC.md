# Buổi 034 — Migrate GET với provider fanout và partial result

> **Đặt bài này vào hệ thống:** [business/actors](../../hieu-he-thong/01-business.md) · [system context](../../hieu-he-thong/02-system-context.md) · [read flow](../../hieu-he-thong/03-read-flow.md) · [write/realtime flow](../../hieu-he-thong/05-write-flow.md). Các bài này nối actor, kết quả nghiệp vụ và flow thực tế trước khi đi sâu kỹ thuật.

[Epic: E06 — Nghiệp vụ và migration](../../epics/06-nghiep-vu-va-migration.md) · [Đề bài dự án](../../DE-BAI-DU-AN.md) · [Session trước](../033/BAI-HOC.md) · [Session tiếp](../035/BAI-HOC.md)

## 0. Từ requirement đến bước triển khai này

**Yêu cầu đang giải quyết:** Gọi nhiều nguồn mà vẫn giữ contract, thứ tự và error policy đã cam kết.

**Người hướng dẫn phân tích:** Partial success phải được quyết định trước concurrency; merge không thể suy từ việc nhiều goroutine trả về.

**Quyết định và trade-off:** Tuần tự đơn giản nhưng chậm; bounded fanout giảm chờ, đổi lại cần order/context/error aggregation. Chọn partial chỉ khi contract cho phép.

**Plan của bước này:** Viết parity cases → lập task list → giới hạn workers → giữ vị trí kết quả → merge/errors → map đúng contract.

**Nghiệm thu và điều cần quan sát:** Timeout/cancel/partial/default/order được kiểm; reporting production dùng POST, bài GET mẫu không đổi method thật.

Bạn có thể đọc hướng dẫn và code ngay tại [mục 7](#solutions), cùng tests ở phần ví dụ. Mục 6 là phạm vi triển khai để theo dõi, không yêu cầu tự giải trước. Các quyết định mẫu ở đây phục vụ bản học; contract và chính sách production cần đối chiếu riêng.


## 1. Learning objectives

Bạn triển khai được một operation đọc dữ liệu từ nhiều provider mà vẫn giữ thứ tự output, giới hạn concurrency và hủy request theo context. Bạn phân biệt được partial success đã được contract cho phép với lỗi infrastructure buộc toàn bộ request thất bại, rồi viết được parity cases trước khi thay endpoint cũ.

## 2. Fundamental concepts

Nguồn tham chiếu là `modules/core/reporting/internal/adapters/ao/adapter.go`. Adapter này tạo các report task, dùng `errgroup.SetLimit(4)` và ghi kết quả vào vị trí đã xác định. Lỗi từng task được đưa vào `ReportBucket.Errors`; task goroutine trả `nil` để một provider lỗi không tự hủy các task còn lại. Buckets có items rỗng thay vì biến mất; một số report còn có mapping tên cột, sort ổn định và tham số được allowlist.

Reporting hiện dùng POST cho `GetDeviceStatistics`, không phải GET. Bài này lấy cơ chế fanout làm mẫu cho một GET mới và không đổi method của endpoint thật. Parity phải đối chiếu contract của chính operation đang migrate; không suy ra rằng mọi report đều có cùng default, sort hay partial policy.

Provider URL thuộc cấu hình tin cậy của tenant router. Nhận URL tùy ý từ query tạo nguy cơ SSRF. Context deadline được truyền xuống từng outbound request; response body có giới hạn. Error public chỉ có mã ổn định, còn log nội bộ có thể thêm failure class đã được làm sạch.

## 3. Mental model

Xem mỗi provider như một ô kết quả đã được đặt tên và cấp chỗ trong response. Worker chỉ được ghi vào ô của mình. Contract quyết định ô lỗi có `items: []` và `error: upstream_error` hay toàn operation trả lỗi. Số worker tối đa phải nhỏ hơn hoặc bằng budget của upstream, không tỷ lệ không giới hạn với số phần tử client gửi.

Cancellation là tín hiệu của toàn request. Trong ví dụ, provider lỗi riêng lẻ cho partial result; caller hủy context thì `Reports` trả context error. Đây là hai tình huống khác nhau cần test riêng.

## 4. Worked examples

Tạo hai `httptest.Server`: server thứ nhất trả một row, server thứ hai trả 503 chứa chi tiết nhạy cảm. Response phải giữ provider thứ nhất ở index 0, giữ bucket thứ hai ở index 1 và không lộ body lỗi. Đáp án cung cấp code thực sự thực hiện HTTP request thay vì fake luôn trả một struct.

Lập parity fixture cho operation thật: không có dữ liệu, một provider, nhiều provider, một provider timeout, tất cả provider lỗi, malformed JSON, numeric presence bằng 0, field thiếu, page đầu/cuối, sort có giá trị bằng nhau, timezone và cancellation. Nếu endpoint cũ trả 502 khi tất cả provider lỗi thì phải thêm chính sách đó vào adapter; ví dụ hiện tại cố ý giữ tất cả bucket lỗi và không đại diện cho mọi contract.

Để áp dụng cho toàn bộ endpoint, lặp inventory từ 033 theo từng operation. So sánh status, headers, content type, field presence, null/rỗng, thứ tự và side effect. Golden JSON phải normalize các trường biến thiên được chỉ rõ như traceId; không được xóa mọi trường khác nhau chỉ để test xanh.

### Một đoạn code để nhìn rõ cơ chế

Đoạn dưới được trích từ lời giải của session này. Các type, imports và tests đầy đủ nằm trong [BAI-HOC.md](BAI-HOC.md#solutions); đây không phải một chương trình độc lập.

```go
type Bucket struct {
	Provider string `json:"provider"`
	Items    []Row  `json:"items"`
	Error    string `json:"error,omitempty"`
}
```

Mỗi upstream có một bucket kết quả riêng. Nhờ đó caller phân biệt được upstream trả danh sách rỗng với upstream thất bại. Hàm Reports trong lời giải còn giới hạn concurrency và giữ thứ tự kết quả ổn định.

## 5. Why & Trade-offs

Fanout giảm latency từ tổng thời gian các provider xuống gần thời gian provider chậm nhất nhưng tăng đồng thời outbound calls. Partial result giữ được dữ liệu hữu ích nhưng client phải hiểu phần nào thiếu. Không được âm thầm đổi một endpoint fail-fast thành partial success trong migration vì response 200 có thể thay đổi quyết định nghiệp vụ.

Concurrency limit không thay thế rate limit; retry ở mỗi tầng có thể khuếch đại tải. Thêm retry chỉ khi thao tác đọc an toàn, có deadline còn lại và budget tổng được kiểm soát.

<a id="exercises"></a>

## 6. Phạm vi triển khai và tiêu chí nghiệm thu

### 1. Learning objectives

Bạn triển khai được một operation đọc dữ liệu từ nhiều provider mà vẫn giữ thứ tự output, giới hạn concurrency và hủy request theo context. Bạn phân biệt được partial success đã được contract cho phép với lỗi infrastructure buộc toàn bộ request thất bại, rồi viết được parity cases trước khi thay endpoint cũ.

### 2. Fundamental concepts

Đọc [bài học](BAI-HOC.md) trước khi viết code. Dùng một thư mục lab riêng với module `example.com/learn/maestro-business`; không sửa production repository và không import package private. Đáp án có toàn bộ source và test trong Markdown.

### 3. Mental model

Trước khi chạy, viết expected behavior theo đầu vào, kết quả và side effect. Phân biệt invariant được test trong process với integration cần môi trường triển khai.

### 4. Worked examples

1. Tạo hai HTTP provider thật bằng httptest: một trả dữ liệu, một lỗi. Cài bounded fanout và output theo thứ tự cấu hình.

2. Giữ bucket rỗng thay vì null; che upstream error body; truyền cancellation đến outbound request.

3. Viết bảng parity cho một GET đã chọn, gồm defaults, presence, sort, partial/all failure và cancellation. Không gán policy mẫu cho tất cả endpoint.

Chép `go.mod`, `solution.go`, `solution_test.go` từ lời giải vào cùng thư mục nếu muốn đối chiếu sau khi tự làm. Chạy `go test -race -count=1 ./...`; kết quả mong đợi là các invariant đều pass, không có race report. Dependency graph dùng Go directive 1.25.0 nhưng các phiên bản transitive có thể yêu cầu toolchain mới hơn; môi trường xác minh dùng Go 1.26.5 và cache đã có sẵn. Giữ go.sum khi thực hành; không dùng `@latest`.

### 5. Why & Trade-offs

Một test chỉ chứng minh đường đi đã thực thi. Trong báo cáo, ghi command, toolchain, dependency graph, kết quả và những tầng chưa chạy. Đừng thay việc kiểm tra protocol bằng một assertion chỉ so lại struct vừa tạo.

<a id="solutions"></a>

## 7. Hướng dẫn triển khai và code đầy đủ

Mở phần dưới để theo dõi cách triển khai, code và tests ngay trong buổi học. Tự làm lại là tùy chọn; bạn không cần giải bài trước khi xem hướng dẫn.

<details>
<summary>Mở hướng dẫn triển khai và code đầy đủ</summary>

<!-- BEGIN SOLUTIONS -->

### 1. Learning objectives

Lời giải tập trung vào invariant của bài: Giữ bucket rỗng thay vì null; che upstream error body; truyền cancellation đến outbound request.

### 2. Fundamental concepts

Các file bên dưới là source hoàn chỉnh của một package độc lập. Chép mỗi code block vào đúng tên file ở tiêu đề trong một thư mục mới. Không gộp source của các buổi khác nhau vào cùng package vì một số tên kiểu được lặp lại. `go.mod` giữ graph đã pin của bộ integration tham chiếu, bao gồm một số dependency gián tiếp để tránh chọn nhầm version chưa cache. Khi có mạng và dùng lab riêng, chạy `go mod tidy` rồi giữ cả go.mod và go.sum.

### 3. Mental model

Đọc test trước: nó tạo đầu vào thật ở boundary phù hợp, chờ kết quả và kiểm tra side effect. Fake chỉ thay hệ thống ngoài; logic authorization, mapping và lifecycle vẫn chạy trong code được học.

### 4. Worked examples

#### `go.mod`

```go
module example.com/learn/maestro-business

go 1.25.0

require (
	github.com/alicebob/miniredis/v2 v2.38.0
	github.com/gorilla/websocket v1.5.3
	github.com/prometheus/client_golang v1.23.2
	github.com/redis/go-redis/v9 v9.19.0
	go.opentelemetry.io/otel v1.45.0
	go.opentelemetry.io/otel/sdk v1.45.0
	go.opentelemetry.io/otel/trace v1.45.0
	google.golang.org/grpc v1.83.2
	google.golang.org/protobuf v1.36.12
)

require github.com/go-jose/go-jose/v4 v4.1.4 // indirect

require (
	github.com/beorn7/perks v1.0.1 // indirect
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/coreos/go-oidc/v3 v3.20.0
	github.com/davecgh/go-spew v1.1.2-0.20180830191138-d8f796af33cc // indirect
	github.com/go-logr/logr v1.4.4 // indirect
	github.com/go-logr/stdr v1.2.2 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/munnerz/goautoneg v0.0.0-20191010083416-a7dc8b61c822 // indirect
	github.com/pmezard/go-difflib v1.0.1-0.20181226105442-5d4384ee4fb2 // indirect
	github.com/prometheus/client_model v0.6.2 // indirect
	github.com/prometheus/common v0.66.1 // indirect
	github.com/prometheus/procfs v0.21.1 // indirect
	github.com/yuin/gopher-lua v1.1.1 // indirect
	go.opentelemetry.io/auto/sdk v1.2.1 // indirect
	go.opentelemetry.io/otel/metric v1.45.0 // indirect
	go.uber.org/atomic v1.11.0 // indirect
	go.yaml.in/yaml/v2 v2.4.2 // indirect
	golang.org/x/net v0.58.0 // indirect
	golang.org/x/oauth2 v0.36.0
	golang.org/x/sys v0.47.0 // indirect
	golang.org/x/text v0.41.0 // indirect
	google.golang.org/genproto/googleapis/api v0.0.0-20260825221802-da73d73af1c5
	google.golang.org/genproto/googleapis/rpc v0.0.0-20260825221802-da73d73af1c5 // indirect
)
```

#### `solution.go`

```go
package course

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sync"
)

type Row struct {
	ID string `json:"id"`
}
type Target struct{ Name, URL string }
type Bucket struct {
	Provider string `json:"provider"`
	Items    []Row  `json:"items"`
	Error    string `json:"error,omitempty"`
}

// targets phải đến từ trusted tenant router, tuyệt đối không lấy URL từ request.
func Reports(ctx context.Context, client *http.Client, targets []Target, limit int) ([]Bucket, error) {
	if limit < 1 {
		return nil, errors.New("limit must be positive")
	}
	out := make([]Bucket, len(targets))
	sem := make(chan struct{}, limit)
	var wg sync.WaitGroup
	for i, target := range targets {
		out[i] = Bucket{Provider: target.Name, Items: []Row{}}
		select {
		case sem <- struct{}{}:
		case <-ctx.Done():
			wg.Wait()
			return nil, ctx.Err()
		}
		wg.Add(1)
		go func(i int, target Target) {
			defer wg.Done()
			defer func() { <-sem }()
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, target.URL, nil)
			if err != nil {
				out[i].Error = "upstream_error"
				return
			}
			res, err := client.Do(req)
			if err != nil {
				out[i].Error = "upstream_error"
				return
			}
			defer res.Body.Close()
			if res.StatusCode != http.StatusOK {
				out[i].Error = "upstream_error"
				return
			}
			// Giới hạn response tránh decode một body không có giới hạn.
			dec := json.NewDecoder(http.MaxBytesReader(nil, res.Body, 1<<20))
			var rows []Row
			if err = dec.Decode(&rows); err != nil {
				out[i].Error = "upstream_error"
				return
			}
			if rows != nil {
				out[i].Items = rows
			}
		}(i, target)
	}
	wg.Wait()
	if ctx.Err() != nil {
		return nil, fmt.Errorf("reports canceled: %w", ctx.Err())
	}
	return out, nil
}
```

#### `solution_test.go`

```go
package course

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestPartialStableOrdering(t *testing.T) {
	good := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(`[{"id":"d1"}]`)) }))
	defer good.Close()
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Error(w, "private detail", 503) }))
	defer bad.Close()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	out, err := Reports(ctx, good.Client(), []Target{{"first", good.URL}, {"second", bad.URL}}, 2)
	if err != nil || len(out) != 2 || out[0].Items[0].ID != "d1" || out[1].Provider != "second" || out[1].Error != "upstream_error" || out[1].Items == nil {
		t.Fatalf("%+v %v", out, err)
	}
	cancel()
	_, err = Reports(ctx, good.Client(), []Target{{"x", good.URL}}, 1)
	if !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
```

Chạy `go test -race -count=1 ./...`. Test socket cần loopback networking; trên sandbox cấm listen, lỗi `operation not permitted` là giới hạn môi trường, không được sửa thành test không có network rồi báo protocol đã pass.

### 5. Why & Trade-offs

Fanout giảm latency từ tổng thời gian các provider xuống gần thời gian provider chậm nhất nhưng tăng đồng thời outbound calls. Partial result giữ được dữ liệu hữu ích nhưng client phải hiểu phần nào thiếu. Không được âm thầm đổi một endpoint fail-fast thành partial success trong migration vì response 200 có thể thay đổi quyết định nghiệp vụ.

Concurrency limit không thay thế rate limit; retry ở mỗi tầng có thể khuếch đại tải. Thêm retry chỉ khi thao tác đọc an toàn, có deadline còn lại và budget tổng được kiểm soát.

Bằng chứng chạy thật được tổng hợp ở `MILESTONE-SYSTEM.md`; container build và Kubernetes rollout chưa được thực hiện trong lần biên soạn này.

<!-- END SOLUTIONS -->

</details>
