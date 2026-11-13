# Lời giải buổi 06 — Bounded queue và adapter từ wire stream sang event stream

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md) · [Snapshot cuối](../../UNG-DUNG-HOAN-CHINH.md)

## Từng bước giải

Giải quyết waiter trước khi nghĩ tới buffer. Phân biệt kết thúc bình thường với thất bại rồi thêm giới hạn capacity. Sau đó thay transport: tạo wire có chunk bị chia tùy ý, pump parser vào queue, dùng finally để kết thúc pump. Không để Promise của pump reject mà không có người xử lý.

## Code hoàn chỉnh của phần thay đổi

Chép nguyên nội dung mỗi khối vào đúng đường dẫn trên tiêu đề. Nếu file đã có, thay toàn bộ. Tất cả import dùng file từ các buổi trước; bảng lắp ghép ở [chuẩn bị](../../CHUAN-BI.md) ghi rõ thời điểm thay phiên bản. Không có phần source nào cần lấy từ repo Neura.

### `src/queue.ts`

```ts
// Một producer, một consumer; overflow làm thất bại toàn stream, không bỏ delta.
export class AsyncQueue<T> implements AsyncIterable<T> {
  private buffer: T[] = [];
  private waiter: { resolve: (r: IteratorResult<T>) => void; reject: (e: unknown) => void } | null = null;
  private ended = false;
  private failure: Error | null = null;
  constructor(private readonly capacity = 32) {
    if (!Number.isInteger(capacity) || capacity < 1) throw new Error('capacity phải là số nguyên dương');
  }
  push(value: T): void {
    if (this.ended) throw new Error('Queue đã đóng');
    if (this.waiter) {
      const waiter = this.waiter;
      this.waiter = null;
      waiter.resolve({ done: false, value });
      return;
    }
    if (this.buffer.length >= this.capacity) {
      const error = new Error('Consumer không theo kịp; queue đầy');
      this.fail(error);
      throw error;
    }
    this.buffer.push(value);
  }
  close(): void {
    if (this.ended) return;
    this.ended = true;
    if (this.waiter) {
      this.waiter.resolve({ done: true, value: undefined });
      this.waiter = null;
    }
  }
  fail(error: Error): void {
    if (this.ended) return;
    this.failure = error;
    this.buffer = [];
    const waiter = this.waiter;
    this.waiter = null;
    this.ended = true;
    if (waiter) waiter.reject(error);
  }
  private next(): Promise<IteratorResult<T>> {
    if (this.failure) return Promise.reject(this.failure);
    if (this.buffer.length) return Promise.resolve({ done: false, value: this.buffer.shift()! });
    if (this.ended) return Promise.resolve({ done: true, value: undefined });
    if (this.waiter) return Promise.reject(new Error('Chỉ hỗ trợ một consumer'));
    return new Promise((resolve, reject) => { this.waiter = { resolve, reject }; });
  }
  [Symbol.asyncIterator](): AsyncIterator<T> {
    return {
      next: () => this.next(),
      return: async () => {
        this.buffer = [];
        this.close();
        return { done: true, value: undefined };
      },
    };
  }
}
```

### `src/transport.ts`

```ts
import type { RunInput, RunEvent } from './domain';
import { parseSSE } from './sse';
import { AsyncQueue } from './queue';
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
async function* wire(input: RunInput, signal: AbortSignal): AsyncGenerator<Uint8Array> {
  const encoder = new TextEncoder();
  const response = `Bạn hỏi: ${input.prompt}. Đây là phản hồi mock cho ${input.conversationId}.`;
  const events: RunEvent[] = [{ type: 'start', runId: input.runId }];
  const parts = response.match(/.{1,9}/gu) ?? [];
  for (const text of parts) events.push({ type: 'delta', runId: input.runId, text });
  events.push(input.prompt.includes('/loi')
    ? { type: 'error', runId: input.runId, message: 'Lỗi mock có chủ ý. Hãy sửa câu hỏi rồi gửi lại.' }
    : { type: 'done', runId: input.runId });
  for (const event of events) {
    const bytes = encoder.encode(`data: ${JSON.stringify(event)}\r\n\r\n`);
    // Cố tình chia frame và byte UTF-8 ở vị trí bất kỳ.
    for (let i = 0; i < bytes.length; i += 13) {
      await wait(4, signal);
      yield bytes.slice(i, i + 13);
    }
  }
}
export class MockAgent implements Agent {
  async *run(input: RunInput, signal: AbortSignal): AsyncGenerator<RunEvent> {
    const local = new AbortController();
    const abort = () => local.abort();
    if (signal.aborted) local.abort();
    signal.addEventListener('abort', abort, { once: true });
    const queue = new AsyncQueue<RunEvent>(32);
    const pump = (async () => {
      try {
        for await (const event of parseSSE(wire(input, local.signal))) {
          if (local.signal.aborted) throw abortError();
          queue.push(event);
        }
        queue.close();
      } catch (error) { queue.fail(error instanceof Error ? error : new Error(String(error))); }
    })();
    try { for await (const event of queue) yield event; }
    finally {
      local.abort();
      signal.removeEventListener('abort', abort);
      await pump;
    }
  }
}
```

## Kiểm tra và lý giải kết quả

Chạy hoặc lần theo từng dòng của worked example trong [bài học](BAI-HOC.md). Đầu tiên ghi giá trị mong đợi trước khi chạy; sau đó so với console.assert. Nếu có thông báo assertion failed, dừng ở input nhỏ nhất gây khác biệt, thay vì thử thay nhiều guard cùng lúc. Những đoạn probe là module riêng trong `src/probe.ts`, không chép vào file nghiệp vụ và không cần giữ trong snapshot cuối.

Sau khi hoàn thành, nói lại bằng lời của bạn: dữ liệu nào thuộc domain, tài nguyên nào có owner và tác vụ muộn nào có thể bị bỏ qua. Nếu chưa giải thích được, quay về mental model rồi chạy lại cùng ví dụ bằng dữ liệu khác.
