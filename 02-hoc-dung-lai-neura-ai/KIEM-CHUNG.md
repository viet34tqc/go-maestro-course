# Ghi nhận kiểm chứng

[Mục lục](README.md) · [Snapshot cuối](UNG-DUNG-HOAN-CHINH.md) · [Bài kiểm tra](sessions/012/LOI-GIAI.md)

Ngày soạn và kiểm chứng: 13/11/2026. Phần giao chỉ có Markdown. Code được trích từ chính code fence của tài liệu vào một thư mục tạm để chạy; không sửa repository nguồn và không cài thêm dependencies vào đó.

## Bằng chứng tự động

Các file trong 12 lời giải được lắp tăng dần theo đúng thứ tự buổi học. Mỗi mốc được TypeScript strict kiểm tra cùng worked example tương ứng; cả 12 mốc đều qua. Điều này kiểm tra import giữa các buổi và giúp phát hiện ví dụ chỉ chạy được khi vô tình lấy file từ buổi sau.

Sau đó trích đủ 16 file từ UNG-DUNG-HOAN-CHINH.md, không lấy source từ Neura. Trong thư mục được trích, cả ba lệnh sau đều kết thúc với exit code 0:

```sh
npm run check
npm test
npm run build
```

Đầu ra assertions:

```text
PASS: reducer, protocol, UTF-8/SSE, queue, epoch, history, ownership, mock integration
```

Build tạo bundle thành công từ 23 module, gồm HTML, CSS và JavaScript. Môi trường đã chạy: Node 24.16.0, TypeScript 5.9.3, React và ReactDOM 18.3.1, Vite 8.3.5, React type definitions 18.3.4 và ReactDOM type definitions 18.3.0. Package manifest trong snapshot ghi cùng các phiên bản package này. Việc kiểm chứng dùng dependencies đã có sẵn; chưa kiểm chứng một lần cài mới từ package registry hoặc mọi hệ điều hành.

Bộ assertions bao gồm immutable reducer, event run cũ, delta trước start, Unicode/CRLF bị cắt từng byte, EOF giữa frame, queue FIFO/close/fail/overflow, consumer đang đợi được đánh thức khi fail, run không nghe abort về muộn sau Stop, local thắng khi reconcile, stale history sau local revision mới, EOF thiếu terminal, done trước start, delete/dispose không hồi sinh history, mock completed/error và gửi mới sau lỗi.

## Phần cần thử trong browser

Chưa chạy browser automation hoặc screen reader trong lần soạn này. Những điểm sau là checklist để người học kiểm tra, không phải kết quả đã quan sát trực tiếp:

1. Gửi câu hỏi ngắn, dài và có tiếng Việt/emoji; text hiển thị đúng và phase chuyển rõ.
2. Stop ngay sau gửi và Stop giữa stream; partial text giữ lại, trạng thái aborted, gửi tiếp được.
3. Gửi `/loi`, quan sát failure; retry cùng câu hỏi tiếp tục lỗi có chủ ý; câu hỏi mới không có `/loi` hoàn tất.
4. Tạo A/B, cho cả hai chạy, chuyển qua lại; message không lẫn. Xóa A lúc chạy không làm B dừng.
5. Ẩn panel rồi mở lại; run vẫn được giữ bởi session owner.
6. Lưu history, tải lại; bắt đầu run mới trong lúc history đang chờ thì response cũ bị bỏ.
7. Đang nhận text thì cuộn lên; không bị kéo xuống. Bấm Đến cuối để bám lại.
8. Dùng Tab/Shift+Tab để tới ô hỏi, message region và các nút; Enter/Space hoạt động theo native semantics, focus outline nhìn thấy.
9. Dùng screen reader để đánh giá label, thông báo phase và lỗi; không giả định có ARIA là đã đủ accessible.

## Giới hạn của kết quả

Type-check, build và assertions không chứng minh production readiness, khả năng tiếp cận hoàn chỉnh hay tương thích AG-UI thật. Không có backend, authentication, provider AI, tool execution, lưu bền vững, reconnect, file/voice hoặc benchmark hiệu năng. Abort frontend chỉ ngừng công việc cục bộ theo contract của mock; không thể suy ra side effect trên server thật đã được hoàn tác.
