# Lời giải buổi 04 — Controller, cancellation và hàng rào epoch

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md) · [Snapshot cuối](../../UNG-DUNG-HOAN-CHINH.md)

## Từng bước giải

Lưu state trước, thêm dispatch và subscription rồi mới thêm send. Trong send, chụp token cùng handle; trong catch và finally luôn kiểm tra token. Stop tăng epoch trước abort để callback về đồng bộ cũng mất quyền ghi. Cuối cùng thêm dispose idempotent và retry có điều kiện phase.

## Code hoàn chỉnh của phần thay đổi

Chép nguyên nội dung mỗi khối vào đúng đường dẫn trên tiêu đề. Nếu file đã có, thay toàn bộ. Tất cả import dùng file từ các buổi trước; bảng lắp ghép ở [chuẩn bị](../../CHUAN-BI.md) ghi rõ thời điểm thay phiên bản. Không có phần source nào cần lấy từ repo Neura.

### `src/controller.ts`

```ts
import { active, type Conversation, type RunInput } from './domain';
import { reduce, type Action } from './reducer';
import type { Agent } from './transport';
export class Controller {
  private state: Conversation;
  private listeners = new Set<() => void>();
  private epoch = 0;
  private revision = 0;
  private handle: AbortController | null = null;
  private disposed = false;
  constructor(initial: Conversation, private readonly agent: Agent, private readonly makeId: () => string = () => crypto.randomUUID()) {
    this.state = initial;
  }
  getSnapshot = (): Conversation => this.state;
  subscribe = (listener: () => void): (() => void) => {
    this.listeners.add(listener);
    return () => { this.listeners.delete(listener); };
  };
  private dispatch(action: Action): void {
    const next = reduce(this.state, action);
    if (next === this.state) return;
    this.state = next;
    this.revision++;
    for (const listener of this.listeners) listener();
  }
  async send(raw: string): Promise<void> {
    const prompt = raw.trim();
    if (!prompt || this.disposed || active(this.state.phase)) return;
    const token = ++this.epoch;
    const handle = new AbortController();
    this.handle = handle;
    const input: RunInput = { conversationId: this.state.id, runId: this.makeId(), prompt };
    this.dispatch({ type: 'begin', runId: input.runId, prompt });
    let terminal = false;
    try {
      for await (const event of this.agent.run(input, handle.signal)) {
        if (this.disposed || token !== this.epoch) return;
        if (event.runId !== input.runId) throw new Error('Transport trả sai runId');
        this.dispatch({ type: 'event', event });
        if (event.type === 'done' || event.type === 'error') { terminal = true; break; }
      }
      if (!terminal && token === this.epoch && !this.disposed) throw new Error('Stream kết thúc thiếu terminal event');
    } catch (error) {
      if (!this.disposed && token === this.epoch) {
        this.dispatch({ type: 'end', phase: 'failed', error: error instanceof Error ? error.message : String(error) });
      }
    } finally {
      if (token === this.epoch) this.handle = null;
    }
  }
  stop(): void {
    ++this.epoch;
    this.handle?.abort();
    this.handle = null;
    if (!this.disposed) this.dispatch({ type: 'end', phase: 'aborted', error: null });
  }
  retry(): Promise<void> {
    if (this.state.phase !== 'failed' && this.state.phase !== 'aborted') return Promise.resolve();
    const last = [...this.state.messages].reverse().find(m => m.role === 'user');
    return last ? this.send(last.text) : Promise.resolve();
  }
  dispose(): void {
    if (this.disposed) return;
    this.stop();
    this.disposed = true;
    this.listeners.clear();
  }
}
```

## Kiểm tra và lý giải kết quả

Chạy hoặc lần theo từng dòng của worked example trong [bài học](BAI-HOC.md). Đầu tiên ghi giá trị mong đợi trước khi chạy; sau đó so với console.assert. Nếu có thông báo assertion failed, dừng ở input nhỏ nhất gây khác biệt, thay vì thử thay nhiều guard cùng lúc. Những đoạn probe là module riêng trong `src/probe.ts`, không chép vào file nghiệp vụ và không cần giữ trong snapshot cuối.

Sau khi hoàn thành, nói lại bằng lời của bạn: dữ liệu nào thuộc domain, tài nguyên nào có owner và tác vụ muộn nào có thể bị bỏ qua. Nếu chưa giải thích được, quay về mental model rồi chạy lại cùng ví dụ bằng dữ liệu khác.
