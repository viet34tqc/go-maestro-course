# Buổi 06 — Bounded queue và adapter từ wire stream sang event stream

[Mục lục](../../README.md) · [Bài tập](BAI-TAP.md) · [Lời giải](LOI-GIAI.md)

Thời lượng gợi ý: 75–110 phút. Hãy hoàn thành buổi trước; chỉ mở lời giải sau khi tự thử và ghi lại điều chưa hiểu.

## 1. Learning objectives

Bạn xây FIFO queue cho một producer và một consumer, đánh thức consumer khi close hoặc fail, đặt capacity và giải thích chính sách overflow. Bạn thay mock cũ bằng pipeline wire bytes → SSE parser → queue → controller.

## 2. Fundamental concepts

Producer và consumer không luôn chạy cùng tốc độ. Producer có thể nhận nhiều event liên tiếp còn consumer đang bận cập nhật state. Queue là nơi tạm giữ event theo thứ tự đến, không phải nơi sắp xếp lại event theo ý nghĩa nghiệp vụ. Nếu bỏ một delta giữa câu, nội dung cuối sẽ sai dù các phần còn lại đúng thứ tự.

AsyncQueue có ba tình huống next: có buffer thì lấy phần tử đầu; đã kết thúc thì trả done hoặc reject lỗi; chưa có dữ liệu thì giữ một Promise đang đợi. Push giao trực tiếp cho waiter nếu có, nếu không mới thêm vào buffer. Khi close bình thường, consumer được đọc hết buffer trước done. Khi fail, bài học bỏ buffer và báo lỗi ngay vì phần stream còn lại không còn đáng tin.

Capacity chặn tăng bộ nhớ vô hạn theo số event chờ. Khi đầy, queue thất bại toàn stream; không tự bỏ event. Đây là một chiến lược overflow, không phải backpressure thật. Backpressure thật còn cần producer có khả năng chờ một tín hiệu có chỗ trống hoặc nguồn phát có API pause. Một callback socket không tự chậm lại chỉ vì ta tạo bounded queue.

MockAgent mới có một pump đọc parseSSE và đẩy vào queue. Consumer break sau terminal sẽ chạy finally của generator: abort pump, gỡ listener rồi await pump. Local AbortController nối signal bên ngoài với resource của adapter. Khi consumer dừng đọc, producer cũng có đường kết thúc thay vì chạy ngầm vô hạn.

Giới hạn queue tính theo event count; giới hạn frame của parser tính theo text size. Cả hai cùng cần vì 32 event rất lớn vẫn có thể tốn nhiều bộ nhớ. Bản mock dùng delta nhỏ và không tuyên bố giải quyết mọi kiểu tải.

## 3. Mental model

Queue là quầy giao phiếu có số chỗ hữu hạn. Có người đang chờ thì trao ngay; không có thì đặt vào khay. Khay đầy thì phải báo công việc thất bại hoặc yêu cầu nguồn chờ, chứ không lặng lẽ vứt vài phiếu rồi nói câu trả lời vẫn đầy đủ.

## 4. Worked examples

```ts
import { AsyncQueue } from './queue';
const queue = new AsyncQueue<number>(2);
queue.push(10);
queue.push(20);
queue.close();
const values = [];
for await (const value of queue) values.push(value);
console.assert(values.join(',') === '10,20');
const failed = new AsyncQueue<number>(1);
const pending = failed[Symbol.asyncIterator]().next();
failed.fail(new Error('Mất kết nối'));
let rejected = false;
try { await pending; } catch { rejected = true; }
console.assert(rejected);
```

Close giữ buffer; fail đánh thức Promise đang đợi bằng reject. Nếu chỉ đặt ended mà không giải quyết waiter, một controller có thể chờ mãi dù kết nối đã đóng.

## 5. Why & Trade-offs

Fail-fast làm mất phần chưa render nhưng cho người dùng biết câu trả lời không hoàn chỉnh. Với telemetry có thể hợp lý khi bỏ dữ liệu cũ; với text delta thì khác. Queue này chỉ hỗ trợ một consumer và không phải broadcast stream. Mock đã có async generator nên queue không bắt buộc để chạy; ta cố ý thêm adapter pump để học cơ chế cũng dùng với callback transport.

[Buổi trước](../005/BAI-HOC.md) · [Buổi sau](../007/BAI-HOC.md)
