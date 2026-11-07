# Go và Maestro Learning Pack Implementation Plan

Tài liệu lưu lại quá trình biên soạn; bạn không cần đọc để học. Bắt đầu ở [lộ trình](LEARNING-PATH.md).

Kế hoạch đã hoàn tất cho **48 bài ban đầu**; [kế hoạch mở rộng](EXPANSION-PLAN.md) ghi phần bổ sung thành 82 bài theo [50-item crosswalk](OUTLINE-CROSSWALK.md).

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [x]`) syntax for tracking.

**Goal:** Tạo bộ học liệu hoàn chỉnh cho toàn bộ kỹ thuật đã trao đổi, với code, exercises, answers và verification.

**Architecture:** Ba phần authoring độc lập, được điều phối bằng dispatching-parallel-agents; mọi thay đổi nằm trong thư mục học liệu. Go labs được cách ly theo module, chỉ dùng standard library; root scripts kiểm tra toàn bộ deliverables.

**Tech Stack:** Markdown, Go standard library, Python standard library, Make.

**Spec:** `DESIGN.md`.

## Global Constraints

- Tiếng Việt để giải thích; technical terms giữ tiếng Anh.
- Go module floor `go 1.25.0`.
- Không external Go dependencies cho offline labs.
- Không tạo hoặc sửa file trong repo; chỉ ghi vào Desktop. Không commit/push.
- Authoring delegation chỉ chia theo ba thư mục độc lập.
- Educational source đi kèm behavior tests; không tự nhận là production implementation.

## Task 1: Go foundations và idioms

**Files:** `01-go-idioms/{README.md,go.mod,lessons/,answers/,labs/,exercises/}`.

**Interfaces:** A01–A16; một lesson/answer pair và một lab/starter pair cho mỗi ID. Default lab tests pass; exercise-tag tests fail trước khi làm bài.

- [x] A01 struct/composite literals; A02 pointers/receivers/ownership; A03 interfaces/method sets/embedding/assertions/typed nil; A04 constructors/encapsulation/DI/ID registry/function dependencies.
- [x] A05 options struct; A06 functional options; A07 useful zero value; A08 constructor validation; A09 defined types/aliases; A10 struct embedding; A11 delegation; A12 comma-ok; A13 error wrapping; A14 deferred cleanup; A15 custom serialization; A16 generics.
- [x] Với từng ID, viết coding acceptance tests, starter, reference solution và hai bài tập có đáp án phân tích.
- [x] Chạy `GOWORK=off go vet ./...` và `GOWORK=off go test -race ./...` trong module.

## Task 2: Go project engineering

**Files:** `02-go-project/{README.md,go.mod,lessons/,answers/,labs/,exercises/}`.

**Interfaces:** B01–B13; cùng contract với Task 1, không imports chéo module.

- [x] B01 package boundaries; B02 composition root/DI; B03 configuration; B04 error contracts; B05 lifecycle/shutdown; B06 concurrency; B07 deterministic tests; B08 quality gates; B09 dependencies/repeatable builds; B10 SQL/pools/migrations/transactions; B11 health/observability; B12 benchmarks/profiling/fuzzing; B13 developer experience/docs.
- [x] Với từng ID, cung cấp code runnable hoặc mô hình rõ giới hạn, coding exercise, reasoning exercise, answer và behavior tests.
- [x] Ghi rõ PostgreSQL integration prerequisites; không báo SQL integration đã chạy trong stdlib simulation.
- [x] Chạy vet, tests và race tests.

## Task 3: Architecture và shared data

**Files:** `03-architecture/{README.md,go.mod,lessons/,answers/,labs/,exercises/}`.

**Interfaces:** C01–C19; cùng contract với Task 1, không imports chéo module.

- [x] C01 control/data plane; C02 descriptors/self-registration/contracts; C03 ports/adapters/anti-corruption layer; C04 tenant/capability routing; C05 identity/trust/AuthN/AuthZ; C06 server-side session/refresh coordination; C07 bounded fan-out/partial success; C08 resilience; C09 telemetry/backpressure; C10 strangler migration; C11 realtime lifecycle; C12 boundary/contract testing.
- [x] C13 shared loader/projection; C14 TTL/LRU/shared cache; C15 request coalescing/distributed leases; C16 caller/shared-work contexts; C17 typed/raw fidelity; C18 structured upstream errors/semantic retry; C19 functional core/imperative shell/legacy semantics.
- [x] Với từng ID, cung cấp mô phỏng stdlib chạy được và nêu rõ điều gì cần kiểm chứng thêm trên infrastructure thật.
- [x] Chạy vet, tests và race tests.

## Task 4: Navigation, practice workflow và coverage

**Files:** `README.md`, `GLOSSARY.md`, `COVERAGE.md`, `LABS.md`, `CAPSTONE.md`, `curriculum.json`, `Makefile`, `scripts/check_course.py`.

**Interfaces:** Root documents chỉ dùng relative links trong pack hoặc links thật đến source Maestro; checker tiêu thụ IDs/titles trong curriculum JSON.

- [x] Tạo index đủ 48 IDs, dependencies giữa các phần và learning routes.
- [x] Viết glossary, cách chạy labs/starters/solutions, capstone có acceptance criteria và answer guide.
- [x] Tạo checker cho files bắt buộc, local links, code fences, curriculum completeness và starter/test layout.
- [x] Tạo Make targets để kiểm tra nội dung và chạy tất cả modules với `GOWORK=off`.

## Task 5: Review và verification

- [x] Review nội dung: từng bài có theory, sample, hai exercises và đầy đủ answers; không có lời hứa về integration chưa chạy.
- [x] Kiểm tra default solutions: formatting, vet, tests, race tests.
- [x] Kiểm tra starter acceptance suites fail có ý nghĩa; không lẫn lỗi compile với bài chưa làm.
- [x] Sửa links, commands, teaching errors và flaky tests được phát hiện.
- [x] Ghi kết quả thật vào `VERIFICATION.md`; đánh dấu checklist hoàn tất theo evidence và báo đường dẫn entry point.
