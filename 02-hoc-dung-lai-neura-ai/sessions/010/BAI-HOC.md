# Buổi 10 — Scroll ổn định và khả năng tiếp cận khi text đang tăng

[Mục lục](../../README.md) · [Bài tập](BAI-TAP.md) · [Lời giải](LOI-GIAI.md)

Thời lượng gợi ý: 75–110 phút. Hãy hoàn thành buổi trước; chỉ mở lời giải sau khi tự thử và ghi lại điều chưa hiểu.

## 1. Learning objectives

Bạn cho view bám cuối khi người dùng muốn theo dõi, giữ vị trí khi họ đang đọc phía trên và có nút về cuối. Bạn bổ sung label, focus, status và button semantics mà không đọc to từng token cho screen reader.

## 2. Fundamental concepts

Streaming làm chiều cao message thay đổi liên tục. Nếu mỗi delta đều scroll xuống, người đang đọc phần trước sẽ bị kéo khỏi vị trí. Hành vi mong muốn phụ thuộc ý định người dùng. Ref follow giữ trạng thái “đang ở gần cuối” mà không phải render lại mỗi lần scroll. Khoảng cách tới đáy là scrollHeight trừ scrollTop và clientHeight; dưới 48 pixel thì xem như còn theo dõi.

Effect chạy khi messages đổi. Nếu follow còn true, nó đưa scrollTop xuống scrollHeight. Khi người dùng cuộn lên xa đáy, effect không chạm vị trí nữa. Nút Đến cuối đặt follow=true và cuộn ngay. Submit cũng bật follow vì người dùng vừa tạo một lượt mới và thường muốn nhìn nó. Bản học dùng cuộn tức thời để tránh hàng đợi smooth animation theo từng delta.

Ref box giữ DOM node, không phải domain state. Ref input giúp trả focus về ô hỏi sau submit. Textarea có label liên kết qua htmlFor/id; nút Stop nằm trong form phải có type=button để không gửi thêm câu hỏi. Vùng message có tabIndex=0 để người dùng bàn phím đưa focus vào vùng cuộn.

Thông báo trạng thái dùng role=status và aria-live=polite cho các chuyển phase. Toàn bộ text stream không nằm trong live region: đọc lại từng token có thể gây nhiễu nghiêm trọng. Lỗi có role=alert vì cần được biết ngay. Focus-visible có outline tương phản; button vẫn là native button để giữ Enter/Space semantics.

Các thuộc tính ARIA hỗ trợ nhưng không tự chứng minh trải nghiệm đã accessible. Cần dùng bàn phím và screen reader thật để xem thứ tự đọc, focus và nội dung động có dễ hiểu không.

## 3. Mental model

Auto-scroll giống người giữ trang sách: chỉ lật tiếp nếu người đọc đang ở trang mới nhất. Khi họ quay lại đọc một trang cũ, ứng dụng cần tôn trọng vị trí đó cho tới khi họ chủ động trở về cuối.

## 4. Worked examples

```ts
// Ví dụ tính toán độc lập, không cần DOM.
function nearBottom(scrollHeight: number, scrollTop: number, clientHeight: number) {
  return scrollHeight - scrollTop - clientHeight < 48;
}
console.assert(nearBottom(1000, 610, 360));
console.assert(!nearBottom(1000, 200, 360));
```

Trong trường hợp đầu còn 30 pixel tới đáy nên có thể tiếp tục bám. Trường hợp sau còn 440 pixel, cho thấy người dùng đã quay lên đọc. App đầy đủ trong lời giải áp dụng phép tính này cho onScroll.

## 5. Why & Trade-offs

Một ref follow nhỏ phù hợp khung chat chưa virtualize. Khi thêm virtualization, ảnh tải muộn hoặc prepend history hàng nghìn dòng, giữ vị trí cần anchor theo message và bù thay đổi chiều cao; scrollTop đơn giản chưa đủ. Ngưỡng 48 pixel là quyết định UX có thể chỉnh, không phải một hằng số chuẩn cho mọi thiết bị.

[Buổi trước](../009/BAI-HOC.md) · [Buổi sau](../011/BAI-HOC.md)
