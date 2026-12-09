# Buổi 031 — Goose, GORM và transaction: optimistic lock, idempotency, outbox

> **Mốc auth 09/12/2026:** develop đã merge `0e676212` (MR !630). Envoy vẫn giữ; user service ext_authz thay Authorino/k3s. Đọc [thay đổi, lý do và trade-offs](../../THAY-DOI-AUTH-AUTHORINO-K3S.md). Code lab dưới đây giữ nguyên để học cơ chế; không phải bản sao cấu hình production mới.

> **Đặt bài này vào hệ thống:** [business/actors](../../hieu-he-thong/01-business.md) · [system context](../../hieu-he-thong/02-system-context.md) · [identity và ownership](../../hieu-he-thong/04-domain-data.md) · [hai loại session](../../hieu-he-thong/05-write-flow.md). Các bài này nối actor, kết quả nghiệp vụ và flow thực tế trước khi đi sâu kỹ thuật.

[Epic: E05 — Dữ liệu và tích hợp](../../epics/05-du-lieu-va-tich-hop.md) · [Đề bài dự án](../../DE-BAI-DU-AN.md) · [Session trước](../030/BAI-HOC.md) · [Session tiếp](../032/BAI-HOC.md)

## 0. Từ requirement đến bước triển khai này

**Yêu cầu đang giải quyết:** Cập nhật đồng thời, retry và thay schema không được tạo trạng thái dở dang.

**Người hướng dẫn phân tích:** Version check, idempotency record và outbox phải được xét cùng transaction; ORM không thay invariant.

**Quyết định và trade-off:** Ghi từng bước ít code nhưng crash window; transaction/outbox thêm schema/worker nhưng giữ nhóm thay đổi nhất quán trong DB.

**Plan của bước này:** Migration versioned → repository → update có expected version → kiểm fingerprint → ghi outbox cùng transaction → test rollback.

**Nghiệm thu và điều cần quan sát:** Stale version/key khác payload bị conflict; lỗi bước cuối rollback; external delivery vẫn có thể lặp.

