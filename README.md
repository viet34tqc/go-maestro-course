# Go và Maestro — bộ bài học thực hành

Giải thích bằng tiếng Việt; technical terms giữ tiếng Anh. Mục tiêu: đọc hiểu code, tự implement, giải thích failure modes và chọn tradeoffs cho project khác.

**82 bài:** 26 Go foundations/idioms, 25 project engineering, 19 architecture/shared-data và 12 concrete Maestro stack. Giữ nguyên 48 bài ban đầu; bổ sung 34 bài cùng examples, exercises và answers. Xem [bảng đối chiếu đủ 50 mục bạn gửi](OUTLINE-CROSSWALK.md), [lộ trình mới](LEARNING-PATH.md) và [update notes](UPDATE-NOTES.md).

## Bắt đầu

1. Đọc [cách thực hành](LABS.md). `labs/` chứa code mẫu và reference solutions; `exercises/` chứa starter để bạn tự làm; `answers/` giải thích đáp án.
2. Người mới Go bắt đầu A17–A23, rồi A01–A04; xem prerequisites và lộ trình thay vì học máy móc theo số ID.
3. Mở lesson, dự đoán behavior trước khi chạy sample. Các bài mới có thêm predict-output và debug exercises.
4. Implement starter và chạy tests với tag `exercise`. Default green chỉ chứng minh references chạy được.
5. Khi nắm từng cơ chế, làm [capstone runnable](capstone/README.md): một HTTP application ghép hai providers, cache, coalescing và lifecycle.

```bash
cd ~/Desktop/go-maestro-course
make check
```

## Ba mức thực hành

- **Offline lessons:** bốn Go modules không có external dependencies. Một số HTTP tests mở loopback socket; môi trường cần cho phép local listening.
- **Library/infrastructure integration:** [database](integrations/database/README.md) và [Maestro stack](integrations/maestro-stack/README.md), modules riêng có dependencies. Mỗi integration ghi prerequisites; skip không được tính là pass integration thật.
- **Application tổng hợp:** [capstone](capstone/README.md) có source runnable và tests đi xuyên HTTP boundary; [đề bài và design guide](CAPSTONE.md) cùng các bài extension.

Mô hình offline dạy một invariant cụ thể; gRPC/Redis/database/identity simulation không tự chứng minh protocol, persistence hay deployment thật. [Verification](VERIFICATION.md) ghi rõ checks đã chạy và giới hạn.

Toàn bộ học liệu nằm ngoài repositories. Source Maestro chỉ được đọc qua local links; không chỉnh sửa production khi học. Root course không có go.mod; chạy Go commands trong từng module hoặc dùng Make targets.

## Index

### [Go foundations và idioms](01-go-idioms/README.md)

