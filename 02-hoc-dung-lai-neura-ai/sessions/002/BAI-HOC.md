# Buổi 02 — Viết pure reducer và state machine của một lượt trả lời

[Mục lục](../../README.md) · [Bài tập](BAI-TAP.md) · [Lời giải](LOI-GIAI.md)

Thời lượng gợi ý: 75–110 phút. Hãy hoàn thành buổi trước; chỉ mở lời giải sau khi tự thử và ghi lại điều chưa hiểu.

## 1. Learning objectives

Bạn tự tạo hai message lúc bắt đầu run, ghép từng delta bằng immutable update, từ chối thứ tự event sai và bỏ qua event từ run cũ. Bạn giải thích được invariant “một run đã kết thúc thì text không tiếp tục đổi”.

## 2. Fundamental concepts

Reducer là pure function nhận state và action rồi tính state tiếp theo. Nó không đọc đồng hồ, mở kết nối hay gọi React. Nhờ vậy cùng một bộ input luôn cho cùng output và bạn có thể thử thứ tự event mà không phụ thuộc mạng.

Immutable update không có nghĩa sao chép mọi thứ. Khi delta chỉ sửa assistant message, reducer tạo array mới và object mới cho message đó; các message còn lại giữ tham chiếu. State cũ vẫn nguyên vẹn, giúp subscription và React nhận ra thay đổi qua identity.

State machine mô tả bước nào được phép xảy ra. `begin` đưa idle hoặc terminal phase sang submitting. Event start chuyển sang generating. Delta chỉ hợp lệ trong generating. Done chốt completed. Error chốt failed, còn local Stop chốt aborted. Một event thuộc run khác bị bỏ qua trước khi kiểm tra sequence vì nó không có quyền điều khiển run hiện tại.

Trong bài học, assistant message rỗng được tạo ngay lúc begin. Đây là chỗ hiển thị chờ trả lời và là nơi delta sẽ được ghép. Tạo message vào mỗi delta sẽ biến một câu trả lời thành nhiều bong bóng. `order` lấy giá trị lớn nhất hiện có cộng một, giúp history sau này không làm message mới chen lên đầu.

Reducer ném lỗi khi event đúng run nhưng sai sequence. Controller ở buổi 4 sẽ bắt lỗi và đưa UI sang failed. Đây là lỗi protocol, không phải một lần “chưa có text” có thể lặng lẽ bỏ qua.

## 3. Mental model

Reducer giống người ghi sổ theo một quy trình: mở lượt, ghi thêm nội dung, đóng lượt. Mỗi tờ phiếu có mã run. Phiếu của lượt khác không được ghi vào trang đang mở; phiếu của đúng lượt nhưng sai quy trình phải được báo lại.

## 4. Worked examples

```ts
import { createConversation } from './domain';
import { reduce } from './reducer';
const old = createConversation('c');
const sending = reduce(old, { type: 'begin', runId: 'r', prompt: 'Chào' });
const generating = reduce(sending, { type: 'event', event: { type: 'start', runId: 'r' } });
const next = reduce(generating, { type: 'event', event: { type: 'delta', runId: 'r', text: 'Xin chào' } });
console.assert(old.messages.length === 0);
console.assert(generating.messages[1].text === '');
console.assert(next.messages[1].text === 'Xin chào');
const stale = reduce(next, { type: 'event', event: { type: 'delta', runId: 'old', text: 'Sai' } });
console.assert(stale === next);
```

Các biến cũ vẫn đọc được sau khi tạo next. Với event stale, trả lại cùng object còn giúp tránh render vô ích.

## 5. Why & Trade-offs

Reducer tập trung làm chuyển tiếp dễ kiểm tra, nhưng cần action rõ ràng và một lớp điều phối side effect. Với form chỉ có một request, cách này có thể nhiều code hơn cần thiết. Với streaming và Stop, việc ghi rõ invariant giảm số tổ hợp boolean phải nhớ. Bản học chỉ cho một assistant message trong một run; tool hoặc nhiều message trong cùng run cần sequence model phong phú hơn.

[Buổi trước](../001/BAI-HOC.md) · [Buổi sau](../003/BAI-HOC.md)
