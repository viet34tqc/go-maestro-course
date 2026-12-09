# E04 — Người dùng đăng nhập và chỉ thao tác trong quyền được cấp

> **Mốc auth 09/12/2026:** develop đã merge `0e676212` (MR !630). Envoy vẫn giữ; user service ext_authz thay Authorino/k3s. Đọc [thay đổi, lý do và trade-offs](../THAY-DOI-AUTH-AUTHORINO-K3S.md). Trích dẫn/thiết kế cũ còn giữ mốc nguồn được ghi trong bài; không dùng phần lịch sử để kết luận stack hiện tại còn Authorino.

[Các epic](README.md) · [Trước: E03](03-gateway-va-nhieu-service.md) · [Tiếp: E05](05-du-lieu-va-tich-hop.md)

## 1. Requirement được giao

“Nhân viên cần đăng nhập, duy trì phiên và đăng xuất. Người không có danh tính hợp lệ hoặc không có quyền phải bị từ chối. Hệ thống có thể chạy nhiều replica; không được chỉ hoạt động đúng khi mọi request tới cùng một process.”

Tenant fixture ở E01/E03 giúp học routing, nhưng chưa trả lời ai được quyền dùng tenant đó. Epic này thiết lập bằng chứng danh tính và kiểm tra quyền. Security vẫn là điều kiện trước khi phát hành các epic trước; thứ tự này chỉ để giảng từng cơ chế.

## 2. Phân tích: tách ba câu hỏi

**Authentication:** người gọi là ai, credential còn hợp lệ không? **Authorization:** người đó được làm operation này trên resource này không? **Tenant routing:** sau khi có scope tin cậy, service nào/provider nào xử lý? Tenant ID không tự trả lời hai câu đầu.

| Câu hỏi làm rõ | Quyết định cho lab | Hệ quả |
| --- | --- | --- |
| Ai giữ tài khoản/mật khẩu? | Dùng nhà cung cấp OIDC như Keycloak | App xác minh protocol; không tự viết hệ thống mật khẩu |
| Browser giữ gì sau login? | Opaque session cookie, state server-side | Browser không cần giữ provider credential để gọi business API |
| Claim đã decode có tin được? | Chỉ sau khi verify issuer/audience/signature/time theo contract | Không dùng payload JWT tự đọc làm identity |
| Logout replica A thì replica B biết sao? | Có session/revocation shared và policy rõ | Trạng thái chỉ trong RAM không đủ cho yêu cầu này |
| Quyền dựa vào đâu? | Role/operation/tenant/resource theo policy lab | Có role chưa đủ nếu resource ở tenant khác |

Trong Maestro, browser business API dùng Maestro session; không suy rằng Keycloak access token có thể gửi trực tiếp vào mọi endpoint. Từ develop 0e676212, user service trực tiếp trả lời Envoy ext_authz; PDP ở Control vẫn quyết định quyền; lab tập trung cơ chế, không thay đầy đủ chính sách RBAC v2.

## 3. Chia epic và chỉ rõ dependency

| Story | Task | Bằng chứng |
| --- | --- | --- |
| S1: login có bằng chứng | OIDC discovery, state/nonce/PKCE, callback và verify | Callback sai state/issuer/token bị từ chối |
| S2: phiên qua nhiều request | Session ID ngẫu nhiên, cookie policy, Redis store và dữ liệu mã hóa | Không lộ provider token qua cookie/payload public |
| S3: refresh/logout nhiều replica | TTL/revocation và phối hợp refresh theo policy | Session hết hạn/thu hồi không tiếp tục được chấp nhận ngoài policy |
| S4: quyết định quyền | Principal đáng tin → operation/resource → policy → allow/deny | Chưa login, thiếu quyền, sai tenant/resource đi đúng nhánh từ chối |

Ta làm verification trước session vì lưu dữ liệu không đáng tin vào Redis không làm dữ liệu đó trở thành identity hợp lệ. Làm permission sau khi đã có principal để không lẫn xác minh credential với đánh giá quyền.

## 4. Trade-off được giải thích

**JWT trực tiếp từ browser:** có thể giảm session lookup nhưng thay đổi threat model, lưu credential và revocation. **Opaque server session:** dễ kiểm soát lifecycle tại backend, đổi lại phụ thuộc shared store và cookie/CSRF policy. Khóa học chọn phương án phù hợp luồng browser của Maestro; service-key là loại principal riêng, không ép vào cookie session.

**Session local RAM:** dễ làm, mất phiên khi restart và khó đồng bộ logout. **Redis chung:** hỗ trợ nhiều replica nhưng cần availability, TTL và hành vi khi store lỗi. Với protected request không xác minh được, lab từ chối; không fallback cho qua.

**Chỉ kiểm tra role:** đơn giản nhưng có thể cho người có role đọc resource khác tenant. **Kiểm tra operation và resource scope:** thêm dữ liệu/policy cần quản lý nhưng đáp ứng đúng yêu cầu. Kiểm tra đầu gateway vẫn phải đi cùng phạm vi dữ liệu trong backend.

## 5. Plan tới code

1. [025](../sessions/025/BAI-HOC.md): theo luồng browser → identity provider → callback, giải thích các giá trị chống nhầm phiên/replay.
2. [026](../sessions/026/BAI-HOC.md): xác minh token rồi mới tạo trusted principal.
3. [027](../sessions/027/BAI-HOC.md): tạo session/cookie/store, chỉ ra ai giữ và ai xóa credential.
4. [028](../sessions/028/BAI-HOC.md): xử lý refresh/logout/revocation khi có nhiều replica.
5. [029](../sessions/029/BAI-HOC.md): đưa principal vào quyết định authorization qua ext_authz.

Các lab có hướng dẫn/test đầy đủ để đọc ngay; ghép vào transport/data ở [032](../sessions/032/MILESTONE-IDENTITY-DATA.md). Với triển khai RBAC sản phẩm, đọc thêm [bản nguyên tắc RBAC dịch](../tai-lieu-maestro/README.md) và [kiến trúc hiện tại](../KIEN-TRUC-HE-THONG-MAESTRO.md).

## 6. Nghiệm thu

E04-AC1: token/callback không hợp lệ bị từ chối; E04-AC2: browser không nhận credential bí mật trong session ID; E04-AC3: expired/revoked session theo đúng policy; E04-AC4: quyền gắn operation và resource; E04-AC5: fixture auth, mock provider và service thật được ghi khác nhau trong bằng chứng.

Epic kế tiếp bổ sung nơi lưu dữ liệu lâu dài và ghép các lớp: [E05](05-du-lieu-va-tich-hop.md). Login thành công chưa chứng minh query database đã giữ tenant scope.