| Bài | Nội dung | Đáp án |
|---|---|---|
| [A01](01-go-idioms/lessons/a01.md) | Structs và composite literals | [Mở sau khi làm bài](01-go-idioms/answers/a01.md) |
| [A02](01-go-idioms/lessons/a02.md) | Pointers, receivers và ownership | [Mở sau khi làm bài](01-go-idioms/answers/a02.md) |
| [A03](01-go-idioms/lessons/a03.md) | Interfaces, method sets và assertions | [Mở sau khi làm bài](01-go-idioms/answers/a03.md) |
| [A04](01-go-idioms/lessons/a04.md) | Constructors, encapsulation, DI và identity | [Mở sau khi làm bài](01-go-idioms/answers/a04.md) |
| [A05](01-go-idioms/lessons/a05.md) | Options struct | [Mở sau khi làm bài](01-go-idioms/answers/a05.md) |
| [A06](01-go-idioms/lessons/a06.md) | Functional options và closures | [Mở sau khi làm bài](01-go-idioms/answers/a06.md) |
| [A07](01-go-idioms/lessons/a07.md) | Useful zero value | [Mở sau khi làm bài](01-go-idioms/answers/a07.md) |
| [A08](01-go-idioms/lessons/a08.md) | Constructor validation | [Mở sau khi làm bài](01-go-idioms/answers/a08.md) |
| [A09](01-go-idioms/lessons/a09.md) | Defined types và aliases | [Mở sau khi làm bài](01-go-idioms/answers/a09.md) |
| [A10](01-go-idioms/lessons/a10.md) | Struct embedding | [Mở sau khi làm bài](01-go-idioms/answers/a10.md) |
| [A11](01-go-idioms/lessons/a11.md) | Delegation | [Mở sau khi làm bài](01-go-idioms/answers/a11.md) |
| [A12](01-go-idioms/lessons/a12.md) | Comma-ok idiom | [Mở sau khi làm bài](01-go-idioms/answers/a12.md) |
| [A13](01-go-idioms/lessons/a13.md) | Error wrapping, Is và As | [Mở sau khi làm bài](01-go-idioms/answers/a13.md) |
| [A14](01-go-idioms/lessons/a14.md) | Deferred cleanup | [Mở sau khi làm bài](01-go-idioms/answers/a14.md) |
| [A15](01-go-idioms/lessons/a15.md) | Custom serialization | [Mở sau khi làm bài](01-go-idioms/answers/a15.md) |
| [A16](01-go-idioms/lessons/a16.md) | Generics và type constraints | [Mở sau khi làm bài](01-go-idioms/answers/a16.md) |
| [A17](01-go-idioms/lessons/a17.md) | Syntax, scope và control flow | [Mở sau khi làm bài](01-go-idioms/answers/a17.md) |
| [A18](01-go-idioms/lessons/a18.md) | Primitive types, conversions và assertions | [Mở sau khi làm bài](01-go-idioms/answers/a18.md) |
| [A19](01-go-idioms/lessons/a19.md) | Functions, closures, variadic và method values | [Mở sau khi làm bài](01-go-idioms/answers/a19.md) |
| [A20](01-go-idioms/lessons/a20.md) | Zero value, nil và data presence | [Mở sau khi làm bài](01-go-idioms/answers/a20.md) |
| [A21](01-go-idioms/lessons/a21.md) | Arrays, slices và backing arrays | [Mở sau khi làm bài](01-go-idioms/answers/a21.md) |
| [A22](01-go-idioms/lessons/a22.md) | Maps, lookup và shared state | [Mở sau khi làm bài](01-go-idioms/answers/a22.md) |
| [A23](01-go-idioms/lessons/a23.md) | Strings, bytes, runes và Unicode | [Mở sau khi làm bài](01-go-idioms/answers/a23.md) |
| [A24](01-go-idioms/lessons/a24.md) | io.Reader, io.Writer và streaming | [Mở sau khi làm bài](01-go-idioms/answers/a24.md) |
| [A25](01-go-idioms/lessons/a25.md) | Panic, recover và error boundaries | [Mở sau khi làm bài](01-go-idioms/answers/a25.md) |
| [A26](01-go-idioms/lessons/a26.md) | Time, timezone, DST và calendar arithmetic | [Mở sau khi làm bài](01-go-idioms/answers/a26.md) |

### [Go project engineering](02-go-project/README.md)

