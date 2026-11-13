# Lời giải buổi 11 — Nhiều hội thoại, recovery và chính sách retry rõ ràng

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md) · [Snapshot cuối](../../UNG-DUNG-HOAN-CHINH.md)

## Từng bước giải

Giữ ConversationView nhận đúng controller theo activeId; thêm nav phía App chỉ đổi owner snapshot. Thêm nút retry dựa trên phase. Không đặt catch retry rồi nuốt mọi lỗi ở view: controller đã chuyển failure thành state và UI chỉ hiển thị state ấy. Kiểm tra điều hướng bằng ID, không bằng index.

## Code hoàn chỉnh của phần thay đổi

Chép nguyên nội dung mỗi khối vào đúng đường dẫn trên tiêu đề. Nếu file đã có, thay toàn bộ. Tất cả import dùng file từ các buổi trước; bảng lắp ghép ở [chuẩn bị](../../CHUAN-BI.md) ghi rõ thời điểm thay phiên bản. Không có phần source nào cần lấy từ repo Neura.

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

## Kiểm tra và lý giải kết quả

Chạy hoặc lần theo từng dòng của worked example trong [bài học](BAI-HOC.md). Đầu tiên ghi giá trị mong đợi trước khi chạy; sau đó so với console.assert. Nếu có thông báo assertion failed, dừng ở input nhỏ nhất gây khác biệt, thay vì thử thay nhiều guard cùng lúc. Những đoạn probe là module riêng trong `src/probe.ts`, không chép vào file nghiệp vụ và không cần giữ trong snapshot cuối.

Sau khi hoàn thành, nói lại bằng lời của bạn: dữ liệu nào thuộc domain, tài nguyên nào có owner và tác vụ muộn nào có thể bị bỏ qua. Nếu chưa giải thích được, quay về mental model rồi chạy lại cùng ví dụ bằng dữ liệu khác.
