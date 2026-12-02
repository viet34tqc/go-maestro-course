# Đề bài dự án — Vì sao cần xây Maestro?

Muốn nhìn một use case thực tế từ UI tới runtime trước khi dựng lại, đọc [lộ trình 5 nhóm](hieu-he-thong/README.md). Đề bài bên dưới chuyển nhu cầu thành các epic học tập; hai phần bổ sung cho nhau.

[Mục lục](README.md) · [Cách chia dự án thành 8 epic](epics/README.md) · [Epic 01](epics/01-tra-cuu-thiet-bi.md)

## 1. Đặt mình vào buổi nhận việc

Giả sử bạn được giao xây backend cho một ứng dụng hỗ trợ quản lý và chẩn đoán mạng. Khi khách hàng báo mạng có vấn đề, nhân viên hỗ trợ cần tìm đúng khách hàng/thiết bị, đọc thông tin cần thiết, thực hiện thao tác được cấp quyền và theo dõi kết quả. Đây là công việc của người sử dụng; họ không cần biết dữ liệu đang nằm trong AO, CloudCheck hay Expresse.

Các tổ chức dùng sản phẩm có thể sử dụng những hệ thống quản lý khác nhau. Ta gọi tổ chức sử dụng là **tenant**, hệ thống cung cấp một chức năng/dữ liệu là **provider**. Một tenant có thể được cấu hình nhiều provider; chọn một hay gọi nhiều nơi phụ thuộc chức năng và contract.

Maestro đứng giữa ứng dụng và các backend/provider: cung cấp API, xác định danh tính và quyền, chọn đúng nơi xử lý, chuyển đổi hoặc chuyển tiếp dữ liệu theo contract, hỗ trợ các luồng realtime và vận hành. Một số chức năng còn lưu dữ liệu riêng của Maestro. Gateway của sản phẩm gồm cả hạ tầng điều phối traffic và các service xử lý; một HTTP handler nhỏ mới là lát cắt đầu tiên để học.

**Mục tiêu của phần 02:** được dẫn dắt qua cách người triển khai chuyển câu chuyện này thành các quyết định, task, plan và code. Bạn có thể đọc toàn bộ lời giải ngay. Chạy code hay làm lại bài là lựa chọn để quan sát sâu hơn.

## 2. Tách điều đã biết, điều phải hỏi và quyết định của khóa học

| Loại thông tin | Nội dung | Cách sử dụng |
| --- | --- | --- |
| Có nguồn trong dự án | Nhiều tenant/provider; Envoy và control plane; core services; identity và authorization; API cũ và migration | Đọc [kiến trúc hiện có](KIEN-TRUC-HE-THONG-MAESTRO.md) và [tài liệu dịch](tai-lieu-maestro/README.md) khi đối chiếu |
| Cần làm rõ theo từng feature | Tìm bằng gì, field nào bắt buộc, ai được thao tác, lỗi nào cho phép trả một phần, thời hạn dữ liệu | Mỗi epic sẽ làm mẫu quá trình hỏi và chốt phạm vi |
| Quyết định để dạy | Bắt đầu với đọc một device; dùng fixture; tách 8 epic; các ví dụ timeout/cache/state machine | Là chính sách của bản học, cần đối chiếu trước khi dùng cho sản phẩm |

Đây là **requirement được biên soạn lại để học từ hệ thống và tài liệu hiện có**, không phải bản chép yêu cầu gốc của khách hàng hoặc lịch sử quyết định của tác giả Maestro. Khi dùng một chính sách giả định, bài học sẽ nói rõ. Số HTTP operations và phạm vi parity theo [inventory của khóa học](PHAM-VI-VA-PARITY.md), không coi con số đã khảo sát là số endpoint luôn đúng theo thời gian.

## 3. Sếp giao mục tiêu; kỹ sư phải làm rõ điều gì?

Giả sử yêu cầu đầu là: “Nhân viên hỗ trợ cần xem thông tin thiết bị của khách hàng.” Ta chưa thể suy ngay ra database, gRPC hay cache. Trước tiên phân tích:

| Câu hỏi cần hỏi | Vì sao ảnh hưởng cách triển khai | Quyết định cho bản học đầu |
| --- | --- | --- |
| Bước này tìm kiếm hay đọc thiết bị đã biết ID? | Search có pagination và nhiều kết quả; lookup có một target | Đọc một device theo ID để hoàn thành luồng nhỏ trước |
| Tenant nào, dữ liệu nằm ở đâu? | Cùng ID có thể mang nghĩa khác ở hai tổ chức | Có cấu hình ánh xạ tenant tới provider fixture |
| Field nào đủ cho người dùng? | Upstream có thể trả rất nhiều thông tin và có field chưa biết | Model nhỏ gồm ID, tên, online có presence |
| Khi không tìm thấy/lỗi thì làm gì? | Frontend phải phân biệt kết quả rỗng với hệ thống không trả lời | Lỗi có phân loại; không thay lỗi upstream bằng device rỗng |
| Ai được gọi? | Tenant do client tự khai không chứng minh quyền | Ban đầu chỉ mô phỏng trusted boundary; epic 04 mới ghép identity thật |
| Khi nào được xem là hoàn thành? | Compile không chứng minh request được phục vụ đúng | Có case đúng, thiếu input, dữ liệu trả nhầm, tenant sai và dependency lỗi |

Ta chọn lookup làm lát cắt đầu để học. Điều đó không khẳng định yêu cầu sản phẩm gốc chỉ có lookup hoặc endpoint mẫu giống endpoint production. Tính năng tìm kiếm thật được đối chiếu qua tài liệu provider và module tương ứng.

## 4. Từ nhu cầu đến backlog có thứ tự

