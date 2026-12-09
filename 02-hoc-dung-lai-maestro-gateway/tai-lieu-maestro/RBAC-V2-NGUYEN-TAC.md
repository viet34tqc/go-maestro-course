# RBAC v2: luồng quyết định và các nguyên tắc bắt buộc

> **Mốc auth 09/12/2026:** develop đã merge `0e676212` (MR !630). Envoy vẫn giữ; user service ext_authz thay Authorino/k3s. Đọc [thay đổi, lý do và trade-offs](../THAY-DOI-AUTH-AUTHORINO-K3S.md). Trích dẫn/thiết kế cũ còn giữ mốc nguồn được ghi trong bài; không dùng phần lịch sử để kết luận stack hiện tại còn Authorino.

[Mục lục bản dịch](README.md) · [Kiến trúc tổng quan](../KIEN-TRUC-HE-THONG-MAESTRO.md)

Nguồn: [rbac-architecture-design.v2.normative.en.md](/home/viet/apps/maestro-api-gateway/docs/rbac-architecture-design.v2.normative.en.md). Dịch và biên tập ngày **25/11/2026**, theo checkout `420b7654`. Tên API, identifier và code minh họa được giữ để đối chiếu source; các đoạn code rời cần ghép đúng package và dependencies khi thực hành.

Đây là **contract thiết kế**, không phải báo cáo toàn bộ cấu hình đã bật hoặc SLA đã đo. Đọc cùng [trạng thái implementation](/home/viet/apps/maestro-api-gateway/docs/rbac-v2-implementation-status.en.md) và [hướng dẫn vận hành](/home/viet/apps/maestro-api-gateway/docs/rbac-v2-operations.en.md).

[Thiết kế đầy đủ](/home/viet/apps/maestro-api-gateway/docs/rbac-architecture-design.v2.en.md) giải thích lý do. Bài này tập hợp những điều implementation và review phải giữ đúng. Nếu bản tóm tắt mâu thuẫn với thiết kế đầy đủ thì cần xác định và sửa tài liệu sai. Ký hiệu § trỏ tới mục trong thiết kế đầy đủ.

## 1. Đường đi của request

Envoy là nơi thực thi quyết định quyền (PEP). Theo bản merge 0e676212, Envoy gọi trực tiếp ext_authz trong service `user` để xác minh credential và cấp identity assertion theo cấu hình; không còn Authorino ở giữa. Envoy hỏi bộ quyết định quyền (PDP, nằm trong `rpc-control`). Backend kiểm tra lại assertion và trạng thái thu hồi trước khi chạm vào dữ liệu (§3, §11).

PDP xét theo thứ tự sau; bước đầu tiên không đạt sẽ từ chối request (§7):

1. Path phải hợp lệ, đúng dạng chuẩn và có trong manifest. Route không có trong manifest bị từ chối (§8.1).
2. Route `public` được phép không cần credential. Route khác yêu cầu đúng một credential hợp lệ và identity assertion hợp lệ, còn mới.
3. Tenant không đang trong quá trình chuyển liên kết sang realm khác (§9.7).
4. Với user: phiên phải còn hiệu lực theo revocation epochs; role phải được xác định qua role bindings.
5. Route phải chấp nhận loại principal đang gọi: `user`, `service-key` hoặc `service-oidc`.
6. Theo phân loại: `authenticated` cho phép; `tagged` và `permission` tuân theo mục 2.

## 2. Route được bảo vệ thế nào? (§5.5)

| Phân loại | Ai được gọi? | Database có thể thay đổi gì? |
| --- | --- | --- |
| `public` | Bất kỳ ai | Không thay đổi điều kiện của class |
| `authenticated` | Principal hợp lệ, còn mới và thuộc loại route chấp nhận | Không thay đổi điều kiện của class |
| `permission` | Principal có đủ mọi system permission mà manifest yêu cầu | Role nào được cấp permission |
| `tagged` | Role có tag của rule thắng cho tenant, hoặc `tenant:*`; không có rule thì không ai được gọi, kể cả administrator | Rule và các grant của tenant |

Rule thắng là rule cụ thể nhất của tenant (§8.4). Cú pháp giống route: `{name}` khớp một đoạn path; `**` ở cuối khớp phần còn lại. Rule không đổi class hoặc system permission. Cập nhật runtime có thể mở rộng hoặc thu hẹp quyền; mỗi lần đổi rule/grant đều tính chênh lệch quyền thực tế theo role và ghi audit. Role được thêm route được đánh dấu mức cao.

