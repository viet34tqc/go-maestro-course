# Buổi 038 — Docker Compose theo các giai đoạn có thể kiểm chứng

> **Mốc auth 09/12/2026:** develop đã merge `0e676212` (MR !630). Envoy vẫn giữ; user service ext_authz thay Authorino/k3s. Đọc [thay đổi, lý do và trade-offs](../../THAY-DOI-AUTH-AUTHORINO-K3S.md). Code lab dưới đây giữ nguyên để học cơ chế; không phải bản sao cấu hình production mới.

> **Đặt bài này vào hệ thống:** [business/actors](../../hieu-he-thong/01-business.md) · [system context](../../hieu-he-thong/02-system-context.md) · [runtime và failure](../../hieu-he-thong/06-runtime-operations.md). Các bài này nối actor, kết quả nghiệp vụ và flow thực tế trước khi đi sâu kỹ thuật.

[Epic: E08 — Vận hành và nghiệm thu](../../epics/08-van-hanh-va-nghiem-thu.md) · [Đề bài dự án](../../DE-BAI-DU-AN.md) · [Session trước](../037/BAI-HOC.md) · [Session tiếp](../039/BAI-HOC.md)

## 0. Từ requirement đến bước triển khai này

**Yêu cầu đang giải quyết:** Người khác phải chạy được stack từ source và config đã cung cấp.

**Người hướng dẫn phân tích:** Build artifact, DNS/service port và readiness là điều kiện runtime khác với YAML parse được.

**Quyết định và trade-off:** Một Compose khổng lồ khó khoanh lỗi; thêm dependency/application theo giai đoạn tốn vài bước nhưng xác định failure rõ.

**Plan của bước này:** Lấy đúng milestone source → build application → compose dependencies → resolve config/DNS → readiness/retry có budget → smoke.

**Nghiệm thu và điều cần quan sát:** Compose config pass chỉ chứng minh cấu hình; Docker build/run và HTTP runtime cần kết quả riêng.

