# Lộ trình 40 sessions

[Mục lục](README.md) · [Chuẩn bị](CHUAN-BI.md) · [Cách ghép](CACH-GHEP-CAC-MILESTONE.md)

Mỗi session là một đơn vị kiến thức, không bắt buộc học xong trong một ngày. Đọc bài học trước, thử giải thích cơ chế bằng lời của mình, làm bài tập rồi mới xem lời giải. Nếu chưa có thời gian chạy code, hãy dự đoán kết quả test và tìm điều kiện khiến test thất bại.

## Chặng 1: xây nền HTTP — 001–016

Học cách chia domain, provider interface và adapter; chọn provider theo tenant; xử lý HTTP, errors, timeout, cache, singleflight và shutdown. Đầu ra là snapshot HTTP có hai upstream fixtures. Bạn cần giải thích được ai quyết định tenant, cache key gồm gì và ai sở hữu goroutine/resource.

Buổi 015 giới thiệu transport architecture. Đây mới là phần chuẩn bị; implementation gRPC/xDS bắt đầu từ buổi 017.

## Chặng 2: đưa gateway qua gRPC và Envoy — 017–024

Học Protobuf presence và codegen trước, sau đó gRPC interceptor/deadline và JSON transcoding. Tiếp theo là registration, descriptor closure, registry, snapshot, ADS và ACK/NACK. Cuối chặng, ghép transport với chính provider adapters/cache của chặng 1 qua bridge.

Cần hiểu interfaces, context, HTTP và lifecycle trước chặng này. Hãy tách hai câu hỏi: “gRPC service trả đúng không?” và “Envoy đã nhận config và chuyển HTTP request đúng chưa?”. Chúng cần bằng chứng khác nhau.

## Chặng 3: bổ sung identity và durable data — 025–032

Đi từ authorization code + PKCE tới JWT verification, rồi Redis session, refresh/logout và authorization theo tenant/resource. Sau đó thêm pgx pool, Goose migrations, GORM, optimistic locking, idempotency và outbox.

Milestone 032 có chương trình ghép với transport. Chọn SQL lookup hoặc foundation provider lookup; cả hai vẫn kiểm tra quyền sở hữu resource qua database. Fixture session giúp học đường đi trước khi cấu hình login thật. Fixture không thay thế OIDC verification.

Cần phân biệt ID token/access token/session ID, và phân biệt AuthN/AuthZ trước khi ghép. SQL tests chỉ được tính là đã chạy khi có database lab và DSN riêng.

## Chặng 4: business workflows và vận hành — 033–040

Tạo business module, migrate GET có fanout/partial result, thiết kế async action và polling. Học WebSocket lifecycle, observability, Compose, Kubernetes, CI và acceptance.

Các lab có code và tests cho cơ chế cụ thể. Deployment templates là điểm bắt đầu để dựng môi trường; bạn vẫn phải chạy các system checks trước khi công nhận runtime hoạt động. Business labs chưa tự nối tất cả endpoint production vào một server duy nhất.

## Khi muốn tiến tới parity với Maestro hiện tại

Mở [inventory](PHAM-VI-VA-PARITY.md), chọn một nhóm API nhỏ rồi làm từng operation: contract → authorization/tenant → provider mapping → errors/presence → tests → system test → parity. Ghi rõ bằng chứng và trạng thái cho từng operation. Dùng [bộ đối chiếu HTTP](BO-DOI-CHIEU-HTTP.md) cho GET fixtures; các action có side effect cần test riêng và cơ chế kiểm soát replay.

Không nên đo tiến độ bằng số session đã đọc. Hãy đo bằng việc bạn tự giải thích được thiết kế, tự viết lại phần chính và kiểm tra được hành vi khi dependency chậm, mất kết nối hoặc trả dữ liệu sai.
