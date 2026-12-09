# Buổi 026 — JWT verification và trusted principal: đọc claim chưa phải xác thực

> **Mốc auth 09/12/2026:** develop đã merge `0e676212` (MR !630). Envoy vẫn giữ; user service ext_authz thay Authorino/k3s. Đọc [thay đổi, lý do và trade-offs](../../THAY-DOI-AUTH-AUTHORINO-K3S.md). Code lab dưới đây giữ nguyên để học cơ chế; không phải bản sao cấu hình production mới.

> **Đặt bài này vào hệ thống:** [business/actors](../../hieu-he-thong/01-business.md) · [system context](../../hieu-he-thong/02-system-context.md) · [identity và ownership](../../hieu-he-thong/04-domain-data.md) · [hai loại session](../../hieu-he-thong/05-write-flow.md). Các bài này nối actor, kết quả nghiệp vụ và flow thực tế trước khi đi sâu kỹ thuật.

[Epic: E04 — Danh tính và phân quyền](../../epics/04-danh-tinh-va-phan-quyen.md) · [Đề bài dự án](../../DE-BAI-DU-AN.md) · [Session trước](../025/BAI-HOC.md) · [Session tiếp](../027/BAI-HOC.md)

## 0. Từ requirement đến bước triển khai này

**Yêu cầu đang giải quyết:** Backend chỉ tin claim sau khi credential được xác minh.

**Người hướng dẫn phân tích:** Decode JWT chỉ đọc dữ liệu do người gửi cung cấp; principal phải có issuer/audience/signature/time hợp lệ theo policy.

**Quyết định và trade-off:** Tự parse/verify rời rạc dễ thiếu kiểm tra; verifier theo thư viện/protocol thêm cấu hình và JWKS lifecycle nhưng boundary rõ.

**Plan của bước này:** Lấy issuer/audience tin cậy → verify token → kiểm claims bắt buộc → dựng principal → truyền qua context/metadata được bảo vệ.

**Nghiệm thu và điều cần quan sát:** Token sai/expired/wrong audience bị từ chối; ID token/access token/identity assertion không tự thay vai trò nhau.

