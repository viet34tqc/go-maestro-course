# Thử các libraries trong Maestro stack

Module riêng dùng public dependencies đã pin. Không import private Maestro code. Cần Go 1.25.0+ và tải dependencies lần đầu nếu máy chưa có cache. Bỏ GOPROXY=off khi cần cho phép Go tải từ network.

## Chạy tests

```sh
cd integrations/maestro-stack
GOWORK=off GOCACHE=/tmp/go-maestro-course-cache GOTOOLCHAIN=local GOPROXY=off go test -race -count=1 -v ./...
GOWORK=off GOCACHE=/tmp/go-maestro-course-cache GOTOOLCHAIN=local GOPROXY=off go vet ./...
```

Các HTTP/WebSocket/miniredis tests cần mở local socket. Không cần tài khoản provider hay Redis server.

| Test | Thử gì? | Chưa chứng minh điều gì? |
|---|---|---|
| Generated Protobuf / protojson | Optional fields, enum, Timestamp, Struct, JSON | Không chạy Envoy |
| gRPC bufconn | Registration, generated client, metadata, interceptor, status | Không có TLS/ingress; metadata chưa phải authentication |
| Gorilla WebSocket | Upgrade, Origin rejection, message roundtrip | Không có session auth hoặc broadcast nhiều replicas |
| go-redis + miniredis | GETDEL và TTL qua Redis protocol | Chưa có Redis thật, durability/failover/cluster |
| OTel + Prometheus | Trace propagation và registry/counters | Chưa có collector/scrape backend |
| OIDC helpers | Input validation, authorization URL với PKCE/state/nonce | Chưa có live login/token/refresh/logout |

## Protobuf được tạo thế nào?

Descriptor testdata/stack.pb và generated Go đi từ [stack.proto](../../04-maestro-stack/assets/stack.proto). Các versions/commands được ghi trong [stack verification](../../04-maestro-stack/VERIFICATION.md); [codegen guide](../../04-maestro-stack/assets/codegen.md) hướng dẫn tools.

```sh
protoc -I ../../04-maestro-stack/assets -I /home/viet/apps/maestro-api-gateway/third_party --include_imports --include_source_info --descriptor_set_out=testdata/stack.pb ../../04-maestro-stack/assets/stack.proto
```

Include path tuyệt đối dùng các public .proto imports trong checkout local. Ở máy khác, thay bằng thư mục Google APIs/Protobuf phù hợp. Không sửa generated files thủ công để thay schema.

Envoy, Authorino, Keycloak, CI và Kubernetes là artifacts để học, chưa được deploy trong suite này. [Verification](../../VERIFICATION.md) ghi chính xác phần đã chạy.
