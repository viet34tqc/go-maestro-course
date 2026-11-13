# Milestone — Lắp các tầng thành một hệ thống có bằng chứng

## 1. Learning objectives

Mục tiêu là tự lắp lại hình dáng vận hành của Maestro: Envoy data plane, Go xDS control plane, gRPC core module, trusted identity boundary, tenant router, provider adapter, database/cache, asynchronous workflow và streaming. Đây là lộ trình học dựng lại hệ thống; representative endpoint chưa bao phủ mọi operation hiện có. Dùng inventory trong `PHAM-VI-VA-PARITY.md` của khóa học để theo dõi từng endpoint riêng.

Kết quả cần có hai báo cáo: báo cáo component tests chạy được ngay từ Markdown và báo cáo system acceptance qua deployment thật khi người học đã dựng môi trường. Các bước chưa chạy phải giữ trạng thái `not run`, kể cả khi template YAML trông hợp lý.

## 2. Fundamental concepts

### Artifact và vai trò

| Workspace/artifact | Nguồn source | Vai trò và port |
|---|---|---|
| `transport/` | [MILESTONE-TRANSPORT.md](MILESTONE-TRANSPORT.md), source  024 | `cmd/control`: ADS 18000, registration HTTP 18001; `cmd/backend`: gRPC 19090; descriptor `api/course.pb` và `pb/*.go` |
| Envoy demo | `transport/configs/envoy.yaml` từ 024 | HTTP 18080, admin 19000; GetDevice qua JSON transcoding và xDS; fixture tenant-a chưa là auth |
| `foundation/` và `transport-foundation/` | Snapshot foundation trước017 và bridge trong [MILESTONE-TRANSPORT.md](MILESTONE-TRANSPORT.md) | Source HTTP provider adapters và bridge domain → generated gRPC; phải tồn tại để resolve local replace của identity kể cả mode SQL |
| `identity/` | [MILESTONE-IDENTITY-DATA.md](sessions/032/MILESTONE-IDENTITY-DATA.md), cumulative 032 | Một `cmd/gateway`: thay control/backend của 024, authz 19091, user HTTPS 18444; EnvoysecureTLS 18445 |
| `business/` | Các lời giải033–040 | Module `example.com/learn/maestro-business`, `labs/033`…`labs/040`; domain/adapters/workflow/acceptance tests |
| Redis | Compose infra | host 16379 → container 6379; session/cache/leases theo identity adapter; không tự biến action map thành durable storage |
| Postgres | Compose infra | host 15432 → container 5432; migration và durable state phải theo identity/data stage |
| Keycloak | Compose infra | host 18081 → HTTP dev 8080; cần realm/client và HTTPS issuer riêng cho live OIDC của 032 |
| Probe server | Source039 | host 18082 → HTTP 8080; chỉ minh họa probes/drain, không phải core module |

Đường đi request trong deployment authenticated là client → Envoy TLS → fail-closed ext_authz → trusted principal/tenant metadata → gRPC core → domain → tenant-selected provider. Control plane phân phối config, không nhận business traffic. Cookie/session/OIDC ở identity stage không được bỏ qua bằng header `X-Tenant-ID` do client tự đặt.

`broadcast` trong repository hiện fanout HTTP theo cấu hình, còn `websocket` có transparent proxy/SockJS. Hub Gorilla ở036 là lab để học lifecycle và tenant ownership, chưa phải replacement drop-in cho tất cả streaming route production.

## 3. Mental model

### Điều kiện ghép các giai đoạn

1. Hoàn thành source generation024: generated protobuf, gRPC client/server và descriptor phải cùng revision. Chạy transport tests; control nhận registration; snapshot được validate trước publish. Chưa có Envoy thì chỉ báo xDS protocol tests, không báo route live.
2. Hoàn thành identity/data032: session key, boundary token, migration, Redis và database DSN phải có. `cmd/gateway` cumulative 032 thay hai process control/backend024. Khi có OIDC issuer HTTPS tin cậy, provision realm/client/callback trước browser login.
3. Chép business033–040 vào các package riêng. Module tests không private import và không cần container. Khi đưa business logic vào core, generated RPC phải gọi domain boundary với verified principal; không dùng token tĩnh của acceptance harness ở production.
4. Chạy profile theo thứ tự và ghi version/hash artifact. Chỉ sau đó mới chạy system matrix. Giữ inventory endpoint: `not started`, `contract mapped`, `implemented`, `component tested`, `system tested`, `parity verified` là các mốc khác nhau.