Bạn có thể đọc hướng dẫn và code ngay tại [mục 7](#solutions), cùng tests ở phần ví dụ. Mục 6 là phạm vi triển khai để theo dõi, không yêu cầu tự giải trước. Các quyết định mẫu ở đây phục vụ bản học; contract và chính sách production cần đối chiếu riêng.


## 1. Learning objectives

Bạn chạy được migration có version bằng Goose, dùng GORM với PostgreSQL driver thật và phân biệt record-not-found với database error. Bạn thiết kế được transaction ghi trạng thái, kết quả idempotency và outbox cùng nhau, đồng thời kiểm tra stale version, key dùng lại với payload khác và rollback khi bước cuối thất bại.

## 2. Fundamental concepts

Migration là lịch sử thay đổi schema được kiểm soát. File Goose có phần Up và Down; provider ghi version đã áp dụng và không chạy lại cùng migration mỗi lần startup. Expand migration thêm cột trước khi code mới phụ thuộc nó giúp triển khai cuốn chiếu thuận lợi hơn việc đổi tên/xóa cột ngay lập tức.

GORM là một cách xây dựng query và ánh xạ model, không phải lý do để bỏ tenant predicate. `Where(tenant_id AND id).Take` trong Repository giữ ranh giới này. Khi GORM trả ErrRecordNotFound, Get trả nil; khi context bị hủy hoặc database lỗi, nó trả error. Không biến mọi lỗi thành 404.

Optimistic locking kiểm tra version do client đã thấy. Update chỉ thành công nếu version hiện tại bằng Expected. Idempotency lưu fingerprint của cả expected version và payload theo khóa `(tenant_id,operation_key)`. Request lặp cùng nội dung nhận lại kết quả cũ; cùng key nhưng khác nội dung là conflict. Outbox ghi ý định phát event cùng transaction với state, để không có state mới mà mất dấu sự kiện.

## 3. Mental model

Hãy hình dung transaction là một phong bì có ba tờ: trạng thái mới, biên nhận chống xử lý lặp và phiếu gửi sự kiện. Commit chỉ đóng cả phong bì; rollback bỏ cả ba. Nếu ghi outbox lỗi sau khi UPDATE đã chạy, UPDATE cũng phải biến mất.

Advisory transaction lock theo tenant trong bài sắp thứ tự các request, kể cả khi state row chưa được tạo. Hash collision chỉ làm tenant khác chờ thêm; mọi SQL vẫn có tenant predicate nên không trộn dữ liệu. Cách khóa này dễ chứng minh nhưng serialize toàn bộ write của một tenant; sản phẩm lưu lượng lớn thường chọn granularity theo aggregate hoặc constraint/row lock tinh hơn.

## 4. Worked examples

Hàm Apply mở transaction, khóa tenant, tìm biên nhận idempotency trước rồi mới cập nhật state có version. Nếu request đã được xử lý thì trả đúng result_version/result_payload cũ, kể cả khi state hiện tại đã sang version mới. Sau UPDATE, nó ghi biên nhận và outbox rồi Commit.

Test thực chạy PostgreSQL khi có DSN lab, gọi migration hai lần, kiểm tra GORM tenant isolation, NULL trong LEFT JOIN, cancellation và rollback. Tám goroutine cùng gửi một operation key phải chỉ tạo một outbox row. Test cố tạo sẵn version outbox kế tiếp, khiến INSERT cuối thất bại, sau đó kiểm tra state và idempotency đều không đổi.

Hai migration và compose được đưa đầy đủ trong lời giải. PostgreSQL cần được người học khởi động chủ động; bài kiểm tra không tự tạo container hoặc tự chọn một DSN có sẵn trong máy. Đừng trỏ bài vào database có dữ liệu thật vì migration và test tạo bảng/ghi dữ liệu.

### Một đoạn code để nhìn rõ cơ chế

Đoạn dưới được trích từ lời giải của session này. Các type, imports và tests đầy đủ nằm trong [BAI-HOC.md](BAI-HOC.md#solutions); đây không phải một chương trình độc lập.

```go
func (r *Repository) Get(ctx context.Context, tenant string, id int64) (*Device, error) {
	if strings.TrimSpace(tenant) == "" || id < 1 {
		return nil, errors.New("invalid lookup")
	}
	var d Device
	err := r.db.WithContext(ctx).Where("tenant_id = ? AND id = ?", tenant, id).Take(&d).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get device: %w", err)
	}
	return &d, nil
}
```

Repository nhận tenant như một phần của lookup. GORM không tự suy ra tenant giúp bạn; nếu bỏ điều kiện này, query theo ID có thể đọc nhầm dữ liệu của tenant khác.

## 5. Why & Trade-offs

Outbox giải quyết atomicity giữa state và ý định gửi event, chưa giải quyết delivery đúng một lần. Worker phải đọc pending, publish, rồi đánh dấu sent; crash sau publish trước mark có thể gửi trùng, nên consumer cần dedup theo event_id. Lab chưa chạy broker hay worker, vì vậy không tuyên bố đã kiểm chứng delivery end-to-end.

Idempotency record cần retention policy phù hợp retry window. Xóa quá sớm có thể khiến request cũ tác động lại; giữ mãi làm bảng tăng không giới hạn. Fingerprint ở đây dùng SHA-256 và encoding rõ version/payload; khi mở rộng request thành JSON, cần chuẩn hóa semantic payload trước khi băm nếu muốn hai cách viết JSON tương đương có cùng fingerprint.

<a id="exercises"></a>

## 6. Phạm vi triển khai và tiêu chí nghiệm thu

Theo dõi phần thiết kế cùng hướng dẫn triển khai ở mục 7; tự làm lại là tùy chọn. Khi copy code, dùng đúng tên file; mỗi buổi có module riêng để không ghi đè bài trước.

1. Chạy Goose Up hai lần trên database lab; lần sau không được tạo lại schema.
2. Implement Repository.Get bằng GORM với tenant predicate; phân biệt nil record và error.
3. Implement Apply theo thứ tự lock tenant, replay check, optimistic UPDATE, insert idempotency, insert outbox, commit.
4. Dùng nhiều goroutine gửi cùng key và kiểm tra một outbox row. Cùng key khác payload phải conflict.
5. Tạo constraint failure ở INSERT outbox cuối, kiểm tra UPDATE và idempotency đã rollback.
6. Viết mô tả worker gửi outbox theo at-least-once và nơi consumer cần dedup; không gắn nhãn exactly-once cho lời giải.

### Điều kiện hoàn thành

Bạn giải thích được vì sao từng test âm tính phải bị từ chối, chạy được `go test -race -v ./...` và ghi lại test nào Skip. Không sửa production source, không đọc file .env và không dùng credential của môi trường thật cho lab.

### Gợi ý tự đánh giá

Nếu một nhánh trả lỗi, hãy chỉ ra credential hoặc invariant nào chưa được chứng minh. Nếu bài cần dịch vụ ngoài, phân biệt rõ code đã compile, test fixture đã chạy và integration nào còn cần môi trường do bạn cấu hình.

<a id="solutions"></a>

## 7. Hướng dẫn triển khai và code đầy đủ

Mở phần dưới để theo dõi cách triển khai, code và tests ngay trong buổi học. Tự làm lại là tùy chọn; bạn không cần giải bài trước khi xem hướng dẫn.

<details>
<summary>Mở hướng dẫn triển khai và code đầy đủ</summary>

<!-- BEGIN SOLUTIONS -->

Lời giải dùng thư viện thật với phiên bản pin từ source và module cache hiện có; đây không phải tuyên bố phiên bản mới nhất. Tạo các file dưới đây trong một thư mục riêng. Các file _test.go cùng package là fixture/test, không được mang vào binary production.

#### `go.mod`

```gomod
module example.com/learn/identity031

go 1.25.7

require (
	github.com/jackc/pgx/v5 v5.10.0
	github.com/pressly/goose/v3 v3.27.3
	gopkg.in/yaml.v3 v3.0.1
	gorm.io/driver/postgres v1.6.2
	gorm.io/gorm v1.31.2
)

require (
	github.com/davecgh/go-spew v1.1.2-0.20180830191138-d8f796af33cc
	github.com/pmezard/go-difflib v1.0.1-0.20181226105442-5d4384ee4fb2
	go.opentelemetry.io/otel/sdk/metric v1.45.0
	google.golang.org/genproto/googleapis/api v0.0.0-20260825221802-da73d73af1c5
	google.golang.org/genproto/googleapis/rpc v0.0.0-20260825221802-da73d73af1c5
)

require (
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jackc/puddle/v2 v2.2.2 // indirect
	github.com/jinzhu/inflection v1.0.0 // indirect
	github.com/jinzhu/now v1.1.5 // indirect
	github.com/mfridman/interpolate v0.0.2 // indirect
	github.com/sethvargo/go-retry v0.4.0 // indirect
	go.uber.org/multierr v1.11.0 // indirect
	golang.org/x/sync v0.22.0 // indirect
	golang.org/x/text v0.40.0 // indirect
)
```

#### `compose.yaml`

```yaml
services:
  postgres:
    image: postgres:17-alpine
    environment:
      POSTGRES_DB: course
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: course
    ports:
      - "127.0.0.1::5432"
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U postgres -d course"]
      interval: 1s
      timeout: 2s
      retries: 30
    tmpfs:
      - /var/lib/postgresql/data
```

#### `migrations/00001_schema.sql`

```sql
-- +goose Up
CREATE TABLE course_tenants (tenant_id text PRIMARY KEY, display_name text NOT NULL);
CREATE TABLE course_devices (
 tenant_id text NOT NULL REFERENCES course_tenants(tenant_id), id bigint NOT NULL,
 name text NOT NULL, PRIMARY KEY (tenant_id, id)
);
-- The primary-key B-tree supports tenant equality + id range/order.
CREATE TABLE course_device_notes (
 tenant_id text NOT NULL, device_id bigint NOT NULL, note text NOT NULL,
 PRIMARY KEY (tenant_id, device_id),
 FOREIGN KEY (tenant_id, device_id) REFERENCES course_devices(tenant_id, id)
);
CREATE TABLE course_state (
 tenant_id text PRIMARY KEY REFERENCES course_tenants(tenant_id),
 version bigint NOT NULL DEFAULT 0 CHECK (version >= 0), payload text NOT NULL DEFAULT ''
);
CREATE TABLE course_idempotency (
 tenant_id text NOT NULL REFERENCES course_tenants(tenant_id), operation_key text NOT NULL,
 fingerprint bytea NOT NULL, result_version bigint NOT NULL, result_payload text NOT NULL,
 PRIMARY KEY (tenant_id, operation_key)
);
CREATE TABLE course_outbox (
 event_id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 tenant_id text NOT NULL REFERENCES course_tenants(tenant_id), version bigint NOT NULL,
 payload text NOT NULL, created_at timestamptz NOT NULL DEFAULT now(), sent_at timestamptz,
 UNIQUE (tenant_id, version)
);
CREATE INDEX course_outbox_pending ON course_outbox(event_id) WHERE sent_at IS NULL;
-- +goose Down
DROP TABLE course_outbox;
DROP TABLE course_idempotency;
DROP TABLE course_state;
DROP TABLE course_device_notes;
DROP TABLE course_devices;
DROP TABLE course_tenants;
```

#### `migrations/00002_expand_display_name.sql`

```sql
-- +goose Up
-- Expand only: nullable, so old readers/writers remain compatible.
ALTER TABLE course_devices ADD COLUMN display_label text;
-- +goose Down
ALTER TABLE course_devices DROP COLUMN display_label;
```

#### `solution.go`

```go
// Package database is a real PostgreSQL lab. Use only a disposable course DSN.
package lab

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"io/fs"
	"strings"
	"time"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

func Open(ctx context.Context, dsn string) (*sql.DB, error) {
	if strings.TrimSpace(dsn) == "" {
		return nil, errors.New("COURSE_DATABASE_DSN required")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(2)
	db.SetConnMaxLifetime(5 * time.Minute)
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("database ping: %w", err)
	}
	return db, nil
}
func Provider(db *sql.DB) (*goose.Provider, error) {
	sub, err := fs.Sub(migrationFiles, "migrations")
	if err != nil {
		return nil, err
	}
	return goose.NewProvider(goose.DialectPostgres, db, sub)
}
func Migrate(ctx context.Context, db *sql.DB) error {
	p, err := Provider(db)
	if err != nil {
		return err
	}
	_, err = p.Up(ctx)
	return err
}

type Device struct {
	TenantID string `gorm:"column:tenant_id;primaryKey"`
	ID       int64  `gorm:"column:id;primaryKey"`
	Name     string `gorm:"column:name"`
}

func (Device) TableName() string { return "course_devices" }

type DeviceNote struct {
	ID   int64
	Name string
	Note sql.NullString
}

func List(ctx context.Context, db *sql.DB, tenant string, after int64, limit int) ([]Device, error) {
	if strings.TrimSpace(tenant) == "" || after < 0 || limit < 1 || limit > 100 {
		return nil, errors.New("invalid query")
	}
	rows, err := db.QueryContext(ctx, `SELECT tenant_id,id,name FROM course_devices WHERE tenant_id=$1 AND id>$2 ORDER BY id LIMIT $3`, tenant, after, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Device, 0)
	for rows.Next() {
		var d Device
		if err := rows.Scan(&d.TenantID, &d.ID, &d.Name); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}
func Joined(ctx context.Context, db *sql.DB, tenant string) ([]DeviceNote, error) {
	if strings.TrimSpace(tenant) == "" {
		return nil, errors.New("tenant required")
	}
	rows, err := db.QueryContext(ctx, `SELECT d.id,d.name,n.note FROM course_devices d LEFT JOIN course_device_notes n ON n.tenant_id=d.tenant_id AND n.device_id=d.id WHERE d.tenant_id=$1 ORDER BY d.id`, tenant)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]DeviceNote, 0)
	for rows.Next() {
		var row DeviceNote
		if err := rows.Scan(&row.ID, &row.Name, &row.Note); err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

type Repository struct{ db *gorm.DB }

func NewRepository(db *sql.DB) (*Repository, error) {
	g, err := gorm.Open(postgres.New(postgres.Config{Conn: db}), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		return nil, err
	}
	return &Repository{g}, nil
}
func (r *Repository) Get(ctx context.Context, tenant string, id int64) (*Device, error) {
	if strings.TrimSpace(tenant) == "" || id < 1 {
		return nil, errors.New("invalid lookup")
	}
	var d Device
	err := r.db.WithContext(ctx).Where("tenant_id = ? AND id = ?", tenant, id).Take(&d).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get device: %w", err)
	}
	return &d, nil
}

var ErrConflict = errors.New("write conflict")

type Write struct {
	Tenant, Key, Payload string
	Expected             int64
}
type Result struct {
	Version int64
	Payload string
}

// Apply commits state, replay result, and outbox intent in ONE SQL transaction.
// Tenant-scoped transaction advisory lock serializes even the first write.
// Hash collisions serialize unrelated tenants; predicates still isolate their data.
func Apply(ctx context.Context, db *sql.DB, w Write) (Result, error) {
	if strings.TrimSpace(w.Tenant) == "" || strings.TrimSpace(w.Key) == "" || w.Expected < 0 {
		return Result{}, errors.New("invalid write")
	}
	fingerprint := sha256.Sum256([]byte(fmt.Sprintf("%d:%s", w.Expected, w.Payload)))
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return Result{}, err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, w.Tenant); err != nil {
		return Result{}, err
	}
	var oldFingerprint []byte
	var result Result
	err = tx.QueryRowContext(ctx, `SELECT fingerprint,result_version,result_payload FROM course_idempotency WHERE tenant_id=$1 AND operation_key=$2`, w.Tenant, w.Key).Scan(&oldFingerprint, &result.Version, &result.Payload)
	if err == nil {
		if !bytes.Equal(oldFingerprint, fingerprint[:]) {
			return Result{}, ErrConflict
		}
		if err = tx.Commit(); err != nil {
			return Result{}, err
		}
		return result, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return Result{}, err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO course_state(tenant_id) VALUES($1) ON CONFLICT DO NOTHING`, w.Tenant); err != nil {
		return Result{}, err
	}
	err = tx.QueryRowContext(ctx, `UPDATE course_state SET version=version+1,payload=$3 WHERE tenant_id=$1 AND version=$2 RETURNING version,payload`, w.Tenant, w.Expected, w.Payload).Scan(&result.Version, &result.Payload)
	if errors.Is(err, sql.ErrNoRows) {
		return Result{}, ErrConflict
	}
	if err != nil {
		return Result{}, err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO course_idempotency(tenant_id,operation_key,fingerprint,result_version,result_payload) VALUES($1,$2,$3,$4,$5)`, w.Tenant, w.Key, fingerprint[:], result.Version, result.Payload); err != nil {
		return Result{}, err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO course_outbox(tenant_id,version,payload) VALUES($1,$2,$3)`, w.Tenant, result.Version, result.Payload); err != nil {
		return Result{}, err
	}
	if err = tx.Commit(); err != nil {
		return Result{}, err
	}
	return result, nil
}
```

#### `solution_test.go`

```go
package lab

