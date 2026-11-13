# Session 087 — Bài tập

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

1. Mô tả một tình huống stale read và một tình huống lost update; không dùng chung một lời giải cho cả hai.
2. Implement pure function `Rename(current Record, expected int, name string)(Record,bool)`. Record có Name string, Version int. Chỉ đổi tên và tăng version khi expected khớp và name không rỗng; sai điều kiện trả nguyên record,false.
3. Nếu request bị conflict, có nên tự lấy version mới rồi ghi đè không?

## Tiêu chí hoàn thành

Giữ đúng contract của hàm; giải thích ít nhất một điều kiện biên. Với phần thiết kế, ghi giả định, lựa chọn, phương án khác và tình huống làm lựa chọn hiện tại không còn phù hợp. Không cần cài service hoặc tạo file để trả lời.
