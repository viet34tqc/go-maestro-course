# Buổi 030 — PostgreSQL, pgx pool và dữ liệu tách theo tenant

> **Mốc auth 09/12/2026:** develop đã merge `0e676212` (MR !630). Envoy vẫn giữ; user service ext_authz thay Authorino/k3s. Đọc [thay đổi, lý do và trade-offs](../../THAY-DOI-AUTH-AUTHORINO-K3S.md). Code lab dưới đây giữ nguyên để học cơ chế; không phải bản sao cấu hình production mới.

> **Đặt bài này vào hệ thống:** [business/actors](../../hieu-he-thong/01-business.md) · [system context](../../hieu-he-thong/02-system-context.md) · [identity và ownership](../../hieu-he-thong/04-domain-data.md) · [hai loại session](../../hieu-he-thong/05-write-flow.md). Các bài này nối actor, kết quả nghiệp vụ và flow thực tế trước khi đi sâu kỹ thuật.

[Epic: E05 — Dữ liệu và tích hợp](../../epics/05-du-lieu-va-tich-hop.md) · [Đề bài dự án](../../DE-BAI-DU-AN.md) · [Session trước](../029/BAI-HOC.md) · [Session tiếp](../031/BAI-HOC.md)

## 0. Từ requirement đến bước triển khai này

**Yêu cầu đang giải quyết:** Dữ liệu ứng dụng sở hữu phải tồn tại sau restart và không lẫn tenant.

**Người hướng dẫn phân tích:** Chọn khóa/schema từ phạm vi dữ liệu, rồi mới viết query và pool; cache không phải nguồn lưu bền.

**Quyết định và trade-off:** RAM đơn giản nhưng mất dữ liệu; PostgreSQL thêm vận hành/connection budget, có constraint/transaction. Lab chọn SQL cho requirement lưu bền mẫu.

**Plan của bước này:** Chốt composite key/constraint → tạo pool → query parameterized có tenant/context → phân loại not-found/DB error → đóng pool.

**Nghiệm thu và điều cần quan sát:** Hai tenant cùng ID không đọc lẫn; query timeout khác not-found; integration cần PostgreSQL thật.

