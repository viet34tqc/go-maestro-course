# E06 — Thêm chức năng mà vẫn giữ hành vi ứng dụng đang dùng

[Các epic](README.md) · [Trước: E05](05-du-lieu-va-tich-hop.md) · [Tiếp: E07](07-action-va-realtime.md)

## 1. Requirement được giao

“Cần đưa thêm một chức năng nghiệp vụ vào Maestro. Có chức năng lấy dữ liệu ở nhiều nguồn. Với endpoint thay thế hệ cũ, frontend phải tiếp tục nhận đúng hành vi đã cam kết.”

Ta đã có hạ tầng nhưng hạ tầng chưa tự tạo ra business feature. Epic này dạy đi từ một operation có contract đến module, provider calls và phương án kiểm chứng. Không coi việc sinh proto/handler là đã hoàn thành nghiệp vụ.

## 2. Phân tích và làm rõ contract

| Câu hỏi | Cách chốt trong bài | Điều dễ sai nếu bỏ qua |
| --- | --- | --- |
| Feature mới hay migrate? | Ghi rõ từng operation | Thiết kế mới có thể đúng nhưng làm hỏng consumer cũ |
| Output cần normalize hay giữ raw? | Theo contract operation | Mất envelope, null/empty hoặc field provider-specific |
| Một nguồn lỗi có cho trả phần còn lại? | Chỉ khi contract cho phép | Trả 200 thiếu dữ liệu nhưng consumer tưởng đầy đủ |
| Thứ tự/pagination/default ra sao? | Ghi ví dụ input/output và parity cases | Hai lần chạy cho thứ tự khác hoặc default khác hệ cũ |
| Được gọi những target nào? | Provider config tin cậy và giới hạn concurrency | Request tự đưa URL hoặc fanout vô hạn |

Ví dụ bài fanout lấy cơ chế từ reporting để dạy một operation đọc mẫu. Reporting `GetDeviceStatistics` production dùng POST; không đổi nó thành GET chỉ vì tên bài có GET. Chính method, path, operationId và security của operation đích là nguồn xác định contract.

## 3. Chia việc từ operation

| Story | Task cần làm | Bằng chứng |
| --- | --- | --- |
| S1: operation rõ nghĩa | Inputs/defaults/errors/security/examples và acceptance cases | Có thể đánh giá output mà chưa cần nhìn code |
| S2: đi được qua module | Proto, domain capability, handler, provider adapter và registration | Operation không thiếu serving RPC/descriptor/route |
| S3: lấy dữ liệu nhiều nguồn | Task list có concurrency budget; merge và partial policy tường minh | Không đảo thứ tự, bỏ lỗi hoặc trộn scope |
| S4: thay được endpoint cũ | Golden fixtures/parity cho cả happy và negative cases | Method/envelope/null/default/status vẫn theo contract |

Trong repo Maestro, khi thực sự đổi danh tính/access policy endpoint công khai, còn phải đồng bộ route manifest và default rule seed. Khóa học giải thích trách nhiệm đó; thay đổi tài liệu học không sửa endpoint sản phẩm.

## 4. So phương án

**Module chung chứa mọi feature:** ít process nhưng ownership/release và dependency dễ gắn chặt. **Module theo phạm vi nghiệp vụ:** thêm registration/deployment nhưng boundary rõ. Ta lấy mẫu module hiện có để dạy; không tự tách microservice cho mỗi endpoint.

**Gọi nguồn tuần tự:** dễ hiểu, latency cộng dồn. **Fanout song song có giới hạn:** giảm thời gian chờ nhưng cần context, capacity, merge và error policy. **Song song không giới hạn:** có thể làm dependency quá tải. Bài chọn bounded concurrency khi có nhiều tác vụ độc lập.

**All-or-nothing:** phù hợp khi dữ liệu thiếu làm kết quả vô nghĩa. **Partial result có chỉ dấu lỗi:** giữ phần hữu ích nhưng consumer phải hiểu phần thiếu. Ta chỉ chọn sau khi requirement xác nhận; không dùng partial như cách che lỗi.

**Viết lại response cho đẹp:** dễ làm mất tương thích. Với migration, ta giữ contract, ghi rõ điểm bất thường và chỉ đổi có version/thỏa thuận riêng.

## 5. Plan tới code

1. [033](../sessions/033/BAI-HOC.md): theo một operation từ contract tới domain/provider/handler, rồi registration và những phần còn phải nối.
2. [034](../sessions/034/BAI-HOC.md): lập danh sách fetch, giới hạn song song, giữ thứ tự/partial policy và kiểm tra parity.
3. [Milestone system](../MILESTONE-SYSTEM.md): xem cách lấy source các lab và probe. Business workspace chưa tự là một server đã gắn mọi RPC vào transport.

Khi xem code, theo một acceptance case xuyên từng boundary thay vì đọc hết folder trước. Ví dụ một provider lỗi: adapter trả lỗi gì, layer gộp giữ hay hủy kết quả, contract trả envelope/status nào.

## 6. Nghiệm thu

E06-AC1: operation có traceability tới task và test; E06-AC2: tenant/capability kiểm trước provider; E06-AC3: partial policy, default và thứ tự đúng contract; E06-AC4: negative/parity cases không bị bỏ để làm test xanh; E06-AC5: phân biệt lab module với operation đã chạy qua Envoy.

Đọc [phạm vi/parity](../PHAM-VI-VA-PARITY.md) trước khi nói “đã dựng lại Maestro”. Epic tiếp theo xử lý business action có thời gian sống dài hơn một request: [E07](07-action-va-realtime.md).
