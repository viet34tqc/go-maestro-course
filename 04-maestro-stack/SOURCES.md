# Primary sources — checked 2026-11-03

Lessons combine original explanations of their own labs with these primary API/protocol references. No infrastructure behavior is inferred from unit tests. Source URLs are intentionally explicit; dependency versions are pinned in each go.mod.

- D01: [Go modules](https://go.dev/doc/modules/managing-dependencies), local repository paths in repo-map.md (read-only inspection).
- D02: [Proto3 guide](https://protobuf.dev/programming-guides/proto3/), [field presence](https://protobuf.dev/programming-guides/field_presence/), [ProtoJSON](https://protobuf.dev/programming-guides/json/), [Go generated API](https://protobuf.dev/reference/go/go-generated/).
- D03: [gRPC Go tutorial](https://grpc.io/docs/languages/go/basics/), [interceptors](https://grpc.io/docs/guides/interceptors/), [status codes](https://grpc.io/docs/guides/status-codes/).
- D04: [Envoy gRPC JSON transcoder](https://www.envoyproxy.io/docs/envoy/latest/configuration/http/http_filters/grpc_json_transcoder_filter).
- D05: [AIP-151 long-running operations](https://google.aip.dev/151). Lab state machine is an original bounded example, not google.longrunning.Operation compatibility.
- D06: [Gorilla WebSocket API/concurrency/origin](https://pkg.go.dev/github.com/gorilla/websocket).
- D07: [Keycloak overview](https://www.keycloak.org/securing-apps/overview), [official adapter guidance](https://www.keycloak.org/securing-apps/javascript-adapter), [OAuth Security BCP RFC9700](https://www.rfc-editor.org/rfc/rfc9700.html), [go-oidc](https://pkg.go.dev/github.com/coreos/go-oidc/v3/oidc), [oauth2 PKCE APIs](https://pkg.go.dev/golang.org/x/oauth2), [Redis GETDEL](https://redis.io/docs/latest/commands/getdel/), [go-redis](https://pkg.go.dev/github.com/redis/go-redis/v9).
- D08: [Authorino features and API key authentication](https://docs.kuadrant.io/latest/authorino/docs/features/). AuthConfig is not deployed here; the CRD installed in a real cluster determines accepted schema.
- D09: [Go cipher.AEAD](https://pkg.go.dev/crypto/cipher#AEAD), [Go HTTP Cookie](https://pkg.go.dev/net/http#Cookie).
- D10: [Envoy xDS protocol](https://www.envoyproxy.io/docs/envoy/latest/api-docs/xds_protocol). ACK/NACK described separately from the local publication validator.
- D11: [OpenTelemetry Go instrumentation](https://opentelemetry.io/docs/languages/go/instrumentation/), [Prometheus label naming/cardinality](https://prometheus.io/docs/practices/naming/), [Prometheus client API](https://pkg.go.dev/github.com/prometheus/client_golang/prometheus), [slog](https://pkg.go.dev/log/slog).
- D12: [Docker multi-stage](https://docs.docker.com/build/building/multi-stage/), [GitLab CI syntax](https://docs.gitlab.com/ci/yaml/), [Kubernetes probes](https://kubernetes.io/docs/concepts/workloads/pods/probes/), [termination lifecycle](https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle/#pod-termination), [Kustomize](https://kubernetes.io/docs/tasks/manage-kubernetes-objects/kustomization/).

Actual library tests use APIs from the exact cached dependency versions, not an unpinned latest install. Online docs may describe newer releases; compile/test evidence below is the authority for snippets in the optional module. OIDC boundary is compiled and parameter/error-path tested; no Keycloak provider is started and no complete session security claim is made.