Bạn có thể đọc hướng dẫn và code ngay tại [mục 7](#solutions), cùng tests ở phần ví dụ. Mục 6 là phạm vi triển khai để theo dõi, không yêu cầu tự giải trước. Các quyết định mẫu ở đây phục vụ bản học; contract và chính sách production cần đối chiếu riêng.


## 1. Learning objectives

Bạn mô tả được schema tenant và composite primary key, mở pgxpool có giới hạn kết nối và truyền context đến SQL. Bạn thực hiện được truy vấn phân trang keyset với placeholder và kiểm chứng cách ly tenant bằng PostgreSQL thật khi cung cấp DSN lab. Bạn phân biệt rõ test chạy SQL với test bị Skip vì chưa có database.

## 2. Fundamental concepts

Một connection pool là tài nguyên dùng chung, không phải một connection mở mới cho mỗi request. `MaxConns` giới hạn áp lực lên PostgreSQL; tổng kết nối của nhiều replica bằng tổng pool của chúng. `Ping` lúc startup phát hiện DSN và network sai, nhưng không bảo đảm database sẽ còn khỏe suốt vòng đời process.

Composite primary key `(tenant_id,device_id)` vừa diễn tả device ID chỉ duy nhất trong tenant, vừa tạo B-tree phù hợp điều kiện tenant equality và device_id range. Foreign key buộc device thuộc một tenant đã được provision. Khóa ở database không thay authorization, nhưng ngăn nhiều trạng thái không hợp lệ ngay tại nơi dữ liệu được ghi.

Placeholder `$1` chuyển dữ liệu thành parameter. Ghép chuỗi tenant vào SQL có thể tạo SQL injection và làm code khó rà soát. Giá trị tenant truyền vào repository phải đến từ principal đã xác minh, không lấy nguyên `X-Tenant-ID` của client.

## 3. Mental model

Hãy coi tenant là một phần bắt buộc của địa chỉ dữ liệu: địa chỉ không phải device 1 mà là tenant-a/device 1. Repository nào cho phép bỏ tenant thì cũng giống gửi thư không có thành phố: bạn có thể vô tình đọc nhầm dữ liệu có cùng số nhà.

Pool chờ connection theo context của request. Khi client hủy hoặc deadline hết, query phải dừng thay vì tiếp tục chiếm tài nguyên vô hạn. Mỗi `Rows` cần Close và kiểm tra `rows.Err`; lỗi có thể xuất hiện khi đang duyệt chứ không chỉ khi bắt đầu Query.

## 4. Worked examples

`List` nhận tenant, cursor `after` và limit từ 1 đến 100. Kết quả sắp theo device_id nên cursor tiếp theo là ID cuối của trang trước. Vì ID ở lab là text, thứ tự là thứ tự text của database; không hứa rằng d10 đứng sau d9 như số nguyên.

Test tùy chọn tạo hai tenant có cùng device ID d1, đọc tenant thứ nhất và chỉ nhận dữ liệu của tenant đó. Nó gọi `Ping`, `CREATE TABLE`, `INSERT`, `SELECT`, query với context bị cancel và cleanup qua pgx thật. Nếu thiếu `COURSE_DATABASE_DSN`, test ghi Skip rõ ràng; không thay database bằng map để rồi báo đạt PostgreSQL. Test validation tenant chạy được dù không có database.

### Một đoạn code để nhìn rõ cơ chế

Đoạn dưới được trích từ lời giải của session này. Các type, imports và tests đầy đủ nằm trong [BAI-HOC.md](BAI-HOC.md#solutions); đây không phải một chương trình độc lập.

```go
func List(ctx context.Context, p *pgxpool.Pool, tenant, after string, limit int) ([]Device, error) {
	if tenant == "" || limit < 1 || limit > 100 {
		return nil, errors.New("invalid tenant or page")
	}
	rows, e := p.Query(ctx, `SELECT tenant_id,device_id,name FROM lab030_devices WHERE tenant_id=$1 AND device_id>$2 ORDER BY device_id LIMIT $3`, tenant, after, limit)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	result := make([]Device, 0)
	for rows.Next() {
		var d Device
		if e = rows.Scan(&d.Tenant, &d.ID, &d.Name); e != nil {
			return nil, e
		}
		result = append(result, d)
	}
	return result, rows.Err()
}
```

Tenant là điều kiện của query, không phải bước lọc sau khi đã đọc hết dữ liệu. Limit và cursor giới hạn mỗi lần đọc; parameters giữ dữ liệu đầu vào tách khỏi SQL syntax.

## 5. Why & Trade-offs

Điều kiện tenant ở tầng ứng dụng dễ đọc nhưng cần kỷ luật trên mọi query và join. Row Level Security có thể bổ sung phòng vệ, nhưng session variable tenant trên pooled connection phải được set/reset đúng transaction; bài không bật RLS nửa vời. Với PostgreSQL thật, hãy thêm test integration cho cả trường hợp row không tồn tại và row của tenant khác.

DDL `IF NOT EXISTS` trong buổi này chỉ phục vụ schema nhỏ độc lập. Nó không thay quản lý version migration. Buổi 031 chuyển sang Goose, giữ transaction nghiệp vụ và kiểm tra tương tác với GORM thay vì chạy AutoMigrate tùy tiện mỗi lần request.

<a id="exercises"></a>

## 6. Phạm vi triển khai và tiêu chí nghiệm thu

Theo dõi phần thiết kế cùng hướng dẫn triển khai ở mục 7; tự làm lại là tùy chọn. Khi copy code, dùng đúng tên file; mỗi buổi có module riêng để không ghi đè bài trước.

1. Tạo schema tenant/device có composite key và foreign key.
2. Mở pgxpool với MaxConns, connection lifetime và Ping có context.
3. Implement List bằng SQL parameterized, Close rows và kiểm tra rows.Err.
4. Khi có database lab riêng, đặt COURSE_DATABASE_DSN và chạy test: hai tenant cùng ID d1 phải không trộn dữ liệu.
5. Khi chưa có database, xác nhận output có SKIP. Ghi rõ kết luận chưa kiểm chứng PostgreSQL thay vì đánh dấu đã chạy SQL.
6. Giải thích index hiện tại phục vụ WHERE tenant_id và ORDER BY device_id như thế nào.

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
module example.com/learn/identity030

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
	golang.org/x/sync v0.22.0 // indirect
	golang.org/x/text v0.40.0 // indirect
)
```

#### `schema.sql`

```sql
CREATE TABLE IF NOT EXISTS lab030_tenants(tenant_id text PRIMARY KEY);
CREATE TABLE IF NOT EXISTS lab030_devices(
 tenant_id text NOT NULL REFERENCES lab030_tenants(tenant_id),
 device_id text NOT NULL, name text NOT NULL,
 PRIMARY KEY(tenant_id,device_id)
);
```

#### `solution.go`

```go
package lab

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5/pgxpool"
	"time"
)

