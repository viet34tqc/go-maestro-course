# Track verification — 2026-11-03

Environment: Go 1.26.5 linux/amd64; module minimum Go 1.25.0. Commands used GOWORK=off, GOTOOLCHAIN=local and GOCACHE=/tmp/go-maestro-course-cache. Optional dependency resolution/testing used GOPROXY=off and public cached checksums; no GOSUMDB bypass.

- `gofmt` applied to labs/exercises; `go vet ./...` passed.
- `go test -race -count=1 ./...` passed all 12 reference packages.
- Every `go run ./labs/dNN` executed and matched its answer's predicted output, including randomized-key AES-GCM roundtrip.
- All 12 unchanged tagged starters fail at runtime with `exercise not implemented`, not compile errors.
- In an isolated temporary module, replacing starter source with full reference makes all 12 tagged acceptance suites pass. Production files and learner starters remain unchanged.
- protoc 34.1 compiled assets/stack.proto with imported descriptors into the optional module's checked-in testdata/stack.pb. protoc-gen-go v1.36.12 generated optional pb/stack.pb.go.
- Eleven YAML files parsed with PyYAML 6.0.1; `kubectl kustomize assets/deploy/overlays/local` rendered successfully. These checks do not validate Envoy or Authorino semantic schemas.
- `assets/server.go.txt` copied to /tmp as .go and built successfully with Go. Docker image/Compose were not started.
- Optional public integration module: `go vet ./...` and `go test -race -count=1 -v ./...` passed. WebSocket and miniredis required approved local-loopback sandbox escalation; no external service was contacted.

Not run: Envoy, Authorino, Keycloak, real Redis server/cluster, collector/scrape stack, Docker/Compose, GitLab CI or Kubernetes deployment. OIDC library configuration and PKCE URL/input error paths are tested; live JWT/JWKS, discovery, refresh rotation, session cookies and provider logout require separate integration. Default models make no protocol/security/distributed guarantees beyond stated acceptance. Local links point to course assets or read-only Maestro source.

Build-tag note: a green default test run does not grade exercise starters. Use `go test -tags exercise ./exercises/dNN` after implementing one. Never remove deny/malformed/race cases to obtain a pass.
