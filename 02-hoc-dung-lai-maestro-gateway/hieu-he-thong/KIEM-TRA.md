# Ghi nhận đối chiếu nhóm hiểu hệ thống

[Mục lục nhóm bài](README.md)

## Phạm vi ngày 02/12/2026

Đã đọc source frontend Tech Toolbox và Maestro backend để biên soạn 6 bài theo 5 nhóm kiến thức. Nội dung gồm actor/use case, system boundaries, Data Tree read flow, ownership/lifecycle, data-session write/realtime flow và runtime/operations. Chỉ sửa tài liệu trên Desktop; không sửa source/config hoặc endpoint policies trong repository sản phẩm.

## Những khác biệt đã kiểm tra trong code

- UI shell route Tech Toolbox, remote App hooks và query/component Data Tree.
- Readiness gating, query key, retry override, snapshot cache và response shape validation.
- Public protobuf RPC/HTTP annotations, raw-data handler, AO adapter/client và HttpBody response.
- Dataset lookup, subscription precheck/reuse, register/poll/keep-alive/deregister và late-result guards.
- Login session khác provider data session; frontend local state khác shared storage.
- Realtime message handler → metric action → store → Watch List render; notification proxy khác raw-data RPC.
- Startup server/config/health/registration; health không được wire AO check trong main đang đọc.
- sys.Run có service shutdown budget; GracefulStop helper không có nhánh forced Stop riêng bằng timer.

## Kiểm tra tài liệu

Các kiểm tra cấu trúc, liên kết, trích đoạn và bảo toàn code cũ được thực hiện trước khi bàn giao. Source excerpts được so nguyên văn với file và số dòng tương ứng. Script kiểm tra nằm ngoài bộ tài liệu, không phải source ứng dụng cần chạy khi học.

## Giới hạn bằng chứng

Không chạy browser, tests ứng dụng, provider API, database, Envoy, container hoặc cluster trong lần sửa bài này. Đọc test cho biết expected behavior, không phải kết quả chạy test. Không đo latency/throughput/availability, không chứng minh rollout/HA và không suy toàn bộ deployment đang chạy giống base manifest.

Không dùng environment hoặc credentials thật. Các URL trong ví dụ là route/path lấy từ source hoặc fixture; không gọi hệ thống nội bộ. Business personas là cách diễn giải để học, không phải ma trận quyền khách hàng đã được xác nhận. Lifecycle của device provisioning ngoài phạm vi các flow này được giữ là điều cần tìm tiếp, không gán một state machine giả định.
