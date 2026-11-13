# Buổi 12 — Lắp snapshot cuối và kiểm chứng các cuộc đua quan trọng

[Mục lục](../../README.md) · [Bài tập](BAI-TAP.md) · [Lời giải](LOI-GIAI.md)

Thời lượng gợi ý: 75–110 phút. Hãy hoàn thành buổi trước; chỉ mở lời giải sau khi tự thử và ghi lại điều chưa hiểu.

## 1. Learning objectives

Bạn ráp được ứng dụng từ các file đã học mà không cần source Neura, chạy bộ assertions không phụ thuộc test framework và phân biệt kiểm tra core với kiểm tra browser. Bạn tự giải thích đường đi của một ký tự từ mock bytes tới bong bóng chat.

## 2. Fundamental concepts

Kiểm tra streaming cần chủ động điều khiển thứ tự, không chỉ tăng thời gian sleep rồi hy vọng race xuất hiện. Deferred Promise là một Promise có hàm resolve được giữ lại bên ngoài. ManualAgent dùng nó để giữ A, cho B bắt đầu rồi mới nhả A. Agent cố ý không nghe AbortSignal để chứng minh epoch guard độc lập với abort.

Assertions trong bài kiểm tra hành vi: state cũ có đổi không, text có giữ Unicode không, waiter có được đánh thức không, history cũ có ghi đè không, xóa session có bị hồi sinh không. Chúng không đòi một private field có giá trị cụ thể, nên bạn có thể cải tiến cài đặt mà vẫn giữ contract. Mock integration chạy xuyên reducer, controller, adapter, parser và queue.

Type-check kiểm tra tương thích type; build kiểm tra bundle có thể tạo; assertions kiểm tra một số hành vi theo kịch bản. Không loại nào thay được thử browser cho focus và scroll. Một build thành công không chứng minh screen reader đọc thuận tiện. Vì vậy khóa học ghi rõ bằng chứng đã chạy và checklist cần thử tay.

Snapshot cuối là nguồn lắp ghép thống nhất. Các file trước buổi 6, 8, 10 và 11 có phiên bản trung gian để học; không trộn chúng với final một cách ngẫu nhiên. Nếu muốn bắt đầu từ bản cuối để khám phá, chép toàn bộ snapshot, rồi đọc lại từng buổi để hiểu vì sao lớp tương ứng tồn tại.

## 3. Mental model

Test là một phòng tập có thể sắp xếp lại các lá thư đến, chứ không phải camera ngồi chờ mạng ngẫu nhiên tạo lỗi. Bạn điều khiển input và thời điểm để invariant bị thử đúng ở ranh giới khó nhất.

## 4. Worked examples

```ts
export {};
function deferred<T>() {
  let resolve!: (value: T) => void;
  const promise = new Promise<T>(done => { resolve = done; });
  return { promise, resolve };
}
const gate = deferred<string>();
let observed = '';
const pending = gate.promise.then(value => { observed = value; });
console.assert(observed === '');
gate.resolve('Đã cho phép tiếp tục');
await pending;
console.assert(observed === 'Đã cho phép tiếp tục');
```

Không có timer trong cơ chế gate. Test quyết định chính xác lúc công việc tiếp tục. Lời giải dùng cùng ý tưởng cho event run và history response.

## 5. Why & Trade-offs

Bộ assertions nhỏ dễ đọc và không cần Vitest nhưng chưa có báo cáo từng test, coverage hay browser automation. Khi dự án lớn hơn, chuyển các case sang runner phù hợp sẽ cải thiện chẩn đoán. Khóa học cố ý không kiểm tra API thật, quyền truy cập, tool side effect, Markdown sanitization, reconnect hay production performance.

[Buổi trước](../011/BAI-HOC.md) · [Snapshot cuối](../../UNG-DUNG-HOAN-CHINH.md)
