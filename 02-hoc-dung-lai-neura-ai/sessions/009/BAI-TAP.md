# Bài tập buổi 09 — Ghép React view vào external store và chạy khung chat đầu tiên

[Bài học](BAI-HOC.md) · [Đáp án đầy đủ](LOI-GIAI.md)

## Sản phẩm cần hoàn thành

Tạo hoặc thay toàn bộ các file: `src/App.tsx`, `src/main.tsx`, `src/style.css`, `src/vite-env.d.ts`, `index.html`, `package.json`, `tsconfig.json`. Đây là đường dẫn trong thư mục thực hành của riêng bạn; khóa học chỉ giao Markdown. Giữ các file khác của buổi trước. Không dán nhiều phiên bản cùng tên export vào một file.

## Yêu cầu

1. Tạo các file bootstrap/config/style được ghi rõ trong lời giải. Sao chép đúng tất cả module từ buổi 1–8 trước khi mở React.
2. Viết ConversationView có draft, form submit, nút Dừng, message key, thông báo phase và history load/save. Không tạo controller trong render.
3. Gửi câu hỏi, bấm Dừng, gửi tiếp. Ẩn panel lúc đang chạy rồi mở lại: câu trả lời vẫn tiếp tục. Với /loi, UI phải hiển thị lỗi và cho gửi câu hỏi mới. Phần UI được kiểm tra thủ công theo checklist ở buổi 12.

## Cách tự làm

Dành 10 phút vẽ input và output bằng dữ liệu cụ thể trước khi gõ code. Sau đó viết nhánh thành công, thêm nhánh thất bại và kiểm tra state cũ. Nếu mắc, hãy tìm invariant trong bài học rồi tự tạo một ví dụ nhỏ vi phạm invariant đó.

## Gợi ý theo mức

1. Bắt đầu từ contract và kiểu dữ liệu; xem file nào là input của file bạn đang viết.
2. Lần theo worked example bằng tay, ghi state trước và sau từng action hoặc event.
3. Đọc phần giải thích thứ tự xử lý đầu lời giải, rồi đóng lại và viết tiếp trước khi xem code.

## Tiêu chí hoàn thành

Bạn có đủ file nêu trên, mọi import trỏ đến file đã có và đoạn thử trong bài học cho kết quả mong đợi. Bạn giải thích được lý do của từng guard thay vì chỉ chép nó. Với UI, thực hiện đúng các tình huống thử tay của buổi học. Các assertion tổng hợp và giới hạn kiểm chứng nằm ở [buổi 12](../012/LOI-GIAI.md).
