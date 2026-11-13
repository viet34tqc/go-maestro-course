# Lời giải buổi 07 — Session owner và vòng đời độc lập với panel

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md) · [Snapshot cuối](../../UNG-DUNG-HOAN-CHINH.md)

## Từng bước giải

Tạo Map và snapshot trước, sau đó thêm publish làm cửa ra duy nhất cho subscription. Trong delete, dispose controller trước khi bỏ khỏi Map. Trong dispose toàn owner, dọn mọi controller, xuất snapshot rỗng và xóa listener. Buổi 8 sẽ thêm kho history vào cùng ranh giới sở hữu.

## Code hoàn chỉnh của phần thay đổi

Chép nguyên nội dung mỗi khối vào đúng đường dẫn trên tiêu đề. Nếu file đã có, thay toàn bộ. Tất cả import dùng file từ các buổi trước; bảng lắp ghép ở [chuẩn bị](../../CHUAN-BI.md) ghi rõ thời điểm thay phiên bản. Không có phần source nào cần lấy từ repo Neura.

### `src/owner.ts`

```ts
import { createConversation } from './domain';
import type { Agent } from './transport';
import { Controller } from './controller';
export type SessionList = { ids: string[]; activeId: string | null };
export class SessionOwner {
  private controllers = new Map<string, Controller>();
  private listeners = new Set<() => void>();
  private snapshot: SessionList = { ids: [], activeId: null };
  private disposed = false;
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
