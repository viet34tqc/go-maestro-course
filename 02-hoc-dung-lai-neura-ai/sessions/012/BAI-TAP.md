# Bài tập buổi 12 — Lắp snapshot cuối và kiểm chứng các cuộc đua quan trọng

[Bài học](BAI-HOC.md) · [Đáp án đầy đủ](LOI-GIAI.md)

## Sản phẩm cần hoàn thành

Tạo hoặc thay toàn bộ các file: `src/checks.ts`. Đây là đường dẫn trong thư mục thực hành của riêng bạn; khóa học chỉ giao Markdown. Giữ các file khác của buổi trước. Không dán nhiều phiên bản cùng tên export vào một file.

## Yêu cầu

1. Lắp toàn bộ file trong snapshot cuối theo hướng dẫn, thêm checks.ts trong lời giải. Chạy type-check, assertions và build nếu đã có môi trường Node phù hợp.
2. Đọc ManualAgent và chỉ ra vì sao nó bỏ qua signal. Dự đoán test nào sẽ thất bại nếu xóa epoch guard ở controller.
3. Thử tay: gửi, Stop trước text, Stop giữa text, /loi, retry, gửi mới sau lỗi, chạy A/B, ẩn/mở panel, xóa khi chạy, history về muộn, cuộn lên và thao tác bàn phím. Ghi rõ kết quả nào là tự động và kết quả nào là kiểm tra tay.

## Cách tự làm

Dành 10 phút vẽ input và output bằng dữ liệu cụ thể trước khi gõ code. Sau đó viết nhánh thành công, thêm nhánh thất bại và kiểm tra state cũ. Nếu mắc, hãy tìm invariant trong bài học rồi tự tạo một ví dụ nhỏ vi phạm invariant đó.

## Gợi ý theo mức

1. Bắt đầu từ contract và kiểu dữ liệu; xem file nào là input của file bạn đang viết.
2. Lần theo worked example bằng tay, ghi state trước và sau từng action hoặc event.
3. Đọc phần giải thích thứ tự xử lý đầu lời giải, rồi đóng lại và viết tiếp trước khi xem code.

## Tiêu chí hoàn thành

Bạn có đủ file nêu trên, mọi import trỏ đến file đã có và đoạn thử trong bài học cho kết quả mong đợi. Bạn giải thích được lý do của từng guard thay vì chỉ chép nó. Với UI, thực hiện đúng các tình huống thử tay của buổi học. Các assertion tổng hợp và giới hạn kiểm chứng nằm ở [buổi 12](../012/LOI-GIAI.md).
