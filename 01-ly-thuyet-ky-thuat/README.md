# Go, backend engineering và system design

Bộ tài liệu này giúp bạn hiểu cách Go hoạt động, đọc được backend code và tự lựa chọn cách thiết kế. Ví dụ dùng devices, users, jobs và external providers giả lập. Bạn không cần repository hoặc môi trường của một sản phẩm cụ thể.

## Cách dùng một session

Mỗi session nằm trong một folder có ba file:

- **BAI-HOC.md:** lý thuyết, mental model, code mẫu và trade-offs.
- **BAI-TAP.md:** yêu cầu, câu hỏi phân tích và khung code để tự làm khi phù hợp.
- **LOI-GIAI.md:** giải thích đáp án, code đầy đủ và tests của bài tập đó.

Toàn bộ code nằm trong Markdown. Không có file Go, SQL, YAML hay project infrastructure tách riêng. Tên như `main.go` trong bài là tên gợi ý để bạn tự lưu khi muốn chạy, không phải file cần tìm trong bộ tài liệu.

Bạn có thể chỉ đọc: thử dự đoán output, giải thích từng bước và so đáp án. Nếu thực hành, tạo một folder trống cho từng session và chép các khối code theo hướng dẫn. Không ghép code của nhiều sessions vào một package vì có thể trùng tên.

## Format lý thuyết

Mỗi bài có cùng năm phần:

1. **Learning objectives:** sau session bạn hiểu và làm được gì.
2. **Fundamental concepts:** khái niệm, tình huống cần giải quyết, lý do dùng và cơ chế.
3. **Mental model:** cách hình dung để suy luận khi gặp code mới.
4. **Worked examples:** code mẫu cùng giải thích output hoặc state thay đổi.
5. **Why & Trade-offs:** khi nào nên dùng, khi nào không cần và chi phí phải chấp nhận.

Bài tập và lời giải được tách file để bạn tự quyết định khi nào đối chiếu. Thuật ngữ kỹ thuật giữ bằng tiếng Anh, phần giải thích dùng tiếng Việt.

## Lộ trình

| Sessions | Nhóm | Cách học |
|---|---|---|
| 001–026 | Go fundamentals và idioms | Học từ đầu nếu còn khó đọc structs, pointers và interfaces. |
| 027–051 | Go backend engineering | Tổ chức project, concurrency, HTTP, data, tests và vận hành. |
| 052–082 | Architecture, protocols và integrations | Dùng kiến thức nền để hiểu các boundary và failure modes. |
| 083–092 | Quy trình system design | Đi từ requirements, estimates tới trade-offs và kiểm chứng. |

Nếu muốn học tư duy thiết kế sớm, sau session 051 bạn có thể đọc 083–086, rồi quay lại nhóm architecture. Không cần học thuộc mọi pattern trước khi viết một service nhỏ.

## Danh sách sessions

