# Bộ học software engineering

Bộ học có hai phần trong cùng một folder. Tất cả tài liệu, code mẫu, bài tập và code lời giải đều nằm trong Markdown.

## 1. Lý thuyết kỹ thuật

Mở [Go, backend engineering và system design](01-ly-thuyet-ky-thuat/README.md).

Phần này đi từ cách Go hoạt động tới cách tổ chức backend và lựa chọn architecture. Các ví dụ độc lập với repository của sản phẩm; bạn có thể dùng kiến thức cho API services, workers, integration services hoặc hệ thống khác.

Có 92 sessions, sắp theo prerequisites. Mỗi session có `BAI-HOC.md`, `BAI-TAP.md` và `LOI-GIAI.md`. [Session đầu tiên](01-ly-thuyet-ky-thuat/sessions/001/BAI-HOC.md) bắt đầu từ syntax và scope; nhóm system design bắt đầu ở [session 083](01-ly-thuyet-ky-thuat/sessions/083/BAI-HOC.md).

## 2. Học dựng lại Neura AI

Mở [lộ trình dựng ứng dụng chat](02-hoc-dung-lai-neura-ai/README.md).

Phần này có 12 sessions, hướng dẫn xây từng bộ phận của một frontend chat kiểu Neura bằng TypeScript và React: message state, streaming, run lifecycle, cancellation, history và UI. Ứng dụng học tập dùng mock stream, không gọi AI hoặc backend thật. Mục tiêu là tự hiểu và dựng được các cơ chế nền tảng, không phải copy toàn bộ sản phẩm production.

Bạn không phải học hết Go trước khi bắt đầu phần frontend. Hai phần dùng ngôn ngữ khác nhau nhưng có nhiều ý tưởng chung: tách state khỏi IO, dependency injection, ownership, cancellation và kiểm tra stale results.

## Cách học một session

1. Đọc Learning objectives để biết mình cần hiểu gì.
2. Đọc Fundamental concepts và Mental model, rồi tự kể lại cơ chế bằng lời của mình.
3. Theo dõi code ở Worked examples; thử dự đoán kết quả trước khi xem giải thích.
4. Đọc Why & Trade-offs để hiểu khi nào cách làm này phù hợp.
5. Làm bài tập, sau đó mở lời giải của chính session ấy để đối chiếu code và cách suy nghĩ.

Mỗi session là một đơn vị kiến thức, không bắt buộc hoàn thành trong một ngày. Nếu chưa có thời gian thực hành, bạn có thể đọc toàn bộ bằng Markdown. Khi muốn chạy code, tự tạo thư mục thực hành theo hướng dẫn trong bài; không cần dựng môi trường của repository đang làm việc.
