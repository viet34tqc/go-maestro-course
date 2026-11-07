# Bài tập tổng hợp

Thiết kế GET /devices/{id} cho nhiều tenants. Hai providers trả dữ liệu khác nhau nhưng API phải trả cùng dạng response. Provider đôi lúc busy, not found hoặc trả JSON sai.

## Những điều cần làm đúng

1. Hai tenants cùng device ID vẫn nhận đúng dữ liệu của mình.
2. Nhiều callers cùng key chờ chung một fetch.
3. Một caller cancel không làm callers khác mất kết quả.
4. Fetch có timeout; chỉ dữ liệu hợp lệ được cache.
5. Retry đúng lỗi, không vượt tổng thời gian cho phép.
6. Phân biệt false, null và field không có theo yêu cầu API.
7. Shutdown ngừng nhận work mới rồi cleanup work/resources đang có.

## Tự làm hoặc đọc lời giải

- [Application, source và cách chạy](capstone/README.md).
- [Sáu bài tập mở rộng](capstone/EXERCISES.md).
- [Đáp án và giải thích](capstone/ANSWERS.md).

Nếu chưa thực hành, vẽ đường đi của request và đoán chuyện gì xảy ra khi từng bước lỗi. Sau đó so với implementation.
