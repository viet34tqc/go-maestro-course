# Bài tập buổi 02 — Viết pure reducer và state machine của một lượt trả lời

[Bài học](BAI-HOC.md) · [Đáp án đầy đủ](LOI-GIAI.md)

## Sản phẩm cần hoàn thành

Tạo hoặc thay toàn bộ các file: `src/reducer.ts`. Đây là đường dẫn trong thư mục thực hành của riêng bạn; khóa học chỉ giao Markdown. Giữ các file khác của buổi trước. Không dán nhiều phiên bản cùng tên export vào một file.

## Yêu cầu

1. Tạo reducer có bốn action begin, event, end, history như contract. History khi run đang active phải giữ state hiện tại.
2. Giữ state cũ không đổi; ghép delta chỉ vào assistantId; bỏ event runId cũ.
3. Thử done rồi delta: phase phải vẫn completed, text không tăng. Thử delta trước start: phải có exception. Đoạn worked example là kiểm tra tối thiểu trước khi chuyển buổi.

## Cách tự làm

Dành 10 phút vẽ input và output bằng dữ liệu cụ thể trước khi gõ code. Sau đó viết nhánh thành công, thêm nhánh thất bại và kiểm tra state cũ. Nếu mắc, hãy tìm invariant trong bài học rồi tự tạo một ví dụ nhỏ vi phạm invariant đó.

## Gợi ý theo mức

1. Bắt đầu từ contract và kiểu dữ liệu; xem file nào là input của file bạn đang viết.
2. Lần theo worked example bằng tay, ghi state trước và sau từng action hoặc event.
3. Đọc phần giải thích thứ tự xử lý đầu lời giải, rồi đóng lại và viết tiếp trước khi xem code.

## Tiêu chí hoàn thành

Bạn có đủ file nêu trên, mọi import trỏ đến file đã có và đoạn thử trong bài học cho kết quả mong đợi. Bạn giải thích được lý do của từng guard thay vì chỉ chép nó. Với UI, thực hiện đúng các tình huống thử tay của buổi học. Các assertion tổng hợp và giới hạn kiểm chứng nằm ở [buổi 12](../012/LOI-GIAI.md).
