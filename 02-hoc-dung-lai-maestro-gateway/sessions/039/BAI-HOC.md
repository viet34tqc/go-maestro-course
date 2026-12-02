# Buổi 039 — Kubernetes, CI và artifact có thể tái tạo

> **Đặt bài này vào hệ thống:** [business/actors](../../hieu-he-thong/01-business.md) · [system context](../../hieu-he-thong/02-system-context.md) · [runtime và failure](../../hieu-he-thong/06-runtime-operations.md). Các bài này nối actor, kết quả nghiệp vụ và flow thực tế trước khi đi sâu kỹ thuật.

[Epic: E08 — Vận hành và nghiệm thu](../../epics/08-van-hanh-va-nghiem-thu.md) · [Đề bài dự án](../../DE-BAI-DU-AN.md) · [Session trước](../038/BAI-HOC.md) · [Session tiếp](../040/BAI-HOC.md)

## 0. Từ requirement đến bước triển khai này

**Yêu cầu đang giải quyết:** Release phải xác định được binary/descriptor/config và dừng service có budget.

**Người hướng dẫn phân tích:** CI root có thể bỏ sót Go module; manifest đúng cú pháp chưa chứng minh rollout và schema compatibility.

**Quyết định và trade-off:** Build lúc deploy khó tái lập; promote immutable artifact thêm quản lý digest nhưng biết chính xác bản chạy. Probes/drain thêm config để rollout có kiểm soát.

**Plan của bước này:** Pin toolchain/codegen → kiểm drift → test từng module → build/tag digest → manifests/probes/resources → rollout/recovery checks.

**Nghiệm thu và điều cần quan sát:** Ghi codegen/test/build và rollout riêng; rollback image không tự đảo migration hay side effect bên ngoài.

