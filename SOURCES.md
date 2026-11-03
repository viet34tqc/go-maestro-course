# Sources và source-grounding

## Nguồn kỹ thuật chính thức

- [Go specification](https://go.dev/ref/spec): language semantics, method sets, types, generics.
- [Effective Go](https://go.dev/doc/effective_go): idioms và composition.
- [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments): interfaces, contexts, naming.
- [Go modules](https://go.dev/doc/modules/managing-dependencies): module metadata và dependency management.
- [Go testing](https://pkg.go.dev/testing), [race detector](https://go.dev/doc/articles/race_detector), [diagnostics](https://go.dev/doc/diagnostics), [fuzzing](https://go.dev/doc/tutorial/fuzz).
- [HTTP server lifecycle](https://pkg.go.dev/net/http#Server.Shutdown), [context](https://pkg.go.dev/context), [encoding/json](https://pkg.go.dev/encoding/json).
- [Envoy documentation](https://www.envoyproxy.io/docs/envoy/latest/): xDS, transcoding, filters và resilience.
- [Redis distributed locks](https://redis.io/docs/latest/develop/clients/patterns/distributed-locks/): token ownership, expiry và safety considerations.
- [OpenTelemetry context propagation](https://opentelemetry.io/docs/concepts/context-propagation/).
- [Kubernetes probes](https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes/).
- [PostgreSQL documentation](https://www.postgresql.org/docs/current/): SQL, transactions và locking.

Nguồn official hỗ trợ semantics và constraints. Quyết định nên chọn kỹ thuật nào còn phụ thuộc use case; phần lý do chọn trong lesson là phân tích thiết kế, không phải khẳng định lịch sử quyết định của nhóm Maestro.

## Source Maestro trên máy này

Checkout tham khảo: `/home/viet/apps/maestro-api-gateway`. Những links tuyệt đối đến checkout chỉ dùng để đọc source; bộ học liệu không được tạo trong repo.

Nếu di chuyển course sang máy khác, các links nội bộ course vẫn giữ nguyên. Với source Maestro, clone/cung cấp checkout tại vị trí phù hợp rồi tìm theo phần path sau `maestro-api-gateway/` hoặc cập nhật prefix links. Không cần checkout Maestro để chạy offline labs.

Source-grounding thực hiện tại thời điểm biên soạn 2026-11-03. Repo tiếp tục thay đổi nên khi dùng một chi tiết như first-provider resolution, retry code hoặc TTL để quyết định behavior thực tế, đọc implementation hiện hành và tests tương ứng.

## Phạm vi verification

Link tới documentation không đồng nghĩa đã chạy công cụ trong documentation. [VERIFICATION.md](VERIFICATION.md) phân biệt code checks thật với optional integration steps chưa thực hiện.

## Nguồn cho phần mở rộng

Danh sách người học gửi được giữ nguyên ở [OUTLINE-SOURCE.txt](OUTLINE-SOURCE.txt); [crosswalk](OUTLINE-CROSSWALK.md) giải thích cách bao phủ từng mục. Mỗi lesson mới link primary documentation cho technology và actual local source khi có.

- [Go language specification](https://go.dev/ref/spec), [memory model](https://go.dev/ref/mem), [Effective Go](https://go.dev/doc/effective_go).
- [io](https://pkg.go.dev/io), [net/http](https://pkg.go.dev/net/http), [context](https://pkg.go.dev/context), [time](https://pkg.go.dev/time), [embed](https://pkg.go.dev/embed).
- [Go modules reference](https://go.dev/ref/mod), [workspace tutorial](https://go.dev/doc/tutorial/workspaces), [database/sql](https://pkg.go.dev/database/sql).
- [PostgreSQL documentation](https://www.postgresql.org/docs/current/), [GORM docs](https://gorm.io/docs/), [Goose upstream](https://github.com/pressly/goose).
- [Protobuf programming guide](https://protobuf.dev/programming-guides/proto3/), [Go gRPC basics](https://grpc.io/docs/languages/go/basics/), [Envoy transcoder](https://www.envoyproxy.io/docs/envoy/latest/configuration/http/http_filters/grpc_json_transcoder_filter).
- [Keycloak securing apps](https://www.keycloak.org/securing-apps/overview), [Authorino docs](https://docs.kuadrant.io/authorino/).
- [OpenTelemetry Go](https://opentelemetry.io/docs/languages/go/), [Prometheus Go client](https://github.com/prometheus/client_golang), [Kustomize](https://kubernetes.io/docs/tasks/manage-kubernetes-objects/kustomization/).

Library versions trong optional modules được pin trong go.mod/go.sum. Versions là những inputs của bản học liệu này, không có nghĩa luôn là latest. External docs có thể thay đổi; đối chiếu API với pinned module version khi làm bài.