type Device struct{ Tenant, ID, Name string }

func Open(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	if dsn == "" {
		return nil, errors.New("DSN required")
	}
	c, e := pgxpool.ParseConfig(dsn)
	if e != nil {
		return nil, e
	}
	c.MaxConns = 4
	c.MinConns = 0
	c.MaxConnLifetime = 5 * time.Minute
	p, e := pgxpool.NewWithConfig(ctx, c)
	if e != nil {
		return nil, e
	}
	if e = p.Ping(ctx); e != nil {
		p.Close()
		return nil, e
	}
	return p, nil
}
func List(ctx context.Context, p *pgxpool.Pool, tenant, after string, limit int) ([]Device, error) {
	if tenant == "" || limit < 1 || limit > 100 {
		return nil, errors.New("invalid tenant or page")
	}
	rows, e := p.Query(ctx, `SELECT tenant_id,device_id,name FROM lab030_devices WHERE tenant_id=$1 AND device_id>$2 ORDER BY device_id LIMIT $3`, tenant, after, limit)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	result := make([]Device, 0)
	for rows.Next() {
		var d Device
		if e = rows.Scan(&d.Tenant, &d.ID, &d.Name); e != nil {
			return nil, e
		}
		result = append(result, d)
	}
	return result, rows.Err()
}
```

#### `solution_test.go`

```go
package lab

import (
	"context"
	_ "embed"
	"errors"
	"os"
	"testing"
	"time"
)

//go:embed schema.sql
var schema string

func TestPostgresTenantPool(t *testing.T) {
	dsn := os.Getenv("COURSE_DATABASE_DSN")
	if dsn == "" {
		t.Skip("COURSE_DATABASE_DSN absent: PostgreSQL not executed")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	p, e := Open(ctx, dsn)
	if e != nil {
		t.Fatal(e)
	}
	defer p.Close()
	if _, e = p.Exec(ctx, schema); e != nil {
		t.Fatal(e)
	}
	a := "a-" + time.Now().Format("150405.000000000")
	b := a + "-b"
	defer func() {
		cleanup, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		p.Exec(cleanup, "DELETE FROM lab030_devices WHERE tenant_id=$1 OR tenant_id=$2", a, b)
		p.Exec(cleanup, "DELETE FROM lab030_tenants WHERE tenant_id=$1 OR tenant_id=$2", a, b)
	}()
	for _, tenant := range []string{a, b} {
		if _, e = p.Exec(ctx, "INSERT INTO lab030_tenants VALUES($1)", tenant); e != nil {
			t.Fatal(e)
		}
		if _, e = p.Exec(ctx, "INSERT INTO lab030_devices VALUES($1,'d1',$1)", tenant); e != nil {
			t.Fatal(e)
		}
	}
	got, e := List(ctx, p, a, "", 10)
	if e != nil || len(got) != 1 || got[0].Tenant != a {
		t.Fatal(got, e)
	}
	missing, e := List(ctx, p, "missing", "", 10)
	if e != nil || len(missing) != 0 {
		t.Fatal(missing, e)
	}
	bad, cancelBad := context.WithCancel(ctx)
	cancelBad()
	if _, e = List(bad, p, a, "", 1); !errors.Is(e, context.Canceled) {
		t.Fatal("context", e)
	}
}
func TestRejectMissingTenant(t *testing.T) {
	if _, e := List(context.Background(), nil, "", "", 10); e == nil {
		t.Fatal("tenant required")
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
    solution_test.go:5: COURSE_DATABASE_DSN absent: PostgreSQL not executed
--- SKIP: TestPostgresTenantPool (0.00s)
--- PASS: TestRejectMissingTenant (0.00s)
PASS
ok  	example.com/learn/identity030	1.013s
```

HTTP fixture và miniredis cần quyền mở listener cục bộ. Suite này không chứng minh deploy Envoy, Keycloak, Authorino hoặc PostgreSQL cluster đã chạy thành công.

<!-- END SOLUTIONS -->

</details>
