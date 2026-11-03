# Coverage map

**Bản mở rộng:** [crosswalk 50 mục](OUTLINE-CROSSWALK.md) là mapping chi tiết cho 82 bài sau cập nhật; [learning path](LEARNING-PATH.md) ghi thứ tự mới. Phần bên dưới giữ mapping của 48 bài ban đầu.

Tài liệu này đối chiếu toàn bộ nhóm nội dung đã được chọn, bao gồm foundations xuất hiện trong đoạn `adapter.go`, 12 Go idioms, 13 project-engineering topics, 12 architecture topics và 7 shared-data topics. Một số concepts xuất hiện lại ở mức độ nâng cao khác nhau; đây là deliberate progression.

| Nhóm đã trao đổi | Bài bao phủ |
|---|---|
| Struct/composite literal, pointer/receiver, encapsulation, implicit interfaces, method sets, constructor, `ID()`, DI, clock injection, compile-time và runtime assertions | A01–A04; A10–A12; A16 |
| 12 idioms trong bảng học gần nhất | A05–A16 |
| 13 kỹ thuật xây Go project chỉn chu | B01–B13 |
| 12 quyết định architecture của Maestro | C01–C12 |
| Shared loader, TTL/LRU, request coalescing/leases, shared context, typed/raw data, semantic errors/retry, pure mapping | C13–C19 |
| Token refresh/cache stampede | C06, C15 |
| Trust boundary và tenant isolation | C04, C05; cache-key scope trong C14–C15 |
| Default/optional values, absent/null/false, compatibility | A07–A09, A15, C10, C17, C19 |
| Phân biệt application correctness với runtime/infrastructure guarantees | B05–B12, C01–C19 |

## Checklist đầy đủ theo bài

### Go foundations và idioms

- [A01 — Structs và composite literals](01-go-idioms/lessons/a01.md): lesson, code lab, starter, acceptance tests và [đáp án](01-go-idioms/answers/a01.md).
- [A02 — Pointers, receivers và ownership](01-go-idioms/lessons/a02.md): lesson, code lab, starter, acceptance tests và [đáp án](01-go-idioms/answers/a02.md).
- [A03 — Interfaces, method sets và assertions](01-go-idioms/lessons/a03.md): lesson, code lab, starter, acceptance tests và [đáp án](01-go-idioms/answers/a03.md).
- [A04 — Constructors, encapsulation, DI và identity](01-go-idioms/lessons/a04.md): lesson, code lab, starter, acceptance tests và [đáp án](01-go-idioms/answers/a04.md).
- [A05 — Options struct](01-go-idioms/lessons/a05.md): lesson, code lab, starter, acceptance tests và [đáp án](01-go-idioms/answers/a05.md).
- [A06 — Functional options và closures](01-go-idioms/lessons/a06.md): lesson, code lab, starter, acceptance tests và [đáp án](01-go-idioms/answers/a06.md).
- [A07 — Useful zero value](01-go-idioms/lessons/a07.md): lesson, code lab, starter, acceptance tests và [đáp án](01-go-idioms/answers/a07.md).
- [A08 — Constructor validation](01-go-idioms/lessons/a08.md): lesson, code lab, starter, acceptance tests và [đáp án](01-go-idioms/answers/a08.md).
- [A09 — Defined types và aliases](01-go-idioms/lessons/a09.md): lesson, code lab, starter, acceptance tests và [đáp án](01-go-idioms/answers/a09.md).
- [A10 — Struct embedding](01-go-idioms/lessons/a10.md): lesson, code lab, starter, acceptance tests và [đáp án](01-go-idioms/answers/a10.md).
- [A11 — Delegation](01-go-idioms/lessons/a11.md): lesson, code lab, starter, acceptance tests và [đáp án](01-go-idioms/answers/a11.md).
- [A12 — Comma-ok idiom](01-go-idioms/lessons/a12.md): lesson, code lab, starter, acceptance tests và [đáp án](01-go-idioms/answers/a12.md).
- [A13 — Error wrapping, Is và As](01-go-idioms/lessons/a13.md): lesson, code lab, starter, acceptance tests và [đáp án](01-go-idioms/answers/a13.md).
- [A14 — Deferred cleanup](01-go-idioms/lessons/a14.md): lesson, code lab, starter, acceptance tests và [đáp án](01-go-idioms/answers/a14.md).
- [A15 — Custom serialization](01-go-idioms/lessons/a15.md): lesson, code lab, starter, acceptance tests và [đáp án](01-go-idioms/answers/a15.md).
- [A16 — Generics và type constraints](01-go-idioms/lessons/a16.md): lesson, code lab, starter, acceptance tests và [đáp án](01-go-idioms/answers/a16.md).

### Go project engineering

