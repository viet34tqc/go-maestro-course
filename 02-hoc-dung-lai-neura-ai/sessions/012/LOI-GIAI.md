# Lời giải buổi 12 — Lắp snapshot cuối và kiểm chứng các cuộc đua quan trọng

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md) · [Snapshot cuối](../../UNG-DUNG-HOAN-CHINH.md)

## Từng bước giải

Đầu tiên dùng snapshot làm bản đối chiếu cho tên file và import. Chạy type-check trước để bắt lỗi chép code. Assertions dùng core TypeScript nên không cần DOM rendering hoặc dịch vụ. Cuối cùng mở browser và thử checklist; đừng ghi “đã kiểm tra accessibility” nếu chỉ mới nhìn thấy các thuộc tính ARIA trong source.

## Code hoàn chỉnh của phần thay đổi

Chép nguyên nội dung mỗi khối vào đúng đường dẫn trên tiêu đề. Nếu file đã có, thay toàn bộ. Tất cả import dùng file từ các buổi trước; bảng lắp ghép ở [chuẩn bị](../../CHUAN-BI.md) ghi rõ thời điểm thay phiên bản. Không có phần source nào cần lấy từ repo Neura.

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

## Kiểm tra và lý giải kết quả

Chạy hoặc lần theo từng dòng của worked example trong [bài học](BAI-HOC.md). Đầu tiên ghi giá trị mong đợi trước khi chạy; sau đó so với console.assert. Nếu có thông báo assertion failed, dừng ở input nhỏ nhất gây khác biệt, thay vì thử thay nhiều guard cùng lúc. Những đoạn probe là module riêng trong `src/probe.ts`, không chép vào file nghiệp vụ và không cần giữ trong snapshot cuối.

Sau khi hoàn thành, nói lại bằng lời của bạn: dữ liệu nào thuộc domain, tài nguyên nào có owner và tác vụ muộn nào có thể bị bỏ qua. Nếu chưa giải thích được, quay về mental model rồi chạy lại cùng ví dụ bằng dữ liệu khác.
