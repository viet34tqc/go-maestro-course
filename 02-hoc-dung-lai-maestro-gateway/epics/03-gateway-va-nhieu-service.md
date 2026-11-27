# E03 — Nhiều backend cùng phục vụ qua một gateway

[Các epic](README.md) · [Trước: E02](02-provider-va-do-tin-cay.md) · [Tiếp: E04](04-danh-tinh-va-phan-quyen.md)

## 1. Requirement được giao

“Ứng dụng cần một địa chỉ API chung dù các chức năng do nhiều backend cung cấp. Bên ngoài dùng HTTP/JSON; bản học chọn gRPC bên trong để tiếp cận kiến trúc Maestro. Khi service/route thay đổi, đội vận hành cần cập nhật cấu hình có kiểm soát.”

Ta đã có use case và adapter ở foundation. Requirement mới liên quan **cách đưa request đến service**, không yêu cầu viết lại logic đọc device. Dạy transport riêng giúp phân biệt lỗi định tuyến, lỗi chuyển đổi HTTP/gRPC và lỗi provider.

## 2. Làm rõ requirement trước khi chọn xDS

| Câu hỏi | Quyết định bản học | Điều phải bảo vệ |
| --- | --- | --- |
| HTTP contract có đổi khi dùng gRPC? | Giữ canonical contract của milestone transport | So method/path/field/default của chính API lab, không suy ra giống mọi endpoint Maestro |
| Route ít thay đổi thì sao? | Bắt đầu từ bootstrap tĩnh, sau đó học dynamic config | Không coi xDS là điều kiện để viết một API nhỏ |
| Ai được đăng ký service? | Registry/control là kênh cấu hình tin cậy | Browser không được tự khai backend URL/descriptor |
| Cần tenant route riêng lúc nào? | Khi policy/deployment yêu cầu; route chung vẫn có thể resolve provider trong handler | Không nhầm routing service với chọn provider nghiệp vụ |
| “Gửi config thành công” nghĩa là gì? | Phân biệt publish, Envoy nhận và ACK/NACK | Snapshot bị từ chối không được coi đã phục vụ traffic mới |

Đây là quyết định dạy kiến trúc tương tự Maestro. Một sản phẩm đơn giản hơn có thể dùng HTTP nội bộ và config tĩnh; chính requirements vận hành và lựa chọn nền tảng làm xuất hiện control plane.

## 3. Phân rã công việc

| Story | Task triển khai | Nghiệm thu |
| --- | --- | --- |
| S1: contract nội bộ rõ | Proto schema/presence, codegen, gRPC server và interceptor | Gọi RPC đúng, metadata/deadline đi đúng boundary |
| S2: HTTP gọi được RPC | HTTP annotation/OpenAPI, descriptor và Envoy bootstrap | Một request HTTP map đúng method/path/field vào RPC |
| S3: service khai báo với control | Validate registration và lấy đủ descriptor dependencies | Registry không nhận đăng ký thiếu/sai rồi phát config hỏng |
| S4: thay config có kiểm soát | Snapshot xDS, ADS stream, ACK/NACK và tenant route policy | Có version/case invalid; header không tin cậy không đổi scope |
| S5: nhiều module và logic cũ | Composition/lifecycle và bridge sang foundation | Backend vẫn gọi use case cũ; có phân loại bằng chứng tích hợp |

Thứ tự là schema → gRPC → HTTP tĩnh → registration → dynamic config → nhiều module → bridge. Nếu đưa xDS vào trước khi RPC đơn giản chạy đúng, một lỗi HTTP sẽ có quá nhiều lớp để kiểm tra.

## 4. Trade-off và lý do chọn

**HTTP trực tiếp cho mọi service:** ít công cụ sinh mã, debug dễ; từng service phải giữ contract/policy triển khai nhất quán. **HTTP ngoài, gRPC trong qua Envoy:** dùng contract typed và cơ chế gateway của Maestro, đổi lại có proto annotations, generated code, descriptor và một hop. Bản học chọn phương án sau để hiểu hệ đang dùng, không khẳng định gRPC luôn nhanh hoặc tốt hơn.

**Config tĩnh:** dễ kiểm tra diff, đủ cho topology ít đổi nhưng phải quản lý cập nhật theo cách khác. **Control plane xDS:** cập nhật resource động, đổi lại có registry, validation, version và trạng thái phân phối config cần vận hành. Ta dạy cả bước tĩnh để hiểu chi phí của bước động.

**Đưa nghiệp vụ vào Envoy/control:** có thể giảm một lớp gọi nhưng trộn cấu hình traffic với provider rules. Ta giữ use case trong backend; control cấp config, data plane chuyển traffic. PDP trong control của sản phẩm là trách nhiệm quyền riêng, được giải thích trong kiến trúc và E04, không suy từ xDS.

## 5. Plan tới code

| Bước | Session | Điều theo dõi |
| --- | --- | --- |
| 1 | [017](../sessions/017/BAI-HOC.md), [018](../sessions/018/BAI-HOC.md) | Contract/presence/codegen và RPC boundary |
| 2 | [019](../sessions/019/BAI-HOC.md) | HTTP → Envoy → gRPC với config tối thiểu |
| 3 | [020](../sessions/020/BAI-HOC.md), [021](../sessions/021/BAI-HOC.md) | Đăng ký, descriptor closure và xDS publication |
| 4 | [022](../sessions/022/BAI-HOC.md), [023](../sessions/023/BAI-HOC.md) | Trusted tenant route và nhiều service/lifecycle |
| 5 | [024](../sessions/024/BAI-HOC.md) | Ghép transport rồi nối foundation qua bridge |

Source tổng hợp và lệnh codegen/smoke test nằm ở [milestone transport](../MILESTONE-TRANSPORT.md). Các API/version của lab theo milestone đó; không đổi endpoint production khi học.

## 6. Nghiệm thu và giới hạn

E03-AC1: proto/generated API/descriptor nhất quán; E03-AC2: HTTP map đúng RPC; E03-AC3: đăng ký/config sai không được coi thành công; E03-AC4: route không tin tenant do caller tự khai; E03-AC5: bridge dùng foundation thay vì viết một nghiệp vụ thứ hai.

Đọc riêng kết quả codegen, bufconn gRPC, xDS validation/stream và smoke HTTP xuyên Envoy. Các bằng chứng này không thay nhau. Chưa ghép identity thật thì không đưa API lab ra công khai. [E04](04-danh-tinh-va-phan-quyen.md) sẽ thay fixture bằng danh tính được xác minh.
