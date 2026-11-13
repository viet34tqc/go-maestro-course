# Buổi 03 — Tạo transport contract và mock stream có thể dừng

[Mục lục](../../README.md) · [Bài tập](BAI-TAP.md) · [Lời giải](LOI-GIAI.md)

Thời lượng gợi ý: 75–110 phút. Hãy hoàn thành buổi trước; chỉ mở lời giải sau khi tự thử và ghi lại điều chưa hiểu.

## 1. Learning objectives

Bạn viết được interface Agent, tiêu thụ AsyncIterable bằng for await và tạo mock trả lời từng phần. Bạn phân biệt việc tạo generator với việc thật sự bắt đầu chạy generator, đồng thời gỡ abort listener khi timer kết thúc.

## 2. Fundamental concepts

Transport đưa event vào ứng dụng. Controller không cần biết event đến qua HTTP, WebSocket hay một generator giả. Nó chỉ cần một contract: truyền RunInput và AbortSignal, nhận AsyncIterable của RunEvent. Interface mô tả những gì hai bên phải thống nhất, không ép mọi transport có cùng cách cài đặt.

Async generator có thể dừng ở mỗi yield và tiếp tục khi consumer gọi next. `for await` chờ từng giá trị, nên bạn đọc được stream như một vòng lặp tuần tự. Generator là lazy: gọi run tạo ra một đối tượng iterable; phần thân thường chỉ bắt đầu khi được đọc. Tránh mở resource trước khi có owner nếu chưa có lý do rõ ràng.

Mock dùng câu hỏi để sinh một câu trả lời xác định, rồi chia text thành phần nhỏ. Timer chỉ mô phỏng độ trễ, không phải hành vi suy luận của AI. Prompt có `/loi` kết thúc bằng error để bạn luôn tái hiện được nhánh thất bại. Một terminal error không đồng nghĩa với exception của JavaScript: ở đây nó là một event hợp lệ của contract.

AbortSignal chuyển yêu cầu dừng từ owner xuống công việc. Hàm wait kiểm tra cả trường hợp signal đã aborted trước lúc đăng ký, rồi gỡ listener khi resolve hoặc reject. Nếu quên gỡ listener khi timer hoàn tất, nhiều lần wait có thể để lại callback không còn cần thiết. Abort là yêu cầu hủy hợp tác; transport khác có thể phản hồi muộn, nên controller vẫn cần epoch guard.

## 3. Mental model

Contract như ổ cắm chuẩn: controller dùng chung một hình dạng đầu nối, còn mock hay mạng thật là các thiết bị cắm vào. AsyncIterable là một hàng giá trị xuất hiện dần theo thời gian; nó không phải Promise của cả câu trả lời.

## 4. Worked examples

```ts
import { MockAgent } from './transport';
const abort = new AbortController();
let text = '';
for await (const event of new MockAgent().run({ conversationId: 'c', runId: 'r', prompt: 'Streaming' }, abort.signal)) {
  if (event.type === 'delta') text += event.text;
}
console.assert(text.includes('Streaming'));
```

Đoạn này là một module TypeScript có top-level await, ví dụ `src/probe.ts`. Nó không cần React. Thay MockAgent bằng implementation khác của Agent sẽ giữ nguyên vòng lặp. Nếu gọi abort.abort trong lúc đợi, người tiêu thụ phải bắt AbortError; controller sẽ làm việc đó ở buổi sau.

## 5. Why & Trade-offs

Mock deterministic giúp học và test nhưng không đo được latency, reconnect hay quyền truy cập của dịch vụ thật. AbortSignal phù hợp browser API song không chứng minh server đã hoàn tác side effect. Chia chuỗi theo code point bằng regex u tránh cắt surrogate pair; điều này chưa phải phân đoạn grapheme hoàn chỉnh cho mọi emoji tổ hợp.

[Buổi trước](../002/BAI-HOC.md) · [Buổi sau](../004/BAI-HOC.md)
