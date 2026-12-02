# Buổi 037 — Observability thật với OpenTelemetry và Prometheus

> **Đặt bài này vào hệ thống:** [business/actors](../../hieu-he-thong/01-business.md) · [system context](../../hieu-he-thong/02-system-context.md) · [runtime và failure](../../hieu-he-thong/06-runtime-operations.md). Các bài này nối actor, kết quả nghiệp vụ và flow thực tế trước khi đi sâu kỹ thuật.

[Epic: E08 — Vận hành và nghiệm thu](../../epics/08-van-hanh-va-nghiem-thu.md) · [Đề bài dự án](../../DE-BAI-DU-AN.md) · [Session trước](../036/BAI-HOC.md) · [Session tiếp](../038/BAI-HOC.md)

## 0. Từ requirement đến bước triển khai này

**Yêu cầu đang giải quyết:** Đội vận hành cần xác định request chậm/lỗi ở gateway, backend hay provider.

**Người hướng dẫn phân tích:** Trace, metric và log trả lời các câu hỏi khác nhau; health phải nói đúng khả năng nhận traffic.

**Quyết định và trade-off:** Log mọi thứ nhiều dữ liệu nhưng khó kiểm soát; correlation và metric label hữu hạn cần thiết kế nhưng vận hành được.

**Plan của bước này:** Propagate context → tạo spans → metric registry/labels → liveness/readiness → kiểm exporter/scrape và failure cases.

**Nghiệm thu và điều cần quan sát:** Span có parent, metric không tạo series theo device ID tùy ý; DB lỗi không mặc định làm liveness chết.

