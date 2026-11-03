# Lộ trình học sau mở rộng

ID cũ được giữ để bookmarks và bài làm vẫn có ý nghĩa. Thứ tự học dựa trên prerequisites, không phải sắp xếp filename.

## 1. Nếu mới học Go

1. A17 syntax → A18 types → A19 functions → A20 zero/nil.
2. A21 arrays/slices → A22 maps → A23 strings/Unicode.
3. A01 structs → A02 pointers/ownership → A03 interfaces → A04 constructors/DI.
4. A05–A16 idioms; A24 IO → A25 panic boundaries → A26 time.

Không cần thuộc tất cả pattern trước khi viết function nhỏ. Với mỗi bài: dự đoán output, chạy sample, làm starter, giải thích bug và so sánh tradeoffs.

## 2. Nếu bắt đầu xây service

1. B01 packages → B02 composition → B03 configuration → B04 error contracts.
2. B14 context → B15 channels → B16 synchronization trước B06 worker pool.
3. B17 HTTP server → B18 upstream client, dùng lại A24 IO.
4. B05 lifecycle → B07 deterministic tests → B08/B09 quality/builds → B19 modules/workspaces.
5. B22 embedded assets/locales → B10 transaction model → B20 SQL thật → B21 GORM/Goose; integration database khi có PostgreSQL.
6. B24 reload → B25 write semantics; B11/B12/B23 diagnostics.
7. B13 documentation giúp người khác chạy cùng project.

## 3. Nếu muốn đọc Maestro

1. D01 repo map; C03 boundaries; C04 tenant routing.
2. D02 Protobuf → D03 gRPC → D04 transcoding; C01/C02 và D10 control plane.
3. C05/C06 → D07/D08/D09 identity và security.
4. C07–C12 architecture behavior; D05 async jobs; D06 WebSocket.
5. C13–C19 shared data và compatibility; D11 instrumentation; D12 build/deploy.

## 4. Chứng minh mình tự thiết kế được

Làm [capstone](capstone/README.md). Trước khi xem implementation, tự viết contracts và failure matrix từ [đề bài](CAPSTONE.md). Sau đó đọc reference, chạy tests, giải thích ownership/lifecycle, làm [extensions](capstone/EXERCISES.md).

Một bài được coi là đã hiểu khi bạn tự làm coding test pass, giải thích được cơ chế gây behavior, đưa ra counterexample và biết điều kiện nào khiến mình đổi thiết kế. Chạy được reference chưa đủ để đánh dấu hoàn thành kỹ năng.
