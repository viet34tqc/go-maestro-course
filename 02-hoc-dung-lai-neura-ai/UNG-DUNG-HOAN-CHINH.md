# Ứng dụng Neura học tập — snapshot hoàn chỉnh

[Mục lục](README.md) · [Chuẩn bị và cách lắp](CHUAN-BI.md) · [Kiểm chứng](KIEM-CHUNG.md)

Đây là toàn bộ ứng dụng React TypeScript chạy trong browser với mock nội bộ. Không cần backend, account hoặc API key. Nó học các vấn đề thiết kế gợi từ Neura; wire event là protocol giáo dục riêng, không phải tích hợp AG-UI thật và không có cam kết production parity.

## Cách lắp duy nhất cho bản cuối

Tạo một thư mục thực hành trống ở nơi bạn chọn. Với mỗi tiêu đề đường dẫn bên dưới, tạo đúng file đó rồi chép nguyên code block ngay sau tiêu đề. Có 16 file logic; không chép dấu code fence hay tiêu đề vào file. Các import tương đối chỉ trỏ trong thư mục này. Không cần bất kỳ đường dẫn tuyệt đối hay source riêng tư nào.

Bản giao chỉ có Markdown; việc tạo source là thao tác tùy chọn của người học. Đọc lý thuyết, giải bài và đối chiếu code không cần cài đặt gì. Nếu muốn chạy app, dùng Node 22.12 trở lên và npm trong thư mục thực hành của bạn. Sau khi tạo file, cài dependencies theo package.json bằng `npm install`, rồi `npm run dev`. Mở địa chỉ local Vite in ra. Chạy `npm run check`, `npm test`, `npm run build` để kiểm tra. Không chạy các lệnh này trong repo Neura hiện có.

Các phiên bản package ghi ở đây là môi trường đã dùng để kiểm chứng tại thời điểm soạn; khóa học không cài thêm package vào repo nguồn. Kiểm tra thực tế dùng node_modules đã có, xem ghi nhận ở KIEM-CHUNG.

## Danh sách file và code

### `src/domain.ts`

```ts
export type Phase = 'idle' | 'submitting' | 'generating' | 'completed' | 'failed' | 'aborted';
export type Message = { id: string; role: 'user' | 'assistant'; text: string; order: number };
export type Conversation = {
  id: string;
  title: string;
  messages: Message[];
  phase: Phase;
  runId: string | null;
  assistantId: string | null;
  error: string | null;
};
export type RunInput = { conversationId: string; runId: string; prompt: string };
export type RunEvent =
  | { type: 'start'; runId: string }
  | { type: 'delta'; runId: string; text: string }
  | { type: 'done'; runId: string }
  | { type: 'error'; runId: string; message: string };
export function active(phase: Phase): boolean {
  return phase === 'submitting' || phase === 'generating';
}
export function createConversation(id: string, title = 'Hội thoại mới'): Conversation {
  return { id, title, messages: [], phase: 'idle', runId: null, assistantId: null, error: null };
}
```

### `src/reducer.ts`

```ts
import { active, type Conversation, type Message, type RunEvent } from './domain';
export type Action =
  | { type: 'begin'; runId: string; prompt: string }
  | { type: 'event'; event: RunEvent }
  | { type: 'end'; phase: 'failed' | 'aborted'; error: string | null }
  | { type: 'history'; messages: Message[] };
export function reduce(state: Conversation, action: Action): Conversation {
  if (action.type === 'history') {
    if (active(state.phase)) return state;
    return { ...state, messages: action.messages };
  }
  if (action.type === 'begin') {
    if (active(state.phase)) throw new Error('Hội thoại đang chạy');
    const order = state.messages.reduce((max, m) => Math.max(max, m.order), 0) + 1;
    const assistantId = `${action.runId}:assistant`;
    return {
      ...state, phase: 'submitting', runId: action.runId, assistantId, error: null,
      messages: [...state.messages,
        { id: `${action.runId}:user`, role: 'user', text: action.prompt, order },
        { id: assistantId, role: 'assistant', text: '', order: order + 1 }],
    };
  }
  if (action.type === 'end') {
    return active(state.phase) ? { ...state, phase: action.phase, error: action.error } : state;
  }
  const event = action.event;
  if (event.runId !== state.runId || !active(state.phase)) return state;
  if (event.type === 'start') {
    if (state.phase !== 'submitting') throw new Error('start bị lặp');
    return { ...state, phase: 'generating' };
  }
  if (event.type === 'error') return { ...state, phase: 'failed', error: event.message };
  if (state.phase !== 'generating') throw new Error('Phải nhận start trước delta/done');
  if (event.type === 'done') return { ...state, phase: 'completed' };
  return {
    ...state,
    messages: state.messages.map(m => m.id === state.assistantId ? { ...m, text: m.text + event.text } : m),
  };
}
```

