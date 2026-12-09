# Phạm vi kiểm tra các bài luồng Maestro

> **Mốc auth 09/12/2026:** develop đã merge `0e676212` (MR !630). Envoy vẫn giữ; user service ext_authz thay Authorino/k3s. Đọc [thay đổi, lý do và trade-offs](../THAY-DOI-AUTH-AUTHORINO-K3S.md). Ghi nhận kiểm tra cũ bên dưới giữ mốc lịch sử; lần cập nhật tài liệu này không chạy lại tests/deployment.

[Quay lại bản đồ](../LUONG-BEN-TRONG-MAESTRO.md)

Ngày đối chiếu: **23/11/2026**. Mã nguồn: `/home/viet/apps/maestro-api-gateway`, checkout `420b7654`.

## Nội dung đã cập nhật

Cập nhật bản đồ tổng quan và cả 10 bài trong `luong-maestro`: tình huống cụ thể, chuỗi gọi hàm theo chiều đi/về, nơi giữ hoặc đổi dữ liệu, nhánh dừng khi lỗi và lời giải cho phần tự lần theo. Phần giải thích dùng ví dụ trước rồi mới gắn với thuật ngữ/tên hàm.

Các phiên học thực hành và code lab vẫn là tài liệu riêng. Bộ bài này mô tả các luồng có implementation hiện tại: raw-data không tự có thêm cache/DB, BFF LAN ports không tự gọi mọi provider, database mapping IP ping không phải worker queue và notification proxy không parse STOMP frame.

## Các điểm đã đối chiếu trong code

| Luồng | Nơi kiểm tra | Điều cần đọc đúng |
| --- | --- | --- |
| Startup/xDS | `run`, `RegisterService`, `Push` | Wiring trong process khác RPC registration; đặt snapshot chưa chứng minh Envoy đã nhận/chấp nhận. |
| HTTP/gRPC | Protobuf annotation, service descriptor, generated handler, interceptor | Có đoạn code sinh gọi method Go cụ thể; filter/interceptor có thể dừng trước method. |
| Tenant/raw-data | Resolve repository, handler, AO adapter/client | Router trả interface, handler mới gọi tác vụ; optional bool giữ presence. |
| HTTP response/lỗi | extapi, response helpers, mapper | Bytes thành công khác mapping lỗi; context cancellation khác mã lỗi transport cuối. |
| Auth | Header stripping, PDP branches, backend guard | Phân biệt legacy/enforced và off/shadow/enforce; config quyết định nhánh chạy. |
| BFF LAN | Controller/model/CC adapter | Diagnostics là điều kiện bắt buộc, không cung cấp trực tiếp mảng port ở model này. |
| Widget config | Runtime HTTP handler, cache/service/repo | Đọc cache và ghi DB/sync cache là hai đường; singleflight trong một Service. |
| IP ping | Trigger/poll, job mapping, AO adapter | Trigger và Save không chung transaction; status/result có thể sẵn sàng khác lúc. |
| Notification | Route, mux, handler, reverse proxy | Nhánh HTTP/SockJS/WebSocket riêng; route timeout khác chờ upstream headers. |

## Cách kiểm tra tài liệu

Đối chiếu nguyên văn mọi đoạn “Code thật” với file nguồn và số dòng; kiểm tra code fence, bảng Markdown, link local và anchor nội bộ; đếm câu hỏi và kiểm tra có phần lời giải ngay sau câu hỏi. Giữ bản sao tài liệu trước khi ghi để có thể khôi phục.

Kết quả kiểm tra bản cập nhật:

- 12 file Markdown: bản đồ, 10 bài và trang phạm vi kiểm tra.
- 47 câu tự lần theo có lời giải ngay trong bài.
- 54 đoạn code khớp nguyên văn mã nguồn và số dòng; giữ đủ 49 đoạn code đã có trong bản trước.
- 91 liên kết local được kiểm tra trong lần rà trước khi bổ sung bảng kết quả này; gồm 65 link mã nguồn, cùng 5 liên kết từ các trang khác trỏ vào nhóm file cập nhật.
- Code fence cân bằng, các bảng Markdown đủ cột và thứ tự đánh số câu hỏi liên tục.

Các kiểm tra trên xác nhận cấu trúc tài liệu và trích dẫn mã nguồn. Nội dung giải thích đã được đọc đối chiếu với các nhánh xử lý nêu trong bảng; đây không phải kết quả chạy test chức năng của gateway.

## Giới hạn của kết quả

Đây là đối chiếu tài liệu với source. Lượt cập nhật này không chạy stack Envoy/Authorino/Redis/PostgreSQL/AO hoặc gọi thiết bị thật. Các cấu hình như auth mode, xDS enabled, provider và cache enabled được mô tả theo nhánh code, không khẳng định một deployment đang bật chúng.
