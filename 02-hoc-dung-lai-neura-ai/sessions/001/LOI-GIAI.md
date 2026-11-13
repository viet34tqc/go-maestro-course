# Lời giải buổi 01 — Đặt tên dữ liệu trước khi vẽ khung chat

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md) · [Snapshot cuối](../../UNG-DUNG-HOAN-CHINH.md)

## Từng bước giải

Đầu tiên định nghĩa dữ liệu và các trạng thái. Tiếp theo gom event theo field type để compiler giúp kiểm tra payload. Cuối cùng tạo factory trả về một object và array mới. So sánh tham chiếu array trong ví dụ sẽ phát hiện lỗi vô tình chia sẻ dữ liệu.

## Code hoàn chỉnh của phần thay đổi

Chép nguyên nội dung mỗi khối vào đúng đường dẫn trên tiêu đề. Nếu file đã có, thay toàn bộ. Tất cả import dùng file từ các buổi trước; bảng lắp ghép ở [chuẩn bị](../../CHUAN-BI.md) ghi rõ thời điểm thay phiên bản. Không có phần source nào cần lấy từ repo Neura.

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

## Kiểm tra và lý giải kết quả

Chạy hoặc lần theo từng dòng của worked example trong [bài học](BAI-HOC.md). Đầu tiên ghi giá trị mong đợi trước khi chạy; sau đó so với console.assert. Nếu có thông báo assertion failed, dừng ở input nhỏ nhất gây khác biệt, thay vì thử thay nhiều guard cùng lúc. Những đoạn probe là module riêng trong `src/probe.ts`, không chép vào file nghiệp vụ và không cần giữ trong snapshot cuối.

Sau khi hoàn thành, nói lại bằng lời của bạn: dữ liệu nào thuộc domain, tài nguyên nào có owner và tác vụ muộn nào có thể bị bỏ qua. Nếu chưa giải thích được, quay về mental model rồi chạy lại cùng ví dụ bằng dữ liệu khác.