Bạn có thể đọc hướng dẫn và code ngay tại [mục 7](#solutions), cùng tests ở phần ví dụ. Mục 6 là phạm vi triển khai để theo dõi, không yêu cầu tự giải trước. Các quyết định mẫu ở đây phục vụ bản học; contract và chính sách production cần đối chiếu riêng.


## 1. Learning objectives

Bạn tạo được span có parent, kiểm tra exporter trong memory, expose metric qua Prometheus registry riêng và tách liveness khỏi readiness. Bạn thiết kế được metric có cardinality giới hạn và biết kiểm tra telemetry như một phần hành vi hệ thống.

## 2. Fundamental concepts

Repository dùng `go.opentelemetry.io/otel` v1.45.0 và `github.com/prometheus/client_golang` v1.23.2. `modules/infra/pkg/sys/metrics.go` phục vụ `/metrics`; access main cài unary metrics/tracing interceptors và health manager với check Postgres, Redis. Bài này dùng chính SDK/exporter và HTTP metric handler, không dùng struct `Span` tự định nghĩa.

Trace nối những bước của một request bằng context. Metric gộp các request theo tập label hữu hạn. Log chứa sự kiện cụ thể; trace ID nối log với trace khi cần. Không dùng device ID, tenant ID tùy ý, token hoặc URL đầy đủ làm metric label. Với hàng triệu device, mỗi label value mới tạo series mới và làm tăng memory/cost.

Liveness cho biết process còn vận hành; readiness cho biết process có thể nhận traffic phù hợp. Database mất kết nối thường làm readiness false, không bắt buộc làm liveness false. Restart hàng loạt khi database lỗi có thể gây reconnect storm.

## 3. Mental model

Theo một request qua Envoy → auth → gRPC interceptor → business span → outbound provider span. Request context phải đi cùng các lời gọi; tạo `context.Background()` ở adapter sẽ cắt deadline và parent. Trong test, parent span `request` phải là parent của `business.get`.

Telemetry là output có hợp đồng riêng. Counter phải tăng kể cả business trả lỗi; histogram phải ghi một lần; error description không được chứa body provider nhạy cảm. Trace sampling và exporter failure không được biến thành business failure nếu hợp đồng không yêu cầu audit đồng bộ.

## 4. Worked examples

Đáp án dùng `tracetest.NewInMemoryExporter`, synchronous exporter và registry riêng cho từng test. Không dùng global registry nên chạy test nhiều lần không bị duplicate collector. `/ready` trả 503 trước khi startup hoàn tất; `/metrics` phải có counter outcome error sau một request lỗi.

Khi ghép transport milestone, cài W3C TraceContext propagation ở boundary và outbound HTTP transport. Không tin mọi baggage từ client; allowlist các trường được dùng. Production exporter dùng OTLP collector; ví dụ chỉ chứng minh span generation và relationship, chưa chứng minh collector hoặc dashboard chạy.

Viết truy vấn theo operation và outcome đã giới hạn: error rate là error counter chia tổng counter; latency percentile lấy từ histogram bucket theo window đủ dài. Với request mẫu quá ít, p99 không có ý nghĩa thống kê. Đối chiếu SLO với response quan sát được, đừng dùng mỗi CPU thấp để kết luận hệ thống khỏe.

### Một đoạn code để nhìn rõ cơ chế

Đoạn dưới được trích từ lời giải của session này. Các type, imports và tests đầy đủ nằm trong [BAI-HOC.md](BAI-HOC.md#solutions); đây không phải một chương trình độc lập.

```go
func (o *Observe) Run(ctx context.Context, fn func(context.Context) error) error {
	ctx, span := o.Tracer.Start(ctx, "business.get")
	defer span.End()
	start := time.Now()
	err := fn(ctx)
	o.Duration.Observe(time.Since(start).Seconds())
	outcome := "ok"
	if err != nil {
		outcome = "error"
		span.SetStatus(codes.Error, "business failed")
	}
	span.SetAttributes(attribute.String("operation", "get_device"))
	o.Count.WithLabelValues(outcome).Inc()
	return err
}
```

Span và metric bao quanh cùng một operation. Context mới đi tiếp vào dependency để nối trace; labels cần ít giá trị và không chứa token hay device ID tùy ý.

## 5. Why & Trade-offs

Tracing giúp tìm chỗ chậm nhưng thêm overhead; sampling giảm chi phí và cũng làm một số request không có trace. Metric lưu tất cả request theo aggregation hữu hạn phù hợp cảnh báo hơn. Cần cả hai để từ cảnh báo tổng hợp đi đến ví dụ cụ thể.

Readiness phụ thuộc mọi dependency có thể làm ngừng toàn module khi chỉ một endpoint cần database. Có thể tách capability health hoặc degraded response nếu contract cho phép; trước khi tối ưu phải bảo đảm route không gửi request đến handler chưa sẵn sàng.

<a id="exercises"></a>

## 6. Phạm vi triển khai và tiêu chí nghiệm thu

### 1. Learning objectives

Bạn tạo được span có parent, kiểm tra exporter trong memory, expose metric qua Prometheus registry riêng và tách liveness khỏi readiness. Bạn thiết kế được metric có cardinality giới hạn và biết kiểm tra telemetry như một phần hành vi hệ thống.

### 2. Fundamental concepts

Đọc [bài học](BAI-HOC.md) trước khi viết code. Dùng một thư mục lab riêng với module `example.com/learn/maestro-business`; không sửa production repository và không import package private. Đáp án có toàn bộ source và test trong Markdown.

### 3. Mental model

Trước khi chạy, viết expected behavior theo đầu vào, kết quả và side effect. Phân biệt invariant được test trong process với integration cần môi trường triển khai.

### 4. Worked examples

1. Dùng SDK trace exporter thật để kiểm tra parent/child relationship và error status đã làm sạch.

2. Tạo registry riêng, counter theo outcome, histogram latency, /metrics, /live và /ready.

3. Giải thích vì sao tenant/device/token không là metric label; nêu metric và trace cần quan sát khi provider timeout.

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

Lời giải tập trung vào invariant của bài: Tạo registry riêng, counter theo outcome, histogram latency, /metrics, /live và /ready.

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
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
	"net/http"
	"sync/atomic"
	"time"
)

type Observe struct {
	Tracer   trace.Tracer
	Count    *prometheus.CounterVec
	Duration prometheus.Histogram
	Ready    atomic.Bool
}

func NewObserve(tracer trace.Tracer, reg *prometheus.Registry) *Observe {
	o := &Observe{Tracer: tracer, Count: prometheus.NewCounterVec(prometheus.CounterOpts{Name: "business_requests_total", Help: "Bounded outcomes."}, []string{"outcome"}), Duration: prometheus.NewHistogram(prometheus.HistogramOpts{Name: "business_request_seconds", Help: "Business latency.", Buckets: []float64{.001, .01, .1, 1}})}
	reg.MustRegister(o.Count, o.Duration)
	return o
}
func (o *Observe) Run(ctx context.Context, fn func(context.Context) error) error {
	ctx, span := o.Tracer.Start(ctx, "business.get")
	defer span.End()
	start := time.Now()
	err := fn(ctx)
	o.Duration.Observe(time.Since(start).Seconds())
	outcome := "ok"
	if err != nil {
		outcome = "error"
		span.SetStatus(codes.Error, "business failed")
	}
	span.SetAttributes(attribute.String("operation", "get_device"))
	o.Count.WithLabelValues(outcome).Inc()
	return err
}
func (o *Observe) Admin(reg *prometheus.Registry) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.HandlerFor(reg, promhttp.HandlerOpts{}))
	mux.HandleFunc("/live", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })
	mux.HandleFunc("/ready", func(w http.ResponseWriter, r *http.Request) {
		if !o.Ready.Load() {
			http.Error(w, "unavailable", 503)
			return
		}
		w.WriteHeader(200)
	})
	return mux
}
```

#### `solution_test.go`

```go
package course

