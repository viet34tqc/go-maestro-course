# E01 — Nhân viên đọc đúng thông tin thiết bị

[Các epic](README.md) · [Đề bài toàn dự án](../DE-BAI-DU-AN.md) · [Tiếp: E02](02-provider-va-do-tin-cay.md)

## 1. Requirement được giao

“Nhân viên hỗ trợ cần xem thiết bị của tổ chức mình để có thông tin trước khi chẩn đoán. Các tổ chức có thể dùng hệ thống quản lý khác nhau.”

Đề bài chưa yêu cầu dùng interface, DDD hay gRPC. Ta phải xác định một hành vi đủ nhỏ để dựng trước. Bản học chọn **đọc một thiết bị đã biết ID**, sau đó thêm tenant và HTTP. Tìm kiếm nhiều kết quả, thao tác thay đổi thiết bị, giao diện và đăng nhập thật nằm ngoài epic này.

## 2. Người hướng dẫn phân tích và làm rõ

Nếu bắt đầu từ “cần những folder nào”, ta dễ tạo cấu trúc lớn mà chưa biết dữ liệu đúng là gì. Ta bắt đầu bằng đường đi: nhân viên chọn device → backend nhận ID → hỏi nguồn quản lý → kiểm tra kết quả → trả cho ứng dụng.

| Câu hỏi | Quyết định để học | Hệ quả cho thiết kế |
| --- | --- | --- |
| Có những field nào? | ID, tên và online; online có thể chưa biết | Phải phân biệt false với chưa có thông tin |
| ID có duy nhất toàn hệ thống? | Không giả định; tenant tạo phạm vi | Cùng ID ở hai tenant không được tùy tiện dùng chung kết quả |
| Upstream trả HTTP 200 nhưng sai ID? | Từ chối dữ liệu sai target | Kiểm tra cả trước và sau lời gọi provider |
| Client tự gửi tenant có đủ tin không? | Chưa đủ; cần verified identity | Lab dùng boundary mô phỏng; không công khai nó như auth thật |
| Tenant chưa cấu hình nguồn lookup thì sao? | Từ chối, không chọn đại nguồn khác | Registry phải kiểm mapping và báo lỗi rõ |

Các quyết định field và phạm vi này dành cho model nhỏ của khóa học. Với endpoint production, lấy contract của chính endpoint đó; có luồng cần chuyển nguyên payload thay vì ép vào model này.

## 3. Chia epic thành story và task

| Story / lát cắt | Task triển khai và lý do | Tiêu chí nghiệm thu |
| --- | --- | --- |
| S1: đọc đúng device | Chốt model/input/lỗi; viết use case kiểm tra kết quả | ID rỗng bị từ chối; provider trả nhầm ID không trở thành thành công |
| S2: thay nguồn lấy dữ liệu | Định nghĩa nhu cầu provider và fake tương ứng | Chạy được case đúng/lỗi mà không cần tài khoản hoặc mạng |
| S3: phục vụ tenant khác nhau | Cấu hình registry/router cho lookup | Tenant hợp lệ tới đúng nguồn; tenant thiếu/không hỗ trợ bị từ chối |
| S4: ứng dụng gọi được | HTTP adapter chỉ nhận input, gọi use case, map kết quả/lỗi | Handler được kiểm tra ở HTTP boundary, không nuốt lỗi nghiệp vụ |
| S5: làm rõ trust | Tách identity verification, permission và lựa chọn provider | Chứng minh header tự khai không tự tạo ra quyền |

Ta chia theo hành vi để mỗi lần thêm một rủi ro có thể quan sát. Việc tạo type/interface phục vụ các story này, không phải mục tiêu độc lập của sản phẩm.

## 4. Các phương án và trade-off

**Gọi AO trực tiếp trong handler:** ít lớp, hợp lý khi chỉ có một integration đơn giản. Khi thêm nguồn khác, mapping, policy và test dễ dồn vào handler. **Tách dependency provider khỏi use case:** thêm interface và adapter nhưng test quy tắc không cần HTTP/network, dễ thay nguồn. Ta chọn cách thứ hai cho bản học vì đã biết có nhiều provider.

**Chỉ dùng bool cho online:** dễ viết, nhưng false sẽ mang hai nghĩa nếu upstream có trạng thái chưa biết. **Presence-aware field:** code cẩn thận hơn khi đọc/copy nhưng giữ thông tin. Ta chọn presence; không tự coi thiếu dữ liệu là offline.

**Tạo mọi abstraction ngay:** có thể dự phòng quá nhiều chức năng chưa cần. Ta chỉ mô tả capability nhỏ đang gọi. Khi có requirement mới, mở rộng đúng ranh giới có nhu cầu.

## 5. Plan được dẫn dắt tới code

| Thứ tự | Session | Bạn được xem cách làm gì? |
| --- | --- | --- |
| 1 | [001](../sessions/001/BAI-HOC.md) | Tách mục tiêu đọc device thành contract, use case và điều kiện đúng/sai |
| 2 | [002](../sessions/002/BAI-HOC.md) | Biểu diễn field chưa biết, lỗi và ownership dữ liệu |
| 3 | [003](../sessions/003/BAI-HOC.md) | Từ nhu cầu đổi nguồn/test tạo provider port và fake |
| 4 | [004](../sessions/004/BAI-HOC.md) | Đưa tenant vào đường chọn nguồn, giữ scope |
| 5 | [005](../sessions/005/BAI-HOC.md) | Cung cấp HTTP boundary cho luồng đã rõ |
| 6 | [006](../sessions/006/BAI-HOC.md) | Chỉ ra nơi identity phải được xác minh và giới hạn của fixture |

Đọc phần dẫn nhập rồi mở code đầy đủ ngay nếu muốn. Các lab là ví dụ riêng; snapshot tích hợp của cả chặng ở [mốc 016](../UNG-DUNG-HOAN-CHINH.md). Chưa có một ứng dụng auth thật tại cuối 006.

## 6. Nghiệm thu và chuyển epic

E01-AC1: đúng ID trả đúng device; E01-AC2: thiếu ID/sai kết quả bị từ chối; E01-AC3: unknown và offline giữ nghĩa khác nhau; E01-AC4: tenant/mapping sai không đi nhầm nguồn; E01-AC5: fake identity được ghi rõ là fake. Capability resolution theo feature của sản phẩm được đối chiếu thêm ở E06; lab lookup này chỉ dùng interface nhỏ của chính nó.

Bằng chứng nằm trong tests/code của 001–006. Bạn theo dõi input → nhánh xử lý → assertion, không cần tự viết test trước. Khi hiểu vì sao luồng happy path đúng, ta thêm điều kiện thực tế: nguồn chậm/lỗi và nhiều request cùng đến. Đó là [E02](02-provider-va-do-tin-cay.md).
