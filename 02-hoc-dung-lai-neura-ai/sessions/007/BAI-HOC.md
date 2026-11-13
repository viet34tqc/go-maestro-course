# Buổi 07 — Session owner và vòng đời độc lập với panel

[Mục lục](../../README.md) · [Bài tập](BAI-TAP.md) · [Lời giải](LOI-GIAI.md)

Thời lượng gợi ý: 75–110 phút. Hãy hoàn thành buổi trước; chỉ mở lời giải sau khi tự thử và ghi lại điều chưa hiểu.

## 1. Learning objectives

Bạn định nghĩa rõ ai tạo, giữ và dispose controller. Bạn chuyển hội thoại mà không hủy công việc của hội thoại cũ; xóa một hội thoại chỉ dọn tài nguyên thuộc hội thoại đó. Bạn chuẩn bị external store có snapshot ổn định cho danh sách session.

## 2. Fundamental concepts

Component có thể unmount vì panel đóng nhưng session vẫn còn ý nghĩa. Nếu effect của panel sở hữu kết nối, đóng panel sẽ ngầm hủy câu trả lời dù người dùng chỉ muốn thu nhỏ giao diện. SessionOwner đưa ownership lên một lớp lâu sống hơn view. View subscribe khi hiện và unsubscribe khi ẩn; owner giữ controller cho tới khi xóa session hoặc ứng dụng kết thúc.

Một Map từ conversationId đến Controller biểu thị ranh giới sở hữu. Chọn hội thoại chỉ đổi activeId; nó không di chuyển state giữa controller và không gọi stop. Vì thế event của A vẫn cập nhật A trong lúc B đang được xem. Xóa A phải dispose controller của A trước khi xóa tham chiếu. Controller disposed sẽ bỏ response muộn, kể cả khi nguồn không nghe abort.

Owner cũng là external store. Nó tạo một object snapshot mới mỗi khi danh sách hoặc activeId đổi. `getSnapshot` chỉ trả object đã giữ, không dựng array mới mỗi lần đọc. Đây là điều kiện để useSyncExternalStore ở buổi 9 có thể phát hiện thay đổi ổn định.

Dispose được gọi lặp không được tạo side effect tích lũy. Cờ disposed ngăn create hoặc select sau khi owner kết thúc. Trong ứng dụng cuối, owner được tạo ở bootstrap ngoài React; component không quyết định thời điểm hủy session. Việc này tránh nhầm lẫn giữa effect cleanup để bỏ subscription và cleanup để kết thúc một phiên làm việc.

## 3. Mental model

Panel là cửa sổ nhìn vào một bàn làm việc. Đóng cửa sổ không dọn bàn. SessionOwner quản lý các bàn; xóa bàn mới thu hồi giấy tờ và công việc đang diễn ra trên bàn đó.

## 4. Worked examples

```ts
import { SessionOwner } from './owner';
import { MockAgent } from './transport';
const owner = new SessionOwner(new MockAgent());
const a = owner.getSnapshot().activeId!;
const pending = owner.get(a).send('Tôi ở A');
owner.create();
const b = owner.getSnapshot().activeId!;
console.assert(a !== b);
owner.select(a);
console.assert(owner.getSnapshot().activeId === a);
owner.delete(a);
await pending;
console.assert(!owner.getSnapshot().ids.includes(a));
owner.dispose();
owner.dispose();
```

Không cần React để kiểm tra ownership. Khi owner chuyển sang B, A vẫn có controller riêng. Chỉ delete(a) ở đây mới đưa run A sang đường hủy.

## 5. Why & Trade-offs

Owner tồn tại lâu giúp panel nhẹ, nhưng nghĩa là run vẫn dùng tài nguyên khi panel ẩn. Sản phẩm cần quyết định giới hạn số run đồng thời và thời gian sống session. Bản học cho mỗi conversation một run và nhiều conversation cùng chạy. Tên hiển thị chỉ là nhãn; kể cả nhãn trùng, UUID vẫn tách identity.

[Buổi trước](../006/BAI-HOC.md) · [Buổi sau](../008/BAI-HOC.md)
