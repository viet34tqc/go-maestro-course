# Buổi 025 — OAuth2, OpenID Connect và Keycloak: đăng nhập có bằng chứng

> **Mốc auth 09/12/2026:** develop đã merge `0e676212` (MR !630). Envoy vẫn giữ; user service ext_authz thay Authorino/k3s. Đọc [thay đổi, lý do và trade-offs](../../THAY-DOI-AUTH-AUTHORINO-K3S.md). Code lab dưới đây giữ nguyên để học cơ chế; không phải bản sao cấu hình production mới.

> **Đặt bài này vào hệ thống:** [business/actors](../../hieu-he-thong/01-business.md) · [system context](../../hieu-he-thong/02-system-context.md) · [identity và ownership](../../hieu-he-thong/04-domain-data.md) · [hai loại session](../../hieu-he-thong/05-write-flow.md). Các bài này nối actor, kết quả nghiệp vụ và flow thực tế trước khi đi sâu kỹ thuật.

[Epic: E04 — Danh tính và phân quyền](../../epics/04-danh-tinh-va-phan-quyen.md) · [Đề bài dự án](../../DE-BAI-DU-AN.md) · [Session trước](../024/BAI-HOC.md) · [Session tiếp](../026/BAI-HOC.md)

## 0. Từ requirement đến bước triển khai này

**Yêu cầu đang giải quyết:** Người dùng đăng nhập bằng hệ thống danh tính có sẵn.

**Người hướng dẫn phân tích:** Callback phải gắn đúng login attempt và token phải dành cho ứng dụng; redirect thành công chưa chứng minh identity.

**Quyết định và trade-off:** Tự quản mật khẩu tăng trách nhiệm bảo mật; OIDC dùng IdP nhưng cần protocol state/nonce/PKCE và cấu hình tin cậy.

**Plan của bước này:** Discovery/config → tạo login attempt → redirect → nhận callback → kiểm state/nonce và token → dọn pending state.

**Nghiệm thu và điều cần quan sát:** Callback giả/replay hoặc sai issuer không tạo session; fake IdP test khác với login Keycloak thật.