Bạn có thể đọc hướng dẫn và code ngay tại [mục 7](#solutions), cùng tests ở phần ví dụ. Mục 6 là phạm vi triển khai để theo dõi, không yêu cầu tự giải trước. Các quyết định mẫu ở đây phục vụ bản học; contract và chính sách production cần đối chiếu riêng.


## 1. Learning objectives

Bạn lắp được Compose từ artifact có source, tách dependency service khỏi application đã build và xác minh DNS/port trong container. Bạn giải thích được vì sao `depends_on` chưa đủ cho readiness và viết được startup retry có timeout.

## 2. Fundamental concepts

Compose thật của Maestro có Envoy, Go control/core services, Redis, Postgres, Keycloak và Authorino chạy qua một Kubernetes operator cục bộ. Nó còn có Prometheus/Jaeger và nhiều cấu hình domain riêng. Bài học không sao chép `.env` hay credential của repository. Xem `docker-compose.yaml` và `.docker/Dockerfile-local` chỉ để hiểu component roles.

Assets cũ ở `/home/viet/Desktop/go-maestro-course/04-maestro-stack/assets` có `server.go.txt` là HTTP probe server và `envoy-ads.yaml` ghi rõ đây là fragment. Chúng không tự tạo full Maestro. Full transport ở đây phải lấy source control/backend/config từ `MILESTONE-TRANSPORT.md`; identity/data lấy từ `MILESTONE-IDENTITY-DATA.md`.

Một image recipe chỉ có thể build khi mọi COPY source và Go package được cung cấp. Lời giải đưa Compose dependency đầy đủ, cùng transport Dockerfile dùng source từ milestone 017–024. Profile `transport` chỉ được chạy sau khi giải nén source đúng workspace. Không có image nội bộ giả hoặc `cmd/server` tưởng tượng.

## 3. Mental model

Có ba mạng nhìn khác nhau: host dùng mapped port, service trong Compose dùng service DNS/container port, token issuer dùng canonical URL phải nhất quán với client và verifier. `localhost:16379` trên host không phải Redis của container; application trong network dùng `redis:6379`.

`depends_on: service_healthy` xử lý thứ tự startup ban đầu. Khi Redis chết sau mười phút, application vẫn phải trả lỗi hợp lý, đánh readiness và thử phục hồi. Đáp án dùng go-redis với miniredis để kiểm tra outage/restart mà không cần Docker; test đó không xác minh Compose networking hay persistence của Redis thật.

## 4. Worked examples

Chạy profile dependency trước; kiểm tra `redis-cli ping`, `pg_isready` và discovery Keycloak. Sau đó build backend/control từ transport milestone và bật Envoy. Identity bridge phải chạy và trở thành target HTTP trust boundary trước khi expose route bên ngoài; bản transport localhost mặc định tenant-a chỉ là demo trước authentication.

Dùng `docker compose config` kiểm tra interpolation và mounts; dùng network inspect hoặc request từ container kiểm tra DNS. Không thay healthcheck bằng `sleep 20`. Khi Postgres đang migrate, readiness false nhưng process có thể vẫn live. Đặt deadline cho startup hoặc chuyển sang retry background có observable state, tùy contract.

Bài tập Redis dùng tenant-qualified key và TTL. Sau restart, startup check phải phục hồi. Test không khẳng định durable action còn nguyên vì map ở 035 không persistent; durability chỉ được chứng minh khi adapter Postgres và outbox transaction của 025–032 đã được ghép và kiểm tra.

### Một đoạn code để nhìn rõ cơ chế

Đoạn dưới được trích từ lời giải của session này. Các type, imports và tests đầy đủ nằm trong [BAI-HOC.md](BAI-HOC.md#solutions); đây không phải một chương trình độc lập.

```go
func WaitRedis(ctx context.Context, client *redis.Client, interval time.Duration) error {
	if interval <= 0 {
		return fmt.Errorf("invalid interval")
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		if err := client.Ping(ctx).Err(); err == nil {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}
```

Dependency có thể chưa sẵn sàng dù container đã được tạo. Vòng chờ cần chịu sự điều khiển của context, có khoảng nghỉ và trả lỗi khi hết thời gian; không chờ vô hạn trong startup.

## 5. Why & Trade-offs

Compose phù hợp học và integration trên một máy; không mô phỏng đầy đủ pod scheduling, secret distribution hay rolling update. Pin version giúp tái lập nhưng production cần pin digest và cập nhật theo quy trình của tổ chức. `latest` làm cùng một recipe có thể chạy khác nhau.

Tách profiles giúp học dependency mà chưa build application, đồng thời tránh trình bày toàn stack đã chạy khi mới validate YAML. Phải báo riêng static config validation, Go tests, container build, runtime routing và failure injection.

<a id="exercises"></a>

## 6. Phạm vi triển khai và tiêu chí nghiệm thu

### 1. Learning objectives

Bạn lắp được Compose từ artifact có source, tách dependency service khỏi application đã build và xác minh DNS/port trong container. Bạn giải thích được vì sao `depends_on` chưa đủ cho readiness và viết được startup retry có timeout.

### 2. Fundamental concepts

Đọc [bài học](BAI-HOC.md) trước khi viết code. Dùng một thư mục lab riêng với module `example.com/learn/maestro-business`; không sửa production repository và không import package private. Đáp án có toàn bộ source và test trong Markdown.

### 3. Mental model

Trước khi chạy, viết expected behavior theo đầu vào, kết quả và side effect. Phân biệt invariant được test trong process với integration cần môi trường triển khai.

### 4. Worked examples

1. Copy Compose dependency recipe từ lời giải, xác định host port và service DNS của từng thành phần.

2. Chạy test go-redis/miniredis: tenant cache isolation, dependency outage và restart. Không cần cài Docker cho test này.

3. Lập điều kiện mở profile transport/identity; kiểm tra mọi build context/COPY path có source từ milestone tương ứng. Ghi riêng những lệnh chưa chạy.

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

Lời giải tập trung vào invariant của bài: Lập điều kiện mở profile transport/identity; kiểm tra mọi build context/COPY path có source từ milestone tương ứng. Ghi riêng những lệnh chưa chạy.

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
	"fmt"
	"github.com/redis/go-redis/v9"
	"time"
)

// Retry thuộc startup/readiness; không che lỗi của từng business operation.
func WaitRedis(ctx context.Context, client *redis.Client, interval time.Duration) error {
	if interval <= 0 {
		return fmt.Errorf("invalid interval")
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		if err := client.Ping(ctx).Err(); err == nil {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}
func CacheKey(tenant, device string) string {
	return fmt.Sprintf("tenant:%d:%s:device:%s", len(tenant), tenant, device)
}
```

#### `solution_test.go`

```go
package course

import (
	"context"
	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"testing"
	"time"
)

func TestRedisDependencyFailure(t *testing.T) {
	server := miniredis.RunT(t)
	c := redis.NewClient(&redis.Options{Addr: server.Addr(), MaxRetries: -1, DialTimeout: 20 * time.Millisecond})
	defer c.Close()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := WaitRedis(ctx, c, time.Millisecond); err != nil {
		t.Fatal(err)
	}
	if CacheKey("a", "d") == CacheKey("b", "d") {
		t.Fatal("cache tenant collision")
	}
	if err := c.Set(ctx, CacheKey("a", "d"), "a-device", time.Minute).Err(); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Get(ctx, CacheKey("b", "d")).Result(); err != redis.Nil {
		t.Fatal("cross tenant cache", err)
	}
	server.Close()
	failed, stop := context.WithTimeout(context.Background(), 80*time.Millisecond)
	defer stop()
	if err := WaitRedis(failed, c, time.Millisecond); err == nil {
		t.Fatal("outage hidden")
	}
	server.Restart()
	if err := WaitRedis(ctx, c, time.Millisecond); err != nil {
		t.Fatal("recovery", err)
	}
}
```

Chạy `go test -race -count=1 ./...`. Test socket cần loopback networking; trên sandbox cấm listen, lỗi `operation not permitted` là giới hạn môi trường, không được sửa thành test không có network rồi báo protocol đã pass.

#### `compose.yaml`

Đặt tại workspace root, cạnh `transport/`, `identity/`, `business/`. Các profile có chủ ý độc lập: `infra` không tự có user realm; `transport` là demo tenant-a chưa authentication; `lifecycle` chỉ là probe server. Profile authenticated được cung cấp trong `compose.identity.yaml` bên dưới và cần đủ source cùng precondition của identity milestone. Không expose demo transport lên mạng công cộng.

```yaml
name: maestro-learning
services:
  redis:
    image: redis:7.0-alpine
    profiles: [infra]
    ports: ["127.0.0.1:16379:6379"]
    command: [redis-server, --appendonly, "yes"]
    volumes: [redis-data:/data]
    healthcheck:
      test: [CMD, redis-cli, ping]
      interval: 2s
      timeout: 1s
      retries: 20
  postgres:
    image: postgres:17-alpine
    profiles: [infra]
    ports: ["127.0.0.1:15432:5432"]
    environment:
      POSTGRES_USER: course
      POSTGRES_DB: course
      POSTGRES_PASSWORD_FILE: /run/secrets/pg-password
    secrets: [pg-password]
    volumes: [pg-data:/var/lib/postgresql/data]
    healthcheck:
      test: [CMD-SHELL, "pg_isready -U course -d course"]
      interval: 2s
      timeout: 1s
      retries: 30
  keycloak:
    image: quay.io/keycloak/keycloak:26.1.4
    profiles: [infra]
    command: [start-dev, --http-port=8080]
    environment:
      KC_BOOTSTRAP_ADMIN_USERNAME: course-admin
      KC_BOOTSTRAP_ADMIN_PASSWORD: "${COURSE_KC_ADMIN_PASSWORD:?set a local disposable admin password}"
    ports: ["127.0.0.1:18081:8080"]
    # Realm, audience và users được provision theo MILESTONE-IDENTITY-DATA.md.
    # Dev mode dùng embedded store; không giả định đây là Postgres-backed production KC.
  control-plane:
    profiles: [transport]
    network_mode: host
    build:
      context: ./transport
      dockerfile: Dockerfile.course
      args: {TARGET: control}
    stop_grace_period: 12s
  backend:
    profiles: [transport]
    network_mode: host
    build:
      context: ./transport
      dockerfile: Dockerfile.course
      args: {TARGET: backend}
    depends_on: [control-plane]
    # Registration chỉ retry khi process restart; control cần sẵn sàng trước backend.
    restart: on-failure
    stop_grace_period: 12s
  envoy:
    image: envoyproxy/envoy:v1.39.0
    profiles: [transport]
    network_mode: host
    command: [envoy, -c, /etc/envoy/envoy.yaml, --log-level, info]
    volumes: [./transport/configs/envoy.yaml:/etc/envoy/envoy.yaml:ro]
    depends_on: [control-plane, backend]
    stop_grace_period: 15s
  probe:
    profiles: [lifecycle]
    build: {context: ./business, dockerfile: Dockerfile.probe}
    ports: ["127.0.0.1:18082:8080"]
    stop_grace_period: 15s
secrets:
  pg-password:
    file: ./secrets/pg-password
volumes:
  pg-data: {}
  redis-data: {}
```

#### `transport/Dockerfile.course`

Source `transport/` phải được dựng nguyên từ [MILESTONE-TRANSPORT.md](../../MILESTONE-TRANSPORT.md), bao gồm generated `pb/*.go` và `api/course.pb` từ codegen đã pin. Không build trực tiếp thư mục chứa Markdown.

```dockerfile
FROM golang:1.26.5-alpine AS build
ARG TARGET
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN test "$TARGET" = control -o "$TARGET" = backend
RUN CGO_ENABLED=0 go build -mod=readonly -trimpath -ldflags="-buildid=" -o /out/app ./cmd/${TARGET}
FROM scratch
WORKDIR /app
COPY --from=build /out/app /app/app
COPY --from=build /src/api/course.pb /app/api/course.pb
USER 65532:65532
ENTRYPOINT ["/app/app"]
```

#### Chuẩn bị và chạy từng profile

```sh
mkdir -p secrets
# Chỉ tạo secret mới cho lab riêng, không ghi đè credential đang dùng.
(umask 077; test -e secrets/pg-password || openssl rand -hex 24 > secrets/pg-password)
export COURSE_KC_ADMIN_PASSWORD="$(openssl rand -hex 24)"
docker compose -f compose.yaml config --quiet
docker compose -f compose.yaml --profile infra up -d
docker compose -f compose.yaml exec redis redis-cli ping
docker compose -f compose.yaml exec postgres pg_isready -U course -d course
curl --fail http://127.0.0.1:18081/realms/master/.well-known/openid-configuration
# Realm ứng dụng chưa tồn tại cho tới khi provision theo identity milestone.
# Sau khi codegen/extract source transport hoàn chỉnh:
docker compose -f compose.yaml --profile transport build
# Linux host network: giữ nguyên địa chỉ loopback mặc định của lesson 024, không port-mapping.
docker compose -f compose.yaml --profile transport up -d control-plane
# Xác nhận control lắng nghe localhost18001 qua log trước khi chạy backend.
docker compose -f compose.yaml --profile transport up -d backend envoy
curl --fail http://127.0.0.1:19000/ready
curl --fail http://127.0.0.1:18080/v1/devices/d1
```

Image Keycloak 26.1.4 là lựa chọn cho recipe local này; các image Redis/Postgres/Envoy lấy tag đang dùng trong repository đã đọc. Không image nào đã pull hoặc chạy trong lần biên soạn. Tag existence, platform availability và issuer configuration còn phải xác minh khi thực hành. Giữ Keycloak URL issuer thống nhất giữa host, browser và verifier; không lấy việc discovery master hoạt động làm bằng chứng token của realm ứng dụng hợp lệ.

Profile transport dùng host networking trên Linux để dùng nguyên các địa chỉ mặc định `127.0.0.1` của listener, registry và snapshot ở lesson 024. Nếu muốn bridge network/Docker Desktop, trước hết sửa các biến địa chỉ được cung cấp trong source  024, với backend advertised host chính xác, cập nhật Envoy cluster endpoint và thêm test. Khi dùng bridge network, cần đặt `XDS_ADDR`, `REGISTRATION_ADDR`, `LISTENER_HOST`, `GRPC_ADDR`, `BACKEND_HOST`, `BACKEND_PORT` và `CONTROL_REGISTER_URL` cho nhất quán, đồng thời dùng `configs/envoy.container.yaml` của 024. Cả control và backend phải dùng cùng advertised host; chỉ đổi một phía sẽ làm registration bị từ chối.

Khi stop profile, dùng `docker compose --profile transport stop`; không chạy `down -v` nếu còn muốn giữ dữ liệu lab. `depends_on` chỉ là ordering và backend có thể cần restart vì registration endpoint chưa sẵn sàng; log phải chứng minh registration201 và Envoy ACK trước khi đánh routing pass. Config này không cài Authorino operator; policy/bridge ở identity milestone là prerequisite riêng cho authenticated system.

#### `Dockerfile.identity`

Đây là build context workspace root, vì identity module có các dependency local qua bốn thư mục ngang hàng: `foundation/`, `transport/`, `transport-foundation/` và `identity/`. Cả bốn phải có đầy đủ source kể cả khi chạy mode `sql`, vì Go vẫn phải resolve và compile những package đã import. Chỉ dùng sau khi đã chép source 032, bridge trong milestone transport và generated source 024. Image không chứa certificate private key; mount file runtime. HTTPS OIDC cần CA roots nên runtime có copy CA bundle.

```dockerfile
FROM golang:1.26.5-alpine AS build
WORKDIR /src
COPY foundation/ ./foundation/
COPY transport/ ./transport/
COPY transport-foundation/ ./transport-foundation/
COPY identity/ ./identity/
WORKDIR /src/identity
RUN go mod download
RUN CGO_ENABLED=0 go build -mod=readonly -trimpath -o /out/gateway ./cmd/gateway
FROM scratch
WORKDIR /app/identity
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build /out/gateway /app/identity/gateway
COPY --from=build /src/transport/api/course.pb /app/transport/api/course.pb
USER 65532:65532
ENTRYPOINT ["/app/identity/gateway"]
```

#### `compose.identity.yaml`

```yaml
services:
  identity-gateway:
    profiles: [identity]
    network_mode: host
    build: {context: ., dockerfile: Dockerfile.identity}
    environment:
      COURSE_SESSION_KEY: "${COURSE_SESSION_KEY:?raw exactly 32 bytes}"
      COURSE_BOUNDARY_TOKEN: "${COURSE_BOUNDARY_TOKEN:?raw at least 32 bytes}"
      COURSE_DATABASE_DSN: "${COURSE_DATABASE_DSN:?local Postgres DSN required}"
      COURSE_OIDC_ISSUER: "${COURSE_OIDC_ISSUER:-}"
      COURSE_CALLBACK_URL: https://localhost:18444/auth/callback
      COURSE_ORIGIN: https://localhost:18445
      REDIS_ADDR: 127.0.0.1:16379
      COURSE_BACKEND_MODE: "${COURSE_BACKEND_MODE:-sql}"
      AO_URL: "${AO_URL:-http://127.0.0.1:18083}"
      CC_URL: "${CC_URL:-http://127.0.0.1:18084}"
    volumes: [./identity/configs:/app/identity/configs:ro]
    stop_grace_period: 15s
  envoy-secure:
    profiles: [identity]
    image: envoyproxy/envoy:v1.39.0
    network_mode: host
    command: [envoy, -c, /etc/envoy/envoy.yaml, --log-level, info]
    volumes:
      - ./transport/configs/envoy.yaml:/etc/envoy/envoy.yaml:ro
      - ./identity/configs:/app/identity/configs:ro
    # TLS filenames in snapshot must resolve in Envoy too; source  032 uses configs/dev.*
    working_dir: /app/identity
    depends_on: [identity-gateway]
    stop_grace_period: 15s
```

Profile identity là chương trình cumulative 032, thay thế control/backend của 024. Không bật `transport` và `identity` cùng lúc vì chúng dùng chung xDS 18000 và backend 19090. Identity mode có authz 19091, user HTTPS 18444 và Envoy TLS 18445. `COURSE_SESSION_KEY` là raw đúng 32 byte; `COURSE_BOUNDARY_TOKEN` raw ít nhất 32 byte. Không có OIDC issuer thì login503 theo thiết kế, không có fake login ngầm.

```sh
mkdir -p identity/configs
# Chỉ dùng certificate tự ký cho localhost; verifier OIDC thực vẫn cần CA tin cậy.
openssl req -x509 -newkey rsa:2048 -nodes -days 2 \
  -keyout identity/configs/dev.key -out identity/configs/dev.crt \
  -subj /CN=localhost -addext 'subjectAltName=DNS:localhost,IP:127.0.0.1'
# File private key chỉ được cấp quyền cho runtime UID 65532 trong lab riêng.
# Lệnh chown cần quyền quản trị máy thực hành; không thực hiện trong lần soạn bài.
chmod 600 identity/configs/dev.key
sudo chown 65532:65532 identity/configs/dev.key
export COURSE_SESSION_KEY="$(openssl rand -hex 16)"
export COURSE_BOUNDARY_TOKEN="$(openssl rand -hex 24)"
# Nhập DSN với password local khớp file secrets/pg-password, không ghi nó vào source.
# COURSE_DATABASE_DSN='postgres://course:<password>@127.0.0.1:15432/course?sslmode=disable'
docker compose --profile transport stop
# Cần grantread cho UID 65532 trong image, provision realm HTTPS nếu muốn live login.
docker compose -f compose.yaml -f compose.identity.yaml --profile identity config --quiet
docker compose -f compose.yaml -f compose.identity.yaml --profile identity build
# Chỉ chạy sau infra healthy + migrations/config/certificate đúng theo 032.
docker compose -f compose.yaml -f compose.identity.yaml --profile identity up -d
```

Mode mặc định `sql` lấy dữ liệu qua adapter SQL của032. Để chạy provider bridge của foundation, phải có đủ bốn thư mục source kể trên và chọn `COURSE_BACKEND_MODE=foundation`. Mode này vẫn dùng SQL catalog để kiểm tra quyền sở hữu device; provider fake không được bỏ qua authorization hoặc thay catalog tenant. Dùng device `1` đã được seed đúng tenant theo032.

Trong terminal riêng tại workspace root, khởi động fixture có source từ `foundation/cmd/fixtures` trên cổng18083/18084 để tránh Keycloak18081 và probe18082:

```sh
cd foundation
AO_LISTEN=127.0.0.1:18083 CC_LISTEN=127.0.0.1:18084 go run ./cmd/fixtures
```

Trong terminal deployment tại workspace root, chọn mode và endpoint tương ứng:

```sh
export COURSE_BACKEND_MODE=foundation
export AO_URL=http://127.0.0.1:18083
export CC_URL=http://127.0.0.1:18084
docker compose -f compose.yaml -f compose.identity.yaml --profile identity config --quiet
docker compose -f compose.yaml -f compose.identity.yaml --profile identity up -d --force-recreate identity-gateway
```

Các URL này được truyền vào container qua overlay. Linux host networking cho phép process trong container gọi fixture loopback trên host. Với bridge network phải thay bằng địa chỉ host hoặc service DNS thực sự reachable; không dùng loopback của container để chỉ host. Fixture không có credential production và không được expose ra ngoài. Các lệnh startup này vẫn là recipe chưa chạy trong lần biên soạn.

Keycloak profile infra ở trên dùng HTTP dev trên18081; live OIDC của 032 yêu cầu HTTPS issuer. Vì vậy default `infra + identity` chỉ khởi động hạ tầng và secure boundary, không tự có browser login thành công. Dùng realm HTTPS tin cậy theo identity milestone, giữ issuer chính xác và cấu hình client/callback; không tắt TLS verification để ghép cho có. Profile này chưa được build hoặc chạy. Nêu rõ phần thiếu trước khi dùng acceptance matrix.

### 5. Why & Trade-offs

Compose phù hợp học và integration trên một máy; không mô phỏng đầy đủ pod scheduling, secret distribution hay rolling update. Pin version giúp tái lập nhưng production cần pin digest và cập nhật theo quy trình của tổ chức. `latest` làm cùng một recipe có thể chạy khác nhau.

Tách profiles giúp học dependency mà chưa build application, đồng thời tránh trình bày toàn stack đã chạy khi mới validate YAML. Phải báo riêng static config validation, Go tests, container build, runtime routing và failure injection.

Bằng chứng chạy thật được tổng hợp ở `MILESTONE-SYSTEM.md`; container build và Kubernetes rollout chưa được thực hiện trong lần biên soạn này.

<!-- END SOLUTIONS -->

</details>
