# Course expansion implementation plan

Tài liệu lưu lại quá trình biên soạn; bạn không cần đọc để học. Bắt đầu ở [lộ trình](LEARNING-PATH.md).

**Goal:** Đối chiếu 50 mục người học gửi với 48 bài hiện tại, bổ sung bài có lý thuyết, code mẫu, bài tập và đáp án; giữ nguyên bài làm hiện có.

**Destination:** `/home/viet/Desktop/go-maestro-course`. Authoring/verification ở `/tmp/go-maestro-course-expansion`; repositories chỉ đọc. Không commit/push.

**Design:** Giữ IDs A01–A16, B01–B13, C01–C19; thêm A17–A26, B14–B25 và D01–D12. Bốn offline modules dùng standard library. Các integrations dùng libraries và services thật nằm trong modules riêng; test report phân biệt chạy thật, skip và chưa chạy. Capstone là một HTTP service runnable với hai upstream adapters, tenant scope, cache/coalescing, cancellation và tests.

## Tasks và acceptance

- [x] Foundations: A17–A26, một lesson/answer/lab/starter/test pair mỗi ID. `go test -race ./labs/...` pass; starters fail ở runtime; reference thỏa tagged suites.
- [x] Engineering: B14–B25 cùng contract; B22 embedded assets phải được mang theo khi kiểm tra reference-transplant. Database integration có SQL thật, pgx/GORM/Goose và commands Docker/DSN.
- [x] Maestro stack: D01–D12, artifacts Protobuf/Envoy/deployment, mô hình offline và integration thật được phân biệt. Source links phải tồn tại.
- [x] Capstone: `capstone/go.mod`, `service.go`, `http.go`, `cmd/server/main.go`, behavior tests, `README.md`, `EXERCISES.md`, `ANSWERS.md`. Tests chứng minh tenant separation, shared work, cancel riêng caller, bounded upstream read/retry, cache, identity boundary và shutdown.
- [x] Coverage: `OUTLINE-CROSSWALK.md` đủ 50 rows, mỗi row có hiện trạng và links bài; giữ nguyên input ở `OUTLINE-SOURCE.txt`. Cập nhật manifest/index/prerequisites/glossary/Makefile/scripts, không hardcode số bài trong validator.
- [x] Verification: docs/format/vet/tests/reference-transplants, pristine starters, all examples, race, integrations khả thi; lưu evidence và limitations thật.
- [x] Delivery: chỉ copy files mới hoặc có thay đổi; kiểm tra hash baseline của từng Desktop file trước khi ghi, không ghi đè thay đổi của người học. Kiểm tra links tại destination và hash files đã giao.

## Chi tiết file/check contract

Lesson: đủ chín headings hiện có; coding + reasoning và bổ sung output/debug exercises ở bài mới. Answers: đáp án cho toàn bộ exercises, code tham chiếu runnable. `exercises/*` giữ tag `exercise`; default green không có nghĩa học viên làm xong.

`scripts/check_course.py`: đọc expected totals trong manifest, validate ID/count/required files và crosswalk. `scripts/check_solutions.py`: copy source và non-Go assets khi transplant, giữ nguyên original student files. `Makefile`: thêm fourth offline module, capstone và targets integration riêng. Không đưa optional infrastructure checks vào default offline check.

Existing 48 lessons và starters không bị thay thế bởi bài mới. Nếu cần sửa lỗi nội dung thật, phải ghi rõ trong update report.