### `src/sse.ts`

```ts
import type { RunEvent } from './domain';
// Protocol của bài học: mỗi data là một JSON RunEvent; không có reconnect/id/retry.
export function parseEvent(data: string): RunEvent {
  const value: unknown = JSON.parse(data);
  if (!value || typeof value !== 'object') throw new Error('Event phải là object');
  const r = value as Record<string, unknown>;
  if (typeof r.runId !== 'string' || !r.runId) throw new Error('runId không hợp lệ');
  if (r.type === 'start' || r.type === 'done') return { type: r.type, runId: r.runId };
  if (r.type === 'delta' && typeof r.text === 'string') return { type: 'delta', runId: r.runId, text: r.text };
  if (r.type === 'error' && typeof r.message === 'string') return { type: 'error', runId: r.runId, message: r.message };
  throw new Error('Event không được hỗ trợ hoặc thiếu field');
}
export async function* parseSSE(chunks: AsyncIterable<Uint8Array>): AsyncGenerator<RunEvent> {
  const decoder = new TextDecoder('utf-8', { fatal: true });
  let line = '';
  let data: string[] = [];
  let previousCR = false;
  let frameSize = 0;
  function finishLine(): RunEvent | undefined {
    const value = line;
    line = '';
    if (value === '') {
      if (data.length === 0) return undefined;
      const payload = data.join('\n');
      data = [];
      frameSize = 0;
      return parseEvent(payload);
    }
    if (value.startsWith(':')) return undefined;
    const colon = value.indexOf(':');
    const field = colon < 0 ? value : value.slice(0, colon);
    let content = colon < 0 ? '' : value.slice(colon + 1);
    if (content.startsWith(' ')) content = content.slice(1);
    if (field === 'data') {
      frameSize += content.length + 1;
      if (frameSize > 262144) throw new Error('Frame SSE vượt 256 Ki ký tự');
      data.push(content);
    }
    return undefined;
  }
  function* consume(text: string): Generator<RunEvent> {
    for (const char of text) {
      if (previousCR && char === '\n') { previousCR = false; continue; }
      previousCR = false;
      if (char === '\r' || char === '\n') {
        const event = finishLine();
        previousCR = char === '\r';
        if (event) yield event;
      } else {
        line += char;
        if (line.length > 65536) throw new Error('Dòng SSE vượt 64 Ki ký tự');
      }
    }
  }
  for await (const chunk of chunks) yield* consume(decoder.decode(chunk, { stream: true }));
  yield* consume(decoder.decode());
  // Policy có chủ ý: không tự phát event chưa có blank line chốt frame.
  if (line.length || data.length) throw new Error('SSE kết thúc giữa frame');
}
```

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

### `src/App.tsx`

