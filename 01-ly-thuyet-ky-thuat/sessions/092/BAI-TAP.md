# Session 092 — Bài tập

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

1. Viết bản thiết kế 1–2 trang cho case study, gồm requirements, estimates, API, schema, sơ đồ và ba failure scenarios.
2. Implement `ScopedCacheKey(tenant,resource string)(string,error)` dùng JSON array hai strings để tránh nối key nhập nhằng. Từ chối chuỗi rỗng; khác tenant phải ra key khác.
3. Nêu ba điều kiện đo được khiến bạn thay đổi thiết kế. Chọn một thay đổi và viết decision record, bao gồm cách rollout và rollback.

## Tiêu chí hoàn thành

Giữ đúng contract của hàm; giải thích ít nhất một điều kiện biên. Với phần thiết kế, ghi giả định, lựa chọn, phương án khác và tình huống làm lựa chọn hiện tại không còn phù hợp. Không cần cài service hoặc tạo file để trả lời.