| Session | Bài học | Bài tập | Lời giải |
|---|---|---|---|
| 001 | [Syntax, scope và control flow](sessions/001/BAI-HOC.md) | [Bài tập](sessions/001/BAI-TAP.md) | [Lời giải](sessions/001/LOI-GIAI.md) |
| 002 | [Primitive types, conversions và assertions](sessions/002/BAI-HOC.md) | [Bài tập](sessions/002/BAI-TAP.md) | [Lời giải](sessions/002/LOI-GIAI.md) |
| 003 | [Functions, closures, variadic và method values](sessions/003/BAI-HOC.md) | [Bài tập](sessions/003/BAI-TAP.md) | [Lời giải](sessions/003/LOI-GIAI.md) |
| 004 | [Structs và composite literals](sessions/004/BAI-HOC.md) | [Bài tập](sessions/004/BAI-TAP.md) | [Lời giải](sessions/004/LOI-GIAI.md) |
| 005 | [Zero value, nil và data presence](sessions/005/BAI-HOC.md) | [Bài tập](sessions/005/BAI-TAP.md) | [Lời giải](sessions/005/LOI-GIAI.md) |
| 006 | [Arrays, slices và backing arrays](sessions/006/BAI-HOC.md) | [Bài tập](sessions/006/BAI-TAP.md) | [Lời giải](sessions/006/LOI-GIAI.md) |
| 007 | [Maps, lookup và shared state](sessions/007/BAI-HOC.md) | [Bài tập](sessions/007/BAI-TAP.md) | [Lời giải](sessions/007/LOI-GIAI.md) |
| 008 | [Strings, bytes, runes và Unicode](sessions/008/BAI-HOC.md) | [Bài tập](sessions/008/BAI-TAP.md) | [Lời giải](sessions/008/LOI-GIAI.md) |
| 009 | [Pointers, receivers và ownership](sessions/009/BAI-HOC.md) | [Bài tập](sessions/009/BAI-TAP.md) | [Lời giải](sessions/009/LOI-GIAI.md) |
| 010 | [Defined types và aliases](sessions/010/BAI-HOC.md) | [Bài tập](sessions/010/BAI-TAP.md) | [Lời giải](sessions/010/LOI-GIAI.md) |
| 011 | [Comma-ok idiom](sessions/011/BAI-HOC.md) | [Bài tập](sessions/011/BAI-TAP.md) | [Lời giải](sessions/011/LOI-GIAI.md) |
| 012 | [Interfaces, method sets và assertions](sessions/012/BAI-HOC.md) | [Bài tập](sessions/012/BAI-TAP.md) | [Lời giải](sessions/012/LOI-GIAI.md) |
| 013 | [Constructors, encapsulation, DI và identity](sessions/013/BAI-HOC.md) | [Bài tập](sessions/013/BAI-TAP.md) | [Lời giải](sessions/013/LOI-GIAI.md) |
| 014 | [Useful zero value](sessions/014/BAI-HOC.md) | [Bài tập](sessions/014/BAI-TAP.md) | [Lời giải](sessions/014/LOI-GIAI.md) |
| 015 | [Constructor validation](sessions/015/BAI-HOC.md) | [Bài tập](sessions/015/BAI-TAP.md) | [Lời giải](sessions/015/LOI-GIAI.md) |
| 016 | [Options struct](sessions/016/BAI-HOC.md) | [Bài tập](sessions/016/BAI-TAP.md) | [Lời giải](sessions/016/LOI-GIAI.md) |
| 017 | [Functional options và closures](sessions/017/BAI-HOC.md) | [Bài tập](sessions/017/BAI-TAP.md) | [Lời giải](sessions/017/LOI-GIAI.md) |
| 018 | [Struct embedding](sessions/018/BAI-HOC.md) | [Bài tập](sessions/018/BAI-TAP.md) | [Lời giải](sessions/018/LOI-GIAI.md) |
| 019 | [Delegation](sessions/019/BAI-HOC.md) | [Bài tập](sessions/019/BAI-TAP.md) | [Lời giải](sessions/019/LOI-GIAI.md) |
| 020 | [Error wrapping, Is và As](sessions/020/BAI-HOC.md) | [Bài tập](sessions/020/BAI-TAP.md) | [Lời giải](sessions/020/LOI-GIAI.md) |
| 021 | [Deferred cleanup](sessions/021/BAI-HOC.md) | [Bài tập](sessions/021/BAI-TAP.md) | [Lời giải](sessions/021/LOI-GIAI.md) |
| 022 | [io.Reader, io.Writer và streaming](sessions/022/BAI-HOC.md) | [Bài tập](sessions/022/BAI-TAP.md) | [Lời giải](sessions/022/LOI-GIAI.md) |
| 023 | [Custom serialization](sessions/023/BAI-HOC.md) | [Bài tập](sessions/023/BAI-TAP.md) | [Lời giải](sessions/023/LOI-GIAI.md) |
| 024 | [Panic, recover và error boundaries](sessions/024/BAI-HOC.md) | [Bài tập](sessions/024/BAI-TAP.md) | [Lời giải](sessions/024/LOI-GIAI.md) |
| 025 | [Time, timezone, DST và calendar arithmetic](sessions/025/BAI-HOC.md) | [Bài tập](sessions/025/BAI-TAP.md) | [Lời giải](sessions/025/LOI-GIAI.md) |
| 026 | [Generics và type constraints](sessions/026/BAI-HOC.md) | [Bài tập](sessions/026/BAI-TAP.md) | [Lời giải](sessions/026/LOI-GIAI.md) |
| 027 | [Package boundaries và import direction](sessions/027/BAI-HOC.md) | [Bài tập](sessions/027/BAI-TAP.md) | [Lời giải](sessions/027/LOI-GIAI.md) |
| 028 | [Dependency injection và composition root](sessions/028/BAI-HOC.md) | [Bài tập](sessions/028/BAI-TAP.md) | [Lời giải](sessions/028/LOI-GIAI.md) |
| 029 | [Typed configuration và startup validation](sessions/029/BAI-HOC.md) | [Bài tập](sessions/029/BAI-TAP.md) | [Lời giải](sessions/029/LOI-GIAI.md) |
| 030 | [Error contracts và HTTP mapping](sessions/030/BAI-HOC.md) | [Bài tập](sessions/030/BAI-TAP.md) | [Lời giải](sessions/030/LOI-GIAI.md) |
| 031 | [Context fundamentals và propagation](sessions/031/BAI-HOC.md) | [Bài tập](sessions/031/BAI-TAP.md) | [Lời giải](sessions/031/LOI-GIAI.md) |
| 032 | [Goroutines, channels và select](sessions/032/BAI-HOC.md) | [Bài tập](sessions/032/BAI-TAP.md) | [Lời giải](sessions/032/LOI-GIAI.md) |
| 033 | [Synchronization primitives và memory model](sessions/033/BAI-HOC.md) | [Bài tập](sessions/033/BAI-TAP.md) | [Lời giải](sessions/033/LOI-GIAI.md) |
| 034 | [Concurrency và cancellation](sessions/034/BAI-HOC.md) | [Bài tập](sessions/034/BAI-TAP.md) | [Lời giải](sessions/034/LOI-GIAI.md) |
| 035 | [Resource ownership và graceful shutdown](sessions/035/BAI-HOC.md) | [Bài tập](sessions/035/BAI-TAP.md) | [Lời giải](sessions/035/LOI-GIAI.md) |
| 036 | [HTTP server, middleware và streaming](sessions/036/BAI-HOC.md) | [Bài tập](sessions/036/BAI-TAP.md) | [Lời giải](sessions/036/LOI-GIAI.md) |
| 037 | [Upstream HTTP client engineering](sessions/037/BAI-HOC.md) | [Bài tập](sessions/037/BAI-TAP.md) | [Lời giải](sessions/037/LOI-GIAI.md) |
| 038 | [Deterministic testing](sessions/038/BAI-HOC.md) | [Bài tập](sessions/038/BAI-TAP.md) | [Lời giải](sessions/038/LOI-GIAI.md) |
| 039 | [Automated quality gates](sessions/039/BAI-HOC.md) | [Bài tập](sessions/039/BAI-TAP.md) | [Lời giải](sessions/039/LOI-GIAI.md) |
| 040 | [Dependencies và repeatable builds](sessions/040/BAI-HOC.md) | [Bài tập](sessions/040/BAI-TAP.md) | [Lời giải](sessions/040/LOI-GIAI.md) |
| 041 | [Modules, workspaces và code generation](sessions/041/BAI-HOC.md) | [Bài tập](sessions/041/BAI-TAP.md) | [Lời giải](sessions/041/LOI-GIAI.md) |
| 042 | [Database pools, migrations và transactions](sessions/042/BAI-HOC.md) | [Bài tập](sessions/042/BAI-TAP.md) | [Lời giải](sessions/042/LOI-GIAI.md) |
| 043 | [PostgreSQL, SQL và database/sql](sessions/043/BAI-HOC.md) | [Bài tập](sessions/043/BAI-TAP.md) | [Lời giải](sessions/043/LOI-GIAI.md) |
| 044 | [GORM repositories và Goose migrations](sessions/044/BAI-HOC.md) | [Bài tập](sessions/044/BAI-TAP.md) | [Lời giải](sessions/044/LOI-GIAI.md) |
| 045 | [Write idempotency, concurrency và outbox](sessions/045/BAI-HOC.md) | [Bài tập](sessions/045/BAI-TAP.md) | [Lời giải](sessions/045/LOI-GIAI.md) |
| 046 | [Embedded resources, locales và fallback](sessions/046/BAI-HOC.md) | [Bài tập](sessions/046/BAI-TAP.md) | [Lời giải](sessions/046/LOI-GIAI.md) |
| 047 | [Configuration defaults, validation và reload](sessions/047/BAI-HOC.md) | [Bài tập](sessions/047/BAI-TAP.md) | [Lời giải](sessions/047/LOI-GIAI.md) |
| 048 | [Debugging, slog và diagnostic workflow](sessions/048/BAI-HOC.md) | [Bài tập](sessions/048/BAI-TAP.md) | [Lời giải](sessions/048/LOI-GIAI.md) |
| 049 | [Health và observability](sessions/049/BAI-HOC.md) | [Bài tập](sessions/049/BAI-TAP.md) | [Lời giải](sessions/049/LOI-GIAI.md) |
| 050 | [Benchmarking, profiling và fuzzing](sessions/050/BAI-HOC.md) | [Bài tập](sessions/050/BAI-TAP.md) | [Lời giải](sessions/050/LOI-GIAI.md) |
| 051 | [Developer experience và documentation](sessions/051/BAI-HOC.md) | [Bài tập](sessions/051/BAI-TAP.md) | [Lời giải](sessions/051/LOI-GIAI.md) |
| 052 | [Ports, adapters và anti-corruption layer](sessions/052/BAI-HOC.md) | [Bài tập](sessions/052/BAI-TAP.md) | [Lời giải](sessions/052/LOI-GIAI.md) |
| 053 | [Functional core, imperative shell và legacy semantics](sessions/053/BAI-HOC.md) | [Bài tập](sessions/053/BAI-TAP.md) | [Lời giải](sessions/053/LOI-GIAI.md) |
| 054 | [Tenant và capability routing](sessions/054/BAI-HOC.md) | [Bài tập](sessions/054/BAI-TAP.md) | [Lời giải](sessions/054/LOI-GIAI.md) |
| 055 | [Trust boundary, AuthN và AuthZ](sessions/055/BAI-HOC.md) | [Bài tập](sessions/055/BAI-TAP.md) | [Lời giải](sessions/055/LOI-GIAI.md) |
| 056 | [Server-side sessions và refresh coordination](sessions/056/BAI-HOC.md) | [Bài tập](sessions/056/BAI-TAP.md) | [Lời giải](sessions/056/LOI-GIAI.md) |
| 057 | [Bounded fan-out và partial success](sessions/057/BAI-HOC.md) | [Bài tập](sessions/057/BAI-TAP.md) | [Lời giải](sessions/057/LOI-GIAI.md) |
| 058 | [Resilience và failure budgets](sessions/058/BAI-HOC.md) | [Bài tập](sessions/058/BAI-TAP.md) | [Lời giải](sessions/058/LOI-GIAI.md) |
| 059 | [Telemetry, queues và backpressure](sessions/059/BAI-HOC.md) | [Bài tập](sessions/059/BAI-TAP.md) | [Lời giải](sessions/059/LOI-GIAI.md) |
| 060 | [Shared resource loader và projection](sessions/060/BAI-HOC.md) | [Bài tập](sessions/060/BAI-TAP.md) | [Lời giải](sessions/060/LOI-GIAI.md) |
| 061 | [TTL, LRU và shared cache](sessions/061/BAI-HOC.md) | [Bài tập](sessions/061/BAI-TAP.md) | [Lời giải](sessions/061/LOI-GIAI.md) |
| 062 | [Request coalescing và distributed leases](sessions/062/BAI-HOC.md) | [Bài tập](sessions/062/BAI-TAP.md) | [Lời giải](sessions/062/LOI-GIAI.md) |
| 063 | [Caller và shared-work contexts](sessions/063/BAI-HOC.md) | [Bài tập](sessions/063/BAI-TAP.md) | [Lời giải](sessions/063/LOI-GIAI.md) |
| 064 | [Typed view, raw JSON và data fidelity](sessions/064/BAI-HOC.md) | [Bài tập](sessions/064/BAI-TAP.md) | [Lời giải](sessions/064/LOI-GIAI.md) |
| 065 | [Structured upstream errors và semantic retry](sessions/065/BAI-HOC.md) | [Bài tập](sessions/065/BAI-TAP.md) | [Lời giải](sessions/065/LOI-GIAI.md) |
| 066 | [Strangler migration và compatibility](sessions/066/BAI-HOC.md) | [Bài tập](sessions/066/BAI-TAP.md) | [Lời giải](sessions/066/LOI-GIAI.md) |
| 067 | [Boundary và contract testing](sessions/067/BAI-HOC.md) | [Bài tập](sessions/067/BAI-TAP.md) | [Lời giải](sessions/067/LOI-GIAI.md) |
| 068 | [Realtime connection lifecycle](sessions/068/BAI-HOC.md) | [Bài tập](sessions/068/BAI-TAP.md) | [Lời giải](sessions/068/LOI-GIAI.md) |
| 069 | [Control plane và data plane](sessions/069/BAI-HOC.md) | [Bài tập](sessions/069/BAI-TAP.md) | [Lời giải](sessions/069/LOI-GIAI.md) |
| 070 | [Self-registration, descriptors và contracts](sessions/070/BAI-HOC.md) | [Bài tập](sessions/070/BAI-TAP.md) | [Lời giải](sessions/070/LOI-GIAI.md) |
| 071 | [Cách đọc và định hướng một Go repository](sessions/071/BAI-HOC.md) | [Bài tập](sessions/071/BAI-TAP.md) | [Lời giải](sessions/071/LOI-GIAI.md) |
| 072 | [Protobuf, presence và protojson](sessions/072/BAI-HOC.md) | [Bài tập](sessions/072/BAI-TAP.md) | [Lời giải](sessions/072/LOI-GIAI.md) |
| 073 | [gRPC services, metadata và interceptors](sessions/073/BAI-HOC.md) | [Bài tập](sessions/073/BAI-TAP.md) | [Lời giải](sessions/073/LOI-GIAI.md) |
| 074 | [HTTP–gRPC transcoding và API contracts](sessions/074/BAI-HOC.md) | [Bài tập](sessions/074/BAI-TAP.md) | [Lời giải](sessions/074/LOI-GIAI.md) |
| 075 | [Async jobs, action tracking và polling](sessions/075/BAI-HOC.md) | [Bài tập](sessions/075/BAI-TAP.md) | [Lời giải](sessions/075/LOI-GIAI.md) |
| 076 | [WebSocket, broadcast và slow consumers](sessions/076/BAI-HOC.md) | [Bài tập](sessions/076/BAI-TAP.md) | [Lời giải](sessions/076/LOI-GIAI.md) |
| 077 | [OAuth2/OIDC, Keycloak và server sessions](sessions/077/BAI-HOC.md) | [Bài tập](sessions/077/BAI-TAP.md) | [Lời giải](sessions/077/LOI-GIAI.md) |
| 078 | [Authorino, API keys và RBAC](sessions/078/BAI-HOC.md) | [Bài tập](sessions/078/BAI-TAP.md) | [Lời giải](sessions/078/LOI-GIAI.md) |
| 079 | [Secrets, authenticated encryption và redaction](sessions/079/BAI-HOC.md) | [Bài tập](sessions/079/BAI-TAP.md) | [Lời giải](sessions/079/LOI-GIAI.md) |
| 080 | [Envoy, xDS và rate limiting](sessions/080/BAI-HOC.md) | [Bài tập](sessions/080/BAI-TAP.md) | [Lời giải](sessions/080/LOI-GIAI.md) |
| 081 | [OpenTelemetry, Prometheus và observability](sessions/081/BAI-HOC.md) | [Bài tập](sessions/081/BAI-TAP.md) | [Lời giải](sessions/081/LOI-GIAI.md) |
| 082 | [Codegen, Compose, CI và Kubernetes deployment](sessions/082/BAI-HOC.md) | [Bài tập](sessions/082/BAI-TAP.md) | [Lời giải](sessions/082/LOI-GIAI.md) |
| 083 | [Requirements: thiết kế để đáp ứng điều gì?](sessions/083/BAI-HOC.md) | [Bài tập](sessions/083/BAI-TAP.md) | [Lời giải](sessions/083/LOI-GIAI.md) |
| 084 | [Capacity estimation: tính tải trước khi chọn giải pháp](sessions/084/BAI-HOC.md) | [Bài tập](sessions/084/BAI-TAP.md) | [Lời giải](sessions/084/LOI-GIAI.md) |
| 085 | [API và data model bắt đầu từ access patterns](sessions/085/BAI-HOC.md) | [Bài tập](sessions/085/BAI-TAP.md) | [Lời giải](sessions/085/LOI-GIAI.md) |
| 086 | [High-level architecture và tìm bottleneck](sessions/086/BAI-HOC.md) | [Bài tập](sessions/086/BAI-TAP.md) | [Lời giải](sessions/086/LOI-GIAI.md) |
| 087 | [Consistency, replication lag và concurrent writes](sessions/087/BAI-HOC.md) | [Bài tập](sessions/087/BAI-TAP.md) | [Lời giải](sessions/087/LOI-GIAI.md) |
| 088 | [Async jobs, delivery guarantees và outbox](sessions/088/BAI-HOC.md) | [Bài tập](sessions/088/BAI-TAP.md) | [Lời giải](sessions/088/LOI-GIAI.md) |
| 089 | [Reliability: timeout budgets và failure modes](sessions/089/BAI-HOC.md) | [Bài tập](sessions/089/BAI-TAP.md) | [Lời giải](sessions/089/LOI-GIAI.md) |
| 090 | [Backup, restore, failover: dữ liệu nào có thể mất?](sessions/090/BAI-HOC.md) | [Bài tập](sessions/090/BAI-TAP.md) | [Lời giải](sessions/090/LOI-GIAI.md) |
| 091 | [SLI, SLO, load testing và kiểm chứng thiết kế](sessions/091/BAI-HOC.md) | [Bài tập](sessions/091/BAI-TAP.md) | [Lời giải](sessions/091/LOI-GIAI.md) |
| 092 | [Case study: multi-tenant platform và cách phát triển thiết kế](sessions/092/BAI-HOC.md) | [Bài tập](sessions/092/BAI-TAP.md) | [Lời giải](sessions/092/LOI-GIAI.md) |

## Giới hạn của các ví dụ

Các chương trình Go chủ yếu dùng standard library để cô lập cơ chế. Ví dụ mô phỏng transactions không chứng minh một database thật có cùng behavior; ví dụ mô phỏng leases không phải distributed lock implementation; các bài gRPC, OIDC, proxy và Kubernetes phân biệt khái niệm với integration thật. Không cần cài PostgreSQL, Redis hoặc chạy container để đọc.

Các bài hệ thống không có một sơ đồ đúng cho mọi quy mô. Luôn đọc giả định và requirements trước khi mang giải pháp sang project của mình. [Kết quả kiểm tra](KIEM-TRA.md) ghi rõ phần code đã chạy và phần chưa kiểm chứng.
