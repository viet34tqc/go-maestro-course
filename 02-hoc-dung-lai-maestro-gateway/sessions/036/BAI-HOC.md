# Buổi 036 — WebSocket, broadcast và quyền sở hữu subscription

> **Đặt bài này vào hệ thống:** [business/actors](../../hieu-he-thong/01-business.md) · [system context](../../hieu-he-thong/02-system-context.md) · [read flow](../../hieu-he-thong/03-read-flow.md) · [write/realtime flow](../../hieu-he-thong/05-write-flow.md). Các bài này nối actor, kết quả nghiệp vụ và flow thực tế trước khi đi sâu kỹ thuật.

[Epic: E07 — Action và realtime](../../epics/07-action-va-realtime.md) · [Đề bài dự án](../../DE-BAI-DU-AN.md) · [Session trước](../035/BAI-HOC.md) · [Session tiếp](../037/BAI-HOC.md)

## 0. Từ requirement đến bước triển khai này

**Yêu cầu đang giải quyết:** UI nhận cập nhật đúng scope mà client chậm không làm tăng bộ nhớ vô hạn.

**Người hướng dẫn phân tích:** Connection, subscription và business action có lifetime khác nhau; handshake thành công chưa cấp quyền cho mọi topic.

**Quyết định và trade-off:** Polling đơn giản nhưng lặp request; stream cập nhật nhanh nhưng cần lifecycle/backpressure. Hub tự viết và transparent proxy có trách nhiệm khác nhau.

**Plan của bước này:** Auth trước upgrade → validate scope → register subscription → một reader/writer và bounded queue → disconnect/cleanup.

**Nghiệm thu và điều cần quan sát:** Concurrent writes, slow consumer và tenant sai được xử lý; WebSocket lab không đồng nghĩa proxy SockJS/STOMP production.

