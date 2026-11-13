# Buổi 04 — Controller, cancellation và hàng rào epoch

[Mục lục](../../README.md) · [Bài tập](BAI-TAP.md) · [Lời giải](LOI-GIAI.md)

Thời lượng gợi ý: 75–110 phút. Hãy hoàn thành buổi trước; chỉ mở lời giải sau khi tự thử và ghi lại điều chưa hiểu.

## 1. Learning objectives

Bạn điều phối begin → đọc stream → terminal mà reducer vẫn thuần. Bạn cài Stop, retry, subscribe và dispose; kiểm tra được run A về muộn sau khi run B bắt đầu mà không sửa state của B.

## 2. Fundamental concepts

Controller giữ state và điều phối công việc bất đồng bộ. Nó tạo runId, lưu AbortController, gửi begin vào reducer rồi đọc Agent. Mỗi dispatch tạo state mới thì notify các listener. `getSnapshot` trả đúng object state đang giữ; nếu mỗi lần gọi lại tạo object mới, external store trong React sẽ nghĩ dữ liệu luôn thay đổi.

Một run có ít nhất hai dạng identity. runId là danh tính trong dữ liệu, còn epoch là quyền ghi vào controller ở thời điểm hiện tại. Mỗi send mới lấy một token từ epoch. Stop tăng epoch trước khi yêu cầu abort. Vì thế event cũ dù lọt qua transport vẫn thất bại ở phép so token. Đây là lớp bảo vệ riêng, không phụ thuộc đối tác có tuân thủ signal hay không.

Trong finally, chỉ run còn đúng epoch được xóa handle hiện tại. Nếu run A dọn dẹp muộn mà xóa handle của B, nút Stop sau đó không còn hủy đúng công việc. Guard ở finally quan trọng ngang guard ở vòng đọc event.

Controller xem EOF thiếu terminal là failed. Một kết nối đóng bình thường về mặt socket không chứng minh câu trả lời đã hoàn tất. Lỗi protocol do reducer ném cũng được bắt ở cùng đường lỗi. Stop đặt phase aborted ngay để UI phản hồi, trong khi transport được yêu cầu dọn riêng.

Retry của bản học tạo một run mới và thêm một cặp message mới từ câu hỏi cũ. Nó không sửa lại run cũ và không tự phát lại yêu cầu khi gặp lỗi. `dispose` gọi Stop và gỡ listener, lặp lại vẫn an toàn.

## 3. Mental model

Epoch là tấm thẻ ra vào có số phiên bản. Khi Stop được nhấn, thẻ cũ hết hiệu lực ngay; không cần chờ người cầm thẻ ra khỏi tòa nhà. Abort yêu cầu họ dừng làm việc, còn epoch quyết định họ có còn quyền ghi kết quả hay không.

## 4. Worked examples

```ts
import { Controller } from './controller';
import { createConversation } from './domain';
import { MockAgent } from './transport';
let id = 0;
const controller = new Controller(createConversation('c'), new MockAgent(), () => `r${++id}`);
const unsubscribe = controller.subscribe(() => console.log(controller.getSnapshot().phase));
const pending = controller.send('Kiểm tra Stop');
controller.stop();
await pending;
console.assert(controller.getSnapshot().phase === 'aborted');
unsubscribe();
controller.dispose();
controller.dispose();
```

Trong ví dụ Stop xảy ra trước delta đầu. Lệnh await chờ nhánh run cũ dọn xong; epoch bảo đảm catch của run cũ không đổi aborted thành failed. Muốn kiểm tra transport không nghe abort, buổi cuối có ManualAgent được điều khiển bằng deferred Promise.

## 5. Why & Trade-offs

Controller thêm một lớp nhưng giúp React không sở hữu timer và stream. Bản học cho gửi mới sau Stop dù công việc cũ đang dọn; epoch ngăn ghi sai nhưng không làm một transport không hợp tác tự biến mất. Backend thật có thể cần run cancellation endpoint và giới hạn số kết nối. Không được suy ra việc abort frontend đã hoàn tác một tool action trên server.

[Buổi trước](../003/BAI-HOC.md) · [Buổi sau](../005/BAI-HOC.md)