| Bài | Nội dung | Đáp án |
|---|---|---|
| [B01](02-go-project/lessons/b01.md) | Package boundaries và import direction | [Mở sau khi làm bài](02-go-project/answers/b01.md) |
| [B02](02-go-project/lessons/b02.md) | Dependency injection và composition root | [Mở sau khi làm bài](02-go-project/answers/b02.md) |
| [B03](02-go-project/lessons/b03.md) | Typed configuration và startup validation | [Mở sau khi làm bài](02-go-project/answers/b03.md) |
| [B04](02-go-project/lessons/b04.md) | Error contracts và HTTP mapping | [Mở sau khi làm bài](02-go-project/answers/b04.md) |
| [B05](02-go-project/lessons/b05.md) | Resource ownership và graceful shutdown | [Mở sau khi làm bài](02-go-project/answers/b05.md) |
| [B06](02-go-project/lessons/b06.md) | Concurrency và cancellation | [Mở sau khi làm bài](02-go-project/answers/b06.md) |
| [B07](02-go-project/lessons/b07.md) | Deterministic testing | [Mở sau khi làm bài](02-go-project/answers/b07.md) |
| [B08](02-go-project/lessons/b08.md) | Automated quality gates | [Mở sau khi làm bài](02-go-project/answers/b08.md) |
| [B09](02-go-project/lessons/b09.md) | Dependencies và repeatable builds | [Mở sau khi làm bài](02-go-project/answers/b09.md) |
| [B10](02-go-project/lessons/b10.md) | Database pools, migrations và transactions | [Mở sau khi làm bài](02-go-project/answers/b10.md) |
| [B11](02-go-project/lessons/b11.md) | Health và observability | [Mở sau khi làm bài](02-go-project/answers/b11.md) |
| [B12](02-go-project/lessons/b12.md) | Benchmarking, profiling và fuzzing | [Mở sau khi làm bài](02-go-project/answers/b12.md) |
| [B13](02-go-project/lessons/b13.md) | Developer experience và documentation | [Mở sau khi làm bài](02-go-project/answers/b13.md) |
| [B14](02-go-project/lessons/b14.md) | Context fundamentals và propagation | [Mở sau khi làm bài](02-go-project/answers/b14.md) |
| [B15](02-go-project/lessons/b15.md) | Goroutines, channels và select | [Mở sau khi làm bài](02-go-project/answers/b15.md) |
| [B16](02-go-project/lessons/b16.md) | Synchronization primitives và memory model | [Mở sau khi làm bài](02-go-project/answers/b16.md) |
| [B17](02-go-project/lessons/b17.md) | HTTP server, middleware và streaming | [Mở sau khi làm bài](02-go-project/answers/b17.md) |
| [B18](02-go-project/lessons/b18.md) | Upstream HTTP client engineering | [Mở sau khi làm bài](02-go-project/answers/b18.md) |
| [B19](02-go-project/lessons/b19.md) | Modules, workspaces và code generation | [Mở sau khi làm bài](02-go-project/answers/b19.md) |
| [B20](02-go-project/lessons/b20.md) | PostgreSQL, SQL và database/sql | [Mở sau khi làm bài](02-go-project/answers/b20.md) |
| [B21](02-go-project/lessons/b21.md) | GORM repositories và Goose migrations | [Mở sau khi làm bài](02-go-project/answers/b21.md) |
| [B22](02-go-project/lessons/b22.md) | Embedded resources, locales và fallback | [Mở sau khi làm bài](02-go-project/answers/b22.md) |
| [B23](02-go-project/lessons/b23.md) | Debugging, slog và diagnostic workflow | [Mở sau khi làm bài](02-go-project/answers/b23.md) |
| [B24](02-go-project/lessons/b24.md) | Configuration defaults, validation và reload | [Mở sau khi làm bài](02-go-project/answers/b24.md) |
| [B25](02-go-project/lessons/b25.md) | Write idempotency, concurrency và outbox | [Mở sau khi làm bài](02-go-project/answers/b25.md) |

### [Maestro architecture và shared data](03-architecture/README.md)

| Bài | Nội dung | Đáp án |
|---|---|---|
| [C01](03-architecture/lessons/c01.md) | Control plane và data plane | [Mở sau khi làm bài](03-architecture/answers/c01.md) |
| [C02](03-architecture/lessons/c02.md) | Self-registration, descriptors và contracts | [Mở sau khi làm bài](03-architecture/answers/c02.md) |
| [C03](03-architecture/lessons/c03.md) | Ports, adapters và anti-corruption layer | [Mở sau khi làm bài](03-architecture/answers/c03.md) |
| [C04](03-architecture/lessons/c04.md) | Tenant và capability routing | [Mở sau khi làm bài](03-architecture/answers/c04.md) |
| [C05](03-architecture/lessons/c05.md) | Trust boundary, AuthN và AuthZ | [Mở sau khi làm bài](03-architecture/answers/c05.md) |
| [C06](03-architecture/lessons/c06.md) | Server-side sessions và refresh coordination | [Mở sau khi làm bài](03-architecture/answers/c06.md) |
| [C07](03-architecture/lessons/c07.md) | Bounded fan-out và partial success | [Mở sau khi làm bài](03-architecture/answers/c07.md) |
| [C08](03-architecture/lessons/c08.md) | Resilience và failure budgets | [Mở sau khi làm bài](03-architecture/answers/c08.md) |
| [C09](03-architecture/lessons/c09.md) | Telemetry, queues và backpressure | [Mở sau khi làm bài](03-architecture/answers/c09.md) |
| [C10](03-architecture/lessons/c10.md) | Strangler migration và compatibility | [Mở sau khi làm bài](03-architecture/answers/c10.md) |
| [C11](03-architecture/lessons/c11.md) | Realtime connection lifecycle | [Mở sau khi làm bài](03-architecture/answers/c11.md) |
| [C12](03-architecture/lessons/c12.md) | Boundary và contract testing | [Mở sau khi làm bài](03-architecture/answers/c12.md) |
| [C13](03-architecture/lessons/c13.md) | Shared resource loader và projection | [Mở sau khi làm bài](03-architecture/answers/c13.md) |
| [C14](03-architecture/lessons/c14.md) | TTL, LRU và shared cache | [Mở sau khi làm bài](03-architecture/answers/c14.md) |
| [C15](03-architecture/lessons/c15.md) | Request coalescing và distributed leases | [Mở sau khi làm bài](03-architecture/answers/c15.md) |
| [C16](03-architecture/lessons/c16.md) | Caller và shared-work contexts | [Mở sau khi làm bài](03-architecture/answers/c16.md) |
| [C17](03-architecture/lessons/c17.md) | Typed view, raw JSON và data fidelity | [Mở sau khi làm bài](03-architecture/answers/c17.md) |
| [C18](03-architecture/lessons/c18.md) | Structured upstream errors và semantic retry | [Mở sau khi làm bài](03-architecture/answers/c18.md) |
| [C19](03-architecture/lessons/c19.md) | Functional core, imperative shell và legacy semantics | [Mở sau khi làm bài](03-architecture/answers/c19.md) |