Bạn có thể đọc hướng dẫn và code ngay tại [mục 7](#solutions), cùng tests ở phần ví dụ. Mục 6 là phạm vi triển khai để theo dõi, không yêu cầu tự giải trước. Các quyết định mẫu ở đây phục vụ bản học; contract và chính sách production cần đối chiếu riêng.


## 1. Learning objectives

Bạn viết được Deployment có resource budget, probes, non-root container và thời gian drain. Bạn tổ chức CI kiểm tra codegen drift, test, build artifact và ghi digest, đồng thời phân biệt test HTTP drain với rollout Kubernetes thực tế.

## 2. Fundamental concepts

Đọc `deploy/base/deployments.yaml`: Envoy có startup/readiness trên admin `/ready`, còn liveness là kiểm tra socket; các core service có gRPC health probes. `.gitlab-ci.yml` liệt kê nhiều Go module và service theo đường dẫn, tách analysis, lint, test, image build và security. Chỉ chạy test ở root không bảo đảm toàn bộ Go module được kiểm tra.

Generated Go, OpenAPI bundle và descriptor phải xuất phát từ cùng contract revision. Pin protoc/plugin hoặc Buf toolchain; chạy generator rồi kiểm tra git diff. CI xanh với generated file cũ vẫn có thể deploy descriptor sai. Không đặt secret trong generated config hoặc Docker build ARG vì layer/cache có thể giữ nó.

Liveness không phải readiness. `terminationGracePeriodSeconds` là budget tổng cho preStop, endpoint propagation và application shutdown. Nếu gRPC dùng `GracefulStop` mà có stream không kết thúc, cần deadline rồi `Stop`; WebSocket cần explicit close vì HTTP shutdown không quản lý hijacked connection.

## 3. Mental model

Artifact đi theo đường: contract revision → pinned codegen → unit/integration tests → reproducible binary → image digest → deployment revision. Một tag chỉ là tên có thể chuyển; digest ghi nội dung được deploy. Readiness loại pod khỏi endpoint trước khi termination hoàn tất nhưng vẫn có propagation delay, nên application cần tự từ chối request mới khi đã drain.

Test 039 tạo request đang chạy, gọi Shutdown rồi chứng minh request vẫn hoàn thành. Đây là bằng chứng application-level. Kube probes, EndpointSlice, Envoy connection reuse và termination signal cần được kiểm tra bằng rollout thật, chưa được thay thế bởi unit test.

## 4. Worked examples

Lời giải đưa một probe server hoàn chỉnh và Dockerfile để Deployment minh họa không trỏ vào executable không tồn tại. Server này chỉ dạy lifecycle, không phải core gRPC. Khi thay bằng backend transport, dùng gRPC health service của 024 và thay port/probe cho đúng; không đặt HTTP `/ready` lên cổng gRPC.

CI mẫu chạy generator trong workspace transport, `go test -race`, build binary có trimpath và hash artifact. Codegen command phải lấy nguyên command đã pin trong milestone transport; không tự cài `@latest`. Release pipeline của một repository nhiều module phải liệt kê hoặc discover từng module một cách có kiểm soát.

Tạo Kubernetes Secret từ secret manager hoặc lệnh ngoài source control, mount file read-only, đặt RBAC tối thiểu. YAML mẫu không chứa giá trị secret và không yêu cầu tạo Secret không được dùng. Với core cần database credentials, bổ sung `secretKeyRef` từ identity/data milestone và kiểm tra thiếu secret khiến pod fail rõ ràng.

### Một đoạn code để nhìn rõ cơ chế

Đoạn dưới được trích từ lời giải của session này. Các type, imports và tests đầy đủ nằm trong [BAI-HOC.md](BAI-HOC.md#solutions); đây không phải một chương trình độc lập.

```go
func (d *Draining) Shutdown(ctx context.Context, srv *http.Server) error {
	d.Ready.Store(false)
	return srv.Shutdown(ctx)
}
```

Readiness phải chuyển trạng thái trước khi dừng nhận request. Shutdown cho các request đang chạy một khoảng thời gian để hoàn tất; timeout vẫn cần được kiểm soát ở composition root.

## 5. Why & Trade-offs

Distroless hoặc scratch giảm bề mặt runtime nhưng thiếu shell làm preStop `sh -c sleep` không hoạt động. Thiết kế signal handler trong Go và dùng native HTTP lifecycle hook nếu cần. Probe server mẫu dùng scratch nên không thêm shell hook.

Một binary có cùng source chưa chắc có cùng hash nếu toolchain và dependency graph khác nhau. Pin version, giữ go.sum, kiểm tra generated files và ghi provenance là cơ sở trước khi tuyên bố reproducible. Recipe chưa được deploy phải ghi rõ chưa chạy Kubernetes.

<a id="exercises"></a>

## 6. Phạm vi triển khai và tiêu chí nghiệm thu

### 1. Learning objectives

Bạn viết được Deployment có resource budget, probes, non-root container và thời gian drain. Bạn tổ chức CI kiểm tra codegen drift, test, build artifact và ghi digest, đồng thời phân biệt test HTTP drain với rollout Kubernetes thực tế.

### 2. Fundamental concepts

Đọc [bài học](BAI-HOC.md) trước khi viết code. Dùng một thư mục lab riêng với module `example.com/learn/maestro-business`; không sửa production repository và không import package private. Đáp án có toàn bộ source và test trong Markdown.

### 3. Mental model

Trước khi chạy, viết expected behavior theo đầu vào, kết quả và side effect. Phân biệt invariant được test trong process với integration cần môi trường triển khai.

### 4. Worked examples

1. Chạy test drain có request đang thực thi; shutdown chỉ được hoàn tất sau khi request được giải phóng.

2. Đọc Deployment thực trong repo và so với probe server mẫu. Thay HTTP probe bằng gRPC health khi target là core transport.

3. Thiết kế CI codegen-diff/test/build/hash, pin toolchain và dependencies; ghi cách nhận diện artifact được rollout bằng digest.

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

Lời giải tập trung vào invariant của bài: Chạy test drain có request đang thực thi; shutdown chỉ được hoàn tất sau khi request được giải phóng.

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
	"net/http"
	"sync/atomic"
)

type Draining struct {
	Ready atomic.Bool
	Next  http.Handler
}

func (d *Draining) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/live" {
		w.WriteHeader(200)
		return
	}
	if r.URL.Path == "/ready" {
		if !d.Ready.Load() {
			w.WriteHeader(503)
			return
		}
		w.WriteHeader(200)
		return
	}
	if !d.Ready.Load() {
		http.Error(w, "draining", 503)
		return
	}
	d.Next.ServeHTTP(w, r)
}
func (d *Draining) Shutdown(ctx context.Context, srv *http.Server) error {
	d.Ready.Store(false)
	return srv.Shutdown(ctx)
}
```

#### `solution_test.go`

```go
package course

