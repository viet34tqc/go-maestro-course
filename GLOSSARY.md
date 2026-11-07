# Các từ thường gặp

Tra từ khi cần. Tên kỹ thuật giữ tiếng Anh để tìm được trong source và tài liệu gốc.

| Term | Hiểu nhanh |
|---|---|
| Struct | Gom các fields liên quan, ví dụ Device có ID và Name. |
| Composite literal | Tạo value ngay trong code: Device{Name: "router"}. |
| Keyed fields | Ghi tên field trước giá trị để không nhầm vị trí. |
| DTO | Struct chuyển dữ liệu giữa các phần, ví dụ response API. |
| Constructor | Hàm tạo object, thường tên NewService; không phải keyword Go. |
| Pointer receiver | Method nhận *T; có thể sửa object mà bên gọi đang giữ. |
| Method set | Những methods của type; dùng để xét type có implement interface không. |
| Interface | Những methods một bên cần; type có đủ methods thì implement ngầm định. |
| Defined type / alias | Defined type tạo type mới; alias thêm tên cho cùng type. |
| Zero value | Giá trị mặc định: int là 0, string là "", pointer là nil. |
| Typed nil | Interface chứa pointer nil có type; interface đó vẫn có thể khác nil. |
| Embedding | Nhúng type trong struct để dùng fields/methods theo quy tắc Go. |
| Delegation | Method chuyển việc cho dependency, ví dụ adapter gọi client.Fetch. |
| Dependency injection | Truyền dependency từ ngoài, ví dụ client hoặc hàm lấy giờ. |
| Composition root | Chỗ tạo và nối dependencies, thường ở main/startup. |
| Closure | Function dùng biến bên ngoài nó; có thể giữ và sửa biến đó. |
| Backing array | Array chứa phần tử slice; nhiều slices có thể dùng chung array này. |
| Copy / aliasing | Copy có thể vẫn dùng chung dữ liệu bên trong slice/map/pointer. |
| Ownership | Ai được sửa dữ liệu; hàm nào có trách nhiệm đóng resource. |
| Invariant | Điều phải luôn đúng, ví dụ số dư không được âm. |
| Contract | Điều hàm/API hứa với bên gọi: input, kết quả và các lỗi. |
| Boundary | Chỗ dữ liệu đi giữa các phần, ví dụ HTTP request vào handler. |
| Caller | Đoạn code gọi một hàm. |
| Mutation | Thay đổi dữ liệu đã có, ví dụ sửa tags[0]. |
| Provider | Bên cung cấp dữ liệu/chức năng, ví dụ AO hoặc CloudCheck. |
| Adapter | Chuyển dữ liệu/cách gọi của provider thành dạng service cần. |
| Handler | Nhận request, gọi xử lý và trả response. |
| Port | Interface mô tả việc service cần dependency làm. |
| Repository / store | Code đọc/ghi dữ liệu, ví dụ truy vấn database. |
| Context | Mang cancel, deadline và một số request values qua các lời gọi. |
| Timeout / deadline | Timeout là khoảng được chờ; deadline là thời điểm hết thời gian. |
| Fan-out | Chia một việc thành nhiều lời gọi đồng thời. |
| Partial success | Một số phần thành công, phần khác lỗi; kết quả phải nói rõ phần nào. |
| Backpressure | Làm chậm hoặc từ chối việc mới khi xử lý không kịp. |
| TTL | Thời gian cache/session được dùng trước khi hết hạn. |
| LRU | Khi cache đầy, bỏ entry lâu nhất chưa được dùng. |
| Coalescing | Nhiều requests cùng key chờ chung một fetch đang chạy. |
| Lease | Quyền làm việc có hạn dùng; hết hạn không tự dừng worker cũ. |
| Idempotency | Gửi lại cùng yêu cầu không tạo thêm kết quả logic ngoài điều đã hứa. |
| Outbox | Lưu event cần gửi cùng transaction với dữ liệu; gửi event sau. |
| AuthN / AuthZ | AuthN xác minh bạn là ai; AuthZ kiểm tra bạn được làm gì. |
| Control / data plane | Control plane tạo config; data plane dùng config xử lý requests. |
| Presence | Có gửi field hay không; khác với field có giá trị 0. |
| Descriptor | Dữ liệu mô tả Protobuf messages/services để tools/gateway đọc. |
| Transcoding | Chuyển HTTP/JSON thành gRPC/Protobuf theo mapping cấu hình. |
| ACK / NACK | Client chấp nhận / từ chối config update. |
| Trace / span | Trace theo dõi request qua nhiều bước; span là một bước. |
| Cardinality | Số tổ hợp metric labels; device ID có thể tạo quá nhiều series. |
| Benchmark / profile / fuzz | Đo tốc độ / tìm chỗ tốn tài nguyên / thử thêm inputs để tìm lỗi. |
| Byte / rune | Byte là đơn vị dữ liệu; rune là Unicode code point, chưa chắc một ký tự hiển thị trọn vẹn. |
| Streaming | Đọc/ghi từng phần thay vì giữ toàn bộ dữ liệu trong memory. |
| Calendar arithmetic | Tính theo ngày lịch/timezone; một ngày có thể khác 24 giờ ở vùng có DST. |