## 3. Những điều phải luôn đúng

1. **Mặc định từ chối.** Không phân loại được, không có trong danh sách hoặc không xác minh được thì từ chối. Khi không có đủ bằng chứng vì dependency lỗi, không tự cho phép.
2. **Một nơi phát hành.** Chỉ service `user` ký assertion bằng EdDSA, thời hạn tối đa 60 giây. Header identity do client tự gửi bị loại bỏ; backend chỉ tin assertion đã kiểm tra.
3. **Tenant lấy từ assertion**, không lấy danh tính tenant từ header, path hoặc body do client tự khai. Truy cập object thuộc tenant khác trả 404.
4. **Quyền platform** chỉ thuộc OIDC client đã đăng ký của **platform realm** (`PLATFORM_OIDC_ISSUERS`) và được cấp rõ `platform:*`. Role/realm/login trong tenant realm không tự cấp quyền platform (§4.2, §9.9). Tenant administrator không có platform permission. Release đầu không có principal nào giữ quyền này, theo quyết định ngày 11/11/2026.
5. **Role đến từ binding có định danh issuer.** Binding một đối một theo tên; không có API sửa binding. Role Keycloak chưa có binding không cấp quyền. Role bị xóa rồi tạo lại cùng tên không cấp quyền đến khi tenant administrator xác nhận; bảo vệ bắt đầu khi sync nhận ra thay đổi (§9.5). Sync không tự cập nhật/xóa role, grant hoặc binding đã tồn tại. Không được xóa administrator cuối cùng của tenant.
6. **Mỗi request được bảo vệ phải kiểm tra thu hồi.** Đọc epochs từ Redis, cache tối đa 2 giây, quyết định trong 3 giây; đồng thời kiểm tra trạng thái phiên và **revocation fence**. Service `user` chỉ gia hạn heartbeat ngắn khi chứng minh store còn nhất quán. PDP/backend từ chối request user khi thiếu heartbeat hoặc generation của phiên khác generation store. Redis failover/restore làm kết thúc các phiên thuộc lịch sử cũ; thiếu record thì từ chối (§10.6).
7. **Độ mới của policy.** Thay đổi policy phải tới mọi PDP trong 5 giây ở p99 và tối đa 20 giây. PDP không xác nhận được policy trong 120 giây phải từ chối. Không dùng claims cũ quá 5 phút (§10.2).
8. **Backend kiểm tra caller và operation.** Backend kiểm tra assertion, audience, tenant, epochs và fence; operation public được liệt kê rõ trong code (§11.3). Với request được phép có gRPC method, PDP ký quyết định Ed25519 bằng khóa riêng của PDP. Quyết định sống 5 giây, gắn assertion/tenant/`grpc_method`, phiên bản manifest và policy; gửi qua `x-maestro-decision-token`. Backend chỉ giữ public key nên không tự tạo quyết định. Trong `BACKEND_AUTH_DECISION=enforce`, backend từ chối quyết định thiếu, hết hạn, sai method hoặc manifest không được chấp nhận. Backend còn ở chế độ quyết định `off`/`shadow` chưa bắt buộc bằng chứng quyết định; đường mạng tới backend phải giới hạn cho gateway đến khi enforce đầy đủ. Route không có gRPC method, gồm proxy `v1` cũ và một route chỉ có OpenAPI, nằm ngoài kiểm tra này (§11.3).
9. **Mọi thay đổi policy được audit trong cùng transaction**, kèm actor và role mà PDP xác nhận. Audit log chỉ được thêm; chỉ hàm retention được xóa record và không được xóa record mới hơn 90 ngày (§10.7).
10. **Đóng tenant ở hai nơi khi chuyển realm:** policy tại PDP và service `user`, nơi ngừng cấp login/session/assertion cho tenant. Workflow đợi hết lifetime assertion trước khi kết thúc phiên, để việc đóng không phụ thuộc PDP đã nhận policy chưa. Chỉ mở lại sau khi kết thúc phiên, chuyển binding và sync realm mới (§9.7).
11. **Chỉ platform được ủy quyền system permission**, không được ủy quyền `admin:rbac:write`; actor chỉ được cấp tiếp những gì chính actor đang có (§9.4).

