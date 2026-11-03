# Repo reading map — read-only snapshot 2026-11-03

| Directory | Start reading | Responsibility to verify |
|---|---|---|
| modules/core/broadband | pb/cpe_actions.proto → cmd/server/main.go | CPE/customer/WiFi/actions |
| modules/core/access | AGENTS.md → GLOSSARY.md → pb/status.proto | Access equipment APIs |
| modules/core/reporting | pb/reporting.proto → cmd/server/main.go | Reporting API |
| modules/core/techtoolbox | pb/techtoolbox.proto → cmd/server/main.go | Technician tools |
| modules/core/batchfw | pb/batchfw.proto → cmd/server/main.go | Batch firmware API |
| modules/infra/control | internal/xds/snapshot.go → cmd/server/main.go | Resource publication |
| modules/infra/user | internal/oidcclient → session → store | Identity/session lifecycle |
| modules/infra/admin | pb/rbac.proto → cmd/server/bootstrap.go | Administration APIs |
| modules/infra/broadcast | pb/broadcast.proto → cmd/server/main.go | Broadcast service |
| modules/infra/websocket | proxy.go → notification.go | Browser connections |
| modules/{core,infra}/pkg | callers before helper | Shared primitives |

Exercises read source only. `rg 'Register.*Server' modules/infra modules/core` discovers wiring. Inspect caller and test to establish actual behavior; a directory name is not proof of ownership for every failure. Read `apiSpecs` and `gateway/envoy.yaml` alongside proto when tracing HTTP traffic.
