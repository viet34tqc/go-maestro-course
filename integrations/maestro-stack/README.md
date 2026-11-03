# Actual technology integrations — optional public module

Module `example.com/go-maestro/integrations/stack`, Go 1.25.0. No private Maestro imports. This is separate from the default stdlib track. All dependencies are pinned; transitive pins match public versions present in the local cache. The initial go.sum was seeded from existing public checksums then reduced with go mod tidy; module downloads were disabled. No GOSUMDB bypass is needed.

```sh
cd integrations/maestro-stack
GOWORK=off GOCACHE=/tmp/go-maestro-course-cache GOTOOLCHAIN=local GOPROXY=off go test -race -count=1 -v ./...
GOWORK=off GOCACHE=/tmp/go-maestro-course-cache GOTOOLCHAIN=local GOPROXY=off go vet ./...
```

A fresh machine needs dependencies downloaded once (`go mod download` with network access). On this machine all tests passed from cached dependencies. WebSocket httptest and miniredis open loopback sockets; the restricted sandbox required escalation solely to run those local servers. No external provider, cluster or private service is contacted.

| Test | Real API exercised | Limit |
|---|---|---|
| TestGeneratedOptionalPresenceAndEnum | generated pb/stack.pb.go, optional pointer/presence, enum ProtoJSON | generated messages; custom gRPC plugin output remains a recipe |
| TestProtobufPresenceAndProtoJSON | compiled FileDescriptorSet, dynamicpb, protojson, Timestamp, Struct | dynamic messages complement checked-in generated message API tests |
| TestGRPCRegistrationMetadataAndStatus | grpc.Server, official generated health client/server, bufconn, metadata, interceptors, status codes | metadata presence is test transport behavior, **not authentication**; no TLS/DNS/Envoy |
| TestGorillaUpgradeOriginAndRoundtrip | real HTTP upgrade, origin rejection, WebSocket framing/read/write | no session auth, multi-replica broadcast or heartbeat integration |
| TestRedisAtomicConsumeAndTTL | go-redis GETDEL and TTL via miniredis Redis protocol | emulator, no real Redis durability/failover/cluster |
| TestOIDCInputsRejectBeforeNetwork / TestOIDCAuthorizationParameters | compiled go-oidc/oauth2 boundary, PKCE S256/state/nonce URL parameters, early rejects | no live discovery, signed token/JWKS/refresh/logout provider integration |
| TestOTelPropagationAndPrometheusRegistry | OTel SDK in-memory exporter + W3C propagation, Prometheus registry/CounterVec | no collector, scrape server or backend storage |

`testdata/stack.pb` is a real descriptor compiled with protoc 34.1 from [stack.proto](../../04-maestro-stack/assets/stack.proto), with public google/api and well-known imports. Verify tool version for regeneration; the recorded command was:

```sh
protoc -I ../../04-maestro-stack/assets -I /home/viet/apps/maestro-api-gateway/third_party --include_imports --include_source_info --descriptor_set_out=testdata/stack.pb ../../04-maestro-stack/assets/stack.proto
```

The absolute include directory is local read-only source of public .proto dependencies. On another machine replace it with downloaded Google APIs + Protobuf include roots. [Codegen recipe](../../04-maestro-stack/assets/codegen.md) shows Go plugins separately. No generated files or imports are borrowed from private modules.

Not executed here: Envoy, Authorino, Keycloak/OIDC provider, Docker, Compose, GitLab pipelines and Kubernetes. Those remain explicit teaching artifacts. Do not infer production security, retry/delivery guarantees or deploy readiness from these library tests.

`pb/stack.pb.go` is actual output from protoc 34.1 + protoc-gen-go v1.36.12. Regenerate with the same include roots:

```sh
protoc -I ../../04-maestro-stack/assets -I /home/viet/apps/maestro-api-gateway/third_party --go_out=. --go_opt=module=example.com/go-maestro/integrations/stack ../../04-maestro-stack/assets/stack.proto
```

`oidc_boundary.go` is compiled library wiring with explicit configuration parameters and early error returns; `assets/oidc-wiring.go.txt` is an identical teaching copy. It requires a browser-bound, one-use pending state service before ExchangeVerified and a separate server-side session lifecycle after success. No auth token verification is hand-written.
