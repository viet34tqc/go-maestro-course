# Session 089 — Bài tập

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

1. Chọn policy khi diagnostics lỗi nhưng inventory còn khỏe.
2. Implement `FitsBudget(budget,attempt,backoff,reserve time.Duration, attempts int) bool`: attempts phải dương; durations không âm; tổng attempts*attempt+(attempts-1)*backoff+reserve không vượt budget. Bài chỉ dùng giá trị nhỏ đủ tránh overflow.
3. Vì sao HTTP timeout sau POST không chứng minh thao tác chưa được thực hiện?

## Tiêu chí hoàn thành

Giữ đúng contract của hàm; giải thích ít nhất một điều kiện biên. Với phần thiết kế, ghi giả định, lựa chọn, phương án khác và tình huống làm lựa chọn hiện tại không còn phù hợp. Không cần cài service hoặc tạo file để trả lời.
