# Tài liệu Maestro được dịch sang tiếng Việt

**Cập nhật develop 09/12/2026:** [Vì sao bỏ Authorino/k3s nhưng vẫn giữ Envoy?](../THAY-DOI-AUTH-AUTHORINO-K3S.md) Bản merge `0e676212` thay phía trả lời ext_authz bằng user service; không bỏ gateway Envoy.

[Mục lục khóa học](../README.md) · [Kiến trúc tổng quan](../KIEN-TRUC-HE-THONG-MAESTRO.md) · [10 bài lần theo code](../LUONG-BEN-TRONG-MAESTRO.md)

Thư mục này chọn các hướng dẫn trong dự án Maestro để học cách tổ chức hệ thống và thực hiện thay đổi. Bản dịch giữ cấu trúc bài và code ví dụ của nguồn, dịch phần giải thích sang tiếng Việt, đồng thời ghi rõ những chỉnh lý so với nguồn. Tài liệu gốc trong dự án sản phẩm được giữ nguyên.

Đối chiếu checkout `420b7654`, biên tập ngày **25/11/2026**. Những con số về thời gian thu hồi/policy trong bài RBAC là yêu cầu thiết kế; không phải kết quả đo runtime của lần biên tập này. Code mẫu trong nguồn có thể là đoạn rời; không phải mọi khối code đều chạy độc lập.

## Nên đọc bài nào?

| Thứ tự | Bản tiếng Việt | Câu hỏi giải đáp | Nguồn trong Maestro |
| --- | --- | --- | --- |
| 0 | [Kiến trúc hệ thống](../KIEN-TRUC-HE-THONG-MAESTRO.md) | Envoy, Control, user, admin, core, database và các công cụ phối hợp ra sao? | `docs/maestro_gateway_concept.md`, `docs/tech_stack_and_request_flow.md` và source hiện tại |
| 1 | [Tenant và provider](TENANT-VA-PROVIDER.md) | Vì sao dùng chung adapter nhưng mỗi tenant chọn provider khác nhau? | `docs/domain_singleton_tenant_specific.md` |
| 2 | [Gọi API và gộp dữ liệu](GOI-API-VA-GOP-DU-LIEU.md) | Client, adapter, domain và handler chia việc thế nào? | `docs/external_api_aggregation.md` |
| 3 | [Tạo endpoint mới](TAO-ENDPOINT-MOI.md) | Thêm API từ contract tới handler, registration và kiểm tra quyền thế nào? | `docs/endpoint_creation.md` |
| 4 | [Cấu hình Broadcast](CAU-HINH-BROADCAST.md) | Khi nào dùng YAML để gọi và gộp nhiều API? | `docs/broadcast_configuration.md` |
| 5 | [Nguyên tắc RBAC v2](RBAC-V2-NGUYEN-TAC.md) | Ai xác minh danh tính, ai quyết định quyền, khi dependency lỗi thì sao? | `docs/rbac-architecture-design.v2.normative.en.md` |

Các bài bổ sung cho 40 sessions; chúng không thêm session bắt buộc hoặc thay source milestone. Đọc [liên hệ với Maestro](../LIEN-HE-MAESTRO.md) và [phạm vi/parity](../PHAM-VI-VA-PARITY.md) để biết phần nào là lab, phần nào mô tả sản phẩm.

## Những chỉnh lý khi đưa vào khóa học

- Bài tổng quan được biên soạn lại theo cấu trúc tài liệu nguồn, bổ sung các service `rpc-user`, `rpc-admin`, `rpc-techtoolbox` và vai trò PDP của Control. Không dịch nguyên sơ đồ cũ thiếu các thành phần này.
- Bài tenant/provider được dịch theo đầy đủ các mục của nguồn; ví dụ nhiều provider là cấu hình minh họa của bài, không phải bản sao tenant YAML hiện tại.
- Bài gọi API làm rõ AO/CloudCheck là hai cách triển khai; không suy ra mỗi search gọi cả hai. Địa chỉ cấu hình được đổi sang fixture localhost và đoạn hướng dẫn in environment được thay bằng kiểm tra cấu hình không in secret.
- Bài endpoint giữ các bước, code mẫu và phần HTTP status/action dispatch; cập nhật ví dụ `providers`, làm rõ `make`/`protoc`, bổ sung đồng bộ route manifest/rule seed theo `AGENTS.md`. Thay tham chiếu `docs/DYNAMIC_ROUTER.md` không tồn tại bằng bài tenant/provider.
- Bài Broadcast phân biệt cổng host/container, dùng placeholder environment cho token/key và nhắc kiểm tra route/policy khi thêm endpoint logic. JSON có dấu `...` là minh họa lược bỏ.
- Bài RBAC giữ luồng quyết định, phân loại route, 11 nguyên tắc, bảng sự cố, cấu hình yêu cầu và các câu hỏi còn mở. Dùng cùng tài liệu implementation/operations gốc khi kiểm tra một deployment cụ thể.

Tên method, field, header, đường dẫn và code comment tiếng Anh có thể được giữ nguyên để tìm trong source. Phần văn xuôi giải thích được dịch sang tiếng Việt.
