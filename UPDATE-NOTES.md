# Cập nhật theo danh sách 50 mục

## 2026-11-07 — viết lại để dễ đọc

Đã sửa 82 bài và 82 đáp án: câu ngắn, giải thích từ khó, ví dụ Go có kết quả ngay trong Lý thuyết. Hướng dẫn hỗ trợ cả cách học chỉ đọc Markdown. Code labs, tests và bài làm giữ nguyên. Xem [bài struct](01-go-idioms/lessons/a01.md) và [kết quả kiểm tra](VERIFICATION.md).

## Lịch sử bổ sung nội dung

Ngày: 2026-11-03. Giữ tiếng Việt cho giải thích và tiếng Anh cho technical terms.

## Phần mới

- A17–A26: mười bài Go foundations còn thiếu, từ syntax/functions tới slices/maps/Unicode/IO/time.
- B14–B25: mười hai bài về context/concurrency/HTTP/modules/SQL/GORM/Goose/embed/debug/reload/write semantics.
- D01–D12: mười hai bài concrete Maestro stack, repository map, protocols, jobs, identity, gateway và deployment.
- [Crosswalk](OUTLINE-CROSSWALK.md) đối chiếu từng mục 01–50 với bài đã có và bài mới; lưu nguyên văn [input](OUTLINE-SOURCE.txt).
- [Learning path](LEARNING-PATH.md) đưa nền tảng lên trước; giữ nguyên IDs cũ để không làm mất bookmarks.
- [Capstone runnable](capstone/README.md) có code, tests, local fixtures, exercises và full answer guide.
- [Integrations](integrations/README.md) tách actual library/infrastructure code khỏi offline mechanism labs.

## Cách dùng

48 lesson/answer/lab/starter pairs cũ được giữ nguyên. Các bài mới thêm predict-output và debug exercises, ngoài coding/reasoning. `labs/` vẫn chứa working references; `exercises/` vẫn là nơi tự implement; đáp án ở `answers/`.

Root navigation và checker đã nhận bốn tracks. Checker đối chiếu đủ 50 outline items, kiểm tra tổng bài từ manifest và copy embedded assets khi reference-transplant. Regression tests chứng minh student acceptance tests được giữ lại và assets không bị thất lạc.

## Phạm vi

82 lessons không có nghĩa mọi công nghệ đã được deploy lên cluster. Một bài có thể gồm offline mechanism lab, actual config/code snippets và integration extension. [Verification](VERIFICATION.md) ghi riêng checks đã thực sự chạy, skipped checks và giới hạn infrastructure. Các integrations không dùng private module imports hoặc production credentials.

Mọi học liệu nằm trong Desktop folder. Production repositories chỉ là read-only references, không tạo plans hoặc code học tập trong repo.