```tsx
import { useEffect, useRef, useState, useSyncExternalStore, type FormEvent } from 'react';
import { active } from './domain';
import type { Controller } from './controller';
import type { SessionOwner } from './owner';
export function ConversationView({ controller, owner }: { controller: Controller; owner: SessionOwner }) {
  const state = useSyncExternalStore(controller.subscribe, controller.getSnapshot);
  const [draft, setDraft] = useState('');
  const [notice, setNotice] = useState('');
  const [restoring, setRestoring] = useState(false);
  const box = useRef<HTMLDivElement>(null);
  const follow = useRef(true);
  const input = useRef<HTMLTextAreaElement>(null);
  const busy = active(state.phase);
  useEffect(() => {
    if (follow.current && box.current) box.current.scrollTop = box.current.scrollHeight;
  }, [state.messages]);
  function submit(event: FormEvent) {
    event.preventDefault();
    if (busy || !draft.trim()) return;
    const prompt = draft;
    setDraft('');
    setNotice('');
    follow.current = true;
    void controller.send(prompt);
    input.current?.focus();
  }
  async function restore() {
    setRestoring(true);
    try { setNotice(await controller.restore(owner.history) ? 'Đã đối chiếu history.' : 'Bỏ qua history cũ vì state đã thay đổi.'); }
    catch (error) { setNotice(error instanceof Error ? error.message : String(error)); }
    finally { setRestoring(false); }
  }
  return <section className="conversation" aria-label={state.title}>
    <h2>{state.title}</h2>
    <div className="toolbar">
      <button disabled={busy} onClick={() => { owner.history.save(state.id, state.messages); setNotice('Đã lưu trong bộ nhớ của trang.'); }}>Lưu history</button>
      <button disabled={busy || restoring} onClick={() => void restore()}>{restoring ? 'Đang tải history…' : 'Đọc history'}</button>
      <button onClick={() => owner.delete(state.id)}>Xóa hội thoại</button>
    </div>
    <div className="messages" ref={box} tabIndex={0} aria-label="Nội dung hội thoại"
      onScroll={() => { const node = box.current; if (node) follow.current = node.scrollHeight - node.scrollTop - node.clientHeight < 48; }}>
      {state.messages.length === 0 && <p>Gửi câu hỏi đầu tiên. Thêm /loi để thử lỗi có chủ ý.</p>}
      {state.messages.map(message => <article key={message.id} className={message.role}>
        <strong>{message.role === 'user' ? 'Bạn' : 'Neura học tập'}</strong>
        <p>{message.text || (busy ? 'Đang chờ nội dung…' : 'Chưa có nội dung.')}</p>
      </article>)}
    </div>
    <button onClick={() => { follow.current = true; if (box.current) box.current.scrollTop = box.current.scrollHeight; }}>Đến cuối hội thoại</button>
    <p role="status" aria-live="polite">{state.phase === 'generating' ? 'Đang trả lời' : state.phase === 'submitting' ? 'Đang gửi' : state.phase === 'completed' ? 'Đã hoàn tất' : state.phase === 'aborted' ? 'Đã dừng' : state.phase === 'failed' ? 'Lượt trả lời thất bại' : 'Sẵn sàng'}</p>
    {state.error && <p role="alert">{state.error}</p>}
    {(state.phase === 'failed' || state.phase === 'aborted') && <button onClick={() => void controller.retry()}>Thử lại câu hỏi vừa rồi</button>}
    <p role="status">{notice}</p>
    <form onSubmit={submit}>
      <label htmlFor="prompt">Câu hỏi</label>
      <textarea id="prompt" ref={input} value={draft} onChange={event => setDraft(event.target.value)} rows={3}
        placeholder="Ví dụ: giải thích streaming" />
      <div className="toolbar"><button type="submit" disabled={busy || !draft.trim()}>Gửi</button>
        <button type="button" disabled={!busy} onClick={() => controller.stop()}>Dừng</button></div>
    </form>
    <p className="note">Mock học tập, không gọi AI thật. Reload trang sẽ xóa dữ liệu.</p>
  </section>;
}
export default function App({ owner }: { owner: SessionOwner }) {
  const session = useSyncExternalStore(owner.subscribe, owner.getSnapshot);
  const [open, setOpen] = useState(true);
  return <main>
    <h1>Tự xây Neura Chat</h1>
    <div className="toolbar">
      <button onClick={() => owner.create()}>Hội thoại mới</button>
      <button aria-expanded={open} onClick={() => setOpen(value => !value)}>{open ? 'Ẩn panel' : 'Mở panel'}</button>
    </div>
    <nav aria-label="Chọn hội thoại">{session.ids.map((id, index) => <button key={id}
      aria-current={id === session.activeId ? 'page' : undefined} onClick={() => owner.select(id)}>Hội thoại {index + 1}</button>)}</nav>
    {open && session.activeId && <ConversationView key={session.activeId} controller={owner.get(session.activeId)} owner={owner} />}
    {open && !session.activeId && <p>Chưa có hội thoại. Hãy tạo hội thoại mới.</p>}
  </main>;
}
```