import (
	"context"
	"errors"
	"github.com/prometheus/client_golang/prometheus"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestTelemetry(t *testing.T) {
	exporter := tracetest.NewInMemoryExporter()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSyncer(exporter))
	defer tp.Shutdown(context.Background())
	reg := prometheus.NewRegistry()
	o := NewObserve(tp.Tracer("business"), reg)
	parentCtx, parent := tp.Tracer("incoming").Start(context.Background(), "request")
	err := o.Run(parentCtx, func(ctx context.Context) error {
		if !trace.SpanFromContext(ctx).SpanContext().IsValid() {
			t.Fatal("missing context")
		}
		return errors.New("private upstream body")
	})
	parent.End()
	if err == nil {
		t.Fatal("expected failure")
	}
	spans := exporter.GetSpans()
	if len(spans) != 2 || spans[0].Parent.SpanID() != parent.SpanContext().SpanID() {
		t.Fatal("broken trace relationship", spans)
	}
	if strings.Contains(spans[0].Status.Description, "private") {
		t.Fatal("sensitive span")
	}
	ts := httptest.NewServer(o.Admin(reg))
	defer ts.Close()
	res, err := http.Get(ts.URL + "/ready")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 503 {
		t.Fatal(res.StatusCode)
	}
	o.Ready.Store(true)
	res, err = http.Get(ts.URL + "/metrics")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if !strings.Contains(string(b), `business_requests_total{outcome="error"} 1`) {
		t.Fatal(string(b))
	}
}
```

Chạy `go test -race -count=1 ./...`. Test socket cần loopback networking; trên sandbox cấm listen, lỗi `operation not permitted` là giới hạn môi trường, không được sửa thành test không có network rồi báo protocol đã pass.

### 5. Why & Trade-offs

Tracing giúp tìm chỗ chậm nhưng thêm overhead; sampling giảm chi phí và cũng làm một số request không có trace. Metric lưu tất cả request theo aggregation hữu hạn phù hợp cảnh báo hơn. Cần cả hai để từ cảnh báo tổng hợp đi đến ví dụ cụ thể.

Readiness phụ thuộc mọi dependency có thể làm ngừng toàn module khi chỉ một endpoint cần database. Có thể tách capability health hoặc degraded response nếu contract cho phép; trước khi tối ưu phải bảo đảm route không gửi request đến handler chưa sẵn sàng.

Bằng chứng chạy thật được tổng hợp ở `MILESTONE-SYSTEM.md`; container build và Kubernetes rollout chưa được thực hiện trong lần biên soạn này.

<!-- END SOLUTIONS -->

</details>