- [B01 — Package boundaries và import direction](02-go-project/lessons/b01.md): lesson, code lab, starter, acceptance tests và [đáp án](02-go-project/answers/b01.md).
- [B02 — Dependency injection và composition root](02-go-project/lessons/b02.md): lesson, code lab, starter, acceptance tests và [đáp án](02-go-project/answers/b02.md).
- [B03 — Typed configuration và startup validation](02-go-project/lessons/b03.md): lesson, code lab, starter, acceptance tests và [đáp án](02-go-project/answers/b03.md).
- [B04 — Error contracts và HTTP mapping](02-go-project/lessons/b04.md): lesson, code lab, starter, acceptance tests và [đáp án](02-go-project/answers/b04.md).
- [B05 — Resource ownership và graceful shutdown](02-go-project/lessons/b05.md): lesson, code lab, starter, acceptance tests và [đáp án](02-go-project/answers/b05.md).
- [B06 — Concurrency và cancellation](02-go-project/lessons/b06.md): lesson, code lab, starter, acceptance tests và [đáp án](02-go-project/answers/b06.md).
- [B07 — Deterministic testing](02-go-project/lessons/b07.md): lesson, code lab, starter, acceptance tests và [đáp án](02-go-project/answers/b07.md).
- [B08 — Automated quality gates](02-go-project/lessons/b08.md): lesson, code lab, starter, acceptance tests và [đáp án](02-go-project/answers/b08.md).
- [B09 — Dependencies và repeatable builds](02-go-project/lessons/b09.md): lesson, code lab, starter, acceptance tests và [đáp án](02-go-project/answers/b09.md).
- [B10 — Database pools, migrations và transactions](02-go-project/lessons/b10.md): lesson, code lab, starter, acceptance tests và [đáp án](02-go-project/answers/b10.md).
- [B11 — Health và observability](02-go-project/lessons/b11.md): lesson, code lab, starter, acceptance tests và [đáp án](02-go-project/answers/b11.md).
- [B12 — Benchmarking, profiling và fuzzing](02-go-project/lessons/b12.md): lesson, code lab, starter, acceptance tests và [đáp án](02-go-project/answers/b12.md).
- [B13 — Developer experience và documentation](02-go-project/lessons/b13.md): lesson, code lab, starter, acceptance tests và [đáp án](02-go-project/answers/b13.md).

### Maestro architecture và shared data

- [C01 — Control plane và data plane](03-architecture/lessons/c01.md): lesson, code lab, starter, acceptance tests và [đáp án](03-architecture/answers/c01.md).
- [C02 — Self-registration, descriptors và contracts](03-architecture/lessons/c02.md): lesson, code lab, starter, acceptance tests và [đáp án](03-architecture/answers/c02.md).
- [C03 — Ports, adapters và anti-corruption layer](03-architecture/lessons/c03.md): lesson, code lab, starter, acceptance tests và [đáp án](03-architecture/answers/c03.md).
- [C04 — Tenant và capability routing](03-architecture/lessons/c04.md): lesson, code lab, starter, acceptance tests và [đáp án](03-architecture/answers/c04.md).
- [C05 — Trust boundary, AuthN và AuthZ](03-architecture/lessons/c05.md): lesson, code lab, starter, acceptance tests và [đáp án](03-architecture/answers/c05.md).
- [C06 — Server-side sessions và refresh coordination](03-architecture/lessons/c06.md): lesson, code lab, starter, acceptance tests và [đáp án](03-architecture/answers/c06.md).
- [C07 — Bounded fan-out và partial success](03-architecture/lessons/c07.md): lesson, code lab, starter, acceptance tests và [đáp án](03-architecture/answers/c07.md).
- [C08 — Resilience và failure budgets](03-architecture/lessons/c08.md): lesson, code lab, starter, acceptance tests và [đáp án](03-architecture/answers/c08.md).
- [C09 — Telemetry, queues và backpressure](03-architecture/lessons/c09.md): lesson, code lab, starter, acceptance tests và [đáp án](03-architecture/answers/c09.md).
- [C10 — Strangler migration và compatibility](03-architecture/lessons/c10.md): lesson, code lab, starter, acceptance tests và [đáp án](03-architecture/answers/c10.md).
- [C11 — Realtime connection lifecycle](03-architecture/lessons/c11.md): lesson, code lab, starter, acceptance tests và [đáp án](03-architecture/answers/c11.md).
- [C12 — Boundary và contract testing](03-architecture/lessons/c12.md): lesson, code lab, starter, acceptance tests và [đáp án](03-architecture/answers/c12.md).
- [C13 — Shared resource loader và projection](03-architecture/lessons/c13.md): lesson, code lab, starter, acceptance tests và [đáp án](03-architecture/answers/c13.md).
- [C14 — TTL, LRU và shared cache](03-architecture/lessons/c14.md): lesson, code lab, starter, acceptance tests và [đáp án](03-architecture/answers/c14.md).
- [C15 — Request coalescing và distributed leases](03-architecture/lessons/c15.md): lesson, code lab, starter, acceptance tests và [đáp án](03-architecture/answers/c15.md).
- [C16 — Caller và shared-work contexts](03-architecture/lessons/c16.md): lesson, code lab, starter, acceptance tests và [đáp án](03-architecture/answers/c16.md).
- [C17 — Typed view, raw JSON và data fidelity](03-architecture/lessons/c17.md): lesson, code lab, starter, acceptance tests và [đáp án](03-architecture/answers/c17.md).
- [C18 — Structured upstream errors và semantic retry](03-architecture/lessons/c18.md): lesson, code lab, starter, acceptance tests và [đáp án](03-architecture/answers/c18.md).
- [C19 — Functional core, imperative shell và legacy semantics](03-architecture/lessons/c19.md): lesson, code lab, starter, acceptance tests và [đáp án](03-architecture/answers/c19.md).

