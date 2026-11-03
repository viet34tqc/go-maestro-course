# 04 — Maestro technology stack

12 bài D01–D12 đi vào technologies cụ thể sau ba tracks kiến trúc/Go. Module độc lập `example.com/go-maestro/stack`, Go 1.25.0, default labs chỉ standard library.

- [D01 — Đọc repository và phân định trách nhiệm](lessons/d01.md)
- [D02 — Protobuf, presence và ProtoJSON](lessons/d02.md)
- [D03 — gRPC registration, metadata và status errors](lessons/d03.md)
- [D04 — HTTP qua Envoy gRPC JSON transcoding](lessons/d04.md)
- [D05 — Async jobs, polling và batch partial success](lessons/d05.md)
- [D06 — WebSocket broadcast và vòng đời connection](lessons/d06.md)
- [D07 — OIDC Keycloak và Redis session boundary](lessons/d07.md)
- [D08 — AuthN, AuthZ, Authorino và trusted tenant](lessons/d08.md)
- [D09 — Authenticated encryption, cookies và secret redaction](lessons/d09.md)
- [D10 — Envoy xDS snapshots, filters và ACK/NACK](lessons/d10.md)
- [D11 — OpenTelemetry, slog và Prometheus RED](lessons/d11.md)
- [D12 — Codegen tới deploy, probes và graceful drain](lessons/d12.md)

Chạy từ thư mục này:

```sh
GOWORK=off GOCACHE=/tmp/go-maestro-course-cache GOTOOLCHAIN=local go test ./...
GOWORK=off GOCACHE=/tmp/go-maestro-course-cache GOTOOLCHAIN=local go vet ./...
GOWORK=off GOCACHE=/tmp/go-maestro-course-cache GOTOOLCHAIN=local go test -race ./...
GOWORK=off GOCACHE=/tmp/go-maestro-course-cache GOTOOLCHAIN=local go test -tags exercise ./exercises/d01
```

Starter có build tag `exercise`; lệnh cuối cố ý fail runtime trước khi làm bài. Mỗi đáp án chứa thân hàm hoàn chỉnh và link reference. Default tests không chấm starter. Predict output và debug có đáp án riêng ở mỗi bài.

Lab D09 dùng AES-GCM thật. Các lab khác là models stdlib của boundary, không phải implementations gRPC, Redis, WebSocket, Envoy hoặc OIDC. [Optional public module](../integrations/maestro-stack/README.md) chạy protobuf/protojson, gRPC bufconn, Gorilla WebSocket, go-redis/miniredis, OTel SDK và Prometheus library thật. Nó tách dependencies khỏi labs offline.

`assets/` chứa .proto, OpenAPI, Envoy, Authorino, OIDC library wiring, Docker/Compose/GitLab/Kustomize và operational notes. Các infrastructure recipes chưa được apply hoặc khởi chạy. Mẫu OIDC dùng provider/library verification; course không tự phát hoặc tự xác minh JWT. Các commands deploy là để đọc và thực hiện trong sandbox riêng khi đã cấu hình, không phải lệnh đã chạy trên Maestro.

[Verification và phạm vi](VERIFICATION.md), [primary sources](SOURCES.md).