### `src/main.tsx`

```tsx
import { createRoot } from 'react-dom/client';
import App from './App';
import { MockAgent } from './transport';
import { SessionOwner } from './owner';
import './style.css';
const owner = new SessionOwner(new MockAgent());
const element = document.getElementById('root');
if (!element) throw new Error('Thiếu #root');
const root = createRoot(element);
root.render(<App owner={owner} />);
window.addEventListener('pagehide', event => {
  // Trang được giữ trong bfcache vẫn có thể mở lại cùng owner.
  if (!event.persisted) owner.dispose();
});
if (import.meta.hot) import.meta.hot.dispose(() => { root.unmount(); owner.dispose(); });
```

### `src/style.css`

```css
* { box-sizing: border-box; }
body { margin: 0; font-family: system-ui, sans-serif; color: #17253b; background: #edf2f8; }
main { max-width: 900px; margin: auto; padding: 20px; }
button, textarea { font: inherit; }
button { min-height: 42px; padding: 8px 14px; cursor: pointer; border: 1px solid #61738f; border-radius: 8px; background: white; color: #17253b; }
button:disabled { opacity: .55; cursor: default; }
button[aria-current] { color: white; background: #24468b; }
button:focus-visible, textarea:focus-visible, .messages:focus-visible { outline: 3px solid #a85500; outline-offset: 3px; }
.toolbar, nav { display: flex; flex-wrap: wrap; gap: 8px; margin: 12px 0; }
.conversation { background: white; padding: 16px; border-radius: 12px; margin-top: 16px; }
.messages { height: 360px; overflow-y: auto; overscroll-behavior: contain; border: 1px solid #aab6c8; padding: 12px; border-radius: 8px; }
article { margin: 0 0 16px; padding: 12px; border-radius: 8px; background: #f0f3f8; }
article.user { background: #e0ebff; }
article p { white-space: pre-wrap; overflow-wrap: anywhere; margin-bottom: 0; }
textarea { display: block; width: 100%; margin: 8px 0; padding: 10px; resize: vertical; }
.note { font-size: .9rem; color: #4d5d73; }
@media (max-width: 520px) { main { padding: 10px; } .conversation { padding: 10px; } }
```

### `src/vite-env.d.ts`

```ts
/// <reference types="vite/client" />
```

### `index.html`

```html
<!doctype html>
<html lang="vi"><head><meta charset="UTF-8" /><meta name="viewport" content="width=device-width, initial-scale=1.0" /><title>Neura học tập</title></head><body><div id="root"></div><script type="module" src="/src/main.tsx"></script></body></html>
```

### `package.json`

```json
{
  "name": "neura-hoc-tap",
  "private": true,
  "version": "1.0.0",
  "type": "module",
  "scripts": {
    "dev": "vite",
    "build": "tsc --noEmit && vite build",
    "check": "tsc --noEmit",
    "test": "tsc src/checks.ts --outDir .checks --module CommonJS --target ES2022 --lib ES2022,DOM --strict --skipLibCheck && node --input-type=commonjs -e \"require('fs').writeFileSync('.checks/package.json', JSON.stringify({type:'commonjs'})); require('./.checks/checks.js')\""
  },
  "dependencies": {
    "react": "18.3.1",
    "react-dom": "18.3.1"
  },
  "devDependencies": {
    "@types/react": "18.3.4",
    "@types/react-dom": "18.3.0",
    "typescript": "5.9.3",
    "vite": "8.3.5"
  }
}
```

### `tsconfig.json`

```json
{
  "compilerOptions": {
    "target": "ES2022",
    "lib": [
      "ES2022",
      "DOM",
      "DOM.Iterable"
    ],
    "module": "ESNext",
    "moduleResolution": "Bundler",
    "jsx": "react-jsx",
    "strict": true,
    "noEmit": true,
    "skipLibCheck": true,
    "esModuleInterop": true,
    "types": [
      "vite/client"
    ]
  },
  "include": [
    "src"
  ]
}
```

### `src/checks.ts`

