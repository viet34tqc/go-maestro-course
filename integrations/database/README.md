# PostgreSQL thật cho B20, B21, B24 và B25

Module này dùng database/sql + pgx, GORM và Goose. Nó kiểm tra queries theo tenant, transactions, migrations và việc lưu outbox. Có thêm YAML parser thật cho B24.

Cần Go 1.25.7+ theo Goose đã pin, và PostgreSQL riêng. Cách chạy dưới đây dùng Docker Compose với port local tự chọn. Chỉ dùng database học tập: lệnh Down xóa tables course_ và dữ liệu của chúng.

## Chạy từ đầu tới cuối

Mở terminal trong integrations/database. Mỗi lần dùng Compose project name riêng để không đụng database khác. Password course là dữ liệu mẫu của container này.

```sh
course_project="go-maestro-course-${USER:-local}-$$"
docker compose -p "$course_project" up -d --wait --wait-timeout 60
course_endpoint=$(docker compose -p "$course_project" port postgres 5432)
export COURSE_DATABASE_DSN="postgres://postgres:course@${course_endpoint}/course?sslmode=disable"
export GOWORK=off GOTOOLCHAIN=local

go mod download
go run -buildvcs=false ./cmd/course-db migrate
go run -buildvcs=false ./cmd/course-db seed
go run -buildvcs=false ./cmd/course-db query
go run -buildvcs=false ./cmd/course-db write
go run -buildvcs=false ./cmd/course-db write
go test -count=1 -race -v ./...
go vet ./...

# Kiểm tra embedded Down rồi Up chỉ trong database disposable này.
go run -buildvcs=false ./cmd/course-db down
go run -buildvcs=false ./cmd/course-db migrate

# Cleanup toàn bộ fixture; tmpfs không giữ data qua container removal.
docker compose -p "$course_project" down -v
unset COURSE_DATABASE_DSN
```

Nếu một bước lỗi, vẫn chạy cleanup với đúng course_project của lần đó. Image và Go dependencies có thể cần network để tải lần đầu. Query sau seed trả hai records; hai lần write trả cùng version 1 và chỉ tạo một event. Down xóa seed data nên sau Up cần seed lại nếu muốn query dữ liệu mẫu.

## Chưa có database thì sao?

```sh
GOWORK=off GOTOOLCHAIN=local go test -v ./...
```

Thiếu COURSE_DATABASE_DSN thì TestPostgreSQL skip và báo chưa chạy DB thật. TestYAML vẫn chạy. DSN có nhưng kết nối/query lỗi thì test fail, không đổi thành skip.

## SQL đang học

```sql
-- Tenant keyset page: bind values, không interpolate.
SELECT tenant_id, id, name
FROM course_devices
WHERE tenant_id = $1 AND id > $2
ORDER BY id LIMIT $3;

-- Missing note vẫn giữ device, NULL scan bằng sql.NullString.
SELECT d.id, d.name, n.note
FROM course_devices d
LEFT JOIN course_device_notes n
  ON n.tenant_id = d.tenant_id AND n.device_id = d.id
WHERE d.tenant_id = $1 ORDER BY d.id;

-- Optimistic write: zero rows nghĩa stale version/conflict theo contract.
UPDATE course_state SET version=version+1, payload=$3
WHERE tenant_id=$1 AND version=$2
RETURNING version,payload;
```

[Migration đầu](migrations/00001_schema.sql) dùng tenant_id và id làm composite key. Notes cũng join theo cả tenant và device ID. Nếu bỏ tenant khỏi WHERE/JOIN, hai tenants có cùng ID có thể lẫn dữ liệu.

[Migration sau](migrations/00002_expand_display_name.sql) thêm field nullable để code cũ tiếp tục chạy. B20/B21 labs chỉ dùng SQL builder và migration planner; module này mới thực thi SQL/Goose/GORM trên PostgreSQL.

List/Joined đóng Rows và kiểm tra Rows.Err. Repository.Get chỉ đổi gorm.ErrRecordNotFound thành không có dữ liệu; canceled/timeout vẫn là lỗi. Pool giới hạn connections nhưng cần chọn số theo tải thật.

Apply giữ transaction cho state, replay result và outbox. Cùng tenant/key/payload trả lại kết quả cũ; payload khác trả conflict. Nếu insert outbox lỗi, state cũng rollback. Commit lỗi có thể chưa rõ kết quả; không retry write mù bằng key mới.

## Giới hạn

Chưa có worker gửi outbox ra broker. Lưu event bền vững không tự làm delivery thành exactly-once. Code B25 in-memory mất state khi restart; module PostgreSQL này mới lưu bằng database.

ParseYAML dùng yaml.v3, báo unknown fields, từ chối nhiều documents và validate trước dùng. JSON parser ở lab B24 chỉ đọc JSON-form YAML, không đọc đầy đủ YAML block syntax.

## Đọc thêm

- [database/sql](https://pkg.go.dev/database/sql)
- [Transactions](https://go.dev/doc/database/execute-transactions)
- [GORM error handling](https://gorm.io/docs/error_handling.html)
- [Goose provider](https://pressly.github.io/goose/documentation/provider/)
- [YAML v3](https://pkg.go.dev/gopkg.in/yaml.v3)
