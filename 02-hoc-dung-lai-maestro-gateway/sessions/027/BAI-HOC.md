# Buổi 027 — Server session: cookie an toàn và Redis lưu dữ liệu mã hóa

> **Mốc auth 09/12/2026:** develop đã merge `0e676212` (MR !630). Envoy vẫn giữ; user service ext_authz thay Authorino/k3s. Đọc [thay đổi, lý do và trade-offs](../../THAY-DOI-AUTH-AUTHORINO-K3S.md). Code lab dưới đây giữ nguyên để học cơ chế; không phải bản sao cấu hình production mới.

> **Đặt bài này vào hệ thống:** [business/actors](../../hieu-he-thong/01-business.md) · [system context](../../hieu-he-thong/02-system-context.md) · [identity và ownership](../../hieu-he-thong/04-domain-data.md) · [hai loại session](../../hieu-he-thong/05-write-flow.md). Các bài này nối actor, kết quả nghiệp vụ và flow thực tế trước khi đi sâu kỹ thuật.

[Epic: E04 — Danh tính và phân quyền](../../epics/04-danh-tinh-va-phan-quyen.md) · [Đề bài dự án](../../DE-BAI-DU-AN.md) · [Session trước](../026/BAI-HOC.md) · [Session tiếp](../028/BAI-HOC.md)

## 0. Từ requirement đến bước triển khai này

**Yêu cầu đang giải quyết:** Browser duy trì phiên mà không giữ provider credential trong dữ liệu public.

**Người hướng dẫn phân tích:** Tách session ID ngẫu nhiên khỏi nội dung session; xác định cookie và store mỗi bên sở hữu gì.

**Quyết định và trade-off:** Session local RAM đơn giản nhưng không shared/durable; Redis session thêm dependency/TTL và availability, đáp ứng nhiều replica.

**Plan của bước này:** Tạo opaque ID → mã hóa dữ liệu nhạy cảm → lưu TTL → set cookie đúng policy → lookup/expire → xóa theo owner.

**Nghiệm thu và điều cần quan sát:** Cookie không mang token upstream; không xác minh được session thì protected request không được cho qua.

