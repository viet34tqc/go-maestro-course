# Được hướng dẫn dựng Maestro từ requirement đến triển khai

**Cập nhật develop 09/12/2026:** [Vì sao bỏ Authorino/k3s nhưng vẫn giữ Envoy?](THAY-DOI-AUTH-AUTHORINO-K3S.md) Bản merge `0e676212` thay phía trả lời ext_authz bằng user service; không bỏ gateway Envoy.

Phần 02 dạy cách bắt đầu khi được giao một dự án: hiểu nhu cầu, làm rõ requirement, chia epic/story/task, cân nhắc phương án, lên plan rồi dựng hệ thống từng bước. Người hướng dẫn trình bày cả suy luận và code; bạn có thể đọc lời giải ngay, thực hành là tùy chọn.

**Bắt đầu tại [6 bài hiểu hệ thống theo 5 nhóm kiến thức](hieu-he-thong/README.md).** Bạn sẽ đi từ business và actors tới system context, read/write flows, Domain Model và runtime trước khi đào sâu implementation.

Sau đó đọc [Đề bài dự án — Vì sao cần xây Maestro?](DE-BAI-DU-AN.md) và [Epic 01](epics/01-tra-cuu-thiet-bi.md) để học cách chuyển requirement thành plan/code.

## Hai cách đọc bổ sung cho nhau

- **Hiểu hệ thống đang có:** business → system context → UI/backend read flow → ownership/lifecycle → write/realtime flow → runtime. Các bài ở [hieu-he-thong](hieu-he-thong/README.md) nối toàn bộ hành trình, có code, bài tập và đáp án trong cùng file.
- **Học tự dựng hệ thống tương tự:** theo 8 epic và 40 sessions bên dưới; mỗi kỹ thuật có lý do, trade-off và source mẫu. Các lab không tự trở thành bản sao production.


## Lộ trình chính: 8 epic, 40 session

| Epic | Yêu cầu dẫn dắt | Bài triển khai |
| --- | --- | --- |
| [01 — Tra cứu đúng thiết bị](epics/01-tra-cuu-thiet-bi.md) | Nhân viên đọc thiết bị đúng scope từ nguồn phù hợp | 001–006 |
| [02 — Provider và độ tin cậy](epics/02-provider-va-do-tin-cay.md) | Provider chậm/lỗi và nhiều caller không làm request mất kiểm soát | 007–016 |
| [03 — Gateway và nhiều service](epics/03-gateway-va-nhieu-service.md) | Nhiều backend dùng chung cửa vào HTTP, cập nhật traffic config | 017–024 |
| [04 — Danh tính và phân quyền](epics/04-danh-tinh-va-phan-quyen.md) | Login/session/logout và quyền theo operation/resource | 025–029 |
| [05 — Dữ liệu và tích hợp](epics/05-du-lieu-va-tich-hop.md) | Lưu bền, cập nhật nhất quán, ghép identity với lookup | 030–032 |
| [06 — Nghiệp vụ và migration](epics/06-nghiep-vu-va-migration.md) | Thêm feature/gọi nhiều nguồn và giữ contract đã cam kết | 033–034 |
| [07 — Action và realtime](epics/07-action-va-realtime.md) | Theo dõi thao tác dài, retry và subscription có quy tắc | 035–036 |
| [08 — Vận hành và nghiệm thu](epics/08-van-hanh-va-nghiem-thu.md) | Biết bản nào đang chạy, lỗi ở đâu và đã kiểm chứng những gì | 037–040 |

Xem [cách phân rã dự án và dependency giữa các epic](epics/README.md). Khi cần một bài cụ thể, dùng [bản đồ 40 session theo requirement](LO-TRINH-40-SESSION.md).

## Một epic được dạy như thế nào?

1. Nhận requirement bằng ngôn ngữ người dùng hoặc đội vận hành.
2. Người hướng dẫn làm rõ điểm mơ hồ, chốt phạm vi và giả định cho bản học.
3. Chia thành story/task có dependency và acceptance criteria cụ thể.
4. So các phương án, giải thích lựa chọn và chi phí chấp nhận.
5. Đi theo plan tới session có implementation, test và cấu hình.
6. Đánh giá bằng chứng, giới hạn và yêu cầu mới dẫn sang epic tiếp theo.

Mỗi session có phần **0. Từ requirement đến bước triển khai này** để giữ mạch suy nghĩ, sau đó là kiến thức/cơ chế/ví dụ/trade-off. **Mục 6** là phạm vi triển khai và tiêu chí nghiệm thu; **mục 7** là hướng dẫn cùng code đầy đủ. Có thể mở mục 7 ngay. Câu hỏi tự kiểm là tùy chọn.

## Cách dùng các tài liệu hiện có

Đọc [chuẩn bị](CHUAN-BI.md) nếu muốn chạy code; chỉ đọc Markdown không cần cài môi trường. Khi gặp tên component chưa quen, mở [kiến trúc hệ thống Maestro](KIEN-TRUC-HE-THONG-MAESTRO.md). Khi cần source production và nguyên tắc cụ thể, xem [bộ tài liệu dịch](tai-lieu-maestro/README.md), [luồng bên trong Maestro](LUONG-BEN-TRONG-MAESTRO.md) và [liên hệ Maestro](LIEN-HE-MAESTRO.md).

Khóa học tổ chức lại requirement để giải thích hệ thống hiện có; đây không phải lịch sử quyết định hay nguyên văn epic khách hàng. Những chính sách/giá trị của lab được phân biệt với contract sản phẩm. Một số luồng normalize dữ liệu, một số phải giữ nguyên payload theo contract; không áp một mẫu cho mọi endpoint.

## Các mốc ghép source

| Mốc kỹ thuật giữ nguyên | Sessions | Source tổng hợp |
| --- | --- | --- |
| HTTP foundation | 001–016 | [Ứng dụng foundation](UNG-DUNG-HOAN-CHINH.md) |
| Transport/control plane | 017–024 | [Milestone transport và foundation bridge](MILESTONE-TRANSPORT.md) |
| Identity/data | 025–032 | [Milestone identity/data](sessions/032/MILESTONE-IDENTITY-DATA.md) |
| Business/vận hành | 033–040 | [Milestone system](MILESTONE-SYSTEM.md) |

Giữ 40 session và các code blocks để không làm lệch source/milestone. Các lab độc lập không phải các file nối tiếp của cùng một project. Theo [cách ghép milestone](CACH-GHEP-CAC-MILESTONE.md) để lấy đúng source; business workspace chưa tự phục vụ toàn bộ API production.

[Phạm vi và parity](PHAM-VI-VA-PARITY.md) ghi những phần cần đối chiếu. [Kiểm tra foundation](KIEM-TRA.md), [kiểm tra mở rộng](KIEM-TRA-MO-RONG.md) và [bộ đối chiếu HTTP](BO-DOI-CHIEU-HTTP.md) giữ bằng chứng/giới hạn của các kiểm chứng trước đó. Việc chỉnh tài liệu lần này không chạy lại application hoặc triển khai hệ thống.

**Đi tiếp:** [Hiểu hệ thống](hieu-he-thong/README.md) → [Đề bài dự án](DE-BAI-DU-AN.md) → [Epic 01](epics/01-tra-cuu-thiet-bi.md) → [Session 001](sessions/001/BAI-HOC.md).