### Quyền sở hữu dữ liệu

Postgres là source of truth khi dùng durable action/outbox adapter. Redis chứa session/cache/lease theo hợp đồng đã chọn. Provider hoặc thiết bị có side effect riêng: outbox transaction không rollback được reboot đã gửi. WebSocket event là tín hiệu để UI cập nhật; polling action là đường khôi phục sau mất frame. Khi recovery, đối chiếu action ID/version với provider receipt thay vì phát lại mọi lệnh vô điều kiện.

## 4. Worked examples

### Trích source business vào workspace riêng

Lưu script dưới đây trong thư mục lab riêng rồi chạy `python3 extract-business.py <course-root> <workspace-root>`. `course-root` là thư mục khóa học chứa `sessions/033`; đầu ra chỉ do người học tạo khi thực hành. Khóa học được phát hành chỉ bằng Markdown. Source transport và identity lấy đúng milestone tương ứng, không lấy từ repo production.

### `extract-business.py`

```python
from pathlib import Path
import re
import sys
course = Path(sys.argv[1]).resolve()
workspace = Path(sys.argv[2]).resolve()
workspace.mkdir(parents=True, exist_ok=True)

def named_blocks(path):
    text = path.read_text().split("<!-- BEGIN SOLUTIONS -->", 1)[1]
    text = text.split("<!-- END SOLUTIONS -->", 1)[0]
    pattern = r"^#{3,6} `([^`]+)`\n(.*?)(?=^#{2,6} |\Z)"
    blocks = {}
    for name, section in re.findall(pattern, text, flags=re.M | re.S):
        match = re.search(r"^```[^\n]*\n(.*?)^```", section, flags=re.M | re.S)
        if match:
            blocks[name] = match.group(1)
    return blocks

for n in range(33, 41):
    blocks = named_blocks(course / "sessions" / f"{n:03d}" / "BAI-HOC.md")
    target = workspace / "business" / "labs" / f"{n:03d}"
    target.mkdir(parents=True, exist_ok=True)
    for name in ("solution.go", "solution_test.go"):
        (target / name).write_text(blocks[name])
    if n == 33:
        (workspace / "business" / "go.mod").write_text(blocks["go.mod"])
for n, names in {
    38: ["compose.yaml", "transport/Dockerfile.course", "Dockerfile.identity", "compose.identity.yaml"],
    39: ["business/cmd/probe/main.go", "business/Dockerfile.probe", "deploy/probe.yaml", ".gitlab-ci.yml"],
}.items():
    blocks = named_blocks(course / "sessions" / f"{n:03d}" / "BAI-HOC.md")
    for name in names:
        target = workspace / name
        target.parent.mkdir(parents=True, exist_ok=True)
        target.write_text(blocks[name])
print("Extracted business labs and deployment recipes; transport/identity source still comes from their milestones.")
```

Sau khi trích, `business/` có go.mod, labs và probe source. Ở môi trường có mạng, chạy `cd business && go mod tidy` để tạo go.sum rồi `go test -race -count=1 ./...`. Ở máy soạn bài, toàn graph đã được cache và go.sum được lấy từ module integration tham chiếu; không có dependency được download. Không cần Docker để chạy business tests. Source probe dùng stdlib; các package036/037/038 dùng library thật.

### Chạy kiểm tra trong process

```sh
cd business
go test -race -count=1 ./labs/033 ./labs/034 ./labs/035
go test -race -count=1 ./labs/036 ./labs/037 ./labs/038 ./labs/039 ./labs/040
# Toàn bộ package gồm executable probe cũng phải compile:
go test -race -count=1 ./...
```

Các kiểm tra này gồm authorization trước provider, tenant defense, HTTP provider fanout thật và cancellation, concurrent idempotency/versioned action, Gorilla handshake/frame và slow consumer, OTel parent/child cùng metric scrape, Redis outage/restart, in-flight HTTP drain và một HTTP acceptance scenario ghép module + provider fake + workflow. Đây là mức component/integration cục bộ. Các token `a-reader`, `a-writer`, `b-writer` chỉ tồn tại trong wrapper test040.

### Lắp profile deployment

Toàn bộ Compose, Dockerfile, probes và CI nằm ở [lời giải038](sessions/038/BAI-HOC.md#solutions) và [lời giải039](sessions/039/BAI-HOC.md#solutions); extractor trên tạo đúng vị trí tham chiếu. Không có image custom thiếu source. `transport/Dockerfile.course` dùng `cmd/control` hoặc `cmd/backend` từ 024. `Dockerfile.identity` copy đủ bốn sibling root `foundation/`, `transport/`, `transport-foundation/`, `identity/`, build `identity/cmd/gateway` trong `/src/identity` và copy descriptor `transport/api/course.pb`. Mode mặc định `sql` không loại bỏ yêu cầu source của bridge khi compile. `business/Dockerfile.probe` có source main trong039.

Identity có `COURSE_BACKEND_MODE=sql` mặc định; mode `foundation` nối adapter AO/CC thật của foundation qua bridge nhưng vẫn kiểm tra ownership bằng SQL catalog. Recipe038 chạy fixture từ `foundation/cmd/fixtures` bằng `AO_LISTEN=127.0.0.1:18083`, `CC_LISTEN=127.0.0.1:18084`, rồi truyền `AO_URL`/`CC_URL` tương ứng vào overlay. Các cổng này tránh Keycloak18081 và probe18082; fixture cần device `1` được seed đúng tenant trong catalog. Đây là lựa chọn backend dưới cùng identity boundary, không phải một chế độ bỏ authentication.

Chọn một trong hai app profile sau khi infra healthy: `transport` cho routing demo HTTP 18080, hoặc `identity` cho secure stackTLS 18445. Không chạy đồng thời vì chúng dùng chung 18000/19090. Các recipe dùng Linux host network để giữ loopback của canonical milestone; chưa kiểm tra Docker Desktop. Profile lifecycle độc lập chỉ dạy shutdown.

Infra Keycloak HTTP dev không đáp ứng HTTPS issuer của 032. Vì vậy `infra + identity` chưa tự cung cấp login live. Phải có issuer HTTPS, realm/client/callback đúng và CA trust trước positive OIDC test. Không cấu hình issuer thì `/auth/login` trả503; đó là expected unavailable, không phải successful authentication. Cần certificate có localhost SAN, key đọc được bởi runtime UID 65532 và Envoy cùng thấy đường dẫn cert.

### Acceptance matrix qua deployment thật

Mỗi dòng cần command/request, expected, observed, artifact revision và evidence file. Bảng dưới đưa expected, còn observed của deployment trong lần biên soạn là `not run` cho tất cả dòng.

| Nhóm | Kịch bản cụ thể | Kết quả phải kiểm tra |
|---|---|---|
| Route | Demo GET18080 `/v1/devices/d1` sau registration | HTTP200, device_id=d1, tenant fixture; descriptor/version đúng, Envoy ACK; chưa là auth test |
| Auth positive | Browser session/OIDC hợp lệ qua TLS 18445 | Tenant lấy từ verified principal, RPC đúng, provider đúng; token không nằm trong response/log |
| Auth negative | Không có credential, token hết hạn, sai issuer/audience, API key sai | 401/403 theo identity contract, ext_authz fail closed, không gọi business provider |
| Tenant spoof | Token tenant a cộng header tenant b và URL tenant-b | Boundary loại spoof; cross-tenant request bị chặn trước provider; không nhận dữ liệu tenant-b |
| Role | Read-only principal gửi action | 403/PermissionDenied, không ghi action/outbox và không gọi provider write |
| Session | Loginstate replay, logout Origin sai, callback sai, session hết hạn | Bị từ chối, state single-use, cookie flags và session invalidation đúng theo 032 |
| GET parity | Field absent/zero, pagination, sort, empty và malformed upstream | Status, headers, JSON presence và ordering đúng operation fixture; không normalize bỏ khác biệt có ý nghĩa |
| Partial | Một provider503/timeout, tất cả provider lỗi | Partial/fail policy đúng contract operation; bounded concurrency/deadline; không lộ upstream body |
| Async | Cùng key/payload retry sau response mất | Cùng action ID, một durable command/outbox intent; key/payload khác409 |
| Poll | Tenant b poll action của tenant a, stale version update, terminal rewrite | Deny/absent theo contract; compare-and-swap reject; không đảo terminal state |
| Outbox crash | Dừng đột ngột worker sau publish trước Ack | Event có thể gửi lại; provider/consumer dedupe theo stable action ID; accepted action không mất |
| Streaming | Thiếu auth hoặc sai origin, tenant khác, slow reader | Upgrade bị chặn, isolation đúng, queue bounded; close 1013/resume policy rõ; SockJS parity test riêng |
| Trace/metric | Một request đi auth → core → provider | Parent trace xuyên boundary, metric outcome tăng, label có giới hạn; không credential/PII trong span/log |
| Redis failure | Dừng Redis khi còn session/cache activity rồi restart | Failclosed auth nếu không verify được session; readiness/degraded theo 032; không lộ cache tenant khác; phục hồi có thời hạn |
| DB failure | Dừng Postgres giữa submit action, rồi restart | Không trả accepted nếu durable commit chưa thành công; rollback không để lại orphan outbox; migrate/reconnect không mất action đã commit |
| Control failure | Dừng xDS control sau Envoy đãACK | Last-good snapshot còn route theo policy, config mới không publish; restart/re-register có version hợp lệ |
| Bad config | Descriptor/path/resource không hợp lệ | Reject trước publish hoặc Envoy NACK; last-good state không bị thay bởi candidate lỗi |
| Drain | Request đang chạy + SIGTERMcore, connection và WebSocket đang mở | Readiness false, request cũ hoàn tất trong budget, request mới được reroute/refuse, WebSocket được đóng rõ ràng; pod thoát đúng grace period |
| Recovery | Restartapplication/Redis/Postgres sau accepted action | Poll vẫn tìm action nếudurable adapter; cache có thể cold; worker reconcile không phát lại lệnh thiếu kiểm tra |
| Load | Tải bounded theo workload đã ghi, tăng dần concurrency | Báo p50/p95/p99, error rate, số goroutine đang hoạt động và memory, provider QPS; không coi 30 concurrent retries là capacity test |

Với parity toàn API, nối từng dòng operation inventory vào một hoặc nhiều case trên. Operation exportCSV phải so content type, disposition, quoting, encoding và row order; endpoint HttpBody/binary phải so bytes hoặc cấu trúc thích hợp. GET mẫu không đại diện các trường hợp này. Không dùng adminEnvoy `/ready` làm bằng chứng businessprovider sẵn sàng.

### Bằng chứng xác minh của lần biên soạn

Đã chạy Go 1.26.5 với dependency graph pinned, `GOPROXY=off`, cache riêng `/tmp/business-go-cache` và source trích trong `/tmp/business-verify`. Lệnh `go test -mod=readonly -race ./...` chạy thành công cho cả tám package033–040 sau khi cho phép loopback socket; HTTP, WebSocket và miniredis thật đều chạy. Source probe 039 được compile bằng lần kiểm tra cuối được ghi trong báo cáo. Sandbox mặc định cấm listen socket; lần chạy đó thất bại với `operation not permitted`, không phải code logic fail. Test rerun có loopback permission đã pass.

Chưa chạy: Docker image pull/build, Compose runtime, liveKeycloak login, Postgres thật/migrations, Envoy runtimeACK/NACK, Kubernetes apply/rollout, load benchmark, full production endpoint parity. Đã parse YAML bằng PyYAML, chạy `docker compose config --quiet` cho cấu hình ghép infra/identity với giá trị validation giả, và render Deployment/Service bằng `kubectl kustomize`; cả ba bước đều thành công. Đây là static validation, không thay bằng chứng runtime. File báo cáo test do công cụ soạn bài ghi ở `/tmp/business-results.json`; khi xuất khóa học chỉ giữ bản tóm tắt Markdown này, không phát hành code/artifact test.

## 5. Why & Trade-offs

Ghép toàn bộ stack cùng lúc dễ làm một lỗi trust boundary bị nhầm thành lỗi provider. Các giai đoạn ở đây giữ đường đi đủ thật để học và có bằng chứng riêng: protobuf/gRPC/xDS ở transport, OIDC/session/database ở identity, domain/fanout/workflow/streaming ở business. Đến cuối, người học biết chỗ nối nào còn thiếu thay vì coi một HTTP snapshot là toàn Maestro.

Một rebuild có thể đạt kiến trúc tương tự trước khi đạt endpoint parity. Chỉ milestone nào đã có bằng chứng mới được đánh hoàn tất; với phần còn lại, giữ test case, precondition và expected để người tiếp theo thực hiện. Không công bố toàn bộ operation hiện tại đã được implement chỉ từ các lab đại diện.
