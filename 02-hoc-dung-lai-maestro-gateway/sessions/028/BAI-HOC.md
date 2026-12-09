# Buổi 028 — Refresh, logout và revocation khi có nhiều replica

> **Mốc auth 09/12/2026:** develop đã merge `0e676212` (MR !630). Envoy vẫn giữ; user service ext_authz thay Authorino/k3s. Đọc [thay đổi, lý do và trade-offs](../../THAY-DOI-AUTH-AUTHORINO-K3S.md). Code lab dưới đây giữ nguyên để học cơ chế; không phải bản sao cấu hình production mới.

> **Đặt bài này vào hệ thống:** [business/actors](../../hieu-he-thong/01-business.md) · [system context](../../hieu-he-thong/02-system-context.md) · [identity và ownership](../../hieu-he-thong/04-domain-data.md) · [hai loại session](../../hieu-he-thong/05-write-flow.md). Các bài này nối actor, kết quả nghiệp vụ và flow thực tế trước khi đi sâu kỹ thuật.

[Epic: E04 — Danh tính và phân quyền](../../epics/04-danh-tinh-va-phan-quyen.md) · [Đề bài dự án](../../DE-BAI-DU-AN.md) · [Session trước](../027/BAI-HOC.md) · [Session tiếp](../029/BAI-HOC.md)

## 0. Từ requirement đến bước triển khai này

**Yêu cầu đang giải quyết:** Refresh/logout phải đúng khi nhiều replica cùng xử lý một session.

**Người hướng dẫn phân tích:** Mutex local không đồng bộ hai process. Lease còn phải chống owner cũ ghi kết quả sau hết hạn hoặc sau logout.

**Quyết định và trade-off:** Khóa local ít latency nhưng sai scope; Redis lease/CAS tăng logic và roundtrip, đổi lại kiểm được quyền commit refresh.

**Plan của bước này:** Acquire lease → gọi IdP → kiểm owner/old value/TTL → CAS token mới → release đúng owner → logout/revoke.

**Nghiệm thu và điều cần quan sát:** Refresh đang chạy không làm sống lại session đã logout; test concurrency điều phối bằng signal thay vì sleep may rủi.

