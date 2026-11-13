# Tự xây Neura Chat qua 12 buổi

Khóa học này dẫn bạn tự xây một frontend chat theo từng vấn đề cụ thể, từ dữ liệu message đến một ứng dụng React TypeScript có streaming, Stop, history và nhiều hội thoại. Bạn học cách thiết kế trước khi học cách trang trí khung chat. Mỗi buổi có bài học, bài tập thực hành và lời giải chứa đủ code của phần cần tạo hoặc thay.

Đây là bản học dùng mock deterministic, không gọi model, không kết nối backend và không thay thế Neura production. SSE trong khóa học là protocol nhỏ do bài học định nghĩa, không phải lời hứa tích hợp AG-UI đầy đủ.

## Bắt đầu

Đọc [chuẩn bị, quy ước và bảng lắp ghép](CHUAN-BI.md). Đi từ buổi 1 tới buổi 12, tự làm bài tập trước khi đọc lời giải. [Snapshot cuối](UNG-DUNG-HOAN-CHINH.md) chứa toàn bộ file nếu bạn muốn dựng một bản đối chiếu. [Ghi nhận kiểm chứng](KIEM-CHUNG.md) phân biệt phần đã chạy tự động và phần cần thử browser.

Chỉ cần trình đọc Markdown để học. Muốn chạy code, bạn dùng một thư mục thực hành riêng và môi trường Node/React; không cần dịch vụ, container hay quyền truy cập source gốc.

## Lộ trình

| Buổi | Kết quả có thể kiểm tra | Tài liệu |
|---|---|---|
| 01 | Đặt tên dữ liệu trước khi vẽ khung chat | [Bài học](sessions/001/BAI-HOC.md) · [Bài tập](sessions/001/BAI-TAP.md) · [Lời giải](sessions/001/LOI-GIAI.md) |
| 02 | Viết pure reducer và state machine của một lượt trả lời | [Bài học](sessions/002/BAI-HOC.md) · [Bài tập](sessions/002/BAI-TAP.md) · [Lời giải](sessions/002/LOI-GIAI.md) |
| 03 | Tạo transport contract và mock stream có thể dừng | [Bài học](sessions/003/BAI-HOC.md) · [Bài tập](sessions/003/BAI-TAP.md) · [Lời giải](sessions/003/LOI-GIAI.md) |
| 04 | Controller, cancellation và hàng rào epoch | [Bài học](sessions/004/BAI-HOC.md) · [Bài tập](sessions/004/BAI-TAP.md) · [Lời giải](sessions/004/LOI-GIAI.md) |
| 05 | Đọc SSE khi byte, dòng và event không đến cùng lúc | [Bài học](sessions/005/BAI-HOC.md) · [Bài tập](sessions/005/BAI-TAP.md) · [Lời giải](sessions/005/LOI-GIAI.md) |
| 06 | Bounded queue và adapter từ wire stream sang event stream | [Bài học](sessions/006/BAI-HOC.md) · [Bài tập](sessions/006/BAI-TAP.md) · [Lời giải](sessions/006/LOI-GIAI.md) |
| 07 | Session owner và vòng đời độc lập với panel | [Bài học](sessions/007/BAI-HOC.md) · [Bài tập](sessions/007/BAI-TAP.md) · [Lời giải](sessions/007/LOI-GIAI.md) |
| 08 | Đối chiếu history, stale response và xóa dữ liệu đúng chỗ | [Bài học](sessions/008/BAI-HOC.md) · [Bài tập](sessions/008/BAI-TAP.md) · [Lời giải](sessions/008/LOI-GIAI.md) |
| 09 | Ghép React view vào external store và chạy khung chat đầu tiên | [Bài học](sessions/009/BAI-HOC.md) · [Bài tập](sessions/009/BAI-TAP.md) · [Lời giải](sessions/009/LOI-GIAI.md) |
| 10 | Scroll ổn định và khả năng tiếp cận khi text đang tăng | [Bài học](sessions/010/BAI-HOC.md) · [Bài tập](sessions/010/BAI-TAP.md) · [Lời giải](sessions/010/LOI-GIAI.md) |
| 11 | Nhiều hội thoại, recovery và chính sách retry rõ ràng | [Bài học](sessions/011/BAI-HOC.md) · [Bài tập](sessions/011/BAI-TAP.md) · [Lời giải](sessions/011/LOI-GIAI.md) |
| 12 | Lắp snapshot cuối và kiểm chứng các cuộc đua quan trọng | [Bài học](sessions/012/BAI-HOC.md) · [Bài tập](sessions/012/BAI-TAP.md) · [Lời giải](sessions/012/LOI-GIAI.md) |

## Cách đọc theo nền tảng

Nếu mới học TypeScript, đọc kỹ buổi 1–3 và lần theo mọi input/output trước khi chuyển sang async. Nếu đã viết React nhưng chưa hiểu race condition, vẫn làm buổi 4–8 bằng code thuần rồi mới nối UI. Nếu chỉ cần ôn kiến trúc, đọc mental model và trade-offs của cả 12 buổi rồi dùng test buổi 12 để tự giải thích các invariant.

Mỗi buổi khoảng 75–110 phút, có thể chia đôi giữa đọc/thiết kế và viết/thử. Đừng xem việc chép snapshot chạy thành công là đã làm xong bài: bạn cần dự đoán được điều gì xảy ra khi thứ tự response đổi.

## Nguồn và phạm vi

Nội dung tham khảo bộ Neura AI Documentation hiện có: chia lớp frontend, streaming/lifecycle, dữ liệu/history, UI/performance và kiểm thử. Khóa học này tổ chức lại thành chuỗi tự xây từ đầu, không yêu cầu các tài liệu gốc hoặc đường dẫn source tuyệt đối để học hay chạy. Những lựa chọn như bounded queue, mock SSE và policy history bảo thủ là của bản học, không phải khẳng định Neura production có cùng implementation.
