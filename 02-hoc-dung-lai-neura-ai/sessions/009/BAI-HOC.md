# Buổi 09 — Ghép React view vào external store và chạy khung chat đầu tiên

[Mục lục](../../README.md) · [Bài tập](BAI-TAP.md) · [Lời giải](LOI-GIAI.md)

Thời lượng gợi ý: 75–110 phút. Hãy hoàn thành buổi trước; chỉ mở lời giải sau khi tự thử và ghi lại điều chưa hiểu.

## 1. Learning objectives

Bạn dựng được app React TypeScript có composer, message list, Gửi/Dừng và history. Bạn nối UI bằng useSyncExternalStore, giữ domain state ngoài component và hiểu vì sao unsubscribe không đồng nghĩa dispose session.

## 2. Fundamental concepts

React view nhận controller và đọc snapshot bằng useSyncExternalStore. Hook đăng ký listener và yêu cầu một getSnapshot ổn định. Khi controller dispatch state mới, listener thông báo để React đọc lại. State message không được copy thêm vào useState; nếu giữ hai bản, bạn phải tự đồng bộ chúng trong mọi nhánh Stop, history và lỗi.

Draft là dữ liệu người dùng đang gõ, chưa phải một message đã gửi. Nó thuộc useState của composer. Submit chụp draft, xóa ô nhập rồi gọi controller.send; controller tạo message và quyết định có bắt đầu hay không. Button disabled giúp trải nghiệm rõ hơn nhưng controller vẫn giữ guard vì lời gọi có thể đến từ nơi khác ngoài UI.

Bootstrap tạo owner ngoài React rồi truyền xuống App. App ẩn panel bằng conditional rendering. Khi view unmount, subscription được gỡ nhưng owner tiếp tục giữ run. Đây là cách kiểm chứng ownership đã thiết kế trước đó. Nếu owner được tạo lại theo mỗi render hoặc effect cleanup của view gọi dispose, panel sẽ có vòng đời sai.

Message text được đặt trong JSX dưới dạng chuỗi. React escape nội dung giúp một câu trả lời chứa thẻ HTML được hiển thị như text thay vì chạy script. Bản học không dùng dangerouslySetInnerHTML và chưa render Markdown. Muốn thêm Markdown cần xem lại sanitizer và quy tắc link.

`key` dùng message.id. Index của array không phải identity vì history có thể bổ sung message và reorder. ConversationView dùng key=activeId để reset draft và trạng thái cục bộ khi đổi hội thoại; message và run vẫn nằm trong controller. Ở buổi này chưa có thanh chọn hội thoại và retry; chúng được lắp ở buổi 11.

## 3. Mental model

React là bảng hiển thị và bàn phím điều khiển. Controller là người điều phối, reducer là quy tắc cập nhật sổ. Bảng hiển thị có thể được tháo ra mà sổ và công việc vẫn còn.

## 4. Worked examples

```tsx
import { useSyncExternalStore } from 'react';
import type { Controller } from './controller';
export function PhaseLabel({ controller }: { controller: Controller }) {
  const state = useSyncExternalStore(controller.subscribe, controller.getSnapshot);
  return <p role="status">{state.phase}</p>;
}
```

Đây là component hoàn chỉnh, có thể đặt tạm trong `src/PhaseLabel.tsx`; nó không thuộc snapshot cuối. Component không giữ một bản phase riêng và không tự mở stream. App trong lời giải làm tương tự với toàn bộ message list.

## 5. Why & Trade-offs

External store khiến test domain không cần mount React, nhưng yêu cầu quản lý subscription và snapshot identity đúng. Với ứng dụng chỉ dùng local state đơn giản, useReducer trong component có thể đủ. Phiên bản hiện tại chưa tự scroll, nên khi text dài hãy cuộn thủ công; buổi 10 sẽ thêm hành vi có chủ ý thay vì gọi scroll vô điều kiện.

[Buổi trước](../008/BAI-HOC.md) · [Buổi sau](../010/BAI-HOC.md)
