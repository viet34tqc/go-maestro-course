# Session 086 — Bài tập

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

1. Vẽ aggregator có hai provider, nêu phần bắt buộc và optional trong response.
2. Implement `CriticalPath(branches []time.Duration, overhead time.Duration)(time.Duration,error)` cho các nhánh độc lập chạy song song. Trả max(branches)+overhead; durations âm là input sai; danh sách rỗng trả overhead.
3. Nếu thêm 10 replicas mà latency không giảm, bạn đo tiếp ở đâu?

## Tiêu chí hoàn thành

Giữ đúng contract của hàm; giải thích ít nhất một điều kiện biên. Với phần thiết kế, ghi giả định, lựa chọn, phương án khác và tình huống làm lựa chọn hiện tại không còn phù hợp. Không cần cài service hoặc tạo file để trả lời.
