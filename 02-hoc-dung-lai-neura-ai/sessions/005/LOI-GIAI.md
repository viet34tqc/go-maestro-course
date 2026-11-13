# Lời giải buổi 05 — Đọc SSE khi byte, dòng và event không đến cùng lúc

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md) · [Snapshot cuối](../../UNG-DUNG-HOAN-CHINH.md)

## Từng bước giải

Đầu tiên kiểm tra payload độc lập. Sau đó viết finishLine để hiểu cấu trúc SSE, rồi consume để chia dòng qua nhiều chunk. Cuối cùng bọc TextDecoder bên ngoài. Tách ba bước này tránh việc một if khổng lồ vừa xử lý byte vừa hiểu domain. Không thay decoder khi gặp chunk mới.

## Code hoàn chỉnh của phần thay đổi

Chép nguyên nội dung mỗi khối vào đúng đường dẫn trên tiêu đề. Nếu file đã có, thay toàn bộ. Tất cả import dùng file từ các buổi trước; bảng lắp ghép ở [chuẩn bị](../../CHUAN-BI.md) ghi rõ thời điểm thay phiên bản. Không có phần source nào cần lấy từ repo Neura.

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

## Kiểm tra và lý giải kết quả

Chạy hoặc lần theo từng dòng của worked example trong [bài học](BAI-HOC.md). Đầu tiên ghi giá trị mong đợi trước khi chạy; sau đó so với console.assert. Nếu có thông báo assertion failed, dừng ở input nhỏ nhất gây khác biệt, thay vì thử thay nhiều guard cùng lúc. Những đoạn probe là module riêng trong `src/probe.ts`, không chép vào file nghiệp vụ và không cần giữ trong snapshot cuối.

Sau khi hoàn thành, nói lại bằng lời của bạn: dữ liệu nào thuộc domain, tài nguyên nào có owner và tác vụ muộn nào có thể bị bỏ qua. Nếu chưa giải thích được, quay về mental model rồi chạy lại cùng ví dụ bằng dữ liệu khác.
