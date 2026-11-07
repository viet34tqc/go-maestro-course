# Đáp án capstone

## 1. Request đi qua những đâu?

Handler lấy identity, gọi Service.Get(ctx, tenant, id). Service chọn provider và tạo key tenant/provider/device. Có cache thì trả bản copy. Chưa có thì tham gia/tạo fetch chung. Adapter gọi HTTP, đọc response có giới hạn và đổi thành Device. Handler trả JSON hoặc HTTP error.

Tenant header client tự đặt không phải identity. Demo có resolver cho fixtures; production thay bằng auth integration đã xác minh identity.

## 2. A cancel, B còn chờ

A nhận context.Canceled. B vẫn nhận kết quả vì shared fetch dùng service context và timeout riêng. C đọc cache sau đó vẫn nhận dữ liệu gốc vì B chỉ sửa bản copy.

Bỏ tenant khỏi key thì test hai tenants cùng ID phải fail. Nếu provider/account đổi lúc chạy, cách tạo key/làm mới cache cũng phải tính thay đổi đó. Demo giữ config cố định.

## 3. Vì sao copy struct chưa đủ?

Online là pointer. Copy struct vẫn giữ địa chỉ bool cũ. Tạo bool riêng rồi cho bản trả về trỏ vào đó. Thêm slice/map vào Device thì cần xét dữ liệu bên trong có cần copy không.

Test bằng cách sửa object nhận được, đọc cache lại rồi kiểm tra dữ liệu không đổi. Với cancellation, dùng channels làm mốc: fetch bắt đầu → B đã chờ → cancel A → cho fetch xong → B vẫn success. Không dùng sleep để đoán thứ tự.

## 4. Giới hạn tổng số fetches

Kiểm tra cache và flight cũ trước. Chỉ fetch mới chiếm slot. Đủ N fetches thì từ chối ngay theo policy; người chờ cùng flight không chiếm thêm slot. Load xong hoặc lỗi thì trả slot đúng một lần.

Thay đổi count/map dưới cùng mutex. Không đợi slot khi đang giữ mutex mà loader cần để release: có thể deadlock. Test N=2 với ba keys và kiểm tra slot dùng lại sau completion/error.

## 5. Write bị timeout

Timeout chỉ nói client không nhận kịp kết quả; action có thể đã xảy ra. Lưu operation với tenant và idempotency key. Cùng key/cùng payload trả kết quả đã có; cùng key/khác payload trả conflict.

Transaction lưu state, replay result và outbox event cùng lúc. Worker gửi event sau. Crash sau send nhưng trước lưu ack có thể gây gửi lại; downstream cần idempotency hoặc cách đối chiếu. Mutex/lease riêng không đảm bảo action chỉ xảy ra một lần.

Nếu đã lưu job, trả operation ID để client poll. Status lookup vẫn phải kiểm tra tenant và quyền truy cập.

## 6. Integration cần kiểm tra gì?

| Phần | Điều cần thử thật |
|---|---|
| PostgreSQL | Rollback, constraints, queries không trộn tenants |
| Redis | Client protocol, TTL; cluster/failover cần deployment thật |
| gRPC | Serialization/interceptors/status; TLS/Envoy cần test thêm |
| OIDC | Provider verification, callback/browser binding, refresh/logout |

Ghi command, kết quả và phần chưa kiểm tra. SQL DryRun/model in-memory chưa chứng minh database đã thực thi đúng.
