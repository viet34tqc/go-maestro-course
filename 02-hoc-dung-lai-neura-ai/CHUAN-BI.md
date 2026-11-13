# Chuẩn bị và quy ước lắp ghép

[Mục lục](README.md) · [Snapshot cuối](UNG-DUNG-HOAN-CHINH.md)

## Kiến thức vừa đủ

Bạn nên biết biến, function, object/array, map, Promise, async/await và import/export. Với TypeScript, hiểu union, interface và type narrowing là đủ bắt đầu. React chỉ cần function component, JSX, useState, useEffect và useRef; useSyncExternalStore được giải thích ở buổi 9. Không cần biết Neura hoặc AG-UI trước.

Nếu chưa chạy TypeScript, cứ lần theo ví dụ trên giấy: ghi state ban đầu, event được đưa vào và state tiếp theo. Những đoạn code là đầy đủ để chép và thử sau, không yêu cầu cài đặt ngay lúc đọc.

## Thuật ngữ trong câu chuyện

| Thuật ngữ | Ý nghĩa trong khóa học |
|---|---|
| Domain | Dữ liệu và quy tắc của cuộc hội thoại, độc lập với DOM |
| Pure reducer | Tính state mới từ state cũ và action, không tạo side effect |
| Run | Một lần gửi và nhận câu trả lời; conversation có nhiều run |
| Delta | Phần text mới, cần nối theo đúng thứ tự |
| Terminal | Kết quả chốt: completed, failed hoặc aborted |
| Epoch guard | So quyền ghi của công việc với phiên bản hiện tại |
| Adapter | Chuyển chi tiết wire/protocol về contract chung |
| Owner | Nơi có trách nhiệm tạo, giữ và dọn resource |
| Revision | Số lần domain state thay đổi, dùng nhận biết history đã cũ |
| Reconcile | Ghép hai nguồn theo identity với policy rõ ràng |
| Snapshot | Object state được đọc tại một thời điểm, giữ identity tới lần thay đổi |

## Quy ước code

Mọi đường dẫn `src/...` là đường dẫn tương đối trong thư mục thực hành riêng, không phải yêu cầu sửa repo thật. Code block ở LOI-GIAI thay toàn bộ file được ghi trên tiêu đề. Giữ nguyên các file khác từ buổi trước. Không chép đồng thời hai phiên bản cùng một file. Mỗi bước import chỉ trỏ tới module đã tạo ở bước trước hoặc cùng buổi.

Worked example là module probe riêng, thường đặt `src/probe.ts`. Nó không được import vào app và có thể xóa sau khi kiểm tra. Các console.assert hiển thị lỗi nếu điều kiện sai; bộ kiểm tra cuối dùng assert ném exception để tiến trình thất bại rõ ràng. Đừng chỉ nhìn console im lặng rồi suy ra mọi điều đã đúng.

## Bảng lắp ghép tăng dần

| Sau buổi | Tạo hoặc thay toàn bộ | Phần đã có thể thử |
|---|---|---|
| 01 | domain.ts | Factory và type |
| 02 | reducer.ts | Chuyển state không cần UI |
| 03 | transport.ts bản generator trực tiếp | Stream mock, AbortSignal |
| 04 | controller.ts bản chưa history | Gửi, Stop, retry, dispose |
| 05 | sse.ts | Parser độc lập; chưa thay mock |
| 06 | queue.ts; thay transport.ts bằng bản SSE/queue | Pipeline stream đầy đủ |
| 07 | owner.ts bản chưa history | Nhiều controller, select/delete/dispose |
| 08 | history.ts; thay controller.ts và owner.ts | History reconciliation và stale guards |
| 09 | App.tsx; main.tsx; style.css; vite-env.d.ts; index.html; package.json; tsconfig.json | UI đầu tiên, Gửi/Dừng và history |
| 10 | thay App.tsx | Scroll bám cuối theo ý định và accessibility |
| 11 | thay App.tsx | Thanh chọn hội thoại và retry |
| 12 | checks.ts | Assertions tích hợp, kiểm tra snapshot cuối |

Tên trong bảng không ghi `src/` cho gọn: mọi file TypeScript/TSX/CSS nằm trong `src/`; index.html, package.json và tsconfig.json ở root. Snapshot cuối có tiêu đề đường dẫn đầy đủ cho từng file. Trước buổi 9, core có thể được kiểm tra trong môi trường TypeScript sẵn có hoặc bằng suy luận; chưa có giao diện browser.

## Chạy tùy chọn

Để chạy toàn bộ, chép các file của [snapshot cuối](UNG-DUNG-HOAN-CHINH.md) vào một thư mục trống. Node 22.12 trở lên và npm là môi trường gợi ý tương thích với bộ package đã ghi. Sau đó dùng `npm install`, `npm run check`, `npm test`, `npm run dev`. Lệnh `npm run build` tạo bundle. Không cần API key hoặc backend.

Đọc tất cả bài học không cần chạy các lệnh này. Khóa học không cài gì vào repository nguồn. Phiên bản và bằng chứng kiểm chứng được ghi trong [KIEM-CHUNG](KIEM-CHUNG.md).

## Tự đánh giá trước khi đi tiếp

Bạn nên nói được ví dụ cụ thể cho bốn câu hỏi: dữ liệu thuộc conversation nào, event thuộc run nào, ai có quyền ghi sau Stop, ai có trách nhiệm dispose. Nếu một câu chưa rõ, dùng state có hai hội thoại và hai run để mô phỏng trước khi thêm React.