Một **epic** mô tả một khả năng lớn có ích cho người dùng hoặc đội vận hành. Một **story/lát cắt** cho thấy một hành vi có thể quan sát được. Một **task** là việc kỹ thuật cần làm để hoàn thành hành vi đó. Tiêu chí nghiệm thu cho biết dựa vào đâu để chấp nhận kết quả.

Ví dụ: epic “Tra cứu đúng thiết bị” → lát cắt “BSPD đọc device A” → task xác định dữ liệu, gọi provider, cung cấp HTTP, xử lý lỗi → nghiệm thu “A trả đúng A; provider trả B thì bị từ chối”. Task “tạo interface” chỉ có lý do sau khi ta biết cần cô lập phần gọi provider để test và thay implementation.

Ta dùng thứ tự sau:

1. **Tra cứu đúng thiết bị:** có một hành vi xuyên qua các ranh giới nhỏ.
2. **Gọi provider có kiểm soát:** dependency chậm/lỗi, cache và shutdown không phá kết quả.
3. **Cung cấp API qua gateway chung:** nhiều service và cập nhật cấu hình traffic.
4. **Đăng nhập và phân quyền:** thay tenant fixture bằng identity có bằng chứng.
5. **Lưu dữ liệu nhất quán:** bền vững, tenant-scoped và ghép với identity.
6. **Mở rộng chức năng và migration:** thêm module, gọi nhiều nguồn, giữ contract.
7. **Thao tác dài và realtime:** phân biệt đã nhận yêu cầu với đã hoàn thành.
8. **Vận hành và nghiệm thu:** đóng gói, quan sát, phát hành và chứng minh phạm vi.

Đây là thứ tự giảng dạy. Trong dự án thật, bảo mật, observability và yêu cầu triển khai phải được làm rõ từ đầu; việc code sâu ở epic sau không phải cho phép bỏ chúng khi phát hành epic trước.

## 5. Vì sao chưa dựng toàn bộ kiến trúc ngay?

Có thể dựng ngay Envoy, auth, database và mọi module rồi mới viết chức năng đầu. Cách đó cho bức tranh đầy đủ, nhưng một request lỗi sẽ có quá nhiều nguyên nhân để người học phân biệt. Khóa học chọn làm một đường nhỏ đúng trước, rồi đưa thêm điều kiện để giải thích phần kiến trúc tiếp theo.

Ví dụ tiến trình của cùng một request:

```text
Biết device ID → đọc đúng dữ liệu
Thêm tenant → chọn đúng provider và phạm vi
Provider không ổn định → timeout, error policy, cache có điều kiện
Nhiều service → contract nội bộ và gateway chung
Người dùng thật → login, session, quyền và resource scope
Cần lưu lâu dài → schema, transaction và migration
Cần thao tác dài → action state, retry và notification
Đưa vào vận hành → artifact, rollout, telemetry và acceptance
```

Mỗi điều kiện mới phải trả lời được: cách cũ thiếu gì; có những phương án nào; chọn cách nào và chấp nhận chi phí gì. Ta không coi việc có thêm nhiều component là bằng chứng thiết kế tốt hơn.

## 6. Đọc mỗi epic như một buổi được hướng dẫn

Người hướng dẫn sẽ làm mẫu các bước: nhận requirement → đặt câu hỏi → chốt giả định → chia story/task → so phương án → lập plan → dẫn tới code/test → đánh giá nghiệm thu. Bạn theo dõi được cả kết quả lẫn lý do, không phải tự đoán lời giải.

Trong mỗi session, phần **“Từ requirement đến bước triển khai này”** nối công việc hiện tại với epic. Mục 1–5 giải thích kỹ thuật và code mẫu; mục 6 liệt kê phạm vi cần dựng; mục 7 có hướng dẫn và code đầy đủ. Có thể mở mục 7 ngay để theo dõi. Các câu hỏi tự kiểm là tùy chọn, không phải cửa chặn sang bài sau.

Giữ lại một ý sau mỗi bài là đủ: “Vì yêu cầu …, ta chọn …, chấp nhận chi phí …, kiểm chứng bằng …”. Bạn không cần thuộc tên mọi package trước khi hiểu đề bài.

## 7. Những mốc thực sự ghép được

| Mốc | Source và vai trò | Giới hạn cần biết |
| --- | --- | --- |
| HTTP foundation | [Snapshot 001–016](UNG-DUNG-HOAN-CHINH.md) | Provider fixtures và trust giả lập; chưa là full gateway production |
| Transport | [Milestone 017–024](MILESTONE-TRANSPORT.md) | Có codegen/gRPC/xDS và bridge sang foundation; kiểm tra Envoy riêng |
| Identity/data | [Milestone 032](sessions/032/MILESTONE-IDENTITY-DATA.md) | Cần toolchain/dependencies/service của từng bước để chạy đầy đủ |
| Business/system | [Milestone 033–040](MILESTONE-SYSTEM.md) | Các lab và probe minh họa; chưa nối mọi business RPC vào một server |

Các lab giữ workspace riêng theo [hướng dẫn ghép](CACH-GHEP-CAC-MILESTONE.md). Một test mock pass khác với chạy qua Envoy, và một feature mẫu chạy đúng khác với parity toàn Maestro. Khóa học giữ nguyên các ghi nhận chạy/chưa chạy trong [kiểm tra foundation](KIEM-TRA.md) và [kiểm tra mở rộng](KIEM-TRA-MO-RONG.md).

**Bước tiếp theo:** đọc [cách chia 8 epic](epics/README.md), rồi đi vào [Epic 01 — Tra cứu đúng thiết bị](epics/01-tra-cuu-thiet-bi.md).
