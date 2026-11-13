# Session 091 — Bài tập

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

1. Định nghĩa SLI cho API aggregator có diagnostics optional: response thiếu diagnostics có bị coi là lỗi không?
2. Implement `RemainingBudget(total,failed,allowedFailures int)(int,error)`. Các counts không âm, failed và allowedFailures không vượt total. Kết quả có thể âm khi đã vượt budget.
3. Nêu một workload có thể khiến benchmark cache-hit đẹp nhưng production vẫn chậm.

## Tiêu chí hoàn thành

Giữ đúng contract của hàm; giải thích ít nhất một điều kiện biên. Với phần thiết kế, ghi giả định, lựa chọn, phương án khác và tình huống làm lựa chọn hiện tại không còn phù hợp. Không cần cài service hoặc tạo file để trả lời.