```ts
import { createConversation } from './domain';
import type { RunEvent, RunInput, Message } from './domain';
import { reduce } from './reducer';
import { parseSSE } from './sse';
import { AsyncQueue } from './queue';
import { Controller } from './controller';
import { MemoryHistory, reconcile } from './history';
import { SessionOwner } from './owner';
import { MockAgent, type Agent } from './transport';
function assert(condition: unknown, message: string): asserts condition {
  if (!condition) throw new Error(message);
}
async function rejects(work: () => Promise<unknown>, message: string): Promise<void> {
  let rejected = false;
  try { await work(); } catch { rejected = true; }
  assert(rejected, message);
}
function deferred<T>() {
  let resolve!: (value: T) => void;
  const promise = new Promise<T>(done => { resolve = done; });
  return { promise, resolve };
}
async function collect<T>(stream: AsyncIterable<T>): Promise<T[]> {
  const result: T[] = [];
  for await (const item of stream) result.push(item);
  return result;
}
class ManualAgent implements Agent {
  runs: { input: RunInput; release: () => void }[] = [];
  async *run(input: RunInput): AsyncGenerator<RunEvent> {
    const gate = deferred<void>();
    this.runs.push({ input, release: () => gate.resolve() });
    // Cố tình bỏ qua AbortSignal để kiểm tra epoch, không chỉ kiểm tra mock biết nghe abort.
    await gate.promise;
    yield { type: 'start', runId: input.runId };
    yield { type: 'delta', runId: input.runId, text: input.prompt };
    yield { type: 'done', runId: input.runId };
  }
}
class DeferredHistory extends MemoryHistory {
  pending = deferred<Message[]>();
  override load(): Promise<Message[]> { return this.pending.promise; }
}
async function main() {
  const initial = createConversation('c');
  const begun = reduce(initial, { type: 'begin', runId: 'r', prompt: 'Chào' });
  assert(initial.messages.length === 0 && begun.messages.length === 2, 'Immutable begin');
  const started = reduce(begun, { type: 'event', event: { type: 'start', runId: 'r' } });
  const streamed = reduce(started, { type: 'event', event: { type: 'delta', runId: 'r', text: 'Xin chào' } });
  assert(streamed.messages[1].text === 'Xin chào' && started.messages[1].text === '', 'Ghép delta immutable');
  assert(reduce(streamed, { type: 'event', event: { type: 'delta', runId: 'old', text: 'Sai' } }) === streamed, 'Bỏ event run cũ');
  await rejects(async () => reduce(begun, { type: 'event', event: { type: 'delta', runId: 'r', text: 'Sai' } }), 'Delta trước start phải lỗi');
  const event: RunEvent = { type: 'delta', runId: 'r', text: 'Tiếng Việt 😀' };
  const bytes = new TextEncoder().encode(`: ping\r\ndata: ${JSON.stringify(event)}\r\n\r\n`);
  async function* singleBytes() { for (const byte of bytes) yield Uint8Array.of(byte); }
  const parsed = await collect(parseSSE(singleBytes()));
  assert(parsed.length === 1 && JSON.stringify(parsed[0]) === JSON.stringify(event), 'UTF-8 và CRLF bị cắt từng byte');
  async function* partial() { yield new TextEncoder().encode('data: {}'); }
  await rejects(() => collect(parseSSE(partial())), 'EOF giữa frame');
  const queue = new AsyncQueue<number>(2);
  queue.push(1); queue.push(2); queue.close();
  assert(JSON.stringify(await collect(queue)) === '[1,2]', 'FIFO và close drain');
  const waitingQueue = new AsyncQueue<number>();
  const pending = waitingQueue[Symbol.asyncIterator]().next();
  waitingQueue.fail(new Error('test'));
  await rejects(() => pending, 'fail đánh thức consumer đang đợi');
  const overflow = new AsyncQueue<number>(1);
  overflow.push(1);
  await rejects(async () => overflow.push(2), 'Overflow phải báo lỗi');
  await rejects(() => collect(overflow), 'Consumer thấy overflow');
  const manual = new ManualAgent();
  let serial = 0;
  const controller = new Controller(initial, manual, () => `r${++serial}`);
  const first = controller.send('A');
  controller.stop();
  const second = controller.send('B');
  manual.runs[0].release();
  await first;
  assert(controller.getSnapshot().runId === 'r2' && controller.getSnapshot().phase === 'submitting', 'Run A không ghi đè run B');
  manual.runs[1].release(); await second;
  assert(controller.getSnapshot().messages.at(-1)?.text === 'B', 'Run B hoàn tất');
  const remote: Message[] = [{ id: 'm', role: 'assistant', text: 'cũ', order: 1 }];
  const local: Message[] = [{ id: 'm', role: 'assistant', text: 'mới', order: 1 }];
  assert(reconcile(remote, local)[0].text === 'mới', 'Local thắng khi trùng id');
  const history = new DeferredHistory();
  const restoring = controller.restore(history);
  const third = controller.send('C');
  history.pending.resolve(remote);
  assert(await restoring === false, 'History cũ bị bỏ sau local revision mới');
  manual.runs[2].release(); await third;
  const emptyAgent: Agent = { async *run() { return; } };
  const incomplete = new Controller(createConversation('e'), emptyAgent);
  await incomplete.send('test');
  assert(incomplete.getSnapshot().phase === 'failed', 'EOF thiếu done không thành completed');
  const badAgent: Agent = { async *run(input) { yield { type: 'done', runId: input.runId }; } };
  const bad = new Controller(createConversation('b'), badAgent);
  await bad.send('test');
  assert(bad.getSnapshot().phase === 'failed', 'done trước start lỗi protocol');
  const owner = new SessionOwner(manual);
  const id = owner.getSnapshot().activeId!;
  const owned = owner.get(id);
  const ownedRun = owned.send('delete');
  const pendingHistory = new DeferredHistory();
  owned.stop();
  const loading = owned.restore(pendingHistory);
  owner.delete(id);
  pendingHistory.pending.resolve(remote);
  assert(await loading === false, 'Xóa không hồi sinh history');
  manual.runs[3].release(); await ownedRun;
  assert(owner.getSnapshot().ids.length === 0, 'Xóa hủy ownership');
  owner.dispose(); owner.dispose(); controller.dispose(); controller.dispose();
  const mock = new Controller(createConversation('mock'), new MockAgent());
  await mock.send('Chào 😀');
  assert(mock.getSnapshot().phase === 'completed', 'Mock end-to-end completed');
  assert(mock.getSnapshot().messages.at(-1)?.text.includes('Chào 😀'), 'SSE giữ Unicode');
  await mock.send('/loi');
  assert(mock.getSnapshot().phase === 'failed', 'Mock error là terminal failure');
  await mock.send('Câu hỏi mới');
  assert(mock.getSnapshot().phase === 'completed', 'Gửi mới sau lỗi');
  mock.dispose();
  console.log('PASS: reducer, protocol, UTF-8/SSE, queue, epoch, history, ownership, mock integration');
}
void main().catch(error => { console.error(error); throw error; });
```

