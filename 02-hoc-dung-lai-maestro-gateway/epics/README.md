# Từ đề bài đến 8 epic dựng Maestro

Trước khi bắt đầu dựng, đọc [6 bài hiểu hệ thống](../hieu-he-thong/README.md) để biết actor, system boundaries, read/write flows, ownership và runtime. Các epic bên dưới giải thích cách biến yêu cầu thành việc triển khai.

[Mục lục phần 02](../README.md) · [Đề bài dự án](../DE-BAI-DU-AN.md) · [Tra cứu 40 session](../LO-TRINH-40-SESSION.md)

## Cách đọc

Đọc đề bài dự án một lần, sau đó theo thứ tự epic bên dưới. Mỗi epic là một bài giảng hoàn chỉnh: người hướng dẫn phân tích yêu cầu, chốt phạm vi, chia việc, so phương án và đưa plan tới các session có code. Bạn được xem lời giải ngay; tự triển khai là tùy chọn.

Các mã E01, E02… và acceptance criteria trong thư mục này là mã quản lý nội dung khóa học. Chúng không phải Jira epic hoặc cam kết của khách hàng. Các con số/chính sách ghi là “bản học” chỉ có hiệu lực trong ví dụ đó.

## Vì sao chia thành các epic này?

Ta chia theo khả năng cần đạt và loại rủi ro cần giải quyết. “Cache”, “gRPC”, “Redis” là phương tiện nằm trong kế hoạch của epic. Chúng chưa tự nói được ai cần kết quả gì.

| Epic và requirement dẫn dắt | Sessions | Phụ thuộc | Kết quả có thể quan sát |
| --- | --- | --- | --- |
| [E01 — Tra cứu đúng thiết bị](01-tra-cuu-thiet-bi.md) | 001–006 | Đề bài | Đọc đúng device theo tenant trong boundary giả lập |
| [E02 — Provider chậm/lỗi và tải đồng thời](02-provider-va-do-tin-cay.md) | 007–016 | E01 | Request có giới hạn, cache đúng scope, shutdown có kiểm soát; snapshot HTTP |
| [E03 — Nhiều service qua gateway chung](03-gateway-va-nhieu-service.md) | 017–024 | E02 | Contract gRPC/HTTP, registration, xDS và bridge foundation |
| [E04 — Người dùng thật và quyền truy cập](04-danh-tinh-va-phan-quyen.md) | 025–029 | E03 | Login, session, logout/refresh và quyết định quyền có kiểm chứng |
| [E05 — Dữ liệu bền vững và nhất quán](05-du-lieu-va-tich-hop.md) | 030–032 | E04 | Repository tenant-scoped, transaction và mốc ghép identity/data |
| [E06 — Thêm nghiệp vụ và giữ contract](06-nghiep-vu-va-migration.md) | 033–034 | E03–E05 | Một module/operation có boundary rõ, fanout và parity policy |
| [E07 — Thao tác dài và realtime](07-action-va-realtime.md) | 035–036 | E05–E06 | Action có trạng thái, retry có quy tắc và subscription có owner |
| [E08 — Đưa vào vận hành và nghiệm thu](08-van-hanh-va-nghiem-thu.md) | 037–040 | E01–E07 | Telemetry, packaging/rollout plan và bảng bằng chứng acceptance |

Giữ thứ tự session cũ để code và milestone không bị lệch. Epic là trục giải thích được bổ sung; không biến các lab độc lập thành các file có thể nối vào nhau. [Cách ghép](../CACH-GHEP-CAC-MILESTONE.md) chỉ rõ nơi lấy source tổng hợp.

## Một ví dụ cách chia từ epic xuống task

**Epic:** nhân viên xem đúng thiết bị của tenant mình. **Story đầu:** đọc device đã biết ID. Từ story này ta cần contract đủ nhỏ, kiểm tra input/kết quả, một dependency cung cấp dữ liệu, HTTP boundary và test lỗi. Ta chia task theo những kết quả đó vì từng phần có tiêu chí kiểm chứng riêng.

Sau khi luồng một provider rõ, thêm tenant thứ hai để thấy nhu cầu cấu hình chọn provider. Khi nguồn dữ liệu chậm, mở E02 để thêm timeout/cache theo điều kiện. Khi có nhiều backend, mở E03. Cách chia này giải thích dependency giữa các việc; không phải checklist “tạo hết folder rồi mới biết app làm gì”.

## Bản đồ các quyết định quan trọng

| Requirement/ràng buộc | Quyết định được giảng | Khi nào cần xem lại? |
| --- | --- | --- |
| Nhiều nguồn dữ liệu | Model/capability và adapter theo chức năng | Contract cần giữ nguyên provider payload thay vì normalize |
| Nhiều tổ chức | Tenant scope và trusted identity | Resource còn có scope account/device/permission nhỏ hơn tenant |
| Nguồn chậm, nhiều caller đọc cùng dữ liệu | Timeout, cache và singleflight có ownership | Dữ liệu không được phép stale hoặc từng caller có quyền khác nhau |
| HTTP bên ngoài, gRPC bên trong | Transcoding và descriptor | Chỉ một service nhỏ thì HTTP trực tiếp có thể đủ |
| Route thay đổi theo service | Registry, snapshot và ACK/NACK | Cấu hình tĩnh đã đáp ứng nhu cầu vận hành |
| Browser login và nhiều replica | Session server-side và shared state | Threat model, availability hoặc policy revocation thay đổi |
| Thao tác dài có retry | Action state, idempotency, outbox | Provider không hỗ trợ deduplication; phải xử lý kết quả không chắc chắn |

Trade-off cụ thể và plan nằm trong từng epic, không yêu cầu bạn tự chọn trước khi được giải thích. Với câu hỏi chưa có dữ kiện sản phẩm, bài sẽ chốt một giả định để học và chỉ ra hậu quả nếu giả định khác.

## Đánh giá đã hiểu tới đâu

Bạn có thể chỉ đọc xuyên suốt. Nếu muốn kiểm tra hiểu bài, thử giải thích một quyết định theo bốn ý: requirement nào dẫn tới nó, phương án thay thế là gì, chi phí chấp nhận là gì, bằng chứng nào cho thấy quyết định đang hoạt động. Không bắt buộc tự code hoặc làm bài trước khi mở phần hướng dẫn.

**Bắt đầu:** [E01 — Tra cứu đúng thiết bị](01-tra-cuu-thiet-bi.md).