Bạn có thể đọc hướng dẫn và code ngay tại [mục 7](#solutions), cùng tests ở phần ví dụ. Mục 6 là phạm vi triển khai để theo dõi, không yêu cầu tự giải trước. Các quyết định mẫu ở đây phục vụ bản học; contract và chính sách production cần đối chiếu riêng.


## 1. Learning objectives

Bạn xây dựng được một authenticator có issuer, audience và JWKS URL do server cấu hình. Bạn chứng minh bằng test rằng token sai chữ ký, issuer, audience, expiry hoặc thiếu tenant không tạo được principal. Bạn biết thời điểm có thể chuyển dữ liệu từ claim chưa tin cậy thành danh tính được các tầng sau sử dụng.

## 2. Fundamental concepts

JWT gồm header, payload và signature. Decode base64 chỉ cho phép đọc dữ liệu; nó không chứng minh dữ liệu đáng tin. Principal trong chương trình chỉ được tạo sau `Verify`. Với ví dụ này, thuật toán được giới hạn RS256, issuer phải khớp cấu hình, audience phải chứa `maestro-api`, và expiry phải còn hiệu lực.

JWKS là tập public key được lấy từ một địa chỉ tin cậy. Key rotation thay đổi tập key mà không thay private key vào gateway. Không lấy URL JWKS từ trường `jku` trong token rồi tự truy cập: kẻ gửi token khi đó có thể chọn cả key dùng để xác minh nó. Cache của RemoteKeySet giảm số lần truy cập; cần timeout và quan sát lỗi mạng khi chuyển sang IdP thật.

`sub` là danh tính trong một issuer, không phải khóa toàn cục cho mọi issuer. Trong ứng dụng nhiều realm, khóa thực tế thường là cặp issuer và subject hoặc user ID nội bộ đã ánh xạ. Tenant claim cũng chỉ có ý nghĩa khi issuer được phép phát hành danh tính cho tenant đó; buổi 032 kiểm tra tenant cấu hình trước khi tạo session.

Khi có nhiều realm, operator cấu hình allowlist issuer → verifier → tenant. RealmRouter trong lời giải chỉ chọn verifier từ mapping có sẵn rồi kiểm tra tenant claim khớp tenant được phép. Issuer hint chưa xác minh không được tạo discovery URL mới. Test bổ sung token ký đúng nhưng khẳng định tenant của realm khác và yêu cầu deny.

## 3. Mental model

Xem authenticator như cửa kiểm tra vé: nó chỉ nhận vé từ nhà phát hành đã đăng ký, dành cho đúng sự kiện và còn hạn. Sau cửa này, các tầng policy không còn phải tự đọc lại JWT. Chúng nhận một principal chuẩn hóa và quyết định principal có quyền làm gì.

Authentication không đồng nghĩa authorization. Token hợp lệ cho tenant-a vẫn không cho phép đọc tài nguyên tenant-b. Một role lạ trong token cũng không tự có quyền; policy chỉ cấp quyền cho tên role mà nó hiểu. Giữ hai quyết định tách biệt giúp bạn xác định lỗi là credential không hợp lệ hay quyền không đủ.

## 4. Worked examples

`TestRealJWTVerification` tạo một private RSA key mới trong mỗi lần chạy, xuất public key qua HTTP JWKS và ký JWT bằng go-jose. Trường hợp hợp lệ trả subject và tenant. Các trường hợp âm tính chỉ đổi một điều kiện mỗi lần để bạn biết chính xác hàng rào nào bị kiểm tra.

Trong ví dụ ký bằng key khác, issuer và audience vẫn đúng. Nếu chương trình chỉ đọc claim, test đó sẽ lọt; `IDTokenVerifier` thực sự kiểm tra chữ ký nên từ chối. Endpoint JWKS dùng `httptest` không kiểm tra cấu hình Keycloak, TLS ngoài mạng hay rotation của realm thật; nó kiểm tra đường đi HTTP, parse JWKS và xác minh crypto của thư viện.

### Một đoạn code để nhìn rõ cơ chế

Đoạn dưới được trích từ lời giải của session này. Các type, imports và tests đầy đủ nằm trong [BAI-HOC.md](BAI-HOC.md#solutions); đây không phải một chương trình độc lập.

```go
func (r RealmRouter) Verify(ctx context.Context, issuerHint, raw string) (Principal, error) {
	realm, ok := r[issuerHint]
	if !ok || realm.Authenticator == nil {
		return Principal{}, errors.New("issuer not allowed")
	}
	p, e := realm.Authenticator.Verify(ctx, raw)
	if e != nil {
		return Principal{}, e
	}
	if p.Tenant != realm.Tenant {
		return Principal{}, errors.New("issuer cannot assert this tenant")
	}
	return p, nil
}
```

Issuer hint chỉ được dùng để chọn trong allowlist cấu hình sẵn. Tenant lấy từ cấu hình của realm đã được xác minh, không lấy từ một header do client tự gửi.

## 5. Why & Trade-offs

go-oidc verifier được dùng ở đây cho fixture JWT có hình dạng OIDC với claim chuẩn; khi dùng API access token live, phải xác nhận IdP phát JWT tương thích, audience riêng cho API và claim tenant đúng hợp đồng. Opaque access token cần introspection, không thể ép đi qua verifier JWT này.

Cho phép hết hạn hoặc bỏ audience giúp demo dễ chạy nhưng làm sai trust boundary. Lời giải không bật các tùy chọn bỏ kiểm tra đó. Principal struct xuất ra thuận tiện cho bài học, nhưng trong code lớn bạn nên hạn chế constructor ở package authentication để các handler không tự gán claim chưa kiểm tra thành principal.

<a id="exercises"></a>

## 6. Phạm vi triển khai và tiêu chí nghiệm thu

Theo dõi phần thiết kế cùng hướng dẫn triển khai ở mục 7; tự làm lại là tùy chọn. Khi copy code, dùng đúng tên file; mỗi buổi có module riêng để không ghi đè bài trước.

1. Viết authenticator với issuer/audience/JWKS do constructor nhận; không nhận URL từ token header.
2. Tạo RSA fixture và public JWKS bằng go-jose; kiểm tra nhánh hợp lệ trước.
3. Thay lần lượt issuer, audience, expiry, tenant và signing key. Mỗi token phải bị từ chối ở đúng ranh giới.
4. Viết một handler thử đọc tenant từ principal thay vì X-Tenant-ID. Gửi cả JWT hợp lệ tenant-a và header tenant-b, giải thích giá trị nào được dùng.
5. Mô tả cách định danh subject khi có hai issuer cùng phát sub=u1.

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
module example.com/learn/identity026

go 1.25.7

require (
	github.com/coreos/go-oidc/v3 v3.20.0
	github.com/go-jose/go-jose/v4 v4.1.4
)

require golang.org/x/oauth2 v0.36.0 // indirect

require (
 google.golang.org/genproto/googleapis/rpc v0.0.0-20260825221802-da73d73af1c5
 google.golang.org/genproto/googleapis/api v0.0.0-20260825221802-da73d73af1c5
 github.com/davecgh/go-spew v1.1.2-0.20180830191138-d8f796af33cc
 github.com/pmezard/go-difflib v1.0.1-0.20181226105442-5d4384ee4fb2
 go.opentelemetry.io/otel/sdk/metric v1.45.0
)
```

#### `realms.go`

```go
package lab

import (
	"context"
	"errors"
)

// The map is provisioned by operators. An unverified issuer hint can only select an existing verifier.
type Realm struct {
	Tenant        string
	Authenticator *Authenticator
}
type RealmRouter map[string]Realm

func (r RealmRouter) Verify(ctx context.Context, issuerHint, raw string) (Principal, error) {
	realm, ok := r[issuerHint]
	if !ok || realm.Authenticator == nil {
		return Principal{}, errors.New("issuer not allowed")
	}
	p, e := realm.Authenticator.Verify(ctx, raw)
	if e != nil {
		return Principal{}, e
	}
	if p.Tenant != realm.Tenant {
		return Principal{}, errors.New("issuer cannot assert this tenant")
	}
	return p, nil
}
```

#### `solution.go`

```go
package lab

import (
	"context"
	"errors"
	"github.com/coreos/go-oidc/v3/oidc"
)

// Only a configured issuer/JWKS URL may construct this verifier. Never use a token's jku.
type Principal struct {
	Subject string   `json:"sub"`
	Tenant  string   `json:"tenant_id"`
	Roles   []string `json:"roles"`
}
type Authenticator struct{ v *oidc.IDTokenVerifier }

func NewAuthenticator(ctx context.Context, issuer, audience, jwks string) *Authenticator {
	return &Authenticator{oidc.NewVerifier(issuer, oidc.NewRemoteKeySet(ctx, jwks), &oidc.Config{ClientID: audience, SupportedSigningAlgs: []string{"RS256"}})}
}
func (a *Authenticator) Verify(ctx context.Context, raw string) (Principal, error) {
	token, err := a.v.Verify(ctx, raw)
	if err != nil {
		return Principal{}, err
	}
	var p Principal
	if err = token.Claims(&p); err != nil {
		return Principal{}, err
	}
	if p.Subject == "" || p.Tenant == "" {
		return Principal{}, errors.New("subject and tenant required")
	}
	return p, nil
}
```

#### `solution_test.go`

```go
package lab

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	jose "github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// Fresh local keys are test fixtures, unrelated to any live Keycloak realm.
func TestRealJWTVerification(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	public := jose.JSONWebKey{Key: &key.PublicKey, KeyID: "fixture", Algorithm: "RS256", Use: "sig"}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(jose.JSONWebKeySet{Keys: []jose.JSONWebKey{public}})
	}))
	defer srv.Close()
	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: jose.JSONWebKey{Key: key, KeyID: "fixture"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	a := NewAuthenticator(context.Background(), "https://issuer.test", "maestro-api", srv.URL)
	mint := func(issuer, aud string, expiry time.Time, tenant string) string {
		raw, e := jwt.Signed(signer).Claims(jwt.Claims{Issuer: issuer, Subject: "user-a", Audience: jwt.Audience{aud}, Expiry: jwt.NewNumericDate(expiry)}).Claims(map[string]any{"tenant_id": tenant, "roles": []string{"reader"}}).Serialize()
		if e != nil {
			t.Fatal(e)
		}
		return raw
	}
	good := mint("https://issuer.test", "maestro-api", time.Now().Add(time.Hour), "tenant-a")
	p, e := a.Verify(context.Background(), good)
	if e != nil || p.Subject != "user-a" || p.Tenant != "tenant-a" {
		t.Fatal(p, e)
	}
	router := RealmRouter{"https://issuer.test": Realm{Tenant: "tenant-a", Authenticator: a}}
	if _, e := router.Verify(context.Background(), "https://issuer.test", good); e != nil {
		t.Fatal(e)
	}
	if _, e := router.Verify(context.Background(), "https://unlisted.test", good); e == nil {
		t.Fatal("unlisted realm")
	}
	cross := mint("https://issuer.test", "maestro-api", time.Now().Add(time.Hour), "tenant-b")
	if _, e := router.Verify(context.Background(), "https://issuer.test", cross); e == nil {
		t.Fatal("realm asserted another tenant")
	}
	for _, raw := range []string{mint("https://evil.test", "maestro-api", time.Now().Add(time.Hour), "tenant-a"), mint("https://issuer.test", "other", time.Now().Add(time.Hour), "tenant-a"), mint("https://issuer.test", "maestro-api", time.Now().Add(-time.Hour), "tenant-a"), mint("https://issuer.test", "maestro-api", time.Now().Add(time.Hour), "")} {
		if _, e = a.Verify(context.Background(), raw); e == nil {
			t.Fatal("invalid token accepted")
		}
	}
	other, _ := rsa.GenerateKey(rand.Reader, 2048)
	badSigner, _ := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: other}, nil)
	bad, _ := jwt.Signed(badSigner).Claims(jwt.Claims{Issuer: "https://issuer.test", Subject: "u", Audience: jwt.Audience{"maestro-api"}, Expiry: jwt.NewNumericDate(time.Now().Add(time.Hour))}).Serialize()
	if _, e = a.Verify(context.Background(), bad); e == nil {
		t.Fatal("signature accepted")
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
--- PASS: TestRealJWTVerification (0.09s)
PASS
ok  	example.com/learn/identity026	1.107s
```

HTTP fixture và miniredis cần quyền mở listener cục bộ. Suite này không chứng minh deploy Envoy, Keycloak, Authorino hoặc PostgreSQL cluster đã chạy thành công.

<!-- END SOLUTIONS -->

</details>
