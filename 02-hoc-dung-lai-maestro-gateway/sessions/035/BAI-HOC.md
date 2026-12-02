# Buổi 035 — Async action, idempotency, outbox và polling

> **Đặt bài này vào hệ thống:** [business/actors](../../hieu-he-thong/01-business.md) · [system context](../../hieu-he-thong/02-system-context.md) · [read flow](../../hieu-he-thong/03-read-flow.md) · [write/realtime flow](../../hieu-he-thong/05-write-flow.md). Các bài này nối actor, kết quả nghiệp vụ và flow thực tế trước khi đi sâu kỹ thuật.

[Epic: E07 — Action và realtime](../../epics/07-action-va-realtime.md) · [Đề bài dự án](../../DE-BAI-DU-AN.md) · [Session trước](../034/BAI-HOC.md) · [Session tiếp](../036/BAI-HOC.md)

## 0. Từ requirement đến bước triển khai này

**Yêu cầu đang giải quyết:** Thao tác dài cần status và retry có quy tắc sau khi HTTP request kết thúc.

**Người hướng dẫn phân tích:** Accepted không phải completed; crash giữa DB và provider tạo kết quả không chắc chắn cần state/reconcile.

**Quyết định và trade-off:** Chờ đồng bộ ít endpoint nhưng dễ timeout; action ID/outbox/polling thêm state nhưng tách request lifetime. Không hứa exactly-once thiết bị.

**Plan của bước này:** Validate quyền/target/key → fingerprint → transaction action/outbox → worker dispatch/state → status scoped → xử lý retry/conflict.

**Nghiệm thu và điều cần quan sát:** Retry cùng ý định, payload khác, terminal transition và tenant khác đều có case; timeout không chứng minh thiết bị chưa làm.

