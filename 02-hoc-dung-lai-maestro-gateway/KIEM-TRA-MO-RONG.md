# Kiểm tra phần mở rộng 017–040

> **Mốc auth 09/12/2026:** develop đã merge `0e676212` (MR !630). Envoy vẫn giữ; user service ext_authz thay Authorino/k3s. Đọc [thay đổi, lý do và trade-offs](THAY-DOI-AUTH-AUTHORINO-K3S.md). Ghi nhận kiểm tra cũ bên dưới giữ mốc lịch sử; lần cập nhật tài liệu này không chạy lại tests/deployment.

> Ghi chú về bố cục: bài tập và lời giải hiện đã gộp vào BAI-HOC.md của từng session. Các ghi nhận số file hoặc cấu trúc trước đây bên dưới là lịch sử kiểm tra; code được giữ nguyên khi gộp. Riêng script trích source đã được cập nhật theo bố cục mới.

[Mục lục](README.md) · [Foundation đã kiểm tra trước đó](KIEM-TRA.md) · [Cách ghép](CACH-GHEP-CAC-MILESTONE.md)

## Phạm vi bằng chứng ngày 2026-11-13

Đã trích source từ chính code blocks có tên file trong Markdown sang workspace kiểm tra riêng, rồi compile và chạy tests. Không cần private imports của Maestro. Các file source kiểm tra chỉ là artifact tạm; bản bàn giao vẫn chỉ có Markdown.

Môi trường: Go 1.26.5, Linux/amd64; protoc 34.1, protoc-gen-go 1.36.11, protoc-gen-go-grpc 1.6.2. Những version này ghi lại môi trường đã dùng, không khẳng định đây là version mới nhất. Dependencies được resolve từ cache có sẵn; máy mới cần tải chúng theo go.mod và giữ checksum verification mặc định.

## Đã thực thi

| Nhóm | Kiểm tra | Kết quả và giới hạn |
|---|---|---|
| 017–024 | Codegen; Go race tests từ source Markdown, gRPC/interceptors, descriptors, registration, snapshots và ADS ACK/NACK bằng test client | Pass. Client kiểm tra protocol không phải process Envoy |
| 023 | Workspace `go test -race -count=1 -timeout 60s ./... ./core/...` | Pass; module core compile, không có test riêng |
| Transport → foundation bridge | Source bridge từ milestone, generated gRPC API và HTTP foundation/provider fixtures | Race tests pass; không phải HTTP request qua Envoy thật |
| 025–029 | OAuth2/PKCE/state/nonce, JWT thật được ký trong local fixtures, realm allowlist, Redis sessions/refresh/logout, policy/ext_authz | Race tests pass; Redis dùng miniredis, không phải cluster Redis |
| 030 | Validate đầu vào và compile pgx adapter | Non-SQL test pass; test PostgreSQL Skip |
| 031 | Compile Goose/GORM/transaction implementation | Test PostgreSQL Skip vì không cấp DSN |
| 032 | Compile chương trình ghép; policy, snapshot authz/TLS, session → trusted gRPC → foundation provider/cache, logout và login transaction qua replicas | 6 top-level tests pass với race detector; SQL integration Skip |
| 033–040 | Business boundary, fanout/partial results, action/idempotency, WebSocket, OTel/Prometheus, dependency wait, drain và HTTP acceptance harness | Race tests pass; harness dùng fixtures, chưa phải deployed stack |
| Bộ đối chiếu HTTP | Hai HTTP fixture servers, so sánh response và kiểm tra negative cases | Race tests pass; không replay API production |
| Cấu hình | Parse 14 YAML blocks, render merged Compose identity/foundation profile và Kubernetes Kustomize | Pass về cấu trúc/rendering; không chứng minh image build hoặc runtime |
| Tài liệu | Đủ 40 session folders; mỗi folder có bài học/bài tập/lời giải; links nội bộ và format năm phần của bài học | Kiểm tra tự động trước bàn giao |

Lệnh Go thông thường khi kiểm tra là `go test -mod=mod -race -count=1 -timeout 60s ./...`; module workspace 023 dùng lệnh riêng trong bảng. Identity dùng thêm `-v` để ghi rõ Pass/Skip. Đã kiểm tra lại 24 session modules và module bridge từ Markdown, ngoài comparator riêng. Không cộng test bị Skip vào kết quả integration đã đạt.

Ở lần chuẩn bị kiểm tra offline cho 023, `go mod tidy` thử tải một dependency chỉ dùng bởi test của thư viện và không có trong cache. Lệnh workspace được cung cấp cho học viên không cần bước tidy đó; chạy đúng lệnh này đã pass. Đây không phải kết quả SQL/Envoy bị bỏ qua hoặc một test ứng dụng được sửa để pass.

## Chưa thực thi

Chưa chạy process Envoy để kiểm chứng transcoding, TLS, config ACK và request end-to-end. Chưa chạy browser login qua Keycloak thật, Authorino operator hoặc Redis failover. Chưa cấp PostgreSQL lab DSN nên chưa thực thi migrations/transaction/durability trên database thật trong đợt kiểm tra này.

Chưa pull/build/start container images, chưa deploy Kubernetes, chưa chạy load/recovery test trên một hệ thống được triển khai. Các templates và commands là hướng dẫn cho bước thực hành tiếp theo. Session 040 có local acceptance test; nó không thay cho các system checks trong milestone.

Không chạy parity trên 312 HTTP operations. [Inventory](PHAM-VI-VA-PARITY.md) là danh sách công việc cần đối chiếu cho bản học viên, không phải bằng chứng đã dựng đủ mọi behavior hiện tại.

## Khi người học có môi trường riêng

Chạy SQL tests bằng DSN của database học tập, rồi theo từng milestone để chạy Envoy và identity smoke. Ghi command, artifact version, expected/observed và log cho từng bước. Chỉ đánh dấu system tested hoặc parity verified sau khi đã chạy đúng boundary của bước đó; không suy từ compile, config rendering hoặc test fake sang runtime thật.