### [Maestro concrete stack và integration](04-maestro-stack/README.md)

| Bài | Nội dung | Đáp án |
|---|---|---|
| [D01](04-maestro-stack/lessons/d01.md) | Bản đồ Maestro và cách đọc repository | [Mở sau khi làm bài](04-maestro-stack/answers/d01.md) |
| [D02](04-maestro-stack/lessons/d02.md) | Protobuf, presence và protojson | [Mở sau khi làm bài](04-maestro-stack/answers/d02.md) |
| [D03](04-maestro-stack/lessons/d03.md) | gRPC services, metadata và interceptors | [Mở sau khi làm bài](04-maestro-stack/answers/d03.md) |
| [D04](04-maestro-stack/lessons/d04.md) | HTTP–gRPC transcoding và API contracts | [Mở sau khi làm bài](04-maestro-stack/answers/d04.md) |
| [D05](04-maestro-stack/lessons/d05.md) | Async jobs, action tracking và polling | [Mở sau khi làm bài](04-maestro-stack/answers/d05.md) |
| [D06](04-maestro-stack/lessons/d06.md) | WebSocket, broadcast và slow consumers | [Mở sau khi làm bài](04-maestro-stack/answers/d06.md) |
| [D07](04-maestro-stack/lessons/d07.md) | OAuth2/OIDC, Keycloak và server sessions | [Mở sau khi làm bài](04-maestro-stack/answers/d07.md) |
| [D08](04-maestro-stack/lessons/d08.md) | Authorino, API keys và RBAC | [Mở sau khi làm bài](04-maestro-stack/answers/d08.md) |
| [D09](04-maestro-stack/lessons/d09.md) | Secrets, authenticated encryption và redaction | [Mở sau khi làm bài](04-maestro-stack/answers/d09.md) |
| [D10](04-maestro-stack/lessons/d10.md) | Envoy, xDS và rate limiting | [Mở sau khi làm bài](04-maestro-stack/answers/d10.md) |
| [D11](04-maestro-stack/lessons/d11.md) | OpenTelemetry, Prometheus và observability | [Mở sau khi làm bài](04-maestro-stack/answers/d11.md) |
| [D12](04-maestro-stack/lessons/d12.md) | Codegen, Compose, CI và Kubernetes deployment | [Mở sau khi làm bài](04-maestro-stack/answers/d12.md) |

## Tài liệu chung

- [50-item crosswalk](OUTLINE-CROSSWALK.md) và [danh sách gốc](OUTLINE-SOURCE.txt).
- [Learning path](LEARNING-PATH.md), [coverage map](COVERAGE.md), [glossary](GLOSSARY.md).
- [Lab workflow](LABS.md), [capstone](capstone/README.md), [integration guide](integrations/README.md).
- [Sources](SOURCES.md), [verification](VERIFICATION.md), [update notes](UPDATE-NOTES.md).
- [Thiết kế ban đầu](DESIGN.md), [kế hoạch ban đầu](PLAN.md), [kế hoạch mở rộng](EXPANSION-PLAN.md).