## Dòng đi của dữ liệu

Composer gọi send → controller phát begin → reducer tạo user/assistant message → mock sinh byte SSE → TextDecoder giữ byte dở → parser phát RunEvent → queue giữ thứ tự → controller kiểm tra epoch/runId → reducer nối text → external store notify → React render text. Stop vô hiệu epoch trước khi abort, do đó event muộn không có quyền ghi.

## Hành vi chủ động đơn giản hóa

History nằm trong RAM và chỉ lưu khi bấm Lưu history; reload mất hết. Restore không chạy lúc active và bỏ response nếu local revision thay đổi trong lúc chờ. Reconcile local thắng theo messageId; không đồng bộ chỉnh sửa nhiều thiết bị. Delete là xóa cục bộ. Retry tạo run và cặp message mới, không nối lại stream cũ. Prompt `/loi` luôn lỗi, kể cả retry. Draft reset khi chuyển hội thoại; message và run vẫn còn. Ẩn panel không abort. Mỗi hội thoại có một run, nhiều hội thoại được chạy đồng thời.

Parser hỗ trợ data/comment/LF/CRLF/CR theo subset cần cho bài. Không có reconnect, Last-Event-ID, retry field hay toàn bộ AG-UI. Queue hỗ trợ một producer/một consumer và fail-fast khi overflow; nó không làm nguồn mạng chậm lại. UI hiển thị plain text; không tool call, voice, file attachment, Markdown renderer, persistence hoặc xác thực.
