# Session 084 — Bài tập

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

1. Với peak 1.200 RPS, một instance đo được 400 RPS và chỉ muốn sử dụng 75% mức đó, cần ít nhất bao nhiêu replicas đang khỏe?
2. Implement `Replicas(peak, measuredCapacity int, utilization float64) (int,error)`. Peak không âm, capacity dương, utilization trong (0,1]. Dùng phép làm tròn lên; peak bằng 0 trả 0.
3. Muốn chịu được việc mất một replica ngay tại peak, bạn bổ sung điều kiện nào?

## Tiêu chí hoàn thành

Giữ đúng contract của hàm; giải thích ít nhất một điều kiện biên. Với phần thiết kế, ghi giả định, lựa chọn, phương án khác và tình huống làm lựa chọn hiện tại không còn phù hợp. Không cần cài service hoặc tạo file để trả lời.