Bạn có thể đọc hướng dẫn và code ngay tại [mục 7](#solutions), cùng tests ở phần ví dụ. Mục 6 là phạm vi triển khai để theo dõi, không yêu cầu tự giải trước. Các quyết định mẫu ở đây phục vụ bản học; contract và chính sách production cần đối chiếu riêng.


## 1. Learning objectives

Bạn tạo được session ID ngẫu nhiên, giữ token ở server và chỉ đưa một opaque ID vào browser cookie. Bạn dùng go-redis để lưu ciphertext có TTL, dùng AES-GCM để vừa mã hóa vừa phát hiện sửa đổi, và kiểm tra được cookie flags, hết hạn và logout bằng miniredis.

## 2. Fundamental concepts

Cookie là credential theo mô hình bearer: ai có giá trị cookie có thể đại diện session đó. Vì vậy ID cần đủ entropy, không chứa user ID có thể đoán và không được ghi vào log. Cookie `Secure` chỉ gửi qua HTTPS, `HttpOnly` ngăn JavaScript đọc trực tiếp, `SameSite=Lax` hỗ trợ callback từ IdP trong top-level navigation. Prefix `__Host-Http-` đi cùng `Path=/`, không đặt Domain và yêu cầu Secure/HttpOnly ở browser hỗ trợ prefix.

Trong lab, cookie chỉ là opaque session ID; dữ liệu subject, tenant, roles và refresh token nằm ở Redis. Đây là secure-cookie pattern, không phải việc serialize toàn bộ session vào cookie bằng package gorilla/securecookie. Không cần thêm chữ ký cho một ID ngẫu nhiên được tra cứu server-side: ID bị sửa sẽ không tìm thấy. Ciphertext ở Redis mới cần AEAD để không lộ refresh token và không chấp nhận dữ liệu bị sửa.

AES-GCM dùng nonce mới cho mỗi lần mã hóa. Associated data là session ID, nên đổi ciphertext từ key Redis này sang key khác làm việc giải mã thất bại. Encryption key phải được chia sẻ giữa các replica bằng secret quản trị riêng; chuỗi 32 byte trong test chỉ là fixture công khai.

## 3. Mental model

Hình dung cookie là chìa khóa của một ngăn tủ, còn Redis là nơi giữ hồ sơ. Xóa ngăn tủ làm chìa khóa cũ vô dụng ngay cả khi browser vẫn giữ cookie. TTL là thời hạn ngăn tủ tồn tại; `ExpiresAt` bên trong session bổ sung một kiểm tra thời gian ở ứng dụng.

Server-side session giúp logout và kiểm soát vòng đời tập trung, đổi lại mọi request xác thực phụ thuộc vào Redis. Khi Redis lỗi, `Get` trả lỗi và boundary phải từ chối request; không được lấy tenant từ header để cứu đường đi. Miniredis là Redis protocol fixture đủ cho các lệnh bài này, không mô phỏng failover, replication, TLS hay độ bền dữ liệu của Redis cluster.

## 4. Worked examples

`Create` kiểm tra principal và thời hạn, sinh ID 32 byte ngẫu nhiên, mã hóa JSON rồi `SET NX` với TTL. `Get` đọc Redis bằng client thật, giải mã và kiểm tra absolute expiry. `Logout` xóa key; `ClearCookie` chỉ làm browser ngừng gửi credential, còn xóa Redis mới là hành động thu hồi ở server.

Test tìm refresh token trong raw Redis value để phát hiện lưu plaintext, thử chuyển ciphertext sang ID khác để kiểm tra associated data, kiểm tra cookie flags, tăng thời gian miniredis để TTL hết hạn và xác nhận lookup sau logout thất bại. Browser tự thực thi cookie prefix không được kiểm chứng bởi `httptest`; bài chỉ kiểm tra header ứng dụng phát ra.

### Một đoạn code để nhìn rõ cơ chế

Đoạn dưới được trích từ lời giải của session này. Các type, imports và tests đầy đủ nằm trong [BAI-HOC.md](BAI-HOC.md#solutions); đây không phải một chương trình độc lập.

```go
func SetCookie(w http.ResponseWriter, id string, expires time.Time) {
	http.SetCookie(w, &http.Cookie{Name: CookieName, Value: id, Path: "/", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode, Expires: expires})
}
```

Cookie chỉ chứa session ID. Token và dữ liệu nhạy cảm nằm ở server. Secure giới hạn việc gửi qua HTTPS; HttpOnly ngăn JavaScript đọc cookie; SameSite hỗ trợ kiểm soát cross-site request nhưng không thay thế CSRF protection.

## 5. Why & Trade-offs

Mã hóa dữ liệu Redis giảm khả năng đọc token từ snapshot Redis bị lộ, nhưng không thay ACL, network isolation hay quản trị key. Key rotation thực tế cần key ID và cơ chế đọc bằng key cũ trong thời gian chuyển đổi; lab dùng một key để tập trung vào trust boundary.

Session mới phải được tạo sau login hoặc nâng quyền để tránh session fixation. Mỗi session có absolute lifetime dù Redis TTL còn tồn tại. Bài chưa thêm CSRF route; buổi 032 dùng Origin và token CSRF cho refresh/logout, vì HttpOnly và SameSite không thay thế hoàn toàn kiểm tra CSRF của request thay đổi trạng thái.

<a id="exercises"></a>

## 6. Phạm vi triển khai và tiêu chí nghiệm thu

Theo dõi phần thiết kế cùng hướng dẫn triển khai ở mục 7; tự làm lại là tùy chọn. Khi copy code, dùng đúng tên file; mỗi buổi có module riêng để không ghi đè bài trước.

1. Tạo Store với go-redis và AES-GCM; kiểm tra lỗi key có độ dài không hợp lệ.
2. Tạo session 15 phút và đọc lại bằng ID, chỉ đưa ID vào cookie.
3. Kiểm tra raw Redis không chứa refresh token. Đổi ciphertext giữa hai ID và xác nhận giải mã lỗi.
4. Dùng FastForward của miniredis để kiểm tra TTL. Logout rồi giữ cookie cũ, chứng minh lookup thất bại.
5. Phân tích điều gì xảy ra nếu Redis lỗi sau khi browser đã có cookie. Không dùng tenant header làm fallback.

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
module example.com/learn/identity027

go 1.25.7

require (
	github.com/alicebob/miniredis/v2 v2.38.0
	github.com/redis/go-redis/v9 v9.19.0
)

require (
	github.com/davecgh/go-spew v1.1.2-0.20180830191138-d8f796af33cc
	github.com/pmezard/go-difflib v1.0.1-0.20181226105442-5d4384ee4fb2
	go.opentelemetry.io/otel/sdk/metric v1.45.0
	google.golang.org/genproto/googleapis/api v0.0.0-20260825221802-da73d73af1c5
	google.golang.org/genproto/googleapis/rpc v0.0.0-20260825221802-da73d73af1c5
)

require (
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/yuin/gopher-lua v1.1.1 // indirect
	go.uber.org/atomic v1.11.0 // indirect
)
```

#### `solution.go`

```go
package lab

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"github.com/redis/go-redis/v9"
	"io"
	"net/http"
	"time"
)

type Session struct {
	Subject, Tenant, RefreshToken, CSRF string
	Roles                               []string
	ExpiresAt                           time.Time
}
type Store struct {
	R    *redis.Client
	AEAD cipher.AEAD
}

func NewStore(r *redis.Client, key []byte) (*Store, error) {
	b, e := aes.NewCipher(key)
	if e != nil {
		return nil, e
	}
	a, e := cipher.NewGCM(b)
	if e != nil {
		return nil, e
	}
	return &Store{r, a}, nil
}
func NewID() (string, error) {
	b := make([]byte, 32)
	_, e := io.ReadFull(rand.Reader, b)
	return base64.RawURLEncoding.EncodeToString(b), e
}
func (s *Store) encode(id string, v Session) ([]byte, error) {
	p, e := json.Marshal(v)
	if e != nil {
		return nil, e
	}
	n := make([]byte, s.AEAD.NonceSize())
	if _, e = io.ReadFull(rand.Reader, n); e != nil {
		return nil, e
	}
	return s.AEAD.Seal(n, n, p, []byte(id)), nil
}
func (s *Store) decode(id string, b []byte) (Session, error) {
	var v Session
	n := s.AEAD.NonceSize()
	if len(b) < n {
		return v, errors.New("invalid ciphertext")
	}
	p, e := s.AEAD.Open(nil, b[:n], b[n:], []byte(id))
	if e != nil {
		return v, e
	}
	e = json.Unmarshal(p, &v)
	return v, e
}
func (s *Store) Create(ctx context.Context, v Session) (string, error) {
	if v.Subject == "" || v.Tenant == "" || !time.Now().Before(v.ExpiresAt) {
		return "", errors.New("invalid session")
	}
	id, e := NewID()
	if e != nil {
		return "", e
	}
	b, e := s.encode(id, v)
	if e != nil {
		return "", e
	}
	ok, e := s.R.SetNX(ctx, "session:"+id, b, time.Until(v.ExpiresAt)).Result()
	if e != nil {
		return "", e
	}
	if !ok {
		return "", errors.New("ID collision")
	}
	return id, nil
}
func (s *Store) Get(ctx context.Context, id string) (Session, error) {
	b, e := s.R.Get(ctx, "session:"+id).Bytes()
	if e != nil {
		return Session{}, e
	}
	v, e := s.decode(id, b)
	if e != nil {
		return Session{}, e
	}
	if !time.Now().Before(v.ExpiresAt) {
		return Session{}, errors.New("expired session")
	}
	return v, nil
}
func (s *Store) Logout(ctx context.Context, id string) error {
	return s.R.Del(ctx, "session:"+id).Err()
}

const CookieName = "__Host-Http-course-session"

func SetCookie(w http.ResponseWriter, id string, expires time.Time) {
	http.SetCookie(w, &http.Cookie{Name: CookieName, Value: id, Path: "/", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode, Expires: expires})
}
func ClearCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{Name: CookieName, Path: "/", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: -1})
}
```

#### `solution_test.go`

```go
package lab

