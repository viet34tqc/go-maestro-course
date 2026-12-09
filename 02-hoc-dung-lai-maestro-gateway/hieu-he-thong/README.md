# Hiểu Maestro theo 5 nhóm kiến thức

**Cập nhật develop 09/12/2026:** [Vì sao bỏ Authorino/k3s nhưng vẫn giữ Envoy?](../THAY-DOI-AUTH-AUTHORINO-K3S.md) Bản merge `0e676212` thay phía trả lời ext_authz bằng user service; không bỏ gateway Envoy.

[Mục lục phần Maestro](../README.md) · [Đề bài dự án](../DE-BAI-DU-AN.md) · [Bản đồ 40 session](../LO-TRINH-40-SESSION.md)

Phần này giúp bạn hình dung hệ thống trước khi học cách dựng từng thành phần. Sáu bài dùng chung tình huống Tech Toolbox: nhân viên load một thiết bị, xem Data Tree, giữ data session và nhận metric updates. Read flow và write flow tách thành hai bài để dễ theo dõi.

Bạn có thể đọc trọn bài cùng code và đáp án mà không chạy môi trường. Những ví dụ từ source là đoạn để đọc, không phải project độc lập. Chạy production hoặc dùng credentials thật không phải điều kiện của bài học.

## Thứ tự đọc

| Nhóm yêu cầu | Bài học | Sau bài phải trả lời được |
|---|---|---|
| 1. Business Understanding | [01 — Công việc và kết quả nghiệp vụ](01-business.md) | Ai làm gì, vì sao cần Maestro, kết quả hữu ích là gì? |
| 2. System Context | [02 — Thành phần và ranh giới](02-system-context.md) | Ai sở hữu trách nhiệm; đâu là process, network hop, storage và provider? |
| 3. End-to-End Flow: read | [03 — Data Tree từ UI tới AO và trở về](03-read-flow.md) | Route, component, query, RPC, response, loading/error/cache hoạt động ra sao? |
| 4. Domain Model & Data Flow | [04 — Identity, ownership, quan hệ và lifecycle](04-domain-data.md) | Dữ liệu nào thuộc ai; ai được đổi; bản sao nào có thể stale? |
| 3. End-to-End Flow: write/realtime | [05 — Load, register, poll, keep-alive và cleanup](05-write-flow.md) | Khi nào side effect xảy ra, khi nào UI ready, retry/abort có nghĩa gì? |
| 5. Runtime & Operations | [06 — Startup, chẩn đoán lỗi, scaling và shutdown](06-runtime-operations.md) | Chương trình chạy bằng config nào, quan sát ở đâu, failure lan ra sao? |

Mỗi bài có Learning objectives, Fundamental concepts, Mental model, Worked examples, Why & Trade-offs, bài tập và đáp án. Tự làm là tùy chọn. Quan trọng là giải thích được request/dữ liệu đi đâu và vì sao.

## Nối sang phần kỹ thuật hiện có

| Nhu cầu học sâu | Đọc tiếp |
|---|---|
| Struct, interface, adapter và tenant scope | Sessions 001–008; flow backend 03–05 |
| Timeout, errors, cache và cancellation | Sessions 007–014; flow backend 05/08 |
| Envoy, Protobuf/gRPC, registration và xDS | Sessions 015–024; flow backend 01/02 |
| Identity, session và policy | Sessions 025–029/032; flow backend 06 |
| Database, transaction, migration và ownership | Sessions 030–032; flow backend 08/09 |
| Business modules, fanout và async/realtime | Sessions 033–036; flow backend 07/09/10 |
| Telemetry, packaging, probes và acceptance | Sessions 037–040; Epic 08 |

[Bản đồ session](../LO-TRINH-40-SESSION.md) dẫn tới từng bài; [10 flow backend](../LUONG-BEN-TRONG-MAESTRO.md) đi sâu từng hàm.

## Phạm vi cần giữ rõ

Đây là một use case thực tế để học các boundary, không phải tuyên bố Tech Toolbox bao phủ mọi nghiệp vụ broadband/access/reporting/batchfw/admin. Actor nghiệp vụ không tự tương đương role policy. Conceptual relationship diagram không phải schema database. Data Tree read, data session write và notification stream có lifecycle riêng.

Nội dung được đối chiếu source local ngày **02/12/2026**. Chưa chạy browser, provider, database, Envoy hoặc deployment để chứng minh các luồng này end-to-end. [Ghi nhận đối chiếu](KIEM-TRA.md) nêu chính xác phần đã kiểm tra. Source hiện tại không chứng minh lịch sử quyết định gốc hay thông số production; chỗ thiếu evidence được ghi là giới hạn hoặc câu hỏi cần tìm tiếp.
