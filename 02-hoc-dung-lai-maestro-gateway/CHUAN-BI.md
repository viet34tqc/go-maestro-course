# Chuẩn bị và quy ước thực hành

> Mỗi session hiện gộp vào một BAI-HOC.md. Khi lấy source tổng hợp từ session, mở **7. Hướng dẫn triển khai và code đầy đủ** và chỉ chép các code blocks có tên file trong phần đó; không chép code mẫu hoặc starter của mục 6 (phạm vi triển khai). Source nằm trực tiếp trong milestone hoặc snapshot thì chép theo hướng dẫn của chính tài liệu ấy.

[Mục lục](README.md) · [Ứng dụng cuối](UNG-DUNG-HOAN-CHINH.md)

## Chuẩn bị cho chặng 001–016

Bạn nên biết biến, function, struct, interface, pointer, map/slice, error và test trong Go. Context, channel, mutex, WaitGroup và HTTP được giải thích khi xuất hiện; nếu chưa quen, hãy lần theo từng ví dụ nhỏ trước khi đọc code service cuối. Thời lượng gợi ý mỗi buổi 75–110 phút, có thể chia hai phiên đọc và viết/thử.

Ở chặng 001–016, không cần source Maestro, account AO/CloudCheck, Docker, Kubernetes, Redis hoặc credential thật. Fixtures là dữ liệu giáo dục và chỉ chạy local. Không đọc hoặc sửa .env của dự án hiện có để làm bài.

## Hai loại code ở chặng 001–016

| Phần | Mục đích | Cách dùng |
|---|---|---|
| Lab mỗi buổi | Làm rõ một cơ chế với implementation và tests đầy đủ | Tạo thư mục riêng, chép đúng ba file của lời giải |
| Snapshot cuối | Ghép các cơ chế thành một ứng dụng nhất quán | Chép toàn bộ file ở UNG-DUNG-HOAN-CHINH theo đúng đường dẫn |

Các lab 001–016 dùng package `solution` và chỉ standard library. Snapshot dùng package `gateway`; chương trình ở `cmd/gateway` và `cmd/fixtures` dùng package main. Không dùng file source của một lab như dependency của lab khác và không gom các type trùng tên vào một package. Integration map là chỉ dẫn về trách nhiệm, không phải hướng dẫn copy từng function vào source cuối.

## Cách chạy một lab

Tạo thư mục trống ở nơi thực hành của bạn. Chép `go.mod`, `solution.go`, `solution_test.go` từ lời giải tương ứng. Không chép dấu code fence vào file. Chặng 001–016 dùng Go 1.25 trở lên. HTTP examples sử dụng ServeMux với method/path patterns và PathValue. Không cần go.sum hoặc cài module ngoài:

```sh
GOWORK=off GOTOOLCHAIN=local go test -count=1 -race -timeout 30s ./...
```

Nếu toolchain/nền tảng không hỗ trợ race detector, bỏ `-race` để thử hành vi và ghi rõ giới hạn. Buổi 14 dùng httptest.NewServer nên cần quyền mở loopback socket; các bài HTTP recorder và custom RoundTripper không cần bind port. Không dừng process khác để chiếm port; fixtures cuối cho phép chọn port khác.

## Từ vựng theo tình huống

| Thuật ngữ | Cách hiểu trong khóa học |
|---|---|
| Port / adapter | Contract core cần / implementation nói chuyện với hệ ngoài |
| Trust boundary | Điểm chỉ nhận identity sau khi đã xác minh, không tin header client tự khai |
| Presence | Phân biệt chưa có giá trị với giá trị false/zero hợp lệ |
| Ownership | Trách nhiệm tạo, giữ và giải phóng dữ liệu/tài nguyên |
| Scoped key | Key có đủ tenant/provider/device để không trộn phạm vi |
| Coalescing / singleflight | Nhiều callers dùng chung công việc đang chạy |
| Shared-work context | Context owner dùng cho fetch chung, độc lập caller ngừng đợi |
| Drain | Dừng admission trước khi dọn công việc và tài nguyên |
| Composition root | Nơi tạo concrete dependencies và nối thành ứng dụng |
| Data plane / control plane | Xử lý traffic / cấp cấu hình điều khiển traffic |

## Nhịp học có người hướng dẫn

Đọc [đề bài dự án](DE-BAI-DU-AN.md), rồi [epic tương ứng](epics/README.md): người hướng dẫn làm mẫu requirement → phân tích → chia việc → trade-off → plan. Trong session, đọc mục 0 rồi theo giải thích và code đầy đủ ở mục 7 ngay. Mục 6 liệt kê phạm vi/tiêu chí để theo dõi; không bắt buộc tự làm trước. Khi muốn chạy, lấy đúng source của lab/milestone; khi chỉ đọc, lần theo một acceptance case xuyên input, nhánh xử lý và assertion.

Trước buổi 16, bạn nên nói được năm câu: tenant đến từ đâu; key gồm những gì; caller hủy thì ai dừng; ai đóng response body; sau BeginDrain điều gì còn được phép hoàn tất. Nếu chưa rõ, quay lại lab tương ứng thay vì chép snapshot lớn hơn.


## Chuẩn bị cho phần mở rộng 017–040

Chỉ đọc Markdown thì không cần cài thêm. Khi muốn thực hành, xem go.mod và hướng dẫn của từng session. Phần mở rộng dùng thư viện thật cho gRPC, xDS, OIDC, Redis, PostgreSQL và observability; không còn giới hạn ở standard library. Máy mới cần tải dependencies bằng Go modules.

Dùng Go **1.25.7 trở lên** cho toàn bộ phần mở rộng. Bản kiểm tra của tài liệu dùng Go 1.26.5 trên Linux; đây là phiên bản đã dùng để chạy test, không phải lời khẳng định phiên bản mới nhất.

| Phần | Cần gì để chạy tests/code? | Chỉ cần khi kiểm tra runtime |
|---|---|---|
| 017–024 | Go, protoc, protoc-gen-go, protoc-gen-go-grpc; codegen theo transport milestone | Envoy binary/container để thử transcoding/xDS end-to-end |
| 025–029 | Go; local test fixtures cho JWT/JWKS, Redis/session và authz | Keycloak/OIDC issuer, Redis, TLS để thử browser login thật |
| 030–032 | Go; transport generated source và sibling modules cho 032 | PostgreSQL lab + DSN để chạy SQL tests; Redis/certificate và Envoy cho runtime ghép |
| 033–037 | Go và các modules ghi trong lời giải; local test sockets | Provider/streaming/telemetry runtime khi ghép cả hệ thống |
| 038–040 | Go cho component tests; Docker/kubectl để kiểm tra templates | Chủ động dựng Compose/Kubernetes, rồi chạy acceptance/load/recovery |

Protoc plugins và lệnh generation có version cụ thể trong [transport milestone](MILESTONE-TRANSPORT.md). Dependencies có version trong từng go.mod. Generated files không được thay bằng struct tự viết. Với lab nhiều module 023, chạy đúng lệnh workspace của lời giải.

Các SQL tests có thể Skip khi không có `COURSE_DATABASE_DSN`. Chỉ trỏ DSN tới database học tập riêng vì test có migrations và ghi dữ liệu. Test không tự khởi động container, không dùng database hoặc .env của project đang làm việc.

Lắp source theo [CACH-GHEP-CAC-MILESTONE.md](CACH-GHEP-CAC-MILESTONE.md). Các buổi độc lập có thể trùng tên type/function; dùng snapshot tổng hợp khi ghép, không chép các lab lên nhau.