import (
	"context"
	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func fixture(t *testing.T) (*Store, *miniredis.Miniredis) {
	t.Helper()
	m := miniredis.RunT(t)
	r := redis.NewClient(&redis.Options{Addr: m.Addr()})
	t.Cleanup(func() { r.Close() })
	s, e := NewStore(r, []byte("01234567890123456789012345678901"))
	if e != nil {
		t.Fatal(e)
	}
	return s, m
}
func TestEncryptedRedisSession(t *testing.T) {
	s, m := fixture(t)
	ctx := context.Background()
	v := Session{Subject: "u", Tenant: "tenant-a", RefreshToken: "private-refresh", ExpiresAt: time.Now().Add(time.Hour)}
	id, e := s.Create(ctx, v)
	if e != nil {
		t.Fatal(e)
	}
	raw, e := m.Get("session:" + id)
	if e != nil || strings.Contains(raw, "private-refresh") {
		t.Fatal("plaintext", e)
	}
	got, e := s.Get(ctx, id)
	if e != nil || got.Tenant != v.Tenant {
		t.Fatal(got, e)
	}
	m.Set("session:other", raw)
	if _, e = s.Get(ctx, "other"); e == nil {
		t.Fatal("AAD swap")
	}
	w := httptest.NewRecorder()
	SetCookie(w, id, v.ExpiresAt)
	c := w.Result().Cookies()[0]
	if !c.Secure || !c.HttpOnly || c.Path != "/" || c.Domain != "" {
		t.Fatal(c)
	}
	m.FastForward(2 * time.Hour)
	if _, e = s.Get(ctx, id); e == nil {
		t.Fatal("TTL")
	}
	id, e = s.Create(ctx, v)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.Logout(ctx, id); e != nil {
		t.Fatal(e)
	}
	if _, e = s.Get(ctx, id); e == nil {
		t.Fatal("logout")
	}
}
```

### Chạy và đọc kết quả

```sh
go mod tidy
go test -race -v ./...
```

`go.sum` được Go tạo từ các dependency đã pin; giữ file đó cùng module của bạn. Không cần một phiên bản CLI Goose riêng vì code gọi provider API của Goose.

### Bằng chứng kiểm tra bản lời giải

Trong lần biên soạn, source trên được extract sang module tạm và chạy race-enabled Go tests. Go toolchain là 1.26.5; module khai báo baseline Go 1.25.7. Một số command/package có thể cần Go tối thiểu theo dependency đã pin.

```text
--- PASS: TestEncryptedRedisSession (0.01s)
PASS
ok  	example.com/learn/identity027	1.021s
```

HTTP fixture và miniredis cần quyền mở listener cục bộ. Suite này không chứng minh deploy Envoy, Keycloak, Authorino hoặc PostgreSQL cluster đã chạy thành công.

<!-- END SOLUTIONS -->

</details>