import (
	"context"
	"net"
	"net/http"
	"testing"
	"time"
)

func TestDrainCompletesInflight(t *testing.T) {
	entered := make(chan struct{})
	release := make(chan struct{})
	d := &Draining{Next: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { close(entered); <-release; w.Write([]byte("completed")) })}
	d.Ready.Store(true)
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv := &http.Server{Handler: d, ReadHeaderTimeout: time.Second}
	go srv.Serve(l)
	defer srv.Close()
	requestDone := make(chan int, 1)
	go func() {
		res, err := http.Get("http://" + l.Addr().String() + "/work")
		if err != nil {
			requestDone <- 0
			return
		}
		defer res.Body.Close()
		requestDone <- res.StatusCode
	}()
	<-entered
	stopped := make(chan error, 1)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	go func() { stopped <- d.Shutdown(ctx, srv) }()
	// Wait for explicit readiness state, not an assumed fixed sleep.
	for d.Ready.Load() {
		select {
		case <-ctx.Done():
			t.Fatal("did not drain")
		default:
			time.Sleep(time.Millisecond)
		}
	}
	select {
	case <-stopped:
		t.Fatal("shutdown dropped in-flight operation")
	default:
	}
	close(release)
	if code := <-requestDone; code != 200 {
		t.Fatal(code)
	}
	if err := <-stopped; err != nil {
		t.Fatal(err)
	}
}
```

Chạy `go test -race -count=1 ./...`. Test socket cần loopback networking; trên sandbox cấm listen, lỗi `operation not permitted` là giới hạn môi trường, không được sửa thành test không có network rồi báo protocol đã pass.

#### `business/cmd/probe/main.go`

Executable có source hoàn chỉnh dưới đây chỉ dành cho lifecycle recipe. Giữ các package test trong `business/labs/NNN` để root không bị trộn `package main` với `package course`.

```go
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"sync/atomic"
	"syscall"
	"time"
)

func main() {
	var ready atomic.Bool
	ready.Store(true)
	mux := http.NewServeMux()
	mux.HandleFunc("/live", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })
	mux.HandleFunc("/ready", func(w http.ResponseWriter, r *http.Request) {
		if !ready.Load() {
			w.WriteHeader(503)
			return
		}
		w.WriteHeader(200)
	})
	mux.HandleFunc("/work", func(w http.ResponseWriter, r *http.Request) {
		if !ready.Load() {
			http.Error(w, "draining", 503)
			return
		}
		select {
		case <-time.After(2 * time.Second):
			w.Write([]byte("completed"))
		case <-r.Context().Done():
			return
		}
	})
	srv := &http.Server{Addr: ":8080", Handler: mux, ReadHeaderTimeout: time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()
	done := make(chan struct{})
	go func() {
		defer close(done)
		<-ctx.Done()
		ready.Store(false)
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdown); err != nil {
			log.Print(err)
			srv.Close()
		}
	}()
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Print(err)
		stop()
	}
	<-done
}
```

#### `business/Dockerfile.probe`

```dockerfile
FROM golang:1.26.5-alpine AS build
WORKDIR /src
COPY cmd/probe/main.go ./main.go
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-buildid=" -o /out/probe ./main.go
FROM scratch
COPY --from=build /out/probe /probe
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/probe"]
```

#### `deploy/probe.yaml`

```yaml
apiVersion: apps/v1
kind: Deployment
metadata: {name: course-probe}
spec:
  replicas: 2
  strategy:
    type: RollingUpdate
    rollingUpdate: {maxUnavailable: 0, maxSurge: 1}
  selector: {matchLabels: {app: course-probe}}
  template:
    metadata: {labels: {app: course-probe}}
    spec:
      terminationGracePeriodSeconds: 15
      securityContext: {runAsNonRoot: true, runAsUser: 65532}
      containers:
      - name: probe
        image: course-probe:local
        imagePullPolicy: IfNotPresent
        ports: [{name: http, containerPort: 8080}]
        resources:
          requests: {cpu: 50m, memory: 32Mi}
          limits: {cpu: 250m, memory: 64Mi}
        securityContext:
          allowPrivilegeEscalation: false
          readOnlyRootFilesystem: true
          capabilities: {drop: [ALL]}
        startupProbe:
          httpGet: {path: /live, port: http}
          periodSeconds: 2
          failureThreshold: 30
        readinessProbe:
          httpGet: {path: /ready, port: http}
          periodSeconds: 2
          failureThreshold: 1
        livenessProbe:
          httpGet: {path: /live, port: http}
          periodSeconds: 10
          failureThreshold: 3
