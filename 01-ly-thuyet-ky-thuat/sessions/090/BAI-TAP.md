# Session 090 — Bài tập

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

1. Vì sao replica không thay thế backup khi người dùng xóa nhầm toàn bộ dữ liệu?
2. Implement `LossWindow(lastRecoveryPoint,incident time.Time)(time.Duration,error)`: từ chối incident trước recovery point; bằng nhau trả 0.
3. Viết checklist restore drill gồm ít nhất 5 bước và cách xác nhận dữ liệu đúng.

## Tiêu chí hoàn thành

Giữ đúng contract của hàm; giải thích ít nhất một điều kiện biên. Với phần thiết kế, ghi giả định, lựa chọn, phương án khác và tình huống làm lựa chọn hiện tại không còn phù hợp. Không cần cài service hoặc tạo file để trả lời.