Bạn có thể đọc hướng dẫn và code ngay tại [mục 7](#solutions), cùng tests ở phần ví dụ. Mục 6 là phạm vi triển khai để theo dõi, không yêu cầu tự giải trước. Các quyết định mẫu ở đây phục vụ bản học; contract và chính sách production cần đối chiếu riêng.


## 1. Learning objectives

Bạn dùng được Gorilla WebSocket với một reader, một writer, authentication trước upgrade, tenant-scoped subscription và queue có giới hạn. Bạn quyết định được khi nào disconnect slow consumer và phân biệt WebSocket delivery với broadcast fanout trong Maestro.

## 2. Fundamental concepts

Trong repository, `modules/infra/websocket/proxy.go` triển khai transparent reverse proxy, có `ResponseHeaderTimeout` 45 giây và `FlushInterval: -1`. Nó phục vụ cả upstream streaming/SockJS; không phải mọi endpoint streaming đều là hub WebSocket tự viết. `modules/infra/broadcast/internal/app/service.go` lại fanout HTTP theo endpoint config, kiểm tra tenant từ gRPC metadata và method allowlist. Hai module có vai trò khác nhau.

Gorilla WebSocket được dùng trong integration tham chiếu tại `go-maestro-course/integrations/maestro-stack/stack_test.go`; bài này dùng cùng library v1.5.3 để kiểm tra frame và handshake thật. Gorilla yêu cầu ứng dụng quản lý concurrent reader/writer; viết từ nhiều goroutine lên cùng connection dễ gây race hoặc corrupt frame.

Origin không thay authentication. Browser gửi Origin; non-browser có thể giả nó. Principal vẫn phải đến từ cookie/session hoặc token đã xác minh. Subscription tenant không được thay bằng một trường JSON do client tự gửi.

## 3. Mental model

Connection là tài nguyên có chủ sở hữu. Handler sở hữu socket và writer loop; reader goroutine chỉ phát hiện disconnect và cancel. Hub sở hữu tập subscription, quyền remove và tín hiệu closed. Publisher không đóng data channel vì một writer khác có thể đang gửi; ví dụ dùng kênh closed riêng, tránh send-on-closed panic.

Queue là buffer hữu hạn chứ không phải durable event store. Khi đầy, hub remove subscription và writer gửi close code 1013. Client reconnect, dùng cursor hoặc polling để bù phần mất. Nếu không có replay protocol thì contract phải nói rõ live delivery có thể bỏ lỡ event.

## 4. Worked examples

Test đầu tiên tạo subscriber tenant a và b, publish ba message với capacity hai: a bị đóng vì chậm, b không nhận gì. Test handshake thật kiểm tra thiếu token nhận 401, origin sai nhận 403, token và origin đúng đọc được text frame. Một ticker chỉ dùng để chờ subscription đã được đăng ký sau upgrade; đó không phải load test.

Khi nối vào hệ thống, dùng auth bridge/session từ 025–032 thay callback token cố định của test. Không chuyển nguyên bearer token đến một URL upstream do client cung cấp. Với proxy Maestro, target phải cố định từ config; strip các header identity không đáng tin và chỉ thêm identity đã xác minh.

Khi drain deployment, tắt nhận connection mới, đánh readiness false, phát close có lý do và giới hạn thời gian chờ. `http.Server.Shutdown` không tự đóng connection đã hijack như WebSocket; cần registry connection riêng. Hub trong bài tập chưa có shutdown toàn bộ, đó là yêu cầu mở rộng có thể kiểm tra rõ ràng.

### Một đoạn code để nhìn rõ cơ chế

Đoạn dưới được trích từ lời giải của session này. Các type, imports và tests đầy đủ nằm trong [BAI-HOC.md](BAI-HOC.md#solutions); đây không phải một chương trình độc lập.

```go
func (h *Hub) Publish(tenant string, msg []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for s := range h.subs {
		if s.Tenant != tenant {
			continue
		}
		select {
		case s.Queue <- append([]byte(nil), msg...):
		default:
			delete(h.subs, s)
			close(s.closed)
		}
	}
}
```

Không để một subscriber chậm giữ cả hub. Code tạo bản sao message và áp dụng policy khi buffer đầy. Người nhận cần cơ chế đọc lại trạng thái nếu bị ngắt kết nối hoặc mất event.

## 5. Why & Trade-offs

Disconnect slow consumer giữ memory có giới hạn và bảo vệ subscriber khỏe; nó đẩy trách nhiệm resume về client. Drop-oldest phù hợp telemetry có snapshot nhưng không phù hợp audit event. Queue không giới hạn chỉ hoãn lỗi và khiến một browser tab chiếm memory của server.

WebSocket proxy giúp giữ protocol của upstream; hub sở hữu protocol riêng giúp kiểm soát tenant/event tốt hơn nhưng cần tự làm heartbeat, replay, authorization và drain. Chọn theo contract, không thay SockJS bằng Gorilla rồi giả định client cũ tương thích.

<a id="exercises"></a>

## 6. Phạm vi triển khai và tiêu chí nghiệm thu

### 1. Learning objectives

Bạn dùng được Gorilla WebSocket với một reader, một writer, authentication trước upgrade, tenant-scoped subscription và queue có giới hạn. Bạn quyết định được khi nào disconnect slow consumer và phân biệt WebSocket delivery với broadcast fanout trong Maestro.

### 2. Fundamental concepts

Đọc [bài học](BAI-HOC.md) trước khi viết code. Dùng một thư mục lab riêng với module `example.com/learn/maestro-business`; không sửa production repository và không import package private. Đáp án có toàn bộ source và test trong Markdown.

### 3. Mental model

Trước khi chạy, viết expected behavior theo đầu vào, kết quả và side effect. Phân biệt invariant được test trong process với integration cần môi trường triển khai.

### 4. Worked examples

1. Dùng Gorilla để kiểm tra handshake 401/403 và đọc text frame thật qua httptest.

2. Cài tenant subscriptions với queue capacity hai. Subscriber chậm phải bị remove; tenant khác không nhận frame.

3. Ghi ownership của reader, writer, socket và closed signal. Đề xuất test drain tất cả connection, không dựa vào HTTP Shutdown tự đóng WebSocket.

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

Lời giải tập trung vào invariant của bài: Dùng Gorilla để kiểm tra handshake 401/403 và đọc text frame thật qua httptest.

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
	"github.com/gorilla/websocket"
	"net/http"
	"sync"
	"time"
)

type Subscription struct {
	Tenant string
	Queue  chan []byte
	closed chan struct{}
}
type Hub struct {
	mu   sync.Mutex
	subs map[*Subscription]struct{}
}

func NewHub() *Hub { return &Hub{subs: map[*Subscription]struct{}{}} }
func (h *Hub) Subscribe(tenant string) *Subscription {
	h.mu.Lock()
	defer h.mu.Unlock()
	s := &Subscription{Tenant: tenant, Queue: make(chan []byte, 2), closed: make(chan struct{})}
	h.subs[s] = struct{}{}
	return s
}
func (h *Hub) Remove(s *Subscription) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, ok := h.subs[s]; ok {
		delete(h.subs, s)
		close(s.closed)
	}
}
func (h *Hub) Publish(tenant string, msg []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for s := range h.subs {
		if s.Tenant != tenant {
			continue
		}
		select {
		case s.Queue <- append([]byte(nil), msg...):
		default:
			delete(h.subs, s)
			close(s.closed)
		}
	}
}

