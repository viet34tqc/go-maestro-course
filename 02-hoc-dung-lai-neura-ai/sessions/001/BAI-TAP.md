# Bài tập buổi 01 — Đặt tên dữ liệu trước khi vẽ khung chat

[Bài học](BAI-HOC.md) · [Đáp án đầy đủ](LOI-GIAI.md)

## Sản phẩm cần hoàn thành

Tạo hoặc thay toàn bộ các file: `src/domain.ts`. Đây là đường dẫn trong thư mục thực hành của riêng bạn; khóa học chỉ giao Markdown. Giữ các file khác của buổi trước. Không dán nhiều phiên bản cùng tên export vào một file.

## Yêu cầu

1. Viết `Phase`, `Message`, `Conversation`, `RunInput` và union `RunEvent` đúng contract trong bài. Message có `id`, `role`, `text`, `order`; conversation phải bắt đầu ở idle.
2. Viết factory để hai hội thoại không dùng chung array. Viết `active` chỉ trả true với submitting hoặc generating.
3. Dùng đoạn thử ở bài học để kiểm tra hai hội thoại. Giải thích vì sao conversationId không thay thế runId.

## Cách tự làm

Dành 10 phút vẽ input và output bằng dữ liệu cụ thể trước khi gõ code. Sau đó viết nhánh thành công, thêm nhánh thất bại và kiểm tra state cũ. Nếu mắc, hãy tìm invariant trong bài học rồi tự tạo một ví dụ nhỏ vi phạm invariant đó.

## Gợi ý theo mức

1. Bắt đầu từ contract và kiểu dữ liệu; xem file nào là input của file bạn đang viết.
2. Lần theo worked example bằng tay, ghi state trước và sau từng action hoặc event.
3. Đọc phần giải thích thứ tự xử lý đầu lời giải, rồi đóng lại và viết tiếp trước khi xem code.

## Tiêu chí hoàn thành

Bạn có đủ file nêu trên, mọi import trỏ đến file đã có và đoạn thử trong bài học cho kết quả mong đợi. Bạn giải thích được lý do của từng guard thay vì chỉ chép nó. Với UI, thực hiện đúng các tình huống thử tay của buổi học. Các assertion tổng hợp và giới hạn kiểm chứng nằm ở [buổi 12](../012/LOI-GIAI.md).
