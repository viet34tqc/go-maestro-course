# Buổi 05 — Đọc SSE khi byte, dòng và event không đến cùng lúc

[Mục lục](../../README.md) · [Bài tập](BAI-TAP.md) · [Lời giải](LOI-GIAI.md)

Thời lượng gợi ý: 75–110 phút. Hãy hoàn thành buổi trước; chỉ mở lời giải sau khi tự thử và ghi lại điều chưa hiểu.

## 1. Learning objectives

Bạn tách byte chunk khỏi text chunk và event frame, dùng TextDecoder ở streaming mode, xử lý LF/CRLF/CR và nhiều data line. Bạn kiểm tra unknown payload trước khi biến thành RunEvent.

## 2. Fundamental concepts

Mạng không hứa mỗi chunk tương ứng một event. Một ký tự tiếng Việt có thể trải qua hai chunk; một chunk cũng có thể chứa nhiều event. Nếu gọi decoder.decode cho từng chunk mà không bật stream, decoder có thể thay byte chưa đủ thành ký tự lỗi. Với stream: true, decoder giữ phần byte dở để ghép với lần tiếp theo. Lệnh decode không đối số cuối cùng flush phần còn lại.

SSE dùng dòng và blank line để phân cách frame. Parser trong bài giữ một line buffer, danh sách data line và một cờ vừa gặp CR. Khi CR nằm cuối chunk, cờ giúp LF đầu chunk tiếp theo không bị hiểu thành một blank line mới. Comment bắt đầu bằng dấu hai chấm được bỏ qua. Nhiều data line nối bằng newline, rồi payload JSON mới được parse một lần khi gặp blank line.

`JSON.parse` cho ta dữ liệu chưa tin cậy. Ép kiểu bằng as RunEvent không kiểm tra nội dung ở runtime. parseEvent nhận unknown, kiểm tra object, runId, type và field riêng của từng loại. Sai payload được báo lỗi ở ranh giới transport, trước khi lan tới reducer.

Parser có giới hạn dòng 64 Ki ký tự và tổng data của frame 256 Ki ký tự. Queue giới hạn số event ở buổi sau không thể tự ngăn một frame đang tích lũy quá lớn. Giới hạn này là policy của bài học, không phải giới hạn bắt buộc của chuẩn SSE. EOF giữa frame bị coi là lỗi; bản học yêu cầu blank line để chốt frame rõ ràng.

## 3. Mental model

Có ba hộp lồng nhau: byte → dòng text → event. Mỗi hộp có trạng thái chờ riêng. Đóng hộp byte không tự động đóng hộp event; kết nối hết dữ liệu mà chưa có blank line vẫn là một frame chưa hoàn chỉnh.

## 4. Worked examples

```ts
import { parseSSE } from './sse';
const text = 'data: {"type":"delta","runId":"r","text":"Chào 😀"}\r\n\r\n';
const bytes = new TextEncoder().encode(text);
async function* tinyChunks() {
  for (const byte of bytes) yield Uint8Array.of(byte);
}
const received = [];
for await (const event of parseSSE(tinyChunks())) received.push(event);
console.assert(received.length === 1);
console.assert(received[0].type === 'delta' && received[0].text === 'Chào 😀');
```

Chia mỗi byte thành một chunk là cách kiểm tra ranh giới khắt khe: byte Unicode và CRLF chắc chắn bị cắt. Đây là kiểm tra hành vi, không phụ thuộc vị trí chia chunk thực tế của browser.

## 5. Why & Trade-offs

Parser thủ công làm cơ chế lộ rõ cho người học nhưng phải chịu trách nhiệm với ranh giới dữ liệu và policy lỗi. Nó cố ý không làm SSE reconnect, Last-Event-ID, retry hay AG-UI normalization. Hệ thống thật nên chọn thư viện hoặc adapter đã kiểm chứng nếu các yêu cầu đó tồn tại. Tại buổi này transport cũ vẫn chạy; parser mới được tích hợp ở buổi 6.

[Buổi trước](../004/BAI-HOC.md) · [Buổi sau](../006/BAI-HOC.md)
