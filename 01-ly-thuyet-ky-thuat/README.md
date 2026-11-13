# Go, backend engineering và system design

Bộ tài liệu này giúp bạn hiểu cách Go hoạt động, đọc được backend code và tự lựa chọn cách thiết kế. Ví dụ dùng devices, users, jobs và external providers giả lập. Bạn không cần repository hoặc môi trường của một sản phẩm cụ thể.

## Cách dùng một session

Mỗi session nằm trong một folder và chỉ cần mở **BAI-HOC.md**. File gồm lý thuyết, code mẫu, bài tập và lời giải. Phần **Exercises** đặt sau lý thuyết; phần **Solutions** được thu gọn để bạn tự làm trước khi xem đáp án.

Toàn bộ code nằm trong Markdown. Không có file Go, SQL, YAML hay project infrastructure tách riêng. Tên như `main.go` trong bài là tên gợi ý để bạn tự lưu khi muốn chạy, không phải file cần tìm trong bộ tài liệu.

Bạn có thể chỉ đọc: thử dự đoán output, giải thích từng bước và so đáp án. Nếu thực hành, tạo một folder trống cho từng session và chép các khối code theo hướng dẫn. Không ghép code của nhiều sessions vào một package vì có thể trùng tên.

## Format lý thuyết

Phần lý thuyết có năm mục sau; cuối file là **6. Exercises** và **7. Solutions**:

1. **Learning objectives:** sau session bạn hiểu và làm được gì.
2. **Fundamental concepts:** khái niệm, tình huống cần giải quyết, lý do dùng và cơ chế.
3. **Mental model:** cách hình dung để suy luận khi gặp code mới.
4. **Worked examples:** code mẫu cùng giải thích output hoặc state thay đổi.
5. **Why & Trade-offs:** khi nào nên dùng, khi nào không cần và chi phí phải chấp nhận.

Bài tập và lời giải nằm ngay trong bài học; bạn tự quyết định khi nào mở phần đáp án. Thuật ngữ kỹ thuật giữ bằng tiếng Anh, phần giải thích dùng tiếng Việt.

## Lộ trình

| Sessions | Nhóm | Cách học |
|---|---|---|
| 001–026 | Go fundamentals và idioms | Học từ đầu nếu còn khó đọc structs, pointers và interfaces. |
| 027–051 | Go backend engineering | Tổ chức project, concurrency, HTTP, data, tests và vận hành. |
| 052–082 | Architecture, protocols và integrations | Dùng kiến thức nền để hiểu các boundary và failure modes. |
| 083–092 | Quy trình system design | Đi từ requirements, estimates tới trade-offs và kiểm chứng. |

Nếu muốn học tư duy thiết kế sớm, sau session 051 bạn có thể đọc 083–086, rồi quay lại nhóm architecture. Không cần học thuộc mọi pattern trước khi viết một service nhỏ.

## Danh sách sessions