import (
	"context"
	"errors"
	"os"
	"sync"
	"testing"
	"time"
)

func TestPostgreSQL(t *testing.T) {
	dsn := os.Getenv("COURSE_DATABASE_DSN")
	if dsn == "" {
		t.Skip("set COURSE_DATABASE_DSN to a disposable PostgreSQL database; no real DB checks ran")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	db, err := Open(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err = Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	if err = Migrate(ctx, db); err != nil {
		t.Fatal("repeat up", err)
	}
	tenant := "course_test_" + time.Now().Format("150405.000000000")
	other := tenant + "_other"
	// Cleanup is registered AFTER defer Close: t.Cleanup runs after function defers,
	// so it must open its own connection pool rather than use the already closed db.
	t.Cleanup(func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		cleanDB, err := Open(cleanup, dsn)
		if err != nil {
			t.Error(err)
			return
		}
		defer cleanDB.Close()
		for _, table := range []string{"course_outbox", "course_idempotency", "course_state", "course_device_notes", "course_devices", "course_tenants"} {
			if _, err := cleanDB.ExecContext(cleanup, "DELETE FROM "+table+" WHERE tenant_id=$1 OR tenant_id=$2", tenant, other); err != nil {
				t.Errorf("cleanup %s: %v", table, err)
			}
		}
	})
	for _, id := range []string{tenant, other} {
		if _, err = db.ExecContext(ctx, `INSERT INTO course_tenants VALUES($1,$1)`, id); err != nil {
			t.Fatal(err)
		}
	}
	for _, d := range []Device{{tenant, 1, "router"}, {tenant, 2, "switch"}, {tenant, 3, "ap"}, {other, 1, "private"}} {
		if _, err = db.ExecContext(ctx, `INSERT INTO course_devices(tenant_id,id,name) VALUES($1,$2,$3)`, d.TenantID, d.ID, d.Name); err != nil {
			t.Fatal(err)
		}
	}
	if _, err = db.ExecContext(ctx, `INSERT INTO course_device_notes VALUES($1,1,'verified')`, tenant); err != nil {
		t.Fatal(err)
	}
	if _, err = db.ExecContext(ctx, `INSERT INTO course_device_notes VALUES($1,1,'private-note')`, other); err != nil {
		t.Fatal(err)
	}
	page, err := List(ctx, db, tenant, 1, 1)
	if err != nil || len(page) != 1 || page[0].ID != 2 || page[0].TenantID != tenant {
		t.Fatal(page, err)
	}
	empty, err := List(ctx, db, "missing", 0, 10)
	if err != nil || len(empty) != 0 {
		t.Fatal(empty, err)
	}
	joined, err := Joined(ctx, db, tenant)
	if err != nil || len(joined) != 3 || !joined[0].Note.Valid || joined[0].Note.String != "verified" || joined[1].Note.Valid {
		t.Fatal(joined, err)
	}
	otherJoined, err := Joined(ctx, db, other)
	if err != nil || len(otherJoined) != 1 || otherJoined[0].Note.String != "private-note" {
		t.Fatal(otherJoined, err)
	}
	repo, err := NewRepository(db)
	if err != nil {
		t.Fatal(err)
	}
	d, err := repo.Get(ctx, tenant, 1)
	if err != nil || d == nil || d.Name != "router" {
		t.Fatal(d, err)
	}
	d, err = repo.Get(ctx, other, 1)
	if err != nil || d == nil || d.Name != "private" || d.TenantID != other {
		t.Fatal("tenant isolation", d, err)
	}
	d, err = repo.Get(ctx, "missing-tenant", 1)
	if err != nil || d != nil {
		t.Fatal("foreign record must be absent", d, err)
	}
	d, err = repo.Get(ctx, tenant, 999)
	if err != nil || d != nil {
		t.Fatal("missing row", d, err)
	}
	canceled, stop := context.WithCancel(ctx)
	stop()
	if _, err = List(canceled, db, tenant, 0, 10); !errors.Is(err, context.Canceled) {
		t.Fatal("cancel", err)
	}
	if _, err = repo.Get(canceled, tenant, 1); !errors.Is(err, context.Canceled) {
		t.Fatal("gorm canceled is not missing", err)
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO course_devices(tenant_id,id,name) VALUES($1,99,'rollback')`, tenant); err != nil {
		t.Fatal(err)
	}
	if err = tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	d, err = repo.Get(ctx, tenant, 99)
	if err != nil || d != nil {
		t.Fatal("rollback", d, err)
	}
	w := Write{tenant, "key", "enabled", 0}
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r, err := Apply(ctx, db, w)
			if err != nil || r.Version != 1 {
				t.Errorf("concurrent replay %+v %v", r, err)
			}
		}()
	}
	wg.Wait()
	if _, err = Apply(ctx, db, Write{tenant, "key", "changed", 0}); !errors.Is(err, ErrConflict) {
		t.Fatal("fingerprint", err)
	}
	if _, err = Apply(ctx, db, Write{tenant, "stale", "x", 0}); !errors.Is(err, ErrConflict) {
		t.Fatal("version", err)
	}
	var count int
	if err = db.QueryRowContext(ctx, `SELECT count(*) FROM course_outbox WHERE tenant_id=$1`, tenant).Scan(&count); err != nil || count != 1 {
		t.Fatal(count, err)
	}
	r, err := Apply(ctx, db, Write{tenant, "next", "disabled", 1})
	if err != nil || r.Version != 2 {
		t.Fatal(r, err)
	}
	r, err = Apply(ctx, db, w)
	if err != nil || r.Version != 1 || r.Payload != "enabled" {
		t.Fatal("original result", r, err)
	}
	// Outbox failure happens AFTER UPDATE: verify rollback of state and idempotency record.
	if _, err = db.ExecContext(ctx, `INSERT INTO course_outbox(tenant_id,version,payload) VALUES($1,3,'preexisting')`, tenant); err != nil {
		t.Fatal(err)
	}
	if _, err = Apply(ctx, db, Write{tenant, "fail", "should-rollback", 2}); err == nil {
		t.Fatal("expected outbox constraint error")
	}
	var version int64
	if err = db.QueryRowContext(ctx, `SELECT version FROM course_state WHERE tenant_id=$1`, tenant).Scan(&version); err != nil || version != 2 {
		t.Fatal("partial state write", version, err)
	}
	if err = db.QueryRowContext(ctx, `SELECT count(*) FROM course_idempotency WHERE tenant_id=$1 AND operation_key='fail'`, tenant).Scan(&count); err != nil || count != 0 {
		t.Fatal("partial dedupe write", count, err)
	}
}
```

### Chạy và đọc kết quả

```sh
go mod tidy
go test -race -v ./...
```

`go.sum` được Go tạo từ các dependency đã pin; giữ file đó cùng module của bạn. Không cần một phiên bản CLI Goose riêng vì code gọi provider API của Goose.

Test PostgreSQL chỉ thực thi SQL khi bạn chủ động đặt `COURSE_DATABASE_DSN` trỏ vào database lab dùng riêng. Không có DSN thì output phải có `SKIP`; kết quả đó chỉ xác nhận compile và các test không cần database.

### Bằng chứng kiểm tra bản lời giải

Trong lần biên soạn, source trên được extract sang module tạm và chạy race-enabled Go tests. Go toolchain là 1.26.5; module khai báo baseline Go 1.25.7. Một số command/package có thể cần Go tối thiểu theo dependency đã pin.

```text
    solution_test.go:15: set COURSE_DATABASE_DSN to a disposable PostgreSQL database; no real DB checks ran
--- SKIP: TestPostgreSQL (0.00s)
PASS
ok  	example.com/learn/identity031	1.017s
```

HTTP fixture và miniredis cần quyền mở listener cục bộ. Suite này không chứng minh deploy Envoy, Keycloak, Authorino hoặc PostgreSQL cluster đã chạy thành công.

<!-- END SOLUTIONS -->

</details>
