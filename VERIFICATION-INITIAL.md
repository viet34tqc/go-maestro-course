# Verification ban đầu — 48 bài — 2026-11-03

Tài liệu lưu lại quá trình biên soạn; bạn không cần đọc để học. Bắt đầu ở [lộ trình](LEARNING-PATH.md).

Historical report của bản trước mở rộng; xem [verification hiện tại](VERIFICATION.md) cho 82 bài.

## Bản học liệu được kiểm chứng

48 lessons, 48 answer files, 48 coding starters/acceptance suites và 48 reasoning exercises. Ba Go modules độc lập dùng standard library, floor `go 1.25.0`. Code thực chạy bằng **Go 1.26.5 linux/amd64**, CGO enabled; Python 3.12.3. Không khẳng định đã chạy bằng Go 1.25. [Environment](verification/environment.txt).

Source Maestro được tham khảo read-only tại revision `a86b60b2`; repo có thể thay đổi sau thời điểm biên soạn. Bộ học liệu được lưu ở `/home/viet/Desktop/go-maestro-course`, ngoài repo theo yêu cầu người học.

## Checks đã chạy

Các Go commands dùng `GOWORK=off GOTOOLCHAIN=local GOCACHE=/tmp/go-maestro-course-cache`.

| Check | Kết quả | Evidence |
|---|---|---|
| Python validator regression tests | 6 tests pass, gồm code spans chứa Go generics và real Markdown links | [check log](verification/check.log) |
| Cấu trúc 48 lessons/answers, required headings, local file links và code fences | Pass | [check log](verification/check.log) |
| Go formatting và vet trên ba modules | Pass | [check log](verification/check.log) |
| Default reference tests | Pass trên toàn bộ modules | [check log](verification/check.log) |
| Reference implementations áp vào exercise packages trong bản sao tạm | 48/48 acceptance suites pass | [check log](verification/check.log) |
| Fresh race tests với `-count=1 -race` | Pass | [race log](verification/race.log) |
| Pristine starter suites với tag `exercise` | 48/48 fail có ý nghĩa tại runtime; không build/setup failure | [exercise log](verification/exercises.log) |
| Main programs hoặc asserted Go Examples | 48/48 chạy thành công | [examples log](verification/examples.log) |
| B12 benchmark và CPU profile generation | Pass; số đo chỉ minh họa môi trường này | [benchmark log](verification/benchmark.log) |
| B12 fuzzing, 2 seconds, 2 workers | Pass | [fuzz log](verification/fuzz.log) |
| Phân tích CPU profile bằng pprof | Pass với đầy đủ environment và module cwd | [profile log](verification/profile.log) |
| Independent educational/code review | Không phát hiện findings cần sửa | [review record](verification/review.md) |

Root `make check` gồm docs, formatting, vet, default tests và reference-vs-acceptance checks. `make race` chủ động dùng `-count=1` để thực thi mới. Acceptance tests của starters cố ý đỏ đến khi người học làm bài; đây không phải lỗi của reference implementation. Checker solutions chỉ sửa bản copy tạm và relocate module-local import prefixes cần thiết cho Go internal packages.

## Commands tái hiện

Chạy từ root bộ học liệu:

```sh
make check
make race
make examples
make exercise-contracts
```

`make exercise-contracts` chỉ áp dụng khi starters còn nguyên bản; sau khi bạn giải bài tập, dùng tagged tests riêng cho các bài đã làm.

B12, chạy từ `02-go-project`:

```sh
GOWORK=off GOTOOLCHAIN=local GOCACHE=/tmp/go-maestro-course-cache go test ./labs/b12 -run '^$' -bench . -benchmem -benchtime=100ms -count=1 -cpuprofile /tmp/go-course-b12.cpu -o /tmp/go-course-b12.test
GOWORK=off GOTOOLCHAIN=local GOCACHE=/tmp/go-maestro-course-cache go tool pprof -top /tmp/go-course-b12.test /tmp/go-course-b12.cpu
GOWORK=off GOTOOLCHAIN=local GOCACHE=/tmp/go-maestro-course-cache go test ./labs/b12 -run '^$' -fuzz '^FuzzNormalize$' -fuzztime=2s -parallel=2
```

Timing, allocations và fuzz execution counts phụ thuộc máy, load và corpus; không phải performance target cho ứng dụng thực.

## Những gì không được suy ra từ kết quả này

- Chưa chạy infrastructure integration với PostgreSQL, Redis, Envoy/xDS, OIDC providers hoặc cloud APIs. Simulations không chứng minh durability, distributed atomicity, protocol compatibility hay production authentication/security.
- Không chạy external golangci-lint/govulncheck, Docker builds hoặc GitLab pipelines trên course. Những commands đó được dạy với prerequisites riêng; offline checks không cần cài chúng.
- Local link checker kiểm tra file tồn tại, không xác minh mọi remote URL, heading anchor hay mọi khẳng định về production semantics. Các attribution cụ thể phải được đọc lại khi checkout Maestro đổi.
- Race tests chỉ kiểm tra execution paths đã chạy. Không chứng minh absence of races cho mọi scheduling.
- Không sửa, build, test hay triển khai production Maestro như một phần của kiểm chứng course.
