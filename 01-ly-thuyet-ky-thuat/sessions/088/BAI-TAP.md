# Session 088 — Bài tập

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

1. Vẽ API tạo job và API đọc kết quả; nêu behavior khi client retry tạo job.
2. Implement `UniqueEvents(ids []string) []string`: giữ lần đầu của từng ID theo đúng thứ tự input, bỏ ID rỗng. Đây là pure function mô phỏng dedup, không được mô tả là consumer durable.
3. Publisher gửi thành công rồi crash trước khi đánh dấu outbox đã gửi. Chuyện gì xảy ra khi restart?

## Tiêu chí hoàn thành

Giữ đúng contract của hàm; giải thích ít nhất một điều kiện biên. Với phần thiết kế, ghi giả định, lựa chọn, phương án khác và tình huống làm lựa chọn hiện tại không còn phù hợp. Không cần cài service hoặc tạo file để trả lời.