Bạn có thể đọc hướng dẫn và code ngay tại [mục 7](#solutions), cùng tests ở phần ví dụ. Mục 6 là phạm vi triển khai để theo dõi, không yêu cầu tự giải trước. Các quyết định mẫu ở đây phục vụ bản học; contract và chính sách production cần đối chiếu riêng.


## 1. Learning objectives

Bạn thiết kế được action có lifecycle rõ ràng, deduplicate retry theo tenant và idempotency key, cập nhật trạng thái bằng version và giải thích được crash window giữa ghi database với gửi command. Bạn xây dựng được polling không rò dữ liệu tenant khác và phân biệt delivery ít nhất một lần với thực thi đúng một lần.

## 2. Fundamental concepts

Các action trong access không thể được xem như GET kéo dài. Đọc `modules/core/access/internal/adapters/redis/pon_actions_repository.go`, `olt_port_actions_repository.go` và domain `ponrealtime/realtime_lifecycle.go` để thấy tracking, TTL và lifecycle cần được thiết kế cùng business operation. Không áp đặt state machine mẫu lên mọi action hiện tại.

Một HTTP/RPC accepted response chỉ có nghĩa command được nhận bền vững theo hợp đồng. Nó chưa chứng minh thiết bị đã hoàn thành. State mẫu là `queued → running → succeeded|failed`; terminal state không quay ngược. Idempotency key phải gắn với tenant, target và payload. Key cũ với payload mới là conflict, không phải retry.

Transactional outbox ghi action và event trong cùng database transaction. Worker gửi event rồi đánh dấu delivered. Nếu worker chết sau publish trước acknowledge, event sẽ được gửi lại. Consumer và provider action phải có khả năng deduplicate theo action ID. Redis TTL chỉ là cache/lease nếu database là source of truth; mất Redis không được làm một action đã accepted biến mất.

## 3. Mental model

Có ba sổ riêng: action nói người dùng yêu cầu gì, outbox nói hệ thống còn phải chuyển gì, provider receipt nói hệ thống bên ngoài đã nhận hay làm gì. Một transaction chỉ bảo vệ các dòng trong cùng database; nó không bao quanh một HTTP request đến provider.

Đáp án dùng một mutex để mô hình hóa transaction trong một process và version để mô hình hóa compare-and-swap. Đây là executable model cho invariant, không có durability. Thay mutex bằng database transaction và unique constraint khi lắp hệ thống thật; không dùng map này giữa nhiều replica.

## 4. Worked examples

Hai mươi goroutine gửi cùng tenant/key/payload phải nhận cùng action ID và chỉ tạo một outbox event. Worker A đọc version 1; worker B chuyển sang running version 2. A không được dùng version 1 để ghi succeeded. Polling phải lấy tenant từ principal và query bằng tenant cộng key.

Schema production gợi ý nằm trong lời giải. Kiểm tra retry ở ba thời điểm: trước commit, sau commit trước response, sau publish trước Ack. Với lần cuối, test phải chấp nhận duplicate delivery và chứng minh consumer dùng action ID không tạo side effect lần hai. Trong mẫu chỉ kiểm tra pending event vẫn tồn tại; provider idempotency là bước tích hợp tiếp theo.

Cần xác định hợp đồng cho key hết TTL, command bị hủy khi đã chạy, provider không hỗ trợ idempotency và trạng thái unknown sau network timeout. Không tự đổi timeout thành failed nếu thiết bị có thể vẫn đang thực hiện.

### Một đoạn code để nhìn rõ cơ chế

Đoạn dưới được trích từ lời giải của session này. Các type, imports và tests đầy đủ nằm trong [BAI-HOC.md](BAI-HOC.md#solutions); đây không phải một chương trình độc lập.

```go
func (s *Actions) Move(tenant, key string, version int, to string) (Action, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	k := actionKey(tenant, key)
	a, ok := s.byKey[k]
	allowed := a.State == "queued" && to == "running" || a.State == "running" && (to == "succeeded" || to == "failed")
	if !ok || a.Version != version || !allowed {
		return Action{}, ErrTransition
	}
	a.State = to
	a.Version++
	s.byKey[k] = a
	return a, nil
}
```

Version giúp phát hiện hai worker cùng sửa một action. State transition giới hạn đường đi hợp lệ. Lab này dùng bộ nhớ để học cơ chế; durable action/outbox cần transaction và database adapter ở chặng data.

## 5. Why & Trade-offs

Outbox tăng số bảng, worker và nhu cầu cleanup nhưng đóng crash window của dual write. Exactly-once giữa database và thiết bị thường không có sẵn; dùng at-least-once delivery cộng idempotent execution là hợp đồng trung thực hơn.

Polling dễ triển khai và khôi phục sau disconnect. WebSocket giúp cập nhật nhanh nhưng vẫn nên gửi action ID/version để client có thể poll lại khi mất event. Giữ action history lâu hơn cache TTL nếu audit hoặc reconciliation cần dùng.

<a id="exercises"></a>

## 6. Phạm vi triển khai và tiêu chí nghiệm thu

### 1. Learning objectives

Bạn thiết kế được action có lifecycle rõ ràng, deduplicate retry theo tenant và idempotency key, cập nhật trạng thái bằng version và giải thích được crash window giữa ghi database với gửi command. Bạn xây dựng được polling không rò dữ liệu tenant khác và phân biệt delivery ít nhất một lần với thực thi đúng một lần.

### 2. Fundamental concepts

Đọc [bài học](BAI-HOC.md) trước khi viết code. Dùng một thư mục lab riêng với module `example.com/learn/maestro-business`; không sửa production repository và không import package private. Đáp án có toàn bộ source và test trong Markdown.

### 3. Mental model

Trước khi chạy, viết expected behavior theo đầu vào, kết quả và side effect. Phân biệt invariant được test trong process với integration cần môi trường triển khai.

### 4. Worked examples

1. Implement Submit deduplicate theo tenant/key; key cũ nhưng target hoặc payload khác phải conflict.

2. Cài versioned transitions, tenant polling và outbox pending/Ack; chạy nhiều goroutine gửi cùng command.

3. Mô tả ba crash window và transaction SQL thay thế map. Nêu rõ vì sao publish thành công rồi crash vẫn có thể duplicate delivery.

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

Lời giải tập trung vào invariant của bài: Mô tả ba crash window và transaction SQL thay thế map. Nêu rõ vì sao publish thành công rồi crash vẫn có thể duplicate delivery.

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
	"errors"
	"fmt"
	"sync"
)

var ErrConflict = errors.New("idempotency key conflicts with payload")
var ErrTransition = errors.New("invalid transition")

type Action struct {
	ID, Tenant, Device, Payload, State string
	Version                            int
}
type Event struct {
	ID, ActionID, Tenant string
	Delivered            bool
}
type Actions struct {
	mu     sync.Mutex
	next   int
	byKey  map[string]Action
	events map[string]Event
}

func NewActions() *Actions { return &Actions{byKey: map[string]Action{}, events: map[string]Event{}} }

// Tenant và key được encode không nhập nhằng bằng độ dài, tránh key collision.
func actionKey(tenant, key string) string { return fmt.Sprintf("%d:%s%s", len(tenant), tenant, key) }
func (s *Actions) Submit(tenant, key, device, payload string) (Action, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	k := actionKey(tenant, key)
	if tenant == "" || key == "" || device == "" {
		return Action{}, errors.New("missing identity")
	}
	if a, ok := s.byKey[k]; ok {
		if a.Payload != payload || a.Device != device {
			return Action{}, ErrConflict
		}
		return a, nil
	}
	s.next++
	a := Action{ID: fmt.Sprint(s.next), Tenant: tenant, Device: device, Payload: payload, State: "queued", Version: 1}
	s.byKey[k] = a
	s.events[a.ID] = Event{ID: a.ID, ActionID: a.ID, Tenant: tenant}
	return a, nil
}
func (s *Actions) Poll(tenant, key string) (Action, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, ok := s.byKey[actionKey(tenant, key)]
	return a, ok
}
func (s *Actions) Move(tenant, key string, version int, to string) (Action, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	k := actionKey(tenant, key)
	a, ok := s.byKey[k]
	allowed := a.State == "queued" && to == "running" || a.State == "running" && (to == "succeeded" || to == "failed")
	if !ok || a.Version != version || !allowed {
		return Action{}, ErrTransition
	}
	a.State = to
	a.Version++
	s.byKey[k] = a
	return a, nil
}
func (s *Actions) Pending() []Event {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []Event{}
	for _, e := range s.events {
		if !e.Delivered {
			out = append(out, e)
		}
	}
	return out
}
func (s *Actions) Ack(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	e, ok := s.events[id]
	if ok {
		e.Delivered = true
		s.events[id] = e
	}
}
```

#### `solution_test.go`

```go
package course

import (
	"sync"
	"testing"
)

func TestIdempotentWorkflow(t *testing.T) {
	s := NewActions()
	var wg sync.WaitGroup
	for range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := s.Submit("a", "k", "d1", "reboot"); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if len(s.Pending()) != 1 {
		t.Fatal("retry created duplicate outbox events")
	}
	if _, err := s.Submit("a", "k", "d1", "reset"); err != ErrConflict {
		t.Fatal(err)
	}
	if _, ok := s.Poll("b", "k"); ok {
		t.Fatal("cross tenant poll")
	}
	a, _ := s.Poll("a", "k")
	running, err := s.Move("a", "k", a.Version, "running")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.Move("a", "k", a.Version, "succeeded"); err != ErrTransition {
		t.Fatal("stale worker accepted")
	}
	done, err := s.Move("a", "k", running.Version, "succeeded")
	if err != nil || done.State != "succeeded" {
		t.Fatal(done, err)
	}
	// Publish có thể thành công rồi worker chết trước Ack: Pending vẫn trả lại event.
	if len(s.Pending()) != 1 {
		t.Fatal("lost event")
	}
	s.Ack(a.ID)
	if len(s.Pending()) != 0 {
		t.Fatal("ack failed")
	}
}
```

Chạy `go test -race -count=1 ./...`. Test socket cần loopback networking; trên sandbox cấm listen, lỗi `operation not permitted` là giới hạn môi trường, không được sửa thành test không có network rồi báo protocol đã pass.

#### `schema.sql`

```sql
CREATE TABLE actions (
  tenant_id text NOT NULL,
  idem_key text NOT NULL,
  action_id uuid NOT NULL UNIQUE,
  device_id text NOT NULL,
  request_hash text NOT NULL,
  state text NOT NULL CHECK (state IN ('queued','running','succeeded','failed')),
  version bigint NOT NULL DEFAULT 1,
  PRIMARY KEY (tenant_id, idem_key)
);
CREATE TABLE outbox (
  event_id uuid PRIMARY KEY,
  action_id uuid NOT NULL REFERENCES actions(action_id),
  tenant_id text NOT NULL,
  payload jsonb NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  delivered_at timestamptz
);
-- Trong cùng transaction: INSERT action và INSERT outbox; rollback cả hai nếu một bước lỗi.
-- Cập nhật state cần WHERE tenant_id=$1 AND action_id=$2 AND version=$3.
-- Worker có thể claim batch bằng SELECT ... FOR UPDATE SKIP LOCKED và lease;
-- không giữ transaction mở trong lúc gọi network. Lease cần retry/reclaim có kiểm soát.
```

Schema là recipe cho adapter Postgres; test map không chạy SQL này. `request_hash` phải tính từ payload canonical cùng target, không hash một map JSON có ordering không ổn định. Outbox event ID phải ổn định qua retry. Kiểm tra row count của versioned UPDATE: zero row là conflict hoặc không tồn tại, không phải success.

### 5. Why & Trade-offs

Outbox tăng số bảng, worker và nhu cầu cleanup nhưng đóng crash window của dual write. Exactly-once giữa database và thiết bị thường không có sẵn; dùng at-least-once delivery cộng idempotent execution là hợp đồng trung thực hơn.

Polling dễ triển khai và khôi phục sau disconnect. WebSocket giúp cập nhật nhanh nhưng vẫn nên gửi action ID/version để client có thể poll lại khi mất event. Giữ action history lâu hơn cache TTL nếu audit hoặc reconciliation cần dùng.

Bằng chứng chạy thật được tổng hợp ở `MILESTONE-SYSTEM.md`; container build và Kubernetes rollout chưa được thực hiện trong lần biên soạn này.

<!-- END SOLUTIONS -->

</details>
