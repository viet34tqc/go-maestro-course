# E07 — Theo dõi thao tác dài và nhận cập nhật realtime

[Các epic](README.md) · [Trước: E06](06-nghiep-vu-va-migration.md) · [Tiếp: E08](08-van-hanh-va-nghiem-thu.md)

## 1. Requirement được giao

“Nhân viên gửi một thao tác lên thiết bị rồi xem tiến độ/kết quả. Thiết bị có thể phản hồi chậm hơn một HTTP request. Khi mạng chập chờn, người dùng retry không được vô tình tạo thêm tác vụ theo cùng ý định. Các màn hình theo dõi nhận đúng cập nhật và giải phóng subscription khi không còn dùng.”

Tên thao tác và lifecycle trong epic là ví dụ học. Mỗi action thực của Maestro có state, timeout và provider policy riêng; không áp state machine mẫu cho mọi operation.

## 2. Làm rõ những điều “gửi thành công” chưa nói được

| Câu hỏi | Quyết định cho bản học | Hệ quả |
| --- | --- | --- |
| Server đã nhận hay thiết bị đã làm xong? | Tách accepted và completed | Có action ID và trạng thái để theo dõi |
| Retry là cùng ý định hay thao tác mới? | Idempotency key có tenant/target/payload fingerprint | Key cũ với payload khác trả conflict |
| Worker crash sau khi provider nhận? | Thừa nhận delivery có thể lặp | Provider dedupe hoặc có chiến lược reconcile; không hứa exactly-once |
| Notification mất thì sao? | Action status là nguồn tra cứu; stream phục vụ cập nhật | Không lấy việc browser nhận frame làm bằng chứng thiết bị hoàn thành |
| Client đọc chậm? | Queue có giới hạn và overflow policy | Không tăng RAM vô hạn để giữ mọi client |
| Ai được subscribe? | Identity và tenant/resource scope hợp lệ | Upgrade/WebSocket không được bỏ qua authorization |

Với thao tác có tác dụng thật, “không chắc upstream đã làm chưa” là trạng thái cần xử lý nghiệp vụ. Timeout không chứng minh thiết bị chưa thực thi.

## 3. Chia story và task

| Story | Task | Nghiệm thu |
| --- | --- | --- |
| S1: nhận ý định có identity | Validate target/permission/key, tạo action và trạng thái đầu | Retry đúng trả cùng kết quả theo policy; khác payload bị từ chối |
| S2: chuyển command bền vững | Ghi action/outbox trong transaction, worker dispatch và state transition | Không mất ý định do crash giữa hai lần ghi độc lập |
| S3: xem kết quả an toàn | Status/polling endpoint theo tenant và terminal-state rules | Tenant khác không đọc action; terminal không quay ngược tùy tiện |
| S4: đưa cập nhật tới UI | Handshake, subscription scope, reader/writer và bounded queue | Cleanup đúng, slow client không giữ vô hạn tài nguyên |

Ta dựng status trước realtime: khi notification mất, vẫn có đường đọc trạng thái. Sau đó stream cải thiện trải nghiệm, không phải nơi duy nhất cất kết quả nghiệp vụ.

## 4. Phương án và trade-off

**Giữ HTTP mở tới khi thiết bị xong:** ít endpoint nhưng dễ vượt timeout và kết quả trở nên không chắc khi client rời. **Accepted + action ID + polling:** thêm state và API nhưng tách lifetime request khỏi command. Ta chọn mô hình thứ hai cho thao tác mẫu dài.

**Polling:** dễ phục hồi và quan sát, đổi lại có request lặp và độ trễ cập nhật. **WebSocket/SockJS:** đẩy dữ liệu khi có event, đổi lại cần auth/connection/reconnect/backpressure. Có thể dùng kết hợp; không cần thay mọi API đọc bằng stream.

**Tự viết hub:** chủ động protocol nhưng phải sở hữu mọi lifecycle. **Transparent proxy:** phù hợp khi cần giữ upstream protocol, vẫn phải giữ credential/trust boundary. Maestro có websocket proxy và broadcast module với trách nhiệm khác nhau; lab WebSocket không có nghĩa sản phẩm dùng chung một hub tự viết cho mọi luồng.

**Outbox:** giữ ý định gửi và state nhất quán trong DB; đổi lại cần worker và deduplication. Database transaction không bao phủ thiết bị bên ngoài, nên không suy ra thiết bị chỉ thực thi đúng một lần.

## 5. Plan tới code

1. [035](../sessions/035/BAI-HOC.md): theo command từ nhận request, fingerprint, action record và outbox tới worker/polling; đọc cả retry và crash window.
2. [036](../sessions/036/BAI-HOC.md): theo handshake → subscribe → message queue → writer → disconnect; kiểm tra identity/scope, concurrent writes và cleanup.
3. [Milestone system](../MILESTONE-SYSTEM.md): xem package/action probe được ghép đến đâu. Protocol mẫu không tự tương đương SockJS/STOMP production.

**Giới hạn implementation:** session 035 dùng map và mutex trong một process để chạy mô hình transaction/version/outbox, kèm recipe SQL cho adapter PostgreSQL. Lab không có durability và không chứng minh worker phục hồi sau process crash. Các task lưu bền/dispatch ở trên mô tả thiết kế cần có; để triển khai thật phải thay bằng database transaction, unique constraint và worker/recovery có kiểm chứng. Không dùng map lab giữa nhiều replica.

Để đối chiếu Tech Toolbox, dùng các bài flow trong [bản đồ Maestro](../LUONG-BEN-TRONG-MAESTRO.md). Không đưa token upstream ra browser chỉ để làm stream chạy nhanh hơn.

## 6. Nghiệm thu

E07-AC1: accepted khác completed; E07-AC2: retry cùng key và payload có nghĩa rõ; E07-AC3: tenant khác không poll/subscribe được; E07-AC4: state transition và duplicate delivery được xử lý; E07-AC5: disconnect/cancel/overflow có đường cleanup.

Tests ở 035/036 chứng minh cơ chế mẫu. Device action thật cần provider evidence, reconciliation và policy riêng. [E08](08-van-hanh-va-nghiem-thu.md) gom các khả năng đã học thành kế hoạch vận hành/nghiệm thu có bằng chứng.
