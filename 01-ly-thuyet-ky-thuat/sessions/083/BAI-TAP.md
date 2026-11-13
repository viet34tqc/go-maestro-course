# Session 083 — Bài tập

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

1. Viết 3 functional requirements và 3 non-functional requirements cho API quản lý devices. Mỗi non-functional requirement phải có cách đo.
2. Implement `MeetsLatency(samples []int, thresholdMS int, requiredRatio float64) bool`: mẫu phải không rỗng, threshold không âm, ratio thuộc (0,1], mọi latency không âm. Trả true khi tỷ lệ mẫu không vượt threshold đạt requiredRatio; input sai trả false.
3. Vì sao kết quả tốt trên 5 requests chưa chứng minh API chịu được peak load?

## Tiêu chí hoàn thành

Giữ đúng contract của hàm; giải thích ít nhất một điều kiện biên. Với phần thiết kế, ghi giả định, lựa chọn, phương án khác và tình huống làm lựa chọn hiện tại không còn phù hợp. Không cần cài service hoặc tạo file để trả lời.
