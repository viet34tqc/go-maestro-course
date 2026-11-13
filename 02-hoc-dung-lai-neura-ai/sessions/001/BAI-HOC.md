# Buổi 01 — Đặt tên dữ liệu trước khi vẽ khung chat

[Mục lục](../../README.md) · [Bài tập](BAI-TAP.md) · [Lời giải](LOI-GIAI.md)

Thời lượng gợi ý: 75–110 phút. Hãy hoàn thành buổi trước; chỉ mở lời giải sau khi tự thử và ghi lại điều chưa hiểu.

## 1. Learning objectives

Bạn phân biệt được message, conversation và run; mô tả vai trò của từng ID; tự viết một model TypeScript đủ nhỏ để kiểm tra bằng mắt. Kết thúc buổi, bạn tạo được hội thoại rỗng mà chưa cần React.

## 2. Fundamental concepts

Một message là một đơn vị nội dung có tác giả và vị trí trong hội thoại. Conversation là nơi giữ nhiều message và context của chúng. Run là một lần thực hiện yêu cầu: cùng một hội thoại có thể trải qua rất nhiều run. Nếu lấy conversationId làm runId, một response cũ có thể bị coi là câu trả lời mới chỉ vì nó vẫn thuộc cùng hội thoại.

Model không phải bản sao giao diện. Màu bong bóng và ô nhập đang focus không giúp quyết định một delta thuộc lượt nào, nên chưa đặt vào domain. Ngược lại, `runId`, `assistantId` và `phase` cần có từ đầu vì reducer sẽ dựa vào chúng để kiểm tra event. `assistantId` chỉ rõ message đang được ghép text; tìm message cuối cùng rồi ghép bừa dễ hỏng khi history được thêm vào.

`RunEvent` dùng discriminated union: field `type` quyết định các field còn lại. Sau khi kiểm tra `event.type === 'delta'`, TypeScript biết có `text`. Điều này giúp tránh những tổ hợp như một event done nhưng lại bắt buộc có text. Nó chỉ kiểm tra code đã được type-check; JSON nhận từ bên ngoài vẫn cần runtime validation ở buổi 5.

Factory `createConversation` tạo object mới mỗi lần gọi. `active` gom định nghĩa trạng thái đang chạy vào một chỗ. Một boolean loading duy nhất sẽ không kể được người dùng đang chờ request, đang đọc stream, đã dừng hay đã thất bại.

## 3. Mental model

Hãy hình dung conversation như một hồ sơ, message như các trang ghi chép, run như một lần nhờ người khác bổ sung vào hồ sơ. Hồ sơ không đổi số khi có trang mới. Mỗi lần nhờ bổ sung lại cần một mã riêng để biết câu trả lời muộn có còn phù hợp không.

## 4. Worked examples

```ts
import { createConversation, active, type RunEvent } from './domain';
const a = createConversation('c-a', 'Thiết bị A');
const b = createConversation('c-b', 'Thiết bị B');
const event: RunEvent = { type: 'delta', runId: 'r-1', text: 'Xin chào' };
console.assert(a.messages !== b.messages);
console.assert(!active(a.phase));
console.assert(event.type === 'delta' && event.text === 'Xin chào');
```

Đặt đoạn thử ở `src/probe.ts` cạnh `domain.ts` nếu muốn chạy. Hai array khác nhau chứng minh factory không dùng chung kho message. `runId` của event chưa có quan hệ với state nào; buổi sau mới quyết định có nhận event đó hay không.

## 5. Why & Trade-offs

Model nhỏ giúp bạn hiểu và thử bằng dữ liệu cụ thể. Nó chưa mô tả tool call, file, rich content hay context line/device như Neura thật. Khi cần thêm context, chụp giá trị tại thời điểm tạo conversation thay vì đọc tab hiện tại mỗi lần gửi. Không thêm field chỉ vì backend tương lai có thể dùng.

[Chuẩn bị](../../CHUAN-BI.md) · [Buổi sau](../002/BAI-HOC.md)