Bạn có thể đọc hướng dẫn và code ngay tại [mục 7](#solutions), cùng tests ở phần ví dụ. Mục 6 là phạm vi triển khai để theo dõi, không yêu cầu tự giải trước. Các quyết định mẫu ở đây phục vụ bản học; contract và chính sách production cần đối chiếu riêng.


## 1. Learning objectives

Sau buổi này, bạn giải thích được vì sao OAuth2 authorization code không tự chứng minh người dùng là ai, còn OIDC bổ sung ID token để client xác thực phiên đăng nhập. Bạn dựng được authorization URL bằng `oauth2.Config`, dùng S256 PKCE, lưu state một lần và kiểm tra nonce sau khi thư viện xác minh ID token. Bạn cũng phân biệt được test protocol với đăng nhập qua một Keycloak đang chạy.

## 2. Fundamental concepts

Có ba bên tham gia: browser, ứng dụng gateway đóng vai trò OIDC client, và Identity Provider. Browser giữ cookie liên kết với một lần đăng nhập; server giữ state, nonce và PKCE verifier. State chống việc ghép callback của người khác vào browser hiện tại. Nonce liên kết ID token với lần đăng nhập. PKCE chứng minh bên đổi authorization code cũng là bên đã tạo verifier khi bắt đầu flow. Ba giá trị giải quyết ba quan hệ khác nhau; dùng chung một chuỗi cho cả ba làm mất tính độc lập cần thiết.

OIDC discovery lấy authorization endpoint, token endpoint và JWKS từ issuer đã cấu hình. Callback không được tự chọn issuer qua query parameter. `oidc.IDTokenVerifier.Verify` kiểm tra signature, issuer, audience và expiry; thư viện không tự biết nonce nào server đã lưu, nên ứng dụng vẫn phải so sánh nonce. ID token có audience là web client; không đem nó làm API bearer token cho một audience khác.

Trong Maestro hiện tại, `modules/infra/user/internal/oidcclient/client.go` dùng go-oidc và oauth2 theo đúng ranh giới này. `internal/session/service.go` lưu login transaction và lấy tenant từ transaction khi hoàn tất login. Lab dưới đây giữ phần cốt lõi đó nhưng chưa mang toàn bộ cấu hình nhiều realm vào buổi đầu.

## 3. Mental model

Hãy hình dung callback như một phiếu nhận đồ có số giao dịch, chứ không phải một giấy chứng nhận danh tính. Server phải tìm lại giao dịch của đúng browser, hủy quyền sử dụng lần thứ hai, đổi code bằng verifier của giao dịch đó, rồi xác minh ID token và nonce. Chỉ sau tất cả bước này mới được tạo session.

`Attempts` dùng mutex để bạn nhìn rõ thao tác consume là nguyên tử trong một process. Nó là bước học trung gian: nhiều replica không chia sẻ map, process restart làm mất giao dịch và chương trình chưa giới hạn tổng số login pending. Ở buổi 032, cùng hợp đồng này được chuyển sang Redis với TTL, mã hóa và compare-and-delete. Đừng triển khai map này như kho đăng nhập của cluster.

## 4. Worked examples

Lấy browser ID từ cookie ngẫu nhiên `Secure`, `HttpOnly`, `SameSite=Lax`, sau đó gọi `Start`, `LoginURL` và redirect browser. Khi callback đến, gọi `Consume` với state và browser ID trước `ExchangeVerified`. Nếu đổi code thất bại, giao dịch đã dùng vẫn bị hủy; người dùng bắt đầu lại flow. Đây là lựa chọn ưu tiên chống replay hơn là cố dùng lại authorization code một lần.

Các test trong lời giải chạy một token endpoint và một JWKS endpoint bằng `httptest`, tạo RSA key fixture rồi thực sự ký ID token. Test xác minh authorization parameters, code verifier được gửi đi, nonce sai bị từ chối và state không thể dùng lại. Fixture token không phải token của Keycloak thật. Constructor discovery không bị thay bằng hàm luôn trả thành công: bài kiểm tra live discovery được tách thành recipe ở milestone 032.

### Một đoạn code để nhìn rõ cơ chế

Đoạn dưới được trích từ lời giải của session này. Các type, imports và tests đầy đủ nằm trong [BAI-HOC.md](BAI-HOC.md#solutions); đây không phải một chương trình độc lập.

```go
func (b *OIDCBoundary) LoginURL(state, nonce, pkceVerifier string) (string, error) {
	if state == "" || nonce == "" || len(pkceVerifier) < 43 || len(pkceVerifier) > 128 {
		return "", errors.New("valid login attempt required")
	}
	return b.Config.AuthCodeURL(state, oauth2.S256ChallengeOption(pkceVerifier), oidc.Nonce(nonce)), nil
}
```

State, nonce và PKCE verifier được đưa vào các tham số khác nhau. Khi callback quay lại, server cần tìm đúng transaction đã lưu; không chỉ kiểm tra callback có code.

## 5. Why & Trade-offs

Sử dụng thư viện tránh việc tự viết thuật toán JWT hoặc quy trình token exchange. Đổi lại, bạn phải hiểu phần mà thư viện không thể quyết định thay ứng dụng: browser binding, tenant, redirect URL được phép và nơi lưu transaction. Client secret, nếu dùng confidential client, nằm ở server; PKCE vẫn có giá trị bổ sung.

Lab kiểm tra HTTPS cho issuer và callback để tránh vô tình gửi code hoặc credential qua HTTP. Test dùng endpoint HTTP cục bộ chỉ khi tự dựng `OIDCBoundary` với fixture đã biết. Không nới validation production để làm test thuận tiện. Ở môi trường live, cấu hình TLS và trust CA đúng cách thay vì tắt xác minh certificate.

<a id="exercises"></a>

## 6. Phạm vi triển khai và tiêu chí nghiệm thu

Theo dõi phần thiết kế cùng hướng dẫn triển khai ở mục 7; tự làm lại là tùy chọn. Khi copy code, dùng đúng tên file; mỗi buổi có module riêng để không ghi đè bài trước.

1. Vẽ sequence diagram browser, gateway và Keycloak, đánh dấu nơi tạo state/nonce/verifier và nơi giữ từng giá trị.
2. Tạo module từ lời giải rồi viết lại LoginURL bằng oauth2; không tự nối URL query bằng chuỗi.
3. Chạy test trước khi xem cách Consume xử lý replay. Bổ sung test browser sai, hết TTL và callback dùng lần hai.
4. Dùng token endpoint fixture để quan sát code_verifier thật được POST. Đổi nonce trong token đã ký và bảo đảm không trả token về caller.
5. Giải thích vì sao test fixture không chứng minh cấu hình client/realm của Keycloak thật đúng.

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
module example.com/learn/identity025

go 1.25.7

require (
	github.com/coreos/go-oidc/v3 v3.20.0
	golang.org/x/oauth2 v0.36.0
)

require github.com/go-jose/go-jose/v4 v4.1.4

require (
	github.com/davecgh/go-spew v1.1.2-0.20180830191138-d8f796af33cc
	github.com/pmezard/go-difflib v1.0.1-0.20181226105442-5d4384ee4fb2
	go.opentelemetry.io/otel/sdk/metric v1.45.0
	google.golang.org/genproto/googleapis/api v0.0.0-20260825221802-da73d73af1c5
	google.golang.org/genproto/googleapis/rpc v0.0.0-20260825221802-da73d73af1c5
)
```

#### `attempt.go`

```go
package lab

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"golang.org/x/oauth2"
	"sync"
	"time"
)

type Attempt struct {
	State, Nonce, Verifier, Browser string
	Expires                         time.Time
}
type Attempts struct {
	mu      sync.Mutex
	records map[string]Attempt
}

func Random() string {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err)
	}
	return base64.RawURLEncoding.EncodeToString(b[:])
}
func (a *Attempts) Start(browser string, now time.Time) (Attempt, error) {
	if browser == "" {
		return Attempt{}, errors.New("browser binding required")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.records == nil {
		a.records = map[string]Attempt{}
	}
	for k, v := range a.records {
		if !now.Before(v.Expires) {
			delete(a.records, k)
		}
	}
	v := Attempt{Random(), Random(), oauth2.GenerateVerifier(), browser, now.Add(5 * time.Minute)}
	a.records[v.State] = v
	return v, nil
}
func (a *Attempts) Consume(state, browser string, now time.Time) (Attempt, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	v, ok := a.records[state]
	if !ok || browser == "" || v.Browser != browser || !now.Before(v.Expires) {
		return Attempt{}, errors.New("invalid callback state")
	}
	delete(a.records, state)
	return v, nil
}
```

#### `attempt_test.go`

```go
package lab

import (
	"testing"
	"time"
)

func TestOneUseBrowserBoundState(t *testing.T) {
	a := new(Attempts)
	now := time.Now()
	v, e := a.Start("browser-a", now)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = a.Consume(v.State, "browser-b", now); e == nil {
		t.Fatal("wrong browser")
	}
	if _, e = a.Consume(v.State, "browser-a", now); e != nil {
		t.Fatal(e)
	}
	if _, e = a.Consume(v.State, "browser-a", now); e == nil {
		t.Fatal("replay")
	}
	v, _ = a.Start("browser-a", now)
	if _, e = a.Consume(v.State, "browser-a", now.Add(6*time.Minute)); e == nil {
		t.Fatal("expired")
	}
}
```

#### `exchange_test.go`

```go
package lab

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"github.com/coreos/go-oidc/v3/oidc"
	jose "github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
	"golang.org/x/oauth2"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestExchangeVerifiesNonce(t *testing.T) {
	key, e := rsa.GenerateKey(rand.Reader, 2048)
	if e != nil {
		t.Fatal(e)
	}
	signer, e := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: jose.JSONWebKey{Key: key, KeyID: "fixture"}}, nil)
	if e != nil {
		t.Fatal(e)
	}
	pkce := oauth2.GenerateVerifier()
	nonce := "fixture-nonce"
	mux := http.NewServeMux()
	mux.HandleFunc("/jwks", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(jose.JSONWebKeySet{Keys: []jose.JSONWebKey{{Key: &key.PublicKey, KeyID: "fixture", Use: "sig", Algorithm: "RS256"}}})
	})
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		if e := r.ParseForm(); e != nil {
			t.Error(e)
		}
		if r.Form.Get("code_verifier") != pkce || r.Form.Get("grant_type") != "authorization_code" {
			http.Error(w, "invalid grant", 400)
			return
		}
		raw, e := jwt.Signed(signer).Claims(jwt.Claims{Issuer: "https://issuer.test", Subject: "u", Audience: jwt.Audience{"course"}, Expiry: jwt.NewNumericDate(time.Now().Add(time.Hour))}).Claims(map[string]any{"nonce": nonce}).Serialize()
		if e != nil {
			t.Error(e)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"access_token": "fixture-access", "token_type": "Bearer", "expires_in": 3600, "id_token": raw})
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	ctx := context.Background()
	b := &OIDCBoundary{Config: oauth2.Config{ClientID: "course", Endpoint: oauth2.Endpoint{TokenURL: srv.URL + "/token", AuthStyle: oauth2.AuthStyleInParams}}, Verifier: oidc.NewVerifier("https://issuer.test", oidc.NewRemoteKeySet(ctx, srv.URL+"/jwks"), &oidc.Config{ClientID: "course"})}
	if tokens, id, e := b.ExchangeVerified(ctx, "fixture-code", pkce, nonce); e != nil || tokens == nil || id.Subject != "u" {
		t.Fatal(tokens, id, e)
	}
	if tokens, id, e := b.ExchangeVerified(ctx, "fixture-code", pkce, "different-nonce"); e == nil || tokens != nil || id != nil {
		t.Fatal("nonce mismatch accepted")
	}
	if tokens, id, e := b.ExchangeVerified(ctx, "fixture-code", "wrong-verifier", nonce); e == nil || tokens != nil || id != nil {
		t.Fatal("invalid PKCE exchange accepted")
	}
}
```

#### `solution.go`

```go
package lab

