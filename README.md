# Học Go, backend và dựng Maestro Gateway

Bộ học có hai phần trong cùng một folder. Tất cả tài liệu, code mẫu, bài tập và code lời giải đều nằm trong Markdown.

## 1. Lý thuyết kỹ thuật

Mở [Go, backend engineering và system design](01-ly-thuyet-ky-thuat/README.md).

Phần này đi từ cách Go hoạt động tới cách tổ chức backend và lựa chọn architecture. Các ví dụ độc lập với repository của sản phẩm; bạn có thể dùng kiến thức cho API services, workers, integration services hoặc hệ thống khác.

Có 92 sessions, sắp theo prerequisites. Mỗi session chỉ có một `BAI-HOC.md`, gồm lý thuyết, code mẫu, Exercises và Solutions. [Session đầu tiên](01-ly-thuyet-ky-thuat/sessions/001/BAI-HOC.md) bắt đầu từ syntax và scope; nhóm system design bắt đầu ở [session 083](01-ly-thuyet-ky-thuat/sessions/083/BAI-HOC.md).

## 2. Được hướng dẫn dựng Maestro từ requirement đến triển khai

**Muốn hiểu hệ thống trước:** đọc [6 bài Business → Context → Flow → Domain → Runtime](02-hoc-dung-lai-maestro-gateway/hieu-he-thong/README.md). Các bài nối frontend, Maestro và AO trong cùng một use case, trước khi đi vào các kỹ thuật Go.

Bắt đầu từ [đề bài toàn dự án](02-hoc-dung-lai-maestro-gateway/DE-BAI-DU-AN.md), sau đó theo [8 epic](02-hoc-dung-lai-maestro-gateway/epics/README.md). Người hướng dẫn phân tích requirement, làm rõ phạm vi, chia story/task, so phương án/trade-off, lên plan rồi dẫn tới code và nghiệm thu.

Phần này giữ **40 session** có implementation/test/config để đọc ngay; tự code là tùy chọn. Mỗi session có phần nối requirement với quyết định hiện tại. Xem [mục lục phần 02](02-hoc-dung-lai-maestro-gateway/README.md), [bản đồ 40 session](02-hoc-dung-lai-maestro-gateway/LO-TRINH-40-SESSION.md) và [cách ghép milestone](02-hoc-dung-lai-maestro-gateway/CACH-GHEP-CAC-MILESTONE.md).

[Kiến trúc hệ thống](02-hoc-dung-lai-maestro-gateway/KIEN-TRUC-HE-THONG-MAESTRO.md), [tài liệu dịch](02-hoc-dung-lai-maestro-gateway/tai-lieu-maestro/README.md) và [scope/parity](02-hoc-dung-lai-maestro-gateway/PHAM-VI-VA-PARITY.md) dùng để đối chiếu. Requirement học tập được biên soạn lại từ hệ hiện có, không đại diện lịch sử yêu cầu gốc. Các lab/mốc chưa phải bản thay thế đầy đủ Maestro production.

## Cách đọc phần 01 và phần 02

**Phần 02:** theo đề bài → epic → session. Mở mục 7 (hướng dẫn/code) ngay khi muốn; mục 6 là phạm vi triển khai để theo dõi.

**Phần 01** giữ cách học lý thuyết hiện tại:

1. Đọc Learning objectives để biết mình cần hiểu gì.
2. Đọc Fundamental concepts và Mental model, rồi tự kể lại cơ chế bằng lời của mình.
3. Theo dõi code ở Worked examples; thử dự đoán kết quả trước khi xem giải thích.
4. Đọc Why & Trade-offs để hiểu khi nào cách làm này phù hợp.
5. Làm bài tập, sau đó mở mục Solutions ngay trong session ấy để đối chiếu code và cách suy nghĩ.

Mỗi session là một đơn vị kiến thức, không bắt buộc hoàn thành trong một ngày. Nếu chưa có thời gian thực hành, bạn có thể đọc toàn bộ bằng Markdown. Khi muốn chạy code, tự tạo thư mục thực hành theo hướng dẫn trong bài; không cần dựng môi trường của repository đang làm việc.


Mỗi session dùng một file BAI-HOC.md. Phần 01 giữ Exercises/Solutions; phần 02 dùng “Phạm vi triển khai và tiêu chí nghiệm thu” / “Hướng dẫn triển khai và code đầy đủ”. Khi chạy code, chỉ lấy named code blocks ở mục 7 của đúng session; các ví dụ/starter trước đó có thể chưa đủ. Các snapshot và milestone giữ source tổng hợp riêng.


## Luồng xử lý bên trong Maestro

Đọc [bản đồ và 10 bài flow Maestro](02-hoc-dung-lai-maestro-gateway/LUONG-BEN-TRONG-MAESTRO.md). Các bài nằm cùng phần dựng Maestro, gồm sơ đồ, code thật inline, logic xử lý và lý do thiết kế.


Cập nhật 09/12/2026: [Auth chuyển vào user service, Envoy vẫn giữ](02-hoc-dung-lai-maestro-gateway/THAY-DOI-AUTH-AUTHORINO-K3S.md). Đã merge develop tại 0e676212; tài liệu phân biệt lý do ghi trong commit với trade-offs suy từ implementation.
