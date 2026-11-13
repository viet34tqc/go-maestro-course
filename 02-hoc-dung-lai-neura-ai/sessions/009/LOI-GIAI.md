# Lời giải buổi 09 — Ghép React view vào external store và chạy khung chat đầu tiên

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md) · [Snapshot cuối](../../UNG-DUNG-HOAN-CHINH.md)

## Từng bước giải

Lắp package/config và index.html, sau đó main.tsx tạo đúng một owner. Nối App với owner snapshot rồi ConversationView với controller snapshot. Chỉ thêm draft và notice vào local state. Khi nhập text dài, không thêm xử lý scroll vội; trước hết xác nhận domain không bị thay đổi do view ẩn/hiện.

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
  const input = useRef<HTMLTextAreaElement>(null);
  const busy = active(state.phase);
  function submit(event: FormEvent) {
    event.preventDefault();
    if (busy || !draft.trim()) return;
    const prompt = draft;
    setDraft('');
    setNotice('');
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
    <div className="messages" ref={box} tabIndex={0} aria-label="Nội dung hội thoại">
      {state.messages.length === 0 && <p>Gửi câu hỏi đầu tiên. Thêm /loi để thử lỗi có chủ ý.</p>}
      {state.messages.map(message => <article key={message.id} className={message.role}>
        <strong>{message.role === 'user' ? 'Bạn' : 'Neura học tập'}</strong>
        <p>{message.text || (busy ? 'Đang chờ nội dung…' : 'Chưa có nội dung.')}</p>
      </article>)}
    </div>
    <p role="status" aria-live="polite">{state.phase === 'generating' ? 'Đang trả lời' : state.phase === 'submitting' ? 'Đang gửi' : state.phase === 'completed' ? 'Đã hoàn tất' : state.phase === 'aborted' ? 'Đã dừng' : state.phase === 'failed' ? 'Lượt trả lời thất bại' : 'Sẵn sàng'}</p>
    {state.error && <p role="alert">{state.error}</p>}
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

## Kiểm tra và lý giải kết quả

Chạy hoặc lần theo từng dòng của worked example trong [bài học](BAI-HOC.md). Đầu tiên ghi giá trị mong đợi trước khi chạy; sau đó so với console.assert. Nếu có thông báo assertion failed, dừng ở input nhỏ nhất gây khác biệt, thay vì thử thay nhiều guard cùng lúc. Những đoạn probe là module riêng trong `src/probe.ts`, không chép vào file nghiệp vụ và không cần giữ trong snapshot cuối.

Sau khi hoàn thành, nói lại bằng lời của bạn: dữ liệu nào thuộc domain, tài nguyên nào có owner và tác vụ muộn nào có thể bị bỏ qua. Nếu chưa giải thích được, quay về mental model rồi chạy lại cùng ví dụ bằng dữ liệu khác.