Bạn có thể đọc hướng dẫn và code ngay tại [mục 7](#solutions), cùng tests ở phần ví dụ. Mục 6 là phạm vi triển khai để theo dõi, không yêu cầu tự giải trước. Các quyết định mẫu ở đây phục vụ bản học; contract và chính sách production cần đối chiếu riêng.


## 1. Learning objectives

Bạn giải thích được vì sao mutex trong một process không ngăn hai replica cùng dùng một refresh token đang rotation. Bạn triển khai được lease Redis có owner, compare-and-set khi ghi token mới và logout không bị refresh đang chạy làm sống lại session. Bạn viết được test điều phối concurrency bằng channel thay vì dựa vào sleep may rủi.

## 2. Fundamental concepts

Refresh token rotation có thể làm token cũ mất hiệu lực ngay khi IdP cấp token mới. Hai replica đọc cùng một session rồi đồng thời refresh có thể khiến một request thất bại hoặc toàn bộ token family bị thu hồi. Redis `SET NX` cung cấp quyền thực hiện refresh cho một owner trong thời hạn ngắn; replica khác nhận `ErrBusy` và đọc lại sau khi lần đầu hoàn tất.

Lease có thể hết hạn trong lúc owner cũ đang chờ mạng. Vì vậy chỉ khóa trước khi gọi IdP là chưa đủ. Script `finish` kiểm tra owner vẫn giữ lock, session vẫn bằng ciphertext đã đọc và TTL vẫn dương trước khi thay giá trị. Nếu logout đã xóa session hoặc owner khác thay đổi session, kết quả từ IdP không được ghi trở lại.

Script unlock chỉ xóa lock có đúng owner, tránh việc owner cũ xóa lease mới. Session ID ngẫu nhiên không được tái sử dụng sau logout. Absolute lifetime được giữ nguyên qua refresh; không kéo dài vô hạn chỉ vì người dùng liên tục hoạt động.

## 3. Mental model

Hãy tưởng tượng refresh là việc đổi chìa khóa trong lúc tủ có thể bị chủ sở hữu đóng vĩnh viễn. Lease cho biết ai đang được quyền đổi; compare-and-set kiểm tra tủ vẫn là tủ cũ và quyền đó còn hiệu lực khi mang chìa mới về. Logout xóa tủ trước, rồi kết quả đến muộn chỉ có thể bị bỏ đi.

Không thể có transaction nguyên tử trải qua cả Redis và token endpoint của IdP. Nếu mạng đứt sau khi IdP đã đổi token nhưng trước khi server nhận kết quả, bạn không biết token cũ còn dùng được không. Lời giải từ chối và thu hồi local session khi exchange báo lỗi; người dùng login lại. Đây là thất bại an toàn, không phải cam kết refresh đúng một lần trên toàn mạng.

## 4. Worked examples

Test tạo hai Store dùng cùng Redis để đại diện hai replica. Channel `started` dừng provider callback sau khi replica đầu đã lấy lease. Replica thứ hai thử refresh và phải nhận Busy mà không gọi provider. Sau đó test chủ động logout hoặc làm lease hết hạn trước khi cho callback đầu tiếp tục.

Trường hợp logout phải không tạo lại key session. Trường hợp lease hết hạn phải không ghi kết quả cũ. Trường hợp không có thay đổi phải ghi refresh token mới. Các test chạy với race detector để kiểm tra việc điều phối Go; tính nguyên tử phân tán đến từ Lua/Redis chứ không đến từ race detector.

### Một đoạn code để nhìn rõ cơ chế

Đoạn dưới được trích từ lời giải của session này. Các type, imports và tests đầy đủ nằm trong [BAI-HOC.md](BAI-HOC.md#solutions); đây không phải một chương trình độc lập.

```go
func (s *Store) Logout(ctx context.Context, id string) error {
	return s.R.Del(ctx, "session:"+id).Err()
}
```

Đây là thao tác logout trong cùng implementation. Hãy đọc thêm Refresh trong lời giải: nếu refresh đang chạy đồng thời với logout, nó không được ghi lại session đã xóa. Lease và compare-and-set giải quyết cuộc đua đó; chỉ DEL riêng lẻ chưa chứng minh toàn bộ flow an toàn.

## 5. Why & Trade-offs

Local logout có hiệu lực đối với đường request kiểm tra Redis. Nó không tự thu hồi access token đã được cấp cho một hệ thống khác, không logout toàn bộ phiên SSO Keycloak và không xử lý back-channel logout của IdP. Sản phẩm hiện tại có epochs/fence và logout-token validation rộng hơn; xem `modules/infra/user/internal/session/service.go` cùng các test epochs để hiểu lớp tiếp theo.

TTL lease cần lớn hơn timeout token exchange trong điều kiện bình thường. Lab dùng 10 giây lease và 5 giây request timeout; callback thử nghiệm vẫn có thể bị dừng lâu để chứng minh CAS bảo vệ khi lease mất. Không dùng `SET` vô điều kiện sau refresh và không retry mù token rotation khi chưa biết kết quả của lần trước.

<a id="exercises"></a>

## 6. Phạm vi triển khai và tiêu chí nghiệm thu

Theo dõi phần thiết kế cùng hướng dẫn triển khai ở mục 7; tự làm lại là tùy chọn. Khi copy code, dùng đúng tên file; mỗi buổi có module riêng để không ghi đè bài trước.

1. Vẽ timeline hai replica cùng thấy refresh token cũ; chỉ rõ vì sao mutex process không đủ.
2. Implement SetNX owner lease và unlock có kiểm tra owner bằng Lua.
3. Dừng provider callback bằng channel, gọi logout từ replica thứ hai rồi cho callback trả về. Session không được hồi sinh.
4. Làm lease hết hạn trước khi callback xong. CAS phải từ chối kết quả cũ.
5. Giữ mọi điều kiện ổn định để kiểm tra token mới thực sự được ghi. Chạy race detector và giải thích phần race detector không chứng minh được.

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
module example.com/learn/identity028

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

#### `refresh.go`

```go
package lab

import (
	"context"
	"errors"
	"github.com/redis/go-redis/v9"
	"time"
)

var ErrBusy = errors.New("refresh in progress")
var ErrRevoked = errors.New("session revoked or refresh lease lost")
var finish = redis.NewScript(`
if redis.call('GET',KEYS[2]) ~= ARGV[1] then return 0 end
if redis.call('GET',KEYS[1]) ~= ARGV[2] then return 0 end
local ttl=redis.call('PTTL',KEYS[1]); if ttl <= 0 then return 0 end
redis.call('SET',KEYS[1],ARGV[3],'PX',ttl)
return 1`)
var unlock = redis.NewScript(`if redis.call('GET',KEYS[1]) == ARGV[1] then return redis.call('DEL',KEYS[1]) end return 0`)

// No automatic retry of a rotating refresh token after an uncertain network response.
func (s *Store) Refresh(ctx context.Context, id string, exchange func(context.Context, Session) (Session, error)) (Session, error) {
	owner, e := NewID()
	if e != nil {
		return Session{}, e
	}
	lock := "refresh:" + id
	ok, e := s.R.SetNX(ctx, lock, owner, 10*time.Second).Result()
	if e != nil {
		return Session{}, e
	}
	if !ok {
		return Session{}, ErrBusy
	}
	defer func() {
		cleanup, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		_ = unlock.Run(cleanup, s.R, []string{lock}, owner).Err()
	}()
	raw, e := s.R.Get(ctx, "session:"+id).Bytes()
	if e != nil {
		return Session{}, e
	}
	old, e := s.decode(id, raw)
	if e != nil {
		return Session{}, e
	}
	if !time.Now().Before(old.ExpiresAt) {
		return Session{}, ErrRevoked
	}
	bounded, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	next, e := exchange(bounded, old)
	if e != nil {
		_ = s.Logout(ctx, id)
		return Session{}, e
	}
	// Refresh cannot move the principal or extend the absolute session lifetime.
	if next.Subject != old.Subject || next.Tenant != old.Tenant {
		return Session{}, ErrRevoked
	}
	next.ExpiresAt = old.ExpiresAt
	encoded, e := s.encode(id, next)
	if e != nil {
		return Session{}, e
	}
	n, e := finish.Run(ctx, s.R, []string{"session:" + id, lock}, owner, raw, encoded).Int()
	if e != nil {
		return Session{}, e
	}
	if n != 1 {
		return Session{}, ErrRevoked
	}
	return next, nil
}
```

#### `refresh_test.go`

```go
package lab

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestReplicaRefreshLogoutAndLease(t *testing.T) {
	s, m := fixture(t)
	ctx := context.Background()
	v := Session{Subject: "u", Tenant: "t", RefreshToken: "old", ExpiresAt: time.Now().Add(time.Hour)}
	for _, mode := range []string{"logout", "lease", "success"} {
		t.Run(mode, func(t *testing.T) {
			id, e := s.Create(ctx, v)
			if e != nil {
				t.Fatal(e)
			}
			started := make(chan struct{})
			resume := make(chan struct{})
			done := make(chan error, 1)
			go func() {
				_, e := s.Refresh(ctx, id, func(ctx context.Context, old Session) (Session, error) {
					close(started)
					<-resume
					old.RefreshToken = "rotated"
					return old, nil
				})
				done <- e
			}()
			<-started
			replica, _ := NewStore(s.R, []byte("01234567890123456789012345678901"))
			if _, e = replica.Refresh(ctx, id, func(context.Context, Session) (Session, error) {
				t.Error("duplicate provider call")
				return Session{}, nil
			}); !errors.Is(e, ErrBusy) {
				t.Fatal(e)
			}
			switch mode {
			case "logout":
				if e = replica.Logout(ctx, id); e != nil {
					t.Fatal(e)
				}
			case "lease":
				m.FastForward(11 * time.Second)
			}
			close(resume)
			e = <-done
			if mode == "success" {
				got, x := replica.Get(ctx, id)
				if e != nil || x != nil || got.RefreshToken != "rotated" {
					t.Fatal(got, e, x)
				}
			} else if !errors.Is(e, ErrRevoked) {
				t.Fatal("resurrection", e)
			}
		})
	}
}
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
--- PASS: TestReplicaRefreshLogoutAndLease (0.01s)
--- PASS: TestEncryptedRedisSession (0.00s)
PASS
ok  	example.com/learn/identity028	1.028s
```

HTTP fixture và miniredis cần quyền mở listener cục bộ. Suite này không chứng minh deploy Envoy, Keycloak, Authorino hoặc PostgreSQL cluster đã chạy thành công.

<!-- END SOLUTIONS -->

</details>
