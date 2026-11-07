# Thiết kế bộ học liệu Go và Maestro

Tài liệu lưu lại quá trình biên soạn; bạn không cần đọc để học. Bắt đầu ở [lộ trình](LEARNING-PATH.md).

Tài liệu này ghi thiết kế **48 bài ban đầu**. Bản mở rộng theo 50 mục của người học được mô tả ở [EXPANSION-PLAN.md](EXPANSION-PLAN.md), [crosswalk](OUTLINE-CROSSWALK.md) và [update notes](UPDATE-NOTES.md); tổng hiện tại 82 bài, bốn lesson modules cùng capstone và optional integrations.

Ngày: 2026-11-03. Destination: `/home/viet/Desktop/go-maestro-course`; staging kiểm chứng ở `/tmp/go-maestro-course-staging`. Phạm vi được người học chọn: toàn bộ Go idioms, Go project engineering và Maestro architecture đã trao đổi.

## Mục tiêu

Giúp người học giải thích, tự implement, kiểm tra và chọn tradeoff cho từng kỹ thuật; có lý thuyết, code, bài tập và đáp án đầy đủ.

## Cấu trúc được chọn

1. `01-go-idioms`: 16 bài, gồm 4 bài nền tảng và 12 idioms.
2. `02-go-project`: 13 bài project engineering.
3. `03-architecture`: 19 bài, gồm 12 architecture topics và 7 shared-data topics.

Markdown thuận tiện đọc từ IDE và review cùng source. Mỗi phần có Go module độc lập, dùng standard library, không tham gia workspace production. Labs về Envoy/xDS, Redis coordination và PostgreSQL có thể dùng mô hình in-memory; nội dung phải phân biệt mô phỏng với integration thực tế. Những bước cần infrastructure thật phải ghi prerequisites và không được báo đã chạy khi chưa chạy.

## Hợp đồng nội dung

Mỗi lesson có mục tiêu, prerequisites, lý thuyết, code mẫu, tradeoffs/nếu bỏ đi, bài tập, commands kiểm tra, liên hệ source Maestro và nguồn chính thức. Mỗi bài có ít nhất hai bài tập: một coding exercise với acceptance tests và một reasoning exercise. Answer file giải thích cả hai; reference implementation nằm riêng với starter. Mã chưa implement chỉ được xuất hiện ở starter và phải được mô tả rõ là bài tập.

## Hợp đồng kỹ thuật

- Tiếng Việt để giải thích; technical terms giữ tiếng Anh.
- Go module floor `go 1.25.0`; kiểm chứng bằng local Go toolchain hiện có.
- Không external Go dependencies cho offline labs.
- Mỗi phần sở hữu `README.md`, `go.mod`, `lessons/`, `answers/`, `labs/`, `exercises/`.
- IDs liên tục: A01–A16, B01–B13, C01–C19.
- `labs/<id>` chứa code mẫu/reference solution và tests chạy mặc định.
- `exercises/<id>` chứa starter và acceptance tests có build tag `exercise`.
- Starter phải compile; khi chạy `go test -tags exercise ./exercises/<id>` phải fail có ý nghĩa cho đến khi người học hoàn thành.
- Root check chạy vet, tests, race tests; kiểm tra lesson coverage, local links và code fences.
- Không tạo hoặc sửa bất kỳ file nào trong repo. Bộ học liệu chỉ nằm ở Desktop; source Maestro chỉ được đọc để tham khảo. Không commit/push.

## Lý do chọn

Một bài chat dài khó ôn lại; một application tutorial duy nhất dễ khiến người học nhầm cơ chế với use case. Các bài độc lập có lộ trình và capstone giúp vừa tra cứu vừa thực hành. Chi phí là nhiều files; index, coverage map và automated checks quản lý tính nhất quán.

## Tiêu chí hoàn tất

48 lessons và 48 answer files; examples/reference tests chạy được; starters và cách chạy acceptance tests được phân biệt rõ; có glossary, roadmap, coverage map, hướng dẫn labs và capstone; ghi chính xác checks đã chạy và giới hạn integration.
