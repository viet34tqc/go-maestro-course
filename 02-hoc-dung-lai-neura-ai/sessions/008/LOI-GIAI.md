# Lời giải buổi 08 — Đối chiếu history, stale response và xóa dữ liệu đúng chỗ

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md) · [Snapshot cuối](../../UNG-DUNG-HOAN-CHINH.md)

## Từng bước giải

Viết pure reconcile trước vì dễ thử với hai array nhỏ. Tiếp theo thêm kho RAM và độ trễ giả. Cuối cùng thêm restore vào controller: chụp request và revision trước await, kiểm tra cả disposed sau await. Owner là nơi xóa cả controller lẫn history để hai vòng đời không lệch nhau.

## Code hoàn chỉnh của phần thay đổi

Chép nguyên nội dung mỗi khối vào đúng đường dẫn trên tiêu đề. Nếu file đã có, thay toàn bộ. Tất cả import dùng file từ các buổi trước; bảng lắp ghép ở [chuẩn bị](../../CHUAN-BI.md) ghi rõ thời điểm thay phiên bản. Không có phần source nào cần lấy từ repo Neura.

### `src/history.ts`

```ts
import type { Message } from './domain';
export function reconcile(remote: Message[], local: Message[]): Message[] {
  const byId = new Map<string, Message>();
  for (const message of remote) byId.set(message.id, { ...message });
  for (const message of local) byId.set(message.id, { ...message });
  return [...byId.values()].sort((a, b) => a.order - b.order || a.id.localeCompare(b.id));
}
export class MemoryHistory {
  private rows = new Map<string, Message[]>();
  save(id: string, messages: Message[]): void {
    this.rows.set(id, messages.map(m => ({ ...m })));
  }
  async load(id: string): Promise<Message[]> {
    // Chụp snapshot trước khi đợi để dễ tái hiện stale response.
    const snapshot = (this.rows.get(id) ?? []).map(m => ({ ...m }));
    await new Promise<void>(resolve => setTimeout(resolve, 400));
    return snapshot;
  }
  delete(id: string): void { this.rows.delete(id); }
}
```

### `src/controller.ts`

```ts
import { active, type Conversation, type RunInput } from './domain';
import { reduce, type Action } from './reducer';
import type { Agent } from './transport';
import { reconcile, type MemoryHistory } from './history';
export class Controller {
  private state: Conversation;
  private listeners = new Set<() => void>();
  private epoch = 0;
  private revision = 0;
  private historyEpoch = 0;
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
  async restore(history: MemoryHistory): Promise<boolean> {
    if (this.disposed || active(this.state.phase)) return false;
    const request = ++this.historyEpoch;
    const revision = this.revision;
    const remote = await history.load(this.state.id);
    if (this.disposed || request !== this.historyEpoch || revision !== this.revision) return false;
    this.dispatch({ type: 'history', messages: reconcile(remote, this.state.messages) });
    return true;
  }
  dispose(): void {
    if (this.disposed) return;
    this.stop();
    this.disposed = true;
    ++this.historyEpoch;
    this.listeners.clear();
  }
}
```

### `src/owner.ts`

```ts
import { createConversation } from './domain';
import type { Agent } from './transport';
import { Controller } from './controller';
import { MemoryHistory } from './history';
export type SessionList = { ids: string[]; activeId: string | null };
export class SessionOwner {
  private controllers = new Map<string, Controller>();
  private listeners = new Set<() => void>();
  private snapshot: SessionList = { ids: [], activeId: null };
  private disposed = false;
  readonly history = new MemoryHistory();
  constructor(private readonly agent: Agent) { this.create(); }
  getSnapshot = (): SessionList => this.snapshot;
  subscribe = (listener: () => void): (() => void) => {
    this.listeners.add(listener);
    return () => { this.listeners.delete(listener); };
  };
  get(id: string): Controller {
    const controller = this.controllers.get(id);
    if (!controller) throw new Error('Hội thoại không tồn tại');
    return controller;
  }
  private publish(activeId: string | null): void {
    this.snapshot = { ids: [...this.controllers.keys()], activeId };
    for (const listener of this.listeners) listener();
  }
  create(): void {
    if (this.disposed) return;
    const id = crypto.randomUUID();
    this.controllers.set(id, new Controller(createConversation(id, `Hội thoại ${this.controllers.size + 1}`), this.agent));
    this.publish(id);
  }
  select(id: string): void {
    if (!this.disposed && this.controllers.has(id)) this.publish(id);
  }
  delete(id: string): void {
    if (this.disposed) return;
    this.controllers.get(id)?.dispose();
    this.controllers.delete(id);
    this.history.delete(id);
    const selected = this.snapshot.activeId === id ? this.controllers.keys().next().value ?? null : this.snapshot.activeId;
    this.publish(selected);
  }
  dispose(): void {
    if (this.disposed) return;
    this.disposed = true;
    for (const controller of this.controllers.values()) controller.dispose();
    this.controllers.clear();
    this.publish(null);
    this.listeners.clear();
  }
}
```

## Kiểm tra và lý giải kết quả

Chạy hoặc lần theo từng dòng của worked example trong [bài học](BAI-HOC.md). Đầu tiên ghi giá trị mong đợi trước khi chạy; sau đó so với console.assert. Nếu có thông báo assertion failed, dừng ở input nhỏ nhất gây khác biệt, thay vì thử thay nhiều guard cùng lúc. Những đoạn probe là module riêng trong `src/probe.ts`, không chép vào file nghiệp vụ và không cần giữ trong snapshot cuối.

Sau khi hoàn thành, nói lại bằng lời của bạn: dữ liệu nào thuộc domain, tài nguyên nào có owner và tác vụ muộn nào có thể bị bỏ qua. Nếu chưa giải thích được, quay về mental model rồi chạy lại cùng ví dụ bằng dữ liệu khác.