import (
	"context"
	"crypto/subtle"
	"errors"
	"net/url"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

// OIDCInputs are server configuration, never arbitrary callback query parameters.
type OIDCInputs struct{ Issuer, ClientID, ClientSecret, RedirectURL string }

type OIDCBoundary struct {
	Config   oauth2.Config
	Verifier *oidc.IDTokenVerifier
}

// NewOIDCBoundary performs provider discovery using the official library.
// This constructor contacts the configured issuer; tests do not run live discovery.
func NewOIDCBoundary(ctx context.Context, in OIDCInputs) (*OIDCBoundary, error) {
	for _, raw := range []string{in.Issuer, in.RedirectURL} {
		u, err := url.Parse(raw)
		if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || u.Fragment != "" {
			return nil, errors.New("HTTPS issuer and registered callback required")
		}
	}
	if in.ClientID == "" {
		return nil, errors.New("client ID required")
	}
	provider, err := oidc.NewProvider(ctx, in.Issuer)
	if err != nil {
		return nil, errors.New("provider discovery failed")
	}
	return &OIDCBoundary{
		Config:   oauth2.Config{ClientID: in.ClientID, ClientSecret: in.ClientSecret, RedirectURL: in.RedirectURL, Endpoint: provider.Endpoint(), Scopes: []string{oidc.ScopeOpenID, "profile"}},
		Verifier: provider.Verifier(&oidc.Config{ClientID: in.ClientID}),
	}, nil
}

// LoginURL requires cryptographically random state/nonce and oauth2.GenerateVerifier().
// Caller persists a TTL-bounded, one-use record bound to this browser before redirect.
func (b *OIDCBoundary) LoginURL(state, nonce, pkceVerifier string) (string, error) {
	if state == "" || nonce == "" || len(pkceVerifier) < 43 || len(pkceVerifier) > 128 {
		return "", errors.New("valid login attempt required")
	}
	return b.Config.AuthCodeURL(state, oauth2.S256ChallengeOption(pkceVerifier), oidc.Nonce(nonce)), nil
}

// ExchangeVerified runs only after atomic, browser-bound state consumption.
// It never establishes a session or returns tokens until ID-token verification succeeds.
func (b *OIDCBoundary) ExchangeVerified(ctx context.Context, code, pkceVerifier, expectedNonce string) (*oauth2.Token, *oidc.IDToken, error) {
	if b.Verifier == nil || code == "" || pkceVerifier == "" || expectedNonce == "" {
		return nil, nil, errors.New("verified callback inputs required")
	}
	tokens, err := b.Config.Exchange(ctx, code, oauth2.VerifierOption(pkceVerifier))
	if err != nil {
		return nil, nil, errors.New("token exchange failed")
	}
	rawIDToken, ok := tokens.Extra("id_token").(string)
	if !ok || rawIDToken == "" {
		return nil, nil, errors.New("ID token required")
	}
	idToken, err := b.Verifier.Verify(ctx, rawIDToken)
	if err != nil {
		return nil, nil, errors.New("ID token verification failed")
	}
	if subtle.ConstantTimeCompare([]byte(idToken.Nonce), []byte(expectedNonce)) != 1 {
		return nil, nil, errors.New("ID token nonce mismatch")
	}
	return tokens, idToken, nil
}
```

#### `solution_test.go`

```go
package lab

import (
	"context"
	"golang.org/x/oauth2"
	"net/url"
	"testing"
)

func TestOIDCInputsRejectBeforeNetwork(t *testing.T) {
	for _, in := range []OIDCInputs{{Issuer: "http://issuer.test", RedirectURL: "https://api.test/callback", ClientID: "course"}, {Issuer: "https://issuer.test", RedirectURL: "https://api.test/callback"}} {
		if _, err := NewOIDCBoundary(context.Background(), in); err == nil {
			t.Fatal("unsafe configuration accepted")
		}
	}
	b := &OIDCBoundary{}
	if token, id, err := b.ExchangeVerified(context.Background(), "code", "verifier", ""); err == nil || token != nil || id != nil {
		t.Fatal("invalid callback accepted")
	}
}
func TestOIDCAuthorizationParameters(t *testing.T) {
	b := &OIDCBoundary{Config: oauth2.Config{ClientID: "course", RedirectURL: "https://api.test/callback", Endpoint: oauth2.Endpoint{AuthURL: "https://issuer.test/auth"}, Scopes: []string{"openid"}}}
	pkce := oauth2.GenerateVerifier()
	raw, err := b.LoginURL("random-state", "random-nonce", pkce)
	if err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	if q.Get("response_type") != "code" || q.Get("code_challenge_method") != "S256" || q.Get("code_challenge") != oauth2.S256ChallengeFromVerifier(pkce) || q.Get("nonce") != "random-nonce" || q.Get("state") != "random-state" {
		t.Fatal(q)
	}
	if _, err = b.LoginURL("", "nonce", pkce); err == nil {
		t.Fatal("missing state")
	}
}
```

### Chạy và đọc kết quả

```sh
go mod tidy
go test -race -v ./...
```

`go.sum` được Go tạo từ các dependency đã pin; giữ file đó cùng module của bạn. Không cần một phiên bản CLI Goose riêng vì code gọi provider API của Goose.

`Attempts` là kho một process để học consume. Bản Redis nhiều replica nằm trong buổi 032. Test Exchange dùng endpoint fixture và JWT RSA thực sự được ký/verify; chưa chạy một realm Keycloak live.

### Bằng chứng kiểm tra bản lời giải

Trong lần biên soạn, source trên được extract sang module tạm và chạy race-enabled Go tests. Go toolchain là 1.26.5; module khai báo baseline Go 1.25.7. Một số command/package có thể cần Go tối thiểu theo dependency đã pin.

```text
--- PASS: TestOneUseBrowserBoundState (0.00s)
--- PASS: TestExchangeVerifiesNonce (0.02s)
--- PASS: TestOIDCInputsRejectBeforeNetwork (0.00s)
--- PASS: TestOIDCAuthorizationParameters (0.00s)
PASS
ok  	example.com/learn/identity025	1.036s
```

HTTP fixture và miniredis cần quyền mở listener cục bộ. Suite này không chứng minh deploy Envoy, Keycloak, Authorino hoặc PostgreSQL cluster đã chạy thành công.

<!-- END SOLUTIONS -->

</details>
