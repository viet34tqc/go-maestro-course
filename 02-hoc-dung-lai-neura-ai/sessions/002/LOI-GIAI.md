# Lời giải buổi 02 — Viết pure reducer và state machine của một lượt trả lời

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md) · [Snapshot cuối](../../UNG-DUNG-HOAN-CHINH.md)

## Từng bước giải

Xử lý action nội bộ trước, rồi kiểm tra runId và active cho event từ ngoài. Sau khi vượt ranh giới đó mới kiểm tra sequence. Cách đặt thứ tự này tránh biến một event stale thành lỗi của run hiện tại. Giữ việc tạo ID ở ngoài reducer; action begin truyền ID đã tạo sẵn.

## Code hoàn chỉnh của phần thay đổi

Chép nguyên nội dung mỗi khối vào đúng đường dẫn trên tiêu đề. Nếu file đã có, thay toàn bộ. Tất cả import dùng file từ các buổi trước; bảng lắp ghép ở [chuẩn bị](../../CHUAN-BI.md) ghi rõ thời điểm thay phiên bản. Không có phần source nào cần lấy từ repo Neura.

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

## Kiểm tra và lý giải kết quả

Chạy hoặc lần theo từng dòng của worked example trong [bài học](BAI-HOC.md). Đầu tiên ghi giá trị mong đợi trước khi chạy; sau đó so với console.assert. Nếu có thông báo assertion failed, dừng ở input nhỏ nhất gây khác biệt, thay vì thử thay nhiều guard cùng lúc. Những đoạn probe là module riêng trong `src/probe.ts`, không chép vào file nghiệp vụ và không cần giữ trong snapshot cuối.

Sau khi hoàn thành, nói lại bằng lời của bạn: dữ liệu nào thuộc domain, tài nguyên nào có owner và tác vụ muộn nào có thể bị bỏ qua. Nếu chưa giải thích được, quay về mental model rồi chạy lại cùng ví dụ bằng dữ liệu khác.