| Session | Bài học, bài tập và lời giải |
|---|---|
| 001 | [Syntax, scope và control flow](sessions/001/BAI-HOC.md) |
| 002 | [Primitive types, conversions và assertions](sessions/002/BAI-HOC.md) |
| 003 | [Functions, closures, variadic và method values](sessions/003/BAI-HOC.md) |
| 004 | [Structs và composite literals](sessions/004/BAI-HOC.md) |
| 005 | [Zero value, nil và data presence](sessions/005/BAI-HOC.md) |
| 006 | [Arrays, slices và backing arrays](sessions/006/BAI-HOC.md) |
| 007 | [Maps, lookup và shared state](sessions/007/BAI-HOC.md) |
| 008 | [Strings, bytes, runes và Unicode](sessions/008/BAI-HOC.md) |
| 009 | [Pointers, receivers và ownership](sessions/009/BAI-HOC.md) |
| 010 | [Defined types và aliases](sessions/010/BAI-HOC.md) |
| 011 | [Comma-ok idiom](sessions/011/BAI-HOC.md) |
| 012 | [Interfaces, method sets và assertions](sessions/012/BAI-HOC.md) |
| 013 | [Constructors, encapsulation, DI và identity](sessions/013/BAI-HOC.md) |
| 014 | [Useful zero value](sessions/014/BAI-HOC.md) |
| 015 | [Constructor validation](sessions/015/BAI-HOC.md) |
| 016 | [Options struct](sessions/016/BAI-HOC.md) |
| 017 | [Functional options và closures](sessions/017/BAI-HOC.md) |
| 018 | [Struct embedding](sessions/018/BAI-HOC.md) |
| 019 | [Delegation](sessions/019/BAI-HOC.md) |
| 020 | [Error wrapping, Is và As](sessions/020/BAI-HOC.md) |
| 021 | [Deferred cleanup](sessions/021/BAI-HOC.md) |
| 022 | [io.Reader, io.Writer và streaming](sessions/022/BAI-HOC.md) |
| 023 | [Custom serialization](sessions/023/BAI-HOC.md) |
| 024 | [Panic, recover và error boundaries](sessions/024/BAI-HOC.md) |
| 025 | [Time, timezone, DST và calendar arithmetic](sessions/025/BAI-HOC.md) |
| 026 | [Generics và type constraints](sessions/026/BAI-HOC.md) |
| 027 | [Package boundaries và import direction](sessions/027/BAI-HOC.md) |
| 028 | [Dependency injection và composition root](sessions/028/BAI-HOC.md) |
| 029 | [Typed configuration và startup validation](sessions/029/BAI-HOC.md) |
| 030 | [Error contracts và HTTP mapping](sessions/030/BAI-HOC.md) |
| 031 | [Context fundamentals và propagation](sessions/031/BAI-HOC.md) |
| 032 | [Goroutines, channels và select](sessions/032/BAI-HOC.md) |
| 033 | [Synchronization primitives và memory model](sessions/033/BAI-HOC.md) |
| 034 | [Concurrency và cancellation](sessions/034/BAI-HOC.md) |
| 035 | [Resource ownership và graceful shutdown](sessions/035/BAI-HOC.md) |
| 036 | [HTTP server, middleware và streaming](sessions/036/BAI-HOC.md) |
| 037 | [Upstream HTTP client engineering](sessions/037/BAI-HOC.md) |
| 038 | [Deterministic testing](sessions/038/BAI-HOC.md) |
| 039 | [Automated quality gates](sessions/039/BAI-HOC.md) |
| 040 | [Dependencies và repeatable builds](sessions/040/BAI-HOC.md) |
| 041 | [Modules, workspaces và code generation](sessions/041/BAI-HOC.md) |
| 042 | [Database pools, migrations và transactions](sessions/042/BAI-HOC.md) |
| 043 | [PostgreSQL, SQL và database/sql](sessions/043/BAI-HOC.md) |
| 044 | [GORM repositories và Goose migrations](sessions/044/BAI-HOC.md) |
| 045 | [Write idempotency, concurrency và outbox](sessions/045/BAI-HOC.md) |
| 046 | [Embedded resources, locales và fallback](sessions/046/BAI-HOC.md) |
| 047 | [Configuration defaults, validation và reload](sessions/047/BAI-HOC.md) |
| 048 | [Debugging, slog và diagnostic workflow](sessions/048/BAI-HOC.md) |
| 049 | [Health và observability](sessions/049/BAI-HOC.md) |
| 050 | [Benchmarking, profiling và fuzzing](sessions/050/BAI-HOC.md) |
| 051 | [Developer experience và documentation](sessions/051/BAI-HOC.md) |
| 052 | [Ports, adapters và anti-corruption layer](sessions/052/BAI-HOC.md) |
| 053 | [Functional core, imperative shell và legacy semantics](sessions/053/BAI-HOC.md) |
| 054 | [Tenant và capability routing](sessions/054/BAI-HOC.md) |
| 055 | [Trust boundary, AuthN và AuthZ](sessions/055/BAI-HOC.md) |
| 056 | [Server-side sessions và refresh coordination](sessions/056/BAI-HOC.md) |
| 057 | [Bounded fan-out và partial success](sessions/057/BAI-HOC.md) |
| 058 | [Resilience và failure budgets](sessions/058/BAI-HOC.md) |
| 059 | [Telemetry, queues và backpressure](sessions/059/BAI-HOC.md) |
| 060 | [Shared resource loader và projection](sessions/060/BAI-HOC.md) |
| 061 | [TTL, LRU và shared cache](sessions/061/BAI-HOC.md) |
| 062 | [Request coalescing và distributed leases](sessions/062/BAI-HOC.md) |
| 063 | [Caller và shared-work contexts](sessions/063/BAI-HOC.md) |
| 064 | [Typed view, raw JSON và data fidelity](sessions/064/BAI-HOC.md) |
| 065 | [Structured upstream errors và semantic retry](sessions/065/BAI-HOC.md) |
| 066 | [Strangler migration và compatibility](sessions/066/BAI-HOC.md) |
| 067 | [Boundary và contract testing](sessions/067/BAI-HOC.md) |
| 068 | [Realtime connection lifecycle](sessions/068/BAI-HOC.md) |
| 069 | [Control plane và data plane](sessions/069/BAI-HOC.md) |
| 070 | [Self-registration, descriptors và contracts](sessions/070/BAI-HOC.md) |
| 071 | [Cách đọc và định hướng một Go repository](sessions/071/BAI-HOC.md) |
| 072 | [Protobuf, presence và protojson](sessions/072/BAI-HOC.md) |
| 073 | [gRPC services, metadata và interceptors](sessions/073/BAI-HOC.md) |
| 074 | [HTTP–gRPC transcoding và API contracts](sessions/074/BAI-HOC.md) |
| 075 | [Async jobs, action tracking và polling](sessions/075/BAI-HOC.md) |
| 076 | [WebSocket, broadcast và slow consumers](sessions/076/BAI-HOC.md) |
| 077 | [OAuth2/OIDC, Keycloak và server sessions](sessions/077/BAI-HOC.md) |
| 078 | [Authorino, API keys và RBAC](sessions/078/BAI-HOC.md) |
| 079 | [Secrets, authenticated encryption và redaction](sessions/079/BAI-HOC.md) |
| 080 | [Envoy, xDS và rate limiting](sessions/080/BAI-HOC.md) |
| 081 | [OpenTelemetry, Prometheus và observability](sessions/081/BAI-HOC.md) |
| 082 | [Codegen, Compose, CI và Kubernetes deployment](sessions/082/BAI-HOC.md) |
| 083 | [Requirements: thiết kế để đáp ứng điều gì?](sessions/083/BAI-HOC.md) |
| 084 | [Capacity estimation: tính tải trước khi chọn giải pháp](sessions/084/BAI-HOC.md) |
| 085 | [API và data model bắt đầu từ access patterns](sessions/085/BAI-HOC.md) |
| 086 | [High-level architecture và tìm bottleneck](sessions/086/BAI-HOC.md) |
| 087 | [Consistency, replication lag và concurrent writes](sessions/087/BAI-HOC.md) |
| 088 | [Async jobs, delivery guarantees và outbox](sessions/088/BAI-HOC.md) |
| 089 | [Reliability: timeout budgets và failure modes](sessions/089/BAI-HOC.md) |
| 090 | [Backup, restore, failover: dữ liệu nào có thể mất?](sessions/090/BAI-HOC.md) |
| 091 | [SLI, SLO, load testing và kiểm chứng thiết kế](sessions/091/BAI-HOC.md) |
| 092 | [Case study: multi-tenant platform và cách phát triển thiết kế](sessions/092/BAI-HOC.md) |

## Giới hạn của các ví dụ

Các chương trình Go chủ yếu dùng standard library để cô lập cơ chế. Ví dụ mô phỏng transactions không chứng minh một database thật có cùng behavior; ví dụ mô phỏng leases không phải distributed lock implementation; các bài gRPC, OIDC, proxy và Kubernetes phân biệt khái niệm với integration thật. Không cần cài PostgreSQL, Redis hoặc chạy container để đọc.

Các bài hệ thống không có một sơ đồ đúng cho mọi quy mô. Luôn đọc giả định và requirements trước khi mang giải pháp sang project của mình. [Kết quả kiểm tra](KIEM-TRA.md) ghi rõ phần code đã chạy và phần chưa kiểm chứng.