## 4. Hành vi khi dependency lỗi (§10.4)

Đường xác thực runtime hiện do user service ext_authz trả lời. Bảng dưới giữ các mục tiêu failure contract trong thiết kế RBAC gốc; không phải kết quả đo hoặc xác nhận mọi status của implementation mới. Ví dụ code ext_authz có nhánh session verification failure trả 403, nên cần đối chiếu từng nhánh khi kiểm tra runtime. Thiết kế quy định:

| Sự cố | Phiên user | API key | OIDC client | Route public |
| --- | --- | --- | --- | --- |
| Service `user` ngừng hoạt động | 503 | 503 | 503 | Vẫn phục vụ |
| Keycloak ngừng hoạt động | Dùng được đến khi claims cũ 5 phút, sau đó 503; không đăng nhập mới | Vẫn phục vụ | Dùng tới khi token hết hạn, 5 phút; không lấy token mới | Vẫn phục vụ |
| PostgreSQL ngừng hoạt động | Dùng tới khi policy PDP cũ 120 giây, sau đó 503 | 503 ngay | 503 ngay | Vẫn phục vụ |
| Redis thu hồi phiên ngừng hoạt động | Từ chối trong 5 giây | Vẫn phục vụ | Vẫn phục vụ | Vẫn phục vụ |
| Fence không kiểm tra hoặc sửa được store, ví dụ mất PostgreSQL hoặc `user` | Từ chối khi heartbeat hết hạn, 3 giây | Vẫn phục vụ | Vẫn phục vụ | Vẫn phục vụ |
| PDP hoặc auth service ngừng hoạt động | 503 hoặc 403 | 503 hoặc 403 | 503 hoặc 403 | Vẫn phục vụ |

## 5. Các cấu hình thiết kế yêu cầu cho production

| Cấu hình | Giá trị | Mục đích |
| --- | --- | --- |
| `CONTROL_ASSERTION_MODE`, `CONTROL_ROUTE_POLICY`, `CONTROL_POLICY_SOURCE`, `CONTROL_ROLE_BINDINGS` | `enforce`, `manifest`, `snapshot`, `on` | PDP thực thi assertion, manifest, binding và có thể chặn tenant đang chuyển realm |
| `BACKEND_AUTH_MODE` | `enforce` trên mọi backend | Nguyên tắc 8 |
| `ADMIN_REQUIRE_ACTOR_ROLES` | `true` | PAP xét quyền của actor trước khi đổi policy |
| `USER_AUTH_INTERNAL_TOKEN` | Được cấu hình | Bảo vệ endpoint nội bộ của `user` |
| `USER_AUTH_REVOCATION_FENCE`, `CONTROL_REVOCATION_FENCE`, `BACKEND_AUTH_REVOCATION_FENCE` | Cả ba là `on` | Các bên đọc bắt buộc kiểm tra heartbeat của `user` theo nguyên tắc 6 |
| `CONTROL_DECISION_KEYS` + `CONTROL_DECISION_ACTIVE_KEY_ID` tại PDP, `BACKEND_AUTH_DECISION_PUBLIC_KEYS` tại backend, sau đó `CONTROL_DECISION_MAC=off` | Được cấu hình | Chỉ PDP ký quyết định; bỏ MAC dùng chung sau khi mọi backend có public key |
| `CONTROL_REVOCATION_SESSION`, `BACKEND_AUTH_REVOCATION_SESSION` | Cả hai là `on` | Kiểm tra trạng thái phiên để logout vô hiệu hóa assertion của phiên |
| `PLATFORM_OIDC_ISSUERS` | Platform realm | Nguyên tắc 4; không tự cấp platform permission |
| `USER_AUTH_ROLE_RECONCILE_INTERVAL` | Có interval được quyết định hoặc có chấp nhận rõ khoảng trống đồng bộ | Nguyên tắc 5 |

## 6. Các quyết định còn mở trong tài liệu nguồn

Q26: mức sẵn sàng Keycloak; Q27: người quản trị realm; Q28: biện pháp bảo vệ thao tác vận hành; Q29: topology Redis thu hồi phiên; Q9: audit theo tenant, không có bản sao trung tâm. Thiết kế đầy đủ liệt kê người phụ trách tại §14.
