# Buổi 11 — Nhiều hội thoại, recovery và chính sách retry rõ ràng

[Mục lục](../../README.md) · [Bài tập](BAI-TAP.md) · [Lời giải](LOI-GIAI.md)

Thời lượng gợi ý: 75–110 phút. Hãy hoàn thành buổi trước; chỉ mở lời giải sau khi tự thử và ghi lại điều chưa hiểu.

## 1. Learning objectives

Bạn thêm điều hướng theo conversationId, chạy song song hai hội thoại mà state không lẫn và retry có chủ ý sau failed/aborted. Bạn phân biệt gửi lại cùng prompt với khôi phục một stream đã đứt.

## 2. Fundamental concepts

SessionOwner đã tách controller từ buổi 7; bây giờ UI chỉ cần render danh sách ID và gọi select. Việc chuyển hội thoại không gọi stop nên A có thể tiếp tục trong khi người dùng gửi B. View được gắn key theo activeId, do đó draft của view cũ được reset. Đây là policy đơn giản của khóa học; nếu sản phẩm cần nhớ draft riêng từng hội thoại, phải đưa draft vào một store theo ID hoặc giữ các view mounted.

Recovery bắt đầu bằng việc giữ sự thật: partial text vẫn được giữ khi failed hoặc aborted, phase và thông báo cho biết nó chưa hoàn chỉnh. UI không tự đổi nó thành completed để tránh người dùng tin câu trả lời thiếu. Sau lỗi, người dùng có thể gửi câu hỏi mới hoặc chủ động thử lại câu hỏi trước.

Retry ở controller chỉ hợp lệ với failed/aborted. Nó tìm user message cuối cùng và gọi send với cùng text, tạo runId mới và hai message mới. Vì vậy retry không phải resume, cũng không bảo đảm không phát lại side effect trên backend. Với mock, `/loi` luôn gây lỗi lần nữa; muốn hoàn tất, sửa câu hỏi rồi gửi mới. Không thêm tự retry vô hạn cho một lỗi deterministic.

Xóa hội thoại đang chạy dispose đúng controller, rồi chọn hội thoại còn lại. Nút chọn dùng id làm key và aria-current để thể hiện mục hiện tại. Số thứ tự trong nhãn có thể thay đổi sau delete, còn identity trong code vẫn không đổi. Trong hệ thống thật có thể dùng title ổn định và quy trình xác nhận xóa; bản học tập trung vào tài nguyên và race.

## 3. Mental model

Mỗi hội thoại là một hộp thư riêng có nhân viên xử lý riêng. Chuyển màn hình sang hộp B không chuyển thư đang gửi cho A sang B. Thử lại là gửi một phong bì mới, có mã theo dõi mới, dù nội dung câu hỏi giống lần trước.

## 4. Worked examples

```ts
import { SessionOwner } from './owner';
import { MockAgent } from './transport';
const owner = new SessionOwner(new MockAgent());
const a = owner.getSnapshot().activeId!;
const runA = owner.get(a).send('A');
owner.create();
const b = owner.getSnapshot().activeId!;
const runB = owner.get(b).send('B');
await Promise.all([runA, runB]);
console.assert(owner.get(a).getSnapshot().messages.at(-1)?.text.includes('A'));
console.assert(owner.get(b).getSnapshot().messages.at(-1)?.text.includes('B'));
owner.dispose();
```

Hai Promise chạy đồng thời nhưng controller khác nhau. Kiểm tra tốt hơn không chỉ tìm chữ A/B; test cuối còn điều khiển thứ tự run cũ và mới bằng ManualAgent để không phụ thuộc timing.

## 5. Why & Trade-offs

Cho nhiều hội thoại cùng chạy thuận tiện nhưng dùng nhiều kết nối và bộ nhớ hơn. Có thể thêm một scheduler giới hạn tổng run khi yêu cầu thật xuất hiện. Retry thủ công tránh gửi lặp ngoài ý muốn nhưng đòi hỏi người dùng nhận biết lỗi. Khôi phục stream thật cần cursor/sequence và hỗ trợ từ server, không thể suy ra từ một nút Thử lại.

[Buổi trước](../010/BAI-HOC.md) · [Buổi sau](../012/BAI-HOC.md)
