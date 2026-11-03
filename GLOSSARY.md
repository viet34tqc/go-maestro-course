# Glossary

Technical terms giữ tiếng Anh để đối chiếu source và documentation.

| Term | Ý nghĩa trong bộ bài học |
|---|---|
| Language feature | Cơ chế của Go compiler/runtime: struct, method, interface, generic type parameter. |
| Idiom | Cách viết thông dụng tận dụng language features, như comma-ok hoặc deferred cleanup. |
| Design pattern | Cách tổ chức responsibilities và dependencies cho một nhóm vấn đề lặp lại. |
| Architecture | Các boundaries, data/control flows và operational tradeoffs giữa components. |
| Provider | Hệ thống hoặc implementation cung cấp một capability; không tự đồng nghĩa với tenant. |
| Adapter | Component chuyển contract/data của một bên sang contract/data của bên kia. |
| Handler / controller | Boundary nhận request, gọi application/domain behavior và map response. |
| Port | Contract mà business/application component cần, thường biểu diễn bằng interface hẹp. |
| Repository / Store | Abstraction của persistence hoặc resource access; tên phải khớp trách nhiệm thực. |
| Constructor | Function theo convention tạo instance; không phải keyword hay cơ chế tự động của Go. |
| Composite literal | Biểu thức tạo value như Config{Timeout: d}; keyed fields giúp call site rõ nghĩa. |
| Pointer receiver | Receiver *T; ảnh hưởng mutation, copying và method sets, không bảo đảm nhanh hơn. |
| Method set | Tập methods của type; determines interface satisfaction và các lời gọi hợp lệ. |
| Defined type / alias | Defined type tạo identity kiểu riêng; alias đặt tên khác cho cùng type. |
| Zero value | Giá trị mặc định của type; useful zero value là một lựa chọn thiết kế API. |
| Typed nil | Interface có thể chứa concrete nil pointer mà bản thân interface vẫn khác nil. |
| Encapsulation | Giới hạn representation/API được truy cập; trong Go thường ở package boundary. |
| Composition / embedding | Ghép components; embedding có thể promote methods, không phải class inheritance. |
| Delegation | Method chuyển công việc cho dependency, có thể thêm mapping hoặc policy. |
| Dependency injection | Cung cấp dependency từ bên ngoài thay vì component tự tìm/tạo dependency ẩn. |
| Composition root | Nơi tạo và nối dependency graph cùng lifecycle ownership. |
| Closure | Function value giữ các variables từ lexical scope bên ngoài. |
| Invariant | Điều kiện cần luôn đúng trong phạm vi contract được xác định. |
| Ownership | Ai chịu trách nhiệm mutation, lifecycle và cleanup của dữ liệu/resource. |
| Context | Mang cancellation, deadline và request-scoped values; không thay thế dependency container. |
| Deadline / timeout | Deadline là thời điểm giới hạn; timeout là duration dùng tạo deadline. |
| Backpressure | Cơ chế làm chậm/từ chối công việc mới để tránh backlog vượt capacity. |
| Fan-out / fan-in | Phân công việc tới nhiều dependencies rồi thu/gom kết quả. |
| Partial success | Contract cho phép một phần kết quả thành công; cần thể hiện phần thiếu và lỗi. |
| Idempotency | Lặp một operation có cùng hiệu ứng logic với thực hiện một lần theo contract. |
| TTL / LRU | TTL giới hạn tuổi dữ liệu; LRU là eviction policy theo mức độ được dùng gần đây. |
| Request coalescing | Các callers chia sẻ cùng in-flight work theo key; khác với cache kết quả đã có. |
| Lease | Quyền coordination có expiry; cần ownership token và xử lý owner cũ, không tự cho exactly-once. |
| AuthN / AuthZ | Authentication xác minh identity; authorization quyết định identity được làm gì. |
| Trust boundary | Nơi thay đổi mức tin cậy và cần kiểm tra/loại bỏ thông tin không đáng tin. |
| Data plane / control plane | Data plane xử lý traffic; control plane quyết định/phân phối configuration. |
| Descriptor / contract | Descriptor mô tả machine-readable schema; contract còn bao gồm observable behavior. |
| Migration / compatibility | Chuyển đổi implementation/schema và giữ những behaviors client được cam kết. |
| Cardinality | Số tổ hợp label values; cardinality không giới hạn làm metrics tốn tài nguyên. |
| Benchmark / profile / fuzzing | Lần lượt: đo workload, tìm chi phí runtime, khám phá inputs và properties. |

## Bổ sung nền tảng và concrete stack

| Term | Cách hiểu để chọn thiết kế | Bài |
|---|---|---|
| Backing array | Storage các slices có thể cùng dùng; copy slice header không tách dữ liệu | A21 |
| Rune / byte | Unicode code point / một byte; số rune không luôn là số ký tự hiển thị | A23 |
| Streaming | Xử lý dữ liệu qua Reader/Writer theo từng phần với ownership/limits | A24 |
| Calendar arithmetic | Thay đổi ngày lịch theo timezone; khác cộng elapsed duration | A26 |
| Happens-before | Quan hệ synchronization làm writes quan sát được giữa goroutines | B16 |
| Connection pool | Tái sử dụng và giới hạn connections; không tự giới hạn tất cả application work | B18/B20 |
| Idempotency | Lặp operation có semantics được định nghĩa, không tạo thêm logical effect ngoài contract | B25 |
| Outbox | Lưu intent/event cùng transaction của business state để xử lý publish sau | B25 |
| Presence | Có field hay không là thông tin riêng với giá trị zero | A20/D02 |
| Transcoding | Ánh xạ HTTP/JSON request sang gRPC message/method theo descriptor/bindings | D04 |
| ACK / NACK | Client chấp nhận / từ chối config version; cần nhìn cùng resource/version/nonce protocol | D10 |
| Span / trace | Một operation / chuỗi operations liên quan qua propagation | D11 |
| Cardinality | Số tổ hợp labels tạo time series; IDs không giới hạn có thể gây chi phí lớn | D11 |

Tên thư viện không đồng nghĩa guarantee: GORM không bỏ nhu cầu SQL, Redis lease không chứng minh exactly-once, và OpenTelemetry instrumentation không tự chứng minh SLO.