// authenticate phải verify token và return tenant từ claims, không đọc tenant do client tự khai.
func (h *Hub) Handler(authenticate func(*http.Request) (string, bool), allowedOrigin string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tenant, ok := authenticate(r)
		if !ok || tenant == "" {
			http.Error(w, "unauthorized", 401)
			return
		}
		up := websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return r.Header.Get("Origin") == allowedOrigin }}
		conn, err := up.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()
		s := h.Subscribe(tenant)
		defer h.Remove(s)
		ctx, cancel := context.WithCancel(r.Context())
		defer cancel()
		conn.SetReadLimit(1024)
		// Một reader phát hiện disconnect; chỉ goroutine handler được ghi message.
		go func() {
			defer cancel()
			for {
				if _, _, err := conn.ReadMessage(); err != nil {
					return
				}
			}
		}()
		for {
			select {
			case <-ctx.Done():
				return
			case <-s.closed:
				_ = conn.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseTryAgainLater, "slow consumer"), time.Now().Add(time.Second))
				return
			case msg := <-s.Queue:
				_ = conn.SetWriteDeadline(time.Now().Add(time.Second))
				if conn.WriteMessage(websocket.TextMessage, msg) != nil {
					return
				}
			}
		}
	})
}
```

#### `solution_test.go`

```go
package course

import (
	"github.com/gorilla/websocket"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestWebsocketBoundaryAndSlowConsumer(t *testing.T) {
	h := NewHub()
	s := h.Subscribe("a")
	foreign := h.Subscribe("b")
	defer h.Remove(foreign)
	h.Publish("a", []byte("1"))
	h.Publish("a", []byte("2"))
	h.Publish("a", []byte("3"))
	select {
	case <-s.closed:
	default:
		t.Fatal("slow subscriber was not disconnected")
	}
	if len(foreign.Queue) != 0 {
		t.Fatal("cross tenant delivery")
	}
	auth := func(r *http.Request) (string, bool) { return "a", r.Header.Get("Authorization") == "Bearer local-test" }
	ts := httptest.NewServer(h.Handler(auth, "http://course.local"))
	defer ts.Close()
	url := "ws" + strings.TrimPrefix(ts.URL, "http")
	_, res, err := websocket.DefaultDialer.Dial(url, nil)
	if err == nil || res.StatusCode != 401 {
		t.Fatal("unauthenticated upgrade accepted")
	}
	res.Body.Close()
	hdr := http.Header{"Authorization": []string{"Bearer local-test"}, "Origin": []string{"http://evil.local"}}
	_, res, err = websocket.DefaultDialer.Dial(url, hdr)
	if err == nil || res.StatusCode != 403 {
		t.Fatal("bad origin accepted")
	}
	res.Body.Close()
	hdr.Set("Origin", "http://course.local")
	c, _, err := websocket.DefaultDialer.Dial(url, hdr)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	// Subscribe được thực hiện ngay sau upgrade. Gửi đến khi server trả frame để tránh sleep giả định.
	deadline := time.Now().Add(time.Second)
	c.SetReadDeadline(deadline)
	done := make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(time.Millisecond)
		defer ticker.Stop()
		for range ticker.C {
			h.Publish("a", []byte("event"))
			if time.Now().After(deadline) {
				return
			}
		}
	}()
	_, msg, err := c.ReadMessage()
	if err != nil || string(msg) != "event" {
		t.Fatal(string(msg), err)
	}
	c.Close()
	<-done
}
```

Chạy `go test -race -count=1 ./...`. Test socket cần loopback networking; trên sandbox cấm listen, lỗi `operation not permitted` là giới hạn môi trường, không được sửa thành test không có network rồi báo protocol đã pass.

### 5. Why & Trade-offs

Disconnect slow consumer giữ memory có giới hạn và bảo vệ subscriber khỏe; nó đẩy trách nhiệm resume về client. Drop-oldest phù hợp telemetry có snapshot nhưng không phù hợp audit event. Queue không giới hạn chỉ hoãn lỗi và khiến một browser tab chiếm memory của server.

WebSocket proxy giúp giữ protocol của upstream; hub sở hữu protocol riêng giúp kiểm soát tenant/event tốt hơn nhưng cần tự làm heartbeat, replay, authorization và drain. Chọn theo contract, không thay SockJS bằng Gorilla rồi giả định client cũ tương thích.

Bằng chứng chạy thật được tổng hợp ở `MILESTONE-SYSTEM.md`; container build và Kubernetes rollout chưa được thực hiện trong lần biên soạn này.

<!-- END SOLUTIONS -->

</details>
