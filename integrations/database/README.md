# PostgreSQL thật cho B20, B21, B24 và B25

Đây là Go module riêng, không thuộc default stdlib suite. Nó chạy PostgreSQL qua `database/sql` + pgx, GORM tenant repository, Goose migrations từ `embed.FS`, YAML parser thật và transaction lưu state/idempotency/outbox. Cần Go **1.25.7+**, Docker/Compose cho fixture hoặc PostgreSQL disposable do bạn tự quản lý. Không dùng database project/production: `migrate/down` có DDL thật, `down` xóa tables course_ và dữ liệu của chúng.

CLI commands đặt `-buildvcs=false` vì learning artifact không cần VCS stamping; điều này cũng tránh lỗi Git status khi build snapshot từ thư mục tạm.

Versions được đối chiếu read-only với `modules/core/broadband/go.mod` trong Maestro: pgx/v5 v5.10.0, Goose/v3 v3.27.3, GORM v1.31.2, postgres driver v1.6.2. YAML v3.0.1 có trong cache/repo. Goose version này yêu cầu Go 1.25.7 dù course stdlib dùng go 1.25.0. `go.sum` giữ hashes từ nguồn/cache đã có, không tắt checksum verification để chạy bài.

## Khởi động, migration, query, test và cleanup

Working directory là `integrations/database` (nơi có go.mod này). Mỗi run dùng Compose project name riêng và **dynamic loopback port**, không chọn port của project khác. Compose chờ healthcheck `pg_isready`; không dùng sleep để hy vọng DB sẵn sàng.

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

Nếu bước giữa fail, vẫn chạy cleanup với cùng `course_project`. Không dán password thật vào shell history; `course` chỉ là password của container local học tập. Không sửa source DSN thành connection của Maestro. Compose cần image có sẵn hoặc network để pull; module dependencies cũng có thể cần network lần đầu. Docker thiếu hoặc bị chặn thì chỉ chạy unit/YAML tests và ghi rõ chưa chạy DB.

`query` sau seed in hai records demo id 1/2. Hai lần `write` đều trả Version=1/Payload=enabled và chỉ tạo một outbox intent. `down` bỏ cả seed data; muốn query sau up lại phải seed lại. Tests tạo tenant names riêng rồi cleanup rows, không truncate/drop bảng của database bên ngoài. Fixture này chỉ intended một test run trên một disposable DB; không chia sẻ schema migrations với project khác.

## Cách skip được công bố

```sh
GOWORK=off GOTOOLCHAIN=local go test -v ./...
```

Khi `COURSE_DATABASE_DSN` thiếu, `TestPostgreSQL` gọi `t.Skip` với thông báo **no real DB checks ran**; `TestYAML` vẫn chạy. DSN có nhưng connect/migration/query lỗi thì test fail, không fallback về skip để che infrastructure bug. Default course test và stdlib SQL-builder xanh không chứng minh phần này đã chạy.

## SQL và constraints để đọc cùng code

[Migration đầu](migrations/00001_schema.sql) định nghĩa composite primary key `(tenant_id,id)` trên devices và composite foreign key từ notes. Primary-key B-tree đã phục vụ tenant equality + id range/order, không tạo index trùng không cần thiết. [Migration expand](migrations/00002_expand_display_name.sql) thêm nullable display_label; không drop cột hoặc NOT NULL khi old readers/writers còn chạy.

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

`List`/`Joined` defer `Rows.Close`, scan errors và kiểm tra `Rows.Err`. `Open` ping với context, pool max-open=4/max-idle=2/lifetime=5m chỉ là config lab. `Repository.Get` dùng `WithContext`/`Where tenant+id`/`Take`; chỉ `gorm.ErrRecordNotFound` map sang nil,nil. Timeout/canceled errors không biến thành missing.

`Apply` dùng transaction-scoped PostgreSQL advisory lock theo tenant để serialize cả first write, lookup tenant+key fingerprint trước check version, rồi UPDATE state + INSERT replay result + INSERT outbox trong **một transaction**. Defer Rollback bảo vệ mọi early return. Hash collision chỉ tăng serialization giữa tenants, không bỏ tenant predicates. Commit error được trả cho caller; replay cần cùng key để xử lý kết quả commit không chắc chắn.

Tests thực tế bảo vệ tenant pagination, note join cùng ID ở hai tenants, GORM missing/canceled, rollback, concurrent replay, fingerprint/version conflict, original-result replay sau state mới và rollback state/idempotency khi INSERT outbox bị constraint error. Unit tests không chứng minh planner dùng index trên dữ liệu production: tự chạy EXPLAIN (ANALYZE, BUFFERS) trong DB disposable với volume đại diện để học tiếp.

## Giới hạn và hướng phát triển

B20/B21 default chỉ là SQL builder và migration policy planner. Module này thực thi SQL/ORM/migrations nhưng chưa có broker relay, consumer dedupe, lease, retention, poison-message xử lý hoặc exactly-once delivery. B25 in-memory store mất dữ liệu khi restart; PostgreSQL Apply lưu bền state + event intent, chưa publish event. Relay crash sau publish trước mark sent vẫn tạo duplicate; consumer cần stable event ID và idempotent handling.

B24 default dùng encoding/json cho JSON-form YAML subset. `ParseYAML` ở đây dùng yaml.v3 `KnownFields(true)`, từ chối multi-document, áp env override và validate timeout/URL/environment; `TestYAML` chạy được không cần DSN. Nó không có filesystem watcher hoặc resource reload lifecycle. Không dùng JSON parser default để tuyên bố đã hỗ trợ YAML block syntax.

## Nguồn chính thức

- [database/sql](https://pkg.go.dev/database/sql)
- [Transactions](https://go.dev/doc/database/execute-transactions)
- [pgx stdlib](https://pkg.go.dev/github.com/jackc/pgx/v5/stdlib)
- [GORM error handling](https://gorm.io/docs/error_handling.html)
- [Goose provider](https://pressly.github.io/goose/documentation/provider/)
- [Goose embedded migrations](https://pressly.github.io/goose/blog/2021/embed-sql-migrations/)
- [PostgreSQL multicolumn indexes](https://www.postgresql.org/docs/current/indexes-multicolumn.html)
- [YAML v3](https://pkg.go.dev/gopkg.in/yaml.v3)
