# E05 — Lưu dữ liệu đúng scope và ghép thành hệ thống

[Các epic](README.md) · [Trước: E04](04-danh-tinh-va-phan-quyen.md) · [Tiếp: E06](06-nghiep-vu-va-migration.md)

## 1. Requirement được giao

“Một số dữ liệu do ứng dụng sở hữu phải tồn tại sau restart và được nhiều replica sử dụng. Hai tenant có thể có device ID giống nhau. Hai người cùng cập nhật không được âm thầm ghi đè nhau; các thay đổi liên quan cần nhất quán.”

Ta không mặc định sao chép toàn bộ AO/CloudCheck vào database. Trước khi thêm PostgreSQL, phải chỉ ra dữ liệu nào Maestro sở hữu và tại sao provider hoặc cache không đáp ứng yêu cầu. Bản học dùng dữ liệu device nhỏ và operation cập nhật mẫu để minh họa; đây không phải tuyên bố mọi device production nằm trong PostgreSQL của Maestro.

## 2. Phân tích requirement

| Câu hỏi | Quyết định bản học | Vì sao |
| --- | --- | --- |
| Khóa device có cần tenant? | Dùng scope `(tenant_id, device_id)` | Không gộp hai thiết bị chỉ vì ID trùng |
| Không tìm thấy khác DB lỗi không? | Khác; phân loại riêng | Không biến timeout/mất kết nối thành 404 |
| Hai cập nhật cùng phiên bản? | Optimistic version check | Tránh mất cập nhật mà caller không biết |
| Request retry sau timeout? | Có idempotency fingerprint cho operation mẫu | Cùng key khác payload phải conflict |
| Vừa ghi DB vừa gửi event? | Ghi outbox trong transaction, gửi sau | Tránh ghi xong nhưng mất ý định phát event khi crash |

Trước thiết kế schema, chốt invariant bằng ngôn ngữ hành vi: đọc phải đúng tenant, cập nhật dựa trên version đã thấy, và nhóm ghi cần thành công hoặc rollback cùng nhau. Sau đó mới chọn constraint/query/transaction bảo vệ chúng.

## 3. Chia story và task

| Story | Task triển khai | Tiêu chí nghiệm thu |
| --- | --- | --- |
| S1: đọc dữ liệu bền vững | Schema/constraint, pool có owner, query có tenant predicate và context | Cùng device ID khác tenant trả dữ liệu khác; lỗi DB được giữ |
| S2: thay schema kiểm soát | Migration versioned, startup/apply policy | Schema và binary tương thích; có phương án trước khi đổi cột |
| S3: cập nhật nhất quán | Version, idempotency record và outbox trong transaction | Stale version/key conflict/rollback được kiểm tra |
| S4: ghép identity với dữ liệu | Provision tenant có chủ ý, chọn lookup implementation, nối authz/backend | Request không được bỏ qua identity hoặc resource scope |

S4 cần E03/E04. Có SQL repository đúng và login đúng ở hai lab riêng chưa chứng minh request xuyên cả hai ranh giới là đúng.

## 4. Phương án và trade-off

**RAM/file local:** ít hạ tầng nhưng không đáp ứng durability/shared writes của yêu cầu đã chốt. **PostgreSQL:** có constraint/transaction nhưng thêm migration, connection pool, backup và availability. Ta chọn vì requirement lưu trữ, không vì backend nào cũng cần SQL.

**SQL trực tiếp qua pgx:** query và scanning tường minh. **GORM:** thuận tiện mapping/model nhưng vẫn cần tenant predicate và hiểu SQL sinh ra. Khóa học cho xem cả hai ranh giới để thấy ORM không thay quy tắc dữ liệu.

**Khóa lâu khi người dùng sửa:** khó giữ connection và trải nghiệm khi thao tác kéo dài. **Optimistic lock:** version check ngắn ở lúc ghi, đổi lại caller phải xử lý conflict. Đây là chính sách phù hợp operation mẫu, không áp bắt buộc cho mọi transaction.

**Gửi event trước/sau commit bằng hai thao tác rời:** có crash window. **Outbox:** ghi ý định gửi cùng transaction, đổi lại cần worker, retry và deduplication; không tự tạo exactly-once ở provider.

## 5. Plan tới code

1. [030](../sessions/030/BAI-HOC.md): bắt đầu từ khóa dữ liệu và query tenant-scoped, sau đó pool/context và các lỗi khác nhau.
2. [031](../sessions/031/BAI-HOC.md): migration, repository qua GORM, transaction/version/idempotency/outbox; theo dõi cả rollback.
3. [032](../sessions/032/BAI-HOC.md): đọc wiring có giải thích, thay trust fixture bằng identity path và ghép repository vào API canonical của 024.

Mở [milestone identity/data](../sessions/032/MILESTONE-IDENTITY-DATA.md) theo [workspace map](../CACH-GHEP-CAC-MILESTONE.md). Mode SQL lookup và mode foundation provider lookup là lựa chọn implementation; không suy chúng tự đồng bộ hai nguồn dữ liệu.

## 6. Nghiệm thu

E05-AC1: mọi query phù hợp giữ tenant scope; E05-AC2: not-found khác DB unavailable; E05-AC3: version conflict và retry payload khác bị xử lý rõ; E05-AC4: transaction rollback không để ghi dở; E05-AC5: có đường ghép identity → authorization → lookup và bằng chứng riêng cho dependency thật.

Tests cần PostgreSQL/Redis/OIDC được đọc kèm điều kiện chạy. Test bị skip vì thiếu service chưa phải integration pass. Khi đã có ranh giới và dữ liệu, [E06](06-nghiep-vu-va-migration.md) dạy thêm chức năng cụ thể mà vẫn giữ contract.
