# Kết quả trước khi viết lại câu chữ

Đây là báo cáo cũ. Xem [kiểm tra hiện tại](VERIFICATION.md).

# Verification — bản mở rộng 2026-11-03

## Bản học liệu

**82 lessons**: A01–A26, B01–B25, C01–C19, D01–D12. Mỗi bài có lesson, answer, reference lab, compiling starter và tagged acceptance suite. 34 bài mới bổ sung output/debug exercises. [Crosswalk](OUTLINE-CROSSWALK.md) đối chiếu đủ 50 mục; [update notes](UPDATE-NOTES.md) mô tả phần thay đổi.

Bốn lesson modules và capstone dùng standard library với floor Go 1.25.0. Optional database module cần Go 1.25.7+ theo Goose đã pin; stack integration có dependencies riêng. **Thực chạy bằng Go 1.26.5 linux/amd64**, Python 3.12.3, CGO enabled. Không khẳng định đã kiểm chứng trên từng phiên bản floor. [Environment](verification/environment.txt).

## Checks đã chạy

Commands Go dùng `GOWORK=off GOTOOLCHAIN=local GOCACHE=/tmp/go-maestro-course-cache`. Dependency checks của modules optional dùng public cache với GOPROXY=off; không tắt checksum verification. HTTP/WebSocket/miniredis cần quyền mở loopback sockets; sandbox đã cho chạy tests ngoài restriction này.

| Check | Kết quả | Evidence |
|---|---|---|
| Python checker regressions | 9 pass | [check](verification/expansion-check.log) |
| Required files/headings, code fences, local links, 50-item crosswalk | Pass | [check](verification/expansion-check.log) |
| Go formatting, vet và default tests: bốn tracks + capstone | Pass | [check](verification/expansion-check.log) |
| Reference-transplant vào student packages trong bản sao tạm, gồm embed assets | 82/82 pass | [check](verification/expansion-check.log) |
| Fresh `-count=1 -race` trên bốn tracks + capstone | Pass | [race](verification/expansion-race.log) |
| Pristine tagged starters | 82/82 fail tại runtime như thiết kế, không build/setup errors | [starters](verification/expansion-exercises.log) |
| Main programs hoặc asserted Examples | 82/82 chạy thành công | [examples](verification/expansion-examples.log) |
| Capstone actual binary + local fixtures + SIGTERM cleanup | Pass, hai providers và unverified identity rejection | [smoke](verification/expansion-capstone-smoke.log) |
| PostgreSQL 17 actual disposable container + pgx/GORM/Goose | Pass với race; tenant queries/JOIN/not-found/canceled/rollback/concurrent replay/outbox rollback | [database tests](verification/expansion-db-tests.log) |
| Database CLI migrate/seed/query/write replay/Down/Up | Pass; container và volumes được cleanup | [CLI output](verification/expansion-db-cli.log), [commands](integrations/database/README.md) |
| Stack real libraries: Protobuf/protojson, gRPC bufconn, WebSocket, go-redis/miniredis, OTel/Prometheus, OIDC input/auth-URL helpers | 8 tests pass với race/vet | [stack race log](integrations/maestro-stack/verification-final.log) |
| Root `make integrations` không có DSN | YAML + 8 stack tests pass; PostgreSQL test **skip rõ ràng** | [integration target](verification/expansion-integrations.log) |
| Protobuf descriptor và generated Go | protoc 34.1 + protoc-gen-go 1.36.12 thực chạy | [stack verification](04-maestro-stack/VERIFICATION.md) |
| Deployment artifacts | 11 YAML parsed, Kustomize local overlay rendered, sample probe-server compiled | [stack verification](04-maestro-stack/VERIFICATION.md) |
| Preservation/review | 48 bài cũ và original starters giữ nguyên bytes; các findings trong review được xử lý | [preservation](verification/original-content-preservation.txt), [review](verification/expansion-review.md) |

`make integrations` có thể xanh khi PostgreSQL bị skip: **lần chạy có DSN** trong database-test log mới là evidence actual SQL. Redis test dùng miniredis emulator với Redis protocol thật, không phải Redis server/cluster thật. gRPC bufconn dùng protocol/library thật trong process, không đi qua Envoy/TLS.

## Tái hiện

Từ course root:

```sh
make check
make race
make examples
make exercise-contracts
make capstone
make integrations
```

`make exercise-contracts` chỉ dành cho starters nguyên bản; sau khi bạn implement, pass từng tagged suite là đúng. `make solutions` không ghi đè bài làm: copy cả module vào temporary directory, transplant reference code/assets, giữ acceptance tests và relocate package imports khi cần. Default tests xanh không chứng minh bạn đã làm xong exercises.

Để chạy PostgreSQL thực, làm theo [database README](integrations/database/README.md), thiết lập COURSE_DATABASE_DSN tới disposable DB rồi chạy test. [Capstone README](capstone/README.md) có manual commands và `python3 smoke_test.py` cho actual binary; helper dùng ports động, cleanup đúng processes nó tạo.

## Giới hạn

- Không deploy production Maestro. Production repositories chỉ đọc để đối chiếu; không tạo hoặc sửa course files trong repo.
- Chưa chạy Envoy, Authorino, Keycloak, real Redis cluster, collector/scrape backend, GitLab pipeline hoặc Kubernetes rollout. YAML parsing/Kustomize rendering không phải semantic validation của từng controller hoặc deployment evidence.
- OIDC helper tests không chứng minh live discovery/JWKS, issuer verification, callback/browser binding, cookie/refresh/logout integration. Không dùng fixture identity như authentication production.
- Optional database module build/test và go mod verify pass với pinned dependencies. Offline go mod tidy cần thêm upstream test-only dependencies chưa có trong cache; chưa xác nhận tidy trong môi trường network sạch. Xem [database README](integrations/database/README.md) cho prerequisites.
- Race tests chỉ kiểm tra paths đã chạy, không chứng minh absence of every race. Simulations không chứng minh durability/distributed guarantees. Capstone chưa có process-wide admission control; exercise yêu cầu bổ sung policy này.
- Link checker xác minh local files/fences, không kiểm chứng mọi remote URL hoặc mọi production behavior. Source links có thể cần cập nhật khi checkout thay đổi.

[Verification ban đầu](VERIFICATION-INITIAL.md) giữ evidence của 48 bài, gồm B12 benchmark/fuzz/profile; đó là historical report, không thay thế kết quả mở rộng ở trên.
