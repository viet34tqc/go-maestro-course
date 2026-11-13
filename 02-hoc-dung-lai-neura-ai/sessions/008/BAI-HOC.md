# Buổi 08 — Đối chiếu history, stale response và xóa dữ liệu đúng chỗ

[Mục lục](../../README.md) · [Bài tập](BAI-TAP.md) · [Lời giải](LOI-GIAI.md)

Thời lượng gợi ý: 75–110 phút. Hãy hoàn thành buổi trước; chỉ mở lời giải sau khi tự thử và ghi lại điều chưa hiểu.

## 1. Learning objectives

Bạn viết reconcile theo messageId, chọn policy local thắng và giữ thứ tự ổn định. Bạn ngăn history về muộn ghi đè message mới, ngăn request history cũ thắng request mới và bảo đảm xóa session không làm nó hồi sinh.

## 2. Fundamental concepts

History là snapshot đã được ghi nhận trước đó; state đang stream là dữ liệu sống. Trộn hai nguồn bằng cách nối array sẽ tạo message trùng ID. Thay toàn bộ state bằng history lại có thể xóa phần text vừa nhận. Reconcile trong bài dùng Map theo id: thêm remote trước, rồi local ghi đè cùng id, cuối cùng sắp xếp theo order và id để kết quả xác định.

Local thắng là một quyết định, không phải chân lý cho mọi sản phẩm. Nó giữ nội dung hiện đang đọc khi snapshot cũ thiếu delta mới. Bản học không xử lý xung đột sửa message từ nhiều thiết bị, đồng hồ server hay tombstone cho message bị xóa. Khi có các nhu cầu đó, cần version trên server và contract đồng bộ rõ hơn.

Controller có revision tăng mỗi khi state thay đổi. Lúc restore bắt đầu, nó chụp revision. Khi kết quả về, nếu revision đã khác thì bỏ toàn bộ history response. Đây là policy bảo thủ: ưu tiên không làm mất dữ liệu mới hơn việc cố merge mọi response đang đua. historyEpoch còn bảo đảm chỉ request restore mới nhất được áp dụng dù local revision chưa đổi.

Xóa hội thoại dispose controller và xóa record trong MemoryHistory. Response load đã chụp trước lúc xóa có thể vẫn về, nhưng disposed guard ngăn ghi lại state. Bỏ Map entry mà không vô hiệu hóa công việc cũ là chưa giải quyết race. Chỉ abort request history cũng chưa đủ nếu lớp ngoài vẫn resolve Promise sau abort.

MemoryHistory cố ý chụp message trước timer để dễ tái hiện response cũ. Dữ liệu chỉ nằm trong RAM; reload trang sẽ mất. Không có API lưu server và không có cam kết đồng bộ bền vững.

## 3. Mental model

History giống ảnh chụp của quyển sổ lúc trước. Khi ảnh đang được mang tới mà bạn đã viết thêm, đừng lấy ảnh cũ thay quyển sổ. Revision là dấu “đã có thay đổi”, historyEpoch là số thứ tự chuyến giao ảnh.

## 4. Worked examples

```ts
import { reconcile, MemoryHistory } from './history';
import { Controller } from './controller';
import { MockAgent } from './transport';
import { createConversation, type Message } from './domain';
const remote: Message[] = [{ id: 'm', role: 'assistant', text: 'cũ', order: 1 }];
const local: Message[] = [{ id: 'm', role: 'assistant', text: 'mới', order: 1 }];
console.assert(reconcile(remote, local)[0].text === 'mới');
const history = new MemoryHistory();
const controller = new Controller(createConversation('c'), new MockAgent());
const loading = controller.restore(history);
const sending = controller.send('Dữ liệu mới');
console.assert(await loading === false);
await sending;
controller.dispose();
```

Send dispatch begin ngay, nên revision đổi trước khi timer history hoàn tất. Kết quả false có nghĩa policy đã chủ động bỏ response cũ, không phải một lỗi mạng.

## 5. Why & Trade-offs

Revision guard dễ hiểu và kiểm chứng nhưng có thể bỏ response vẫn hữu ích chỉ vì một thay đổi nhỏ. Giải pháp tinh hơn cần merge theo field hoặc version message. Không dùng một biến loading chung cho history và run: tải lịch sử khác gửi câu hỏi. Xóa local trong bài không có nghĩa đã xóa dữ liệu trên server của Neura.

[Buổi trước](../007/BAI-HOC.md) · [Buổi sau](../009/BAI-HOC.md)