---
apiVersion: v1
kind: Service
metadata: {name: course-probe}
spec:
  selector: {app: course-probe}
  ports: [{name: http, port: 8080, targetPort: http}]
```

#### `.gitlab-ci.yml`

```yaml
stages: [test, build]
business-tests:
  stage: test
  image: golang:1.26.5-alpine
  before_script:
    - apk add --no-cache gcc musl-dev
  script:
    - cd business
    - go test -mod=readonly -race -count=1 ./...
  # Test source nằm labs/033…040; loopback sockets phải được CI runner cho phép.
probe-artifact:
  stage: build
  image: golang:1.26.5-alpine
  script:
    - cd business
    - CGO_ENABLED=0 go build -trimpath -ldflags=-buildid= -o probe ./cmd/probe/main.go
    - sha256sum probe > probe.sha256
  artifacts:
    paths: [business/probe, business/probe.sha256]
```

CI này kiểm tra business package và probe artifact có source; nó chưa thay pipeline transport codegen. Trong job riêng, dùng nguyên protoc/plugin command của `MILESTONE-TRANSPORT.md`, rồi `git diff --exit-code -- api pb` trước khi test/build transport. Không đặt một `go generate` trống rồi coi codegen drift đã được kiểm tra. Nếu không commit generated file, so descriptor hash hoặc compare với artifact từ cùng contract revision.

Để thực hành local, chạy `docker build -f business/Dockerfile.probe -t course-probe:local business`. Cluster local phải được load image này theo cơ chế của kind/k3d trước khi apply `deploy/probe.yaml`; remote cluster cần registry và digest. Các bước load/apply/rollout chưa được chạy trong lần soạn bài. Template không trỏ tới image custom bên ngoài thiếu source.

Kiểm tra `/work` đang chạy trong khi gửi SIGTERM: request cũ hoàn thành, request mới ngừng nhận và process thoát trong 15 giây. Với Envoy phải thêm drain cho downstream connection; với gRPC phải expose standard health service và kiểm tra graceful shutdown timeout. Probe server không đại diện business module.

### 5. Why & Trade-offs

Distroless hoặc scratch giảm bề mặt runtime nhưng thiếu shell làm preStop `sh -c sleep` không hoạt động. Thiết kế signal handler trong Go và dùng native HTTP lifecycle hook nếu cần. Probe server mẫu dùng scratch nên không thêm shell hook.

Một binary có cùng source chưa chắc có cùng hash nếu toolchain và dependency graph khác nhau. Pin version, giữ go.sum, kiểm tra generated files và ghi provenance là cơ sở trước khi tuyên bố reproducible. Recipe chưa được deploy phải ghi rõ chưa chạy Kubernetes.

Bằng chứng chạy thật được tổng hợp ở `MILESTONE-SYSTEM.md`; container build và Kubernetes rollout chưa được thực hiện trong lần biên soạn này.

<!-- END SOLUTIONS -->

</details>
