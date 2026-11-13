# Lời giải buổi 03 — Tạo transport contract và mock stream có thể dừng

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md) · [Snapshot cuối](../../UNG-DUNG-HOAN-CHINH.md)

## Từng bước giải

Tạo wait trước vì mọi đoạn chờ cần có đường hủy. Generator phát start sau một lần đợi, phát từng phần của câu trả lời rồi terminal. Giữ nội dung trả lời đơn giản để toàn bộ sự chú ý nằm ở contract và vòng đời. Buổi 6 sẽ thay nguyên file này bằng adapter có SSE và queue, không tạo một Agent thứ hai trong cùng file.

## Code hoàn chỉnh của phần thay đổi

Chép nguyên nội dung mỗi khối vào đúng đường dẫn trên tiêu đề. Nếu file đã có, thay toàn bộ. Tất cả import dùng file từ các buổi trước; bảng lắp ghép ở [chuẩn bị](../../CHUAN-BI.md) ghi rõ thời điểm thay phiên bản. Không có phần source nào cần lấy từ repo Neura.

### `src/transport.ts`

```ts
import type { RunInput, RunEvent } from './domain';
export interface Agent {
  run(input: RunInput, signal: AbortSignal): AsyncIterable<RunEvent>;
}
export function abortError(): DOMException { return new DOMException('Đã dừng', 'AbortError'); }
export function wait(ms: number, signal: AbortSignal): Promise<void> {
  return new Promise((resolve, reject) => {
    if (signal.aborted) { reject(abortError()); return; }
    const abort = () => { clearTimeout(timer); signal.removeEventListener('abort', abort); reject(abortError()); };
    const timer = setTimeout(() => { signal.removeEventListener('abort', abort); resolve(); }, ms);
    signal.addEventListener('abort', abort, { once: true });
  });
}
export class MockAgent implements Agent {
  async *run(input: RunInput, signal: AbortSignal): AsyncGenerator<RunEvent> {
    await wait(30, signal);
    yield { type: 'start', runId: input.runId };
    const answer = `Bạn hỏi: ${input.prompt}. Đây là phản hồi mock cho ${input.conversationId}.`;
    for (const text of answer.match(/.{1,9}/gu) ?? []) {
      await wait(30, signal);
      yield { type: 'delta', runId: input.runId, text };
    }
    yield input.prompt.includes('/loi')
      ? { type: 'error', runId: input.runId, message: 'Lỗi mock có chủ ý' }
      : { type: 'done', runId: input.runId };
  }
}
```

## Kiểm tra và lý giải kết quả

Chạy hoặc lần theo từng dòng của worked example trong [bài học](BAI-HOC.md). Đầu tiên ghi giá trị mong đợi trước khi chạy; sau đó so với console.assert. Nếu có thông báo assertion failed, dừng ở input nhỏ nhất gây khác biệt, thay vì thử thay nhiều guard cùng lúc. Những đoạn probe là module riêng trong `src/probe.ts`, không chép vào file nghiệp vụ và không cần giữ trong snapshot cuối.

Sau khi hoàn thành, nói lại bằng lời của bạn: dữ liệu nào thuộc domain, tài nguyên nào có owner và tác vụ muộn nào có thể bị bỏ qua. Nếu chưa giải thích được, quay về mental model rồi chạy lại cùng ví dụ bằng dữ liệu khác.
