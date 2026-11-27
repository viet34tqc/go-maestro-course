# E02 — Tra cứu vẫn có kiểm soát khi provider chậm hoặc lỗi

[Các epic](README.md) · [Trước: E01](01-tra-cuu-thiet-bi.md) · [Tiếp: E03](03-gateway-va-nhieu-service.md)

## 1. Requirement được giao

“Nhân viên phải nhận kết quả hoặc lỗi trong thời gian có giới hạn. Nhiều người cùng xem một thiết bị không được tạo tải thừa ngoài kiểm soát. Khi cập nhật service, request đang xử lý cần được kết thúc hoặc hủy có quy tắc.”

E01 đã cho ta đường đi đúng, nhưng fake trả lời nhanh chưa cho biết app sẽ làm gì khi backend bên ngoài đứng, trả body quá lớn hoặc dữ liệu lỗi. Epic này đưa các điều kiện đó vào thiết kế, rồi ghép HTTP foundation.

## 2. Phân tích và chốt phạm vi

| Điều cần làm rõ | Quyết định cho bản học | Ảnh hưởng |
| --- | --- | --- |
| Chấp nhận dữ liệu cũ không? | Cho phép một số lookup dùng TTL cấu hình | Cache chỉ bật cho dữ liệu được phép stale; không áp cho mọi endpoint |
| Hai request cùng ID có luôn cùng nghĩa? | Chỉ khi cùng scope và representation | Key phải có tenant/provider/device và các chiều ảnh hưởng kết quả |
| Một caller bỏ chờ thì sao? | Không tự hủy việc còn caller khác cần | Tách caller context với shared-work context |
| Có retry mọi lỗi? | Chỉ retry lỗi tạm thời của thao tác đọc theo policy | Tổng budget có giới hạn; không áp cùng quy tắc cho action ghi |
| Shutdown chờ bao lâu? | Có drain và deadline | Không nhận việc mới rồi chờ vô hạn |

Timeout và TTL là chính sách cần cấu hình/đo; bài không bịa một SLA production. Mục tiêu học là hiểu budget đi qua các lớp và test được khi vượt budget.

## 3. Chia việc theo rủi ro

| Story | Task và thứ tự | Bằng chứng cần có |
| --- | --- | --- |
| S1: gọi nguồn có giới hạn | Tạo client có owner; deadline/body limit; đóng body; adapter giữ presence | Dependency không thể giữ request/tài nguyên vô hạn |
| S2: lỗi có nghĩa ổn định | Phân loại lỗi trước, rồi thêm retry được phép | Invalid/not-found/timeout không bị biến thành thành công |
| S3: cấu hình có thể kiểm soát | Parse và validate config ở startup; nối dependency tập trung | Config sai bị phát hiện trước khi nhận traffic |
| S4: giảm tải lookup hợp lệ | Cache theo scope/capacity, sau đó gộp fetch đang chạy | Không rò tenant; người gọi không sửa được dữ liệu cache dùng chung |
| S5: dừng và ghép app | Drain, cleanup, boundary tests, snapshot foundation | Có đường chạy HTTP tới fixtures và ghi rõ giới hạn |

Làm cache sau khi error contract rõ để biết kết quả nào được giữ. Làm singleflight sau cache để thấy khác nhau giữa dùng lại dữ liệu đã có và dùng chung tác vụ đang chạy.

## 4. So phương án và quyết định

**Gọi upstream mọi lần** cho dữ liệu mới nhất nhưng tăng độ trễ và tải. **Cache TTL** giảm gọi nguồn, đổi lại chấp nhận stale và cần invalidation/scope/capacity. Ta chỉ dùng cho lookup phù hợp; dữ liệu cần realtime có thiết kế khác.

**Mỗi caller có fetch riêng** đơn giản về cancellation nhưng có stampede. **Một fetch chung** giảm tải nhưng cần owner, giới hạn lifetime và chính sách khi caller rời. Ta dạy tách context, không dùng context caller đầu làm owner mặc định.

**Retry ở mọi tầng** tăng cơ hội vượt budget và nhân số lần gọi. Ta đặt policy rõ ở nơi sở hữu thao tác, giữ context và số lần hữu hạn. Với ghi dữ liệu, cần idempotency ở E07 trước khi bàn retry tương tự.

**Dừng process ngay** dễ mất việc đang chạy; **đợi vô hạn** có thể chặn rollout. Ta dừng admission, cho việc hợp lệ hoàn tất trong budget rồi hủy/force-stop theo contract.

## 5. Plan tới code

| Bước | Session | Kết quả được giảng |
| --- | --- | --- |
| 1 | [007](../sessions/007/BAI-HOC.md), [008](../sessions/008/BAI-HOC.md) | HTTP client có giới hạn; adapter chuyển dữ liệu đúng nghĩa |
| 2 | [009](../sessions/009/BAI-HOC.md), [010](../sessions/010/BAI-HOC.md) | Error/retry policy và config được kiểm soát |
| 3 | [011](../sessions/011/BAI-HOC.md), [012](../sessions/012/BAI-HOC.md) | Cache và shared work có scope, ownership riêng |
| 4 | [013](../sessions/013/BAI-HOC.md), [014](../sessions/014/BAI-HOC.md) | Shutdown và tests đi qua boundary |
| 5 | [015](../sessions/015/BAI-HOC.md), [016](../sessions/016/BAI-HOC.md) | Đặt foundation vào bản đồ Maestro, ghép snapshot chạy độc lập |

Buổi 015 giới thiệu kiến trúc transport để chuẩn bị E03; chưa có nghĩa foundation đã triển khai Envoy/xDS. Xem [source ghép](../UNG-DUNG-HOAN-CHINH.md) và [cách chạy/ghép](../CACH-GHEP-CAC-MILESTONE.md).

## 6. Nghiệm thu

E02-AC1: deadline/cancel/body limit đi đúng đường lỗi; E02-AC2: không cache lẫn scope hoặc lộ mutable reference; E02-AC3: caller rời không phá shared work còn hợp lệ; E02-AC4: drain có budget; E02-AC5: snapshot HTTP có fixture/test boundary, phân biệt phần đã chạy và chưa chạy.

Đọc assertions trong 007–014 rồi xem wiring ở 016. [Ghi nhận kiểm tra foundation](../KIEM-TRA.md) là bằng chứng của lần kiểm tra được ghi ở đó, không tự suy ra máy hiện tại đã chạy. Bước tiếp theo là [E03](03-gateway-va-nhieu-service.md), nơi nhiều backend cần dùng chung cửa vào.
