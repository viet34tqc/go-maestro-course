# Milestone 032 — identity, data và gateway gRPC/xDS

> **Mốc auth 09/12/2026:** develop đã merge `0e676212` (MR !630). Envoy vẫn giữ; user service ext_authz thay Authorino/k3s. Đọc [thay đổi, lý do và trade-offs](../../THAY-DOI-AUTH-AUTHORINO-K3S.md). Code lab dưới đây giữ nguyên để học cơ chế; không phải bản sao cấu hình production mới.

> Mỗi session hiện gộp vào một BAI-HOC.md. Khi lấy source tổng hợp từ session, mở **7. Solutions** và chỉ chép các code blocks có tên file trong phần đó; không chép code mẫu hoặc starter của phần Exercises. Source nằm trực tiếp trong milestone hoặc snapshot thì chép theo hướng dẫn của chính tài liệu ấy.

Mốc này thay fixture tenant của buổi 024 bằng session được xác minh, giữ API `course.v1.DeviceService/GetDevice` và `GET /v1/devices/{device_id}`, rồi đưa dữ liệu qua PostgreSQL theo tenant. Đây là một chương trình Go ghép thật các dependency của 025–031 vào transport; phiên bản runtime live vẫn cần bạn chủ động chạy PostgreSQL, Redis, Envoy và, nếu chọn login thật, Keycloak.

## Bố trí workspace và hợp đồng lắp ghép

```text
workspace/
  foundation/            # module foundation hoàn chỉnh của 001–016
  transport-foundation/  # module bridge trong MILESTONE-TRANSPORT.md buổi 024
  transport/             # toàn bộ source buổi 024, gồm pb/ và api/course.pb
  identity/              # mọi file từ các code block có tên file của LOI-GIAI.md buổi 032
    go.mod
    cmd/gateway/main.go
    cmd/fixture/main.go
    configs/envoy.yaml
    configs/course-realm.json
    migrations/00001_schema.sql
    migrations/00002_expand_display_name.sql
```

`go.mod` của identity có `replace example.com/learn/maestro-transport => ../transport`. Đây là đường dẫn tương đối với module identity; không giữ đường `/tmp` của máy người biên soạn. Hai replace còn lại trỏ example.com/learn/maestro-gateway → ../foundation và example.com/learn/transport-foundation → ../transport-foundation. Go không kế thừa replace từ module phụ thuộc, nên cả ba replace phải có trong go.mod của identity. Cả command và snapshot test dùng generated protobuf thật từ sibling transport. Không extract đồng thời cả buổi 025–031 vào cùng thư mục identity vì các buổi độc lập có tên hàm trùng nhau; chỉ extract bản tổng hợp 032.

Luồng xác thực browser dùng cookie `__Host-Http-course-session`. Cookie chỉ chứa ID ngẫu nhiên. State/nonce/verifier pending và refresh token nằm trong Redis, được mã hóa bằng AEAD. Request API đi qua ext_authz trước transcoder; Authorizer lấy principal từ cookie/Redis, tra resource bằng tenant của principal và quyết định policy. Trên allow, nó ghi đè user, tenant, roles và internal token. Backend cần internal token và đúng một giá trị tenant/user trước khi interceptor transport đưa tenant vào context.

| Bề mặt | Địa chỉ mặc định | Vai trò |
| --- | --- | --- |
| User routes HTTPS | 127.0.0.1:18444 | Login, callback, session CSRF, refresh, logout |
| Envoy business HTTPS | 127.0.0.1:18445 | ext_authz → grpc_json_transcoder → backend |
| Authorization gRPC | 127.0.0.1:19091 | Envoy Check API |
| Business gRPC | 127.0.0.1:19090 | DeviceServer có trusted-hop interceptor |
| xDS gRPC | 127.0.0.1:18000 | LDS/CDS thực, node course-envoy |
| Envoy admin | 127.0.0.1:19000 | Quan sát config/ACK ở môi trường lab |
| Redis | 127.0.0.1:16379 | Server-side session và login transaction |
| PostgreSQL | 127.0.0.1:15432 | Tenant, device, migrations, idempotency/outbox |
| Keycloak HTTPS tùy chọn | localhost:18443 | Realm course, authorization code + PKCE |

Dừng cmd/control và cmd/backend của buổi 024 trước khi chạy cmd/gateway: command mới tự chạy cả xDS, authorization và backend. Không chạy song song hai profile dùng cùng các port. Bootstrap Envoy chỉ chỉ đến xDS; các HTTP filter bảo vệ nằm trong listener protobuf được `SecureSnapshot` gửi qua LDS, nên không có tình trạng sửa bootstrap nhưng listener động vẫn dùng tenant fixture.

## Chuẩn bị dependency chủ động

Các username/password ở compose và realm JSON đều là fixture phát triển công khai. Không lấy dữ liệu từ .env hay Secret của cluster thật. Compose này không được tự khởi động bởi test. Tag image được pin để bài đọc rõ ràng, không được hiểu là tag mới nhất hoặc đã kiểm chứng deploy trên mọi máy.

Từ thư mục identity, tạo certificate phát triển ngắn hạn cho localhost. Chỉ dùng private key này trong lab của bạn:

```sh
mkdir -p configs
openssl req -x509 -newkey rsa:2048 -nodes -days 2 \
  -keyout configs/dev.key -out configs/dev.crt \
  -subj '/CN=localhost' \
  -addext 'subjectAltName=DNS:localhost,IP:127.0.0.1' \
  -addext 'basicConstraints=critical,CA:TRUE'
docker compose up -d postgres redis
export COURSE_DATABASE_DSN='postgres://course:course-dev-only@127.0.0.1:15432/course?sslmode=disable'
export COURSE_SESSION_KEY='01234567890123456789012345678901'
export COURSE_BOUNDARY_TOKEN='course-development-boundary-token-32bytes'
go mod tidy
go test -race -v ./...
```

`COURSE_SESSION_KEY` ở đây là raw string đúng 32 byte, không phải hex hoặc base64. Cipher key và boundary token ví dụ là fixture công khai; trong môi trường có dữ liệu thật phải cấp key riêng và quản trị vòng đời riêng. Không dùng DSN của môi trường thật: các test migration tạo bảng và ghi dữ liệu.

Nếu chưa có database, bỏ biến DSN và chỉ chạy test. Bạn sẽ thấy Skip cho SQL; không được ghi nhận bước PostgreSQL đã đạt. Khi có DSN, test thực gọi pgx, Goose, GORM và PostgreSQL, không thay bằng fake database.

## Chạy profile fixture để kiểm tra session → Envoy → gRPC → SQL

Mở terminal trong identity và chạy command. Khi chưa cấu hình issuer, `/auth/login` trả 503 rõ ràng; không có handler login giả tự cấp quyền.

```sh
go run ./cmd/gateway
```

Trong terminal thứ hai, cùng thư mục và cùng các biến môi trường, chạy Envoy native để relative certificate path trỏ đúng thư mục configs:

```sh
envoy -c configs/envoy.yaml --log-level info
```

Terminal thứ ba tạo một server session fixture có chủ ý. Đây là công cụ lab ghi session trực tiếp vào Redis, hoàn toàn không phải bằng chứng login Keycloak:

```sh
COURSE_FIXTURE=local-only go run ./cmd/fixture > cookie.txt
curl --cacert configs/dev.crt -H "Cookie: $(cat cookie.txt)" \
  https://localhost:18445/v1/devices/1
```

Kết quả thành công phải thuộc tenant-a và device 1. Backend tra device từ PostgreSQL đã được command provision; nó không trả lại một tên hardcode trong handler. Adapter SQL đặt display_name từ d.Name; revision giữ zero/default vì model SQL chưa có revision, online vẫn absent vì schema chưa lưu trạng thái đó. Không tự chế giá trị version hoặc online chỉ để response trông đầy đủ.

Chạy các nhánh âm tính bằng cùng runtime:

```sh
curl --cacert configs/dev.crt -i https://localhost:18445/v1/devices/1
curl --cacert configs/dev.crt -H "Cookie: $(cat cookie.txt)" \
  -H 'X-Tenant-ID: tenant-b' https://localhost:18445/v1/devices/1
curl --cacert configs/dev.crt -i -X PATCH -H "Cookie: $(cat cookie.txt)" \
  https://localhost:18445/v1/devices/1
COURSE_FIXTURE=local-only COURSE_FIXTURE_TENANT=tenant-b \
  go run ./cmd/fixture > other-cookie.txt
curl --cacert configs/dev.crt -i -H "Cookie: $(cat other-cookie.txt)" \
  https://localhost:18445/v1/devices/1
```

Thiếu cookie phải deny. Header tenant-b giả trên session tenant-a vẫn đọc tenant-a vì ext_authz overwrite header. PATCH của reader phải deny trước khi đến backend không có RPC PATCH. Session fixture tenant-b không có resource tương ứng trong SQL nên phải deny. Đừng kiểm tra bằng cách mở backend gRPC trực tiếp rồi gắn tenant header: backend yêu cầu internal boundary token và request thiếu nó phải Unauthenticated.

Kiểm tra CSRF và logout local. `/auth/session` trả CSRF token từ server session với Cache-Control no-store. Fixture có giá trị CSRF công khai dưới đây để smoke không cần jq:

```sh
curl --cacert configs/dev.crt -H "Cookie: $(cat cookie.txt)" \
  https://localhost:18444/auth/session
curl --cacert configs/dev.crt -i -X POST -H "Cookie: $(cat cookie.txt)" \
  -H 'Origin: https://localhost:18445' https://localhost:18444/auth/logout
curl --cacert configs/dev.crt -i -X POST -H "Cookie: $(cat cookie.txt)" \
  -H 'Origin: https://localhost:18445' -H 'X-CSRF-Token: course-local-fixture-csrf' \
  https://localhost:18444/auth/logout
curl --cacert configs/dev.crt -i -H "Cookie: $(cat cookie.txt)" \
  https://localhost:18445/v1/devices/1
```

Lần logout thiếu CSRF phải 403; lần đủ bằng chứng phải 204; giữ nguyên cookie cũ để gọi GET sau đó vẫn phải deny. Cách giữ cookie cũ này kiểm tra server revocation, không chỉ kiểm tra browser xóa cookie. Xóa các file cookie fixture khi xong lab.

## Profile tích lũy giữ provider AO/CC và cache của foundation

Command có mode thực đã compile cho đường nghiệp vụ cũ, không cần sửa lại source backend:

```sh
export COURSE_BACKEND_MODE=foundation
export AO_URL='http://127.0.0.1:18081'
export CC_URL='http://127.0.0.1:18082'
go run ./cmd/gateway
```

Hai URL trỏ provider fixture của foundation, không phải URL gateway gọi ngược chính nó. Cần khởi động provider fixture của foundation theo milestone trước đó và bảo đảm nó phục vụ device 1. NewHTTPProvider dùng schema AO/CC thật của foundation; NewService giữ cache theo tenant/provider với TTL và fetch timeout. Lookup hook là `(ctx, deviceID, tenantID)`, sau đó bridge gọi `Service.Get(ctx, tenantID, deviceID)` và ánh xạ display_name/online presence sang protobuf.

Ext_authz vẫn đọc SQL catalog để kiểm tra ownership trước khi backend gọi provider. Vì catalog lab dùng bigint ID, mode này hiện chỉ authorize ID số đã provision, ví dụ 1; nó chưa hỗ trợ mọi định dạng device ID của provider. Để mở rộng, đổi contract catalog theo ID nghiệp vụ và thêm test ownership trước, không bỏ predicate tenant. Bản command mặc định chỉ provision tenant-a/device1; tenant-b cần provisioning có chủ ý trước khi có quyền truy cập provider tương ứng.

Test TestVerifiedSessionToFoundationHTTPAndCache đi qua session Redis → trusted gRPC canonical → bridge → Service.Get → HTTPProvider fixture, và chứng minh hai request chỉ fetch provider một lần. Nó không khởi chạy Envoy hoặc PostgreSQL trong test đó. Test SQL ownership và snapshot được báo riêng; chưa có smoke toàn hệ thống live cho tổ hợp foundation + Envoy + SQL.

## Recipe login Keycloak live tách khỏi fixture verification

Compose có profile `live-idp`, realm JSON đầy đủ trong lời giải. Client course-web là public client dùng authorization code và S256 PKCE, không bật password grant. Mapper tenant_id lấy từ user attribute; mapper roles đưa realm roles vào claim roles. Nhờ thế callback đi qua cùng verifier go-oidc và cùng tenant binding, không tạo principal từ header browser.

```sh
docker compose --profile live-idp up -d keycloak
export COURSE_OIDC_ISSUER='https://localhost:18443/realms/course'
export SSL_CERT_FILE="$PWD/configs/dev.crt"
go run ./cmd/gateway
```

Khởi động lại gateway sau khi đặt issuer vì constructor thực hiện discovery lúc startup. Chờ Keycloak sẵn sàng rồi chạy; nếu discovery lỗi thì startup báo lỗi. `SSL_CERT_FILE` cho Go trust certificate lab; không dùng InsecureSkipVerify. Browser cũng cần trust certificate lab trước khi login để Secure cookie và callback hoạt động đúng.

Mở `https://localhost:18444/auth/login` trong browser, đăng nhập learner với password fixture `course-user-dev-only`. Callback đã đăng ký chính xác là `https://localhost:18444/auth/callback`. Sau callback, cookie session được tạo trên localhost; redirect `/` hiện không có UI và có thể trả 404, nhưng session đã được thiết lập. Mở tiếp `https://localhost:18445/v1/devices/1` để kiểm tra cookie được gửi qua HTTPS đến business listener. Các port là origin khác nhau; lab không cung cấp UI/CORS cho một SPA và không tuyên bố có frontend hoàn chỉnh.

Với session live, lấy CSRF từ `/auth/session` bằng browser/network tooling hoặc client giữ cookie, rồi POST `/auth/refresh` kèm Origin và X-CSRF-Token. Route dùng lease/CAS buổi 028 và token endpoint thật. Nếu có ID token mới thì Verify kiểm tra signature/issuer/audience/expiry và giữ subject/tenant; nếu response không có ID token thì roles trong session chưa được làm mới. Khi refresh lỗi không rõ kết quả, local session bị thu hồi để login lại. Fixture session không có refresh token nên không dùng để chứng minh refresh Keycloak.

Recipe này chưa được chạy với Keycloak/Envoy/PostgreSQL live trong lần biên soạn. Test mặc định đã kiểm tra code exchange và signed nonce bằng HTTP fixture, nhưng chưa kiểm chứng realm import, TLS browser, IdP readiness, rotation hoặc network giữa container thật.

## Mở rộng nhiều realm mà không mở đường cho tenant giả

Runtime hiện có một issuer cấu hình và một tenant cấu hình. Callback chỉ chấp nhận tenant_id bằng COURSE_TENANT và tenant phải đã provision. Trong sản phẩm hiện tại, một tập realm/tenant được quản lý; không được tạo discovery URL bằng cách ghép tenant nhận từ request hoặc tự tin giá trị iss chưa xác minh.

`RealmRouter` trong lời giải minh họa allowlist được operator tạo: issuer URL → verifier đã cấu hình → tenant được phép. Issuer hint chưa xác minh chỉ được chọn một phần tử có sẵn, sau đó verifier vẫn phải kiểm tra signature và issuer thật; cuối cùng tenant claim phải đúng mapping. Test 026/032 có token ký hợp lệ của issuer-a nhưng khai tenant-b và yêu cầu phải deny, cùng trường hợp issuer chưa có trong allowlist.

Để thêm realm-b, tạo client/callback đúng hợp đồng ở realm-b, provision tenant-b, khởi tạo provider/verifier từ URL được cấu hình tin cậy khi startup rồi thêm mapping realm-b→tenant-b. Login transaction phải giữ realm đã chọn và callback phải dùng chính verifier của transaction đó. Không để callback đổi realm bằng query, không chọn tenant từ x-tenant-id và không cho cùng subject giữa hai issuer tự động trở thành một user. Bản command một realm chưa tự cung cấp UI chọn realm hoặc lưu issuer trong session; mở rộng đó phải đổi schema session/identity key và bổ sung test cross-realm logout/refresh trước khi dùng nhiều realm live.

## Checklist revocation và membership cần ghi nhận

- Session logout local được kiểm tra bằng Redis lookup sau xóa và test concurrent refresh đến muộn; không có cơ chế tự hồi sinh session.
- Thay roles trong IdP không tự cập nhật session cũ. Khi refresh response có ID token mới, roles được cập nhật sau verification; nếu không có, cần xác thực lại hoặc cơ chế version/epoch từ authoritative membership store.
- Policy tĩnh reader/operator của lab không phải policy snapshot DB của control-plane hiện tại. Nếu thêm snapshot, phải deny khi chưa load hoặc stale, đồng thời kiểm tra membership version khi authorize.
- Disable user/tenant và logout SSO tại IdP chưa tự thu hồi mọi local session. Keycloak back-channel logout, logout-token verification, tenant/user epochs và fence là phần mở rộng cần implement/test; không đánh dấu đã có chỉ vì local logout chạy đúng.
- Refresh-token rotation có thể thất bại sau khi IdP đã cấp token mới. Không retry token cũ mù quáng; nhánh an toàn của lab thu hồi local session và yêu cầu login lại.

## Mã lắp ghép đã compile

Các file dưới đây trùng source trong BAI-HOC.md. `cmd/gateway` thực sự gọi Assemble, ProvisionTenant, Authorizer, SecureSnapshot và DeviceServer.Lookup; không có handler chừa trống hoặc constructor giả. Hàm SecureSnapshot sửa resource động trước SetSnapshot, giữ dependency closure của descriptor và filter grpc_json_transcoder của buổi 024.

### `cmd/gateway/main.go`

```go
package main

import (
	"context"
	"errors"
	lab "example.com/learn/identity032"
	gateway "example.com/learn/maestro-gateway"
	"example.com/learn/maestro-transport/pb"
	"example.com/learn/maestro-transport/transport"
	bridge "example.com/learn/transport-foundation"
	auth "github.com/envoyproxy/go-control-plane/envoy/service/auth/v3"
	discovery "github.com/envoyproxy/go-control-plane/envoy/service/discovery/v3"
	cache "github.com/envoyproxy/go-control-plane/pkg/cache/v3"
	server "github.com/envoyproxy/go-control-plane/pkg/server/v3"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"
)

func env(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}
func main() {
	if e := run(); e != nil {
		log.Fatal(e)
	}
}
func run() error {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	key := os.Getenv("COURSE_SESSION_KEY")
	secret := os.Getenv("COURSE_BOUNDARY_TOKEN")
	if len(key) != 32 || len(secret) < 32 {
		return errors.New("32-byte session key and boundary token required")
	}
	startup, stop := context.WithTimeout(ctx, 15*time.Second)
	defer stop()
	db, e := lab.Open(startup, os.Getenv("COURSE_DATABASE_DSN"))
	if e != nil {
		return e
	}
	defer db.Close()
	redisClient := redis.NewClient(&redis.Options{Addr: env("REDIS_ADDR", "127.0.0.1:16379")})
	defer redisClient.Close()
	if e = redisClient.Ping(startup).Err(); e != nil {
		return e
	}
	store, e := lab.NewStore(redisClient, []byte(key))
	if e != nil {
		return e
	}
	var boundary *lab.OIDCBoundary
	if issuer := os.Getenv("COURSE_OIDC_ISSUER"); issuer != "" {
		boundary, e = lab.NewOIDCBoundary(startup, lab.OIDCInputs{Issuer: issuer, ClientID: "course-web", RedirectURL: env("COURSE_CALLBACK_URL", "https://localhost:18444/auth/callback")})
		if e != nil {
			return e
		}
	}
	app, e := lab.Assemble(startup, db, store, boundary, env("COURSE_ORIGIN", "https://localhost:18445"), env("COURSE_TENANT", "tenant-a"))
	if e != nil {
		return e
	}
	app.BoundarySecret = secret
	if e = app.ProvisionTenant(startup); e != nil {
		return e
	}
	// Public development fixture. Tenant membership still comes exclusively from a verified session.
	if _, e = db.ExecContext(startup, `INSERT INTO course_devices(tenant_id,id,name) VALUES($1,1,'course-router') ON CONFLICT DO NOTHING`, app.Tenant); e != nil {
		return e
	}
	descriptor, e := os.ReadFile(env("COURSE_DESCRIPTOR_PATH", "../transport/api/course.pb"))
	if e != nil {
		return e
	}
	backendPort, e := strconv.ParseUint(env("BACKEND_PORT", "19090"), 10, 32)
	if e != nil {
		return e
	}
	authzPort, e := strconv.ParseUint(env("AUTHZ_PORT", "19091"), 10, 32)
	if e != nil {
		return e
	}
	service := transport.Service{Name: "core", ProtoService: "course.v1.DeviceService", Host: env("BACKEND_HOST", "127.0.0.1"), Port: uint32(backendPort), Descriptor: descriptor}
	var registry transport.Registry
	if e = registry.Register(service); e != nil {
		return e
	}
	snapshots := cache.NewSnapshotCache(true, cache.IDHash{}, nil)
	snapshot, e := lab.SecureSnapshot("identity-1", service, env("COURSE_TLS_CERT", "configs/dev.crt"), env("COURSE_TLS_KEY", "configs/dev.key"), env("AUTHZ_HOST", "127.0.0.1"), uint32(authzPort))
	if e != nil {
		return e
	}
	if e = snapshots.SetSnapshot(ctx, "course-envoy", snapshot); e != nil {
		return e
	}
	xds := grpc.NewServer()
	discovery.RegisterAggregatedDiscoveryServiceServer(xds, server.NewServer(ctx, snapshots, server.CallbackFuncs{}))
	authServer := grpc.NewServer()
	auth.RegisterAuthorizationServer(authServer, app.Authorizer())
	backend := grpc.NewServer(grpc.ChainUnaryInterceptor(lab.TrustedUnary(secret), transport.TenantFromTrustedMetadata))
	lookup := func(ctx context.Context, id, tenant string) (*pb.Device, error) {
		n, e := strconv.ParseInt(id, 10, 64)
		if e != nil {
			return nil, status.Error(codes.InvalidArgument, "numeric device id required")
		}
		d, e := app.Repo.Get(ctx, tenant, n)
		if e != nil {
			return nil, status.Error(codes.Unavailable, "repository unavailable")
		}
		if d == nil {
			return nil, status.Error(codes.NotFound, "device absent")
		}
		return &pb.Device{DeviceId: id, TenantId: d.TenantID, DisplayName: d.Name}, nil
	}

	mode := env("COURSE_BACKEND_MODE", "sql")
	if mode != "sql" && mode != "foundation" {
		return errors.New("COURSE_BACKEND_MODE must be sql or foundation")
	}
	if mode == "foundation" {
		httpTransport := http.DefaultTransport.(*http.Transport).Clone()
		httpTransport.ResponseHeaderTimeout = time.Second
		defer httpTransport.CloseIdleConnections()
		client := &http.Client{Transport: httpTransport, Timeout: 3 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
		ao, e := gateway.NewHTTPProvider(env("AO_URL", "http://127.0.0.1:18081"), client, "ao")
		if e != nil {
			return e
		}
		cc, e := gateway.NewHTTPProvider(env("CC_URL", "http://127.0.0.1:18082"), client, "cc")
		if e != nil {
			return e
		}
		svc, e := gateway.NewService(ctx, map[string]gateway.Tenant{"tenant-a": {ProviderID: "ao-account-a", Provider: ao}, "tenant-b": {ProviderID: "cc-account-b", Provider: cc}}, gateway.Config{TTL: time.Second, FetchTimeout: 2 * time.Second, MaxEntries: 256})
		if e != nil {
			return e
		}
		defer svc.Close()
		lookup = bridge.Lookup(svc)
	}
	pb.RegisterDeviceServiceServer(backend, transport.DeviceServer{Lookup: lookup})
	// Bind all sockets before starting goroutines so a startup failure cannot leave partial services alive.
	var listeners []net.Listener
	for _, address := range []string{env("XDS_ADDR", "127.0.0.1:18000"), env("AUTHZ_ADDR", "127.0.0.1:19091"), env("GRPC_ADDR", "127.0.0.1:19090")} {
		l, err := net.Listen("tcp", address)
		if err != nil {
			for _, open := range listeners {
				open.Close()
			}
			return err
		}
		listeners = append(listeners, l)
	}
	defer func() {
		for _, l := range listeners {
			l.Close()
		}
	}()
	results := make(chan error, 4)
	for i, s := range []*grpc.Server{xds, authServer, backend} {
		go func(i int, s *grpc.Server) { results <- transport.Run(ctx, listeners[i], s) }(i, s)
	}
	hs := &http.Server{Addr: env("USER_HTTPS_ADDR", "127.0.0.1:18444"), Handler: app.Routes(), ReadHeaderTimeout: 2 * time.Second}
	go func() {
		err := hs.ListenAndServeTLS(env("COURSE_TLS_CERT", "configs/dev.crt"), env("COURSE_TLS_KEY", "configs/dev.key"))
		if errors.Is(err, http.ErrServerClosed) {
			err = nil
		}
		results <- err
	}()
	var first error
	received := 0
	select {
	case <-ctx.Done():
	case first = <-results:
		received = 1
	}
	cancel()
	shutdown, c := context.WithTimeout(context.Background(), 3*time.Second)
	defer c()
	if e = hs.Shutdown(shutdown); e != nil {
		hs.Close()
	}
	for received < 4 {
		select {
		case err := <-results:
			received++
			if first == nil && err != nil {
				first = err
			}
		case <-shutdown.Done():
			xds.Stop()
			authServer.Stop()
			backend.Stop()
			if first == nil {
				first = shutdown.Err()
			}
			return first
		}
	}
	return first
}
```

### `secure_snapshot.go`

```go
package lab

import (
	transport "example.com/learn/maestro-transport/transport"
	cluster "github.com/envoyproxy/go-control-plane/envoy/config/cluster/v3"
	core "github.com/envoyproxy/go-control-plane/envoy/config/core/v3"
	endpoint "github.com/envoyproxy/go-control-plane/envoy/config/endpoint/v3"
	listener "github.com/envoyproxy/go-control-plane/envoy/config/listener/v3"
	ext "github.com/envoyproxy/go-control-plane/envoy/extensions/filters/http/ext_authz/v3"
	hcm "github.com/envoyproxy/go-control-plane/envoy/extensions/filters/network/http_connection_manager/v3"
	tls "github.com/envoyproxy/go-control-plane/envoy/extensions/transport_sockets/tls/v3"
	cachetypes "github.com/envoyproxy/go-control-plane/pkg/cache/types"
	cache "github.com/envoyproxy/go-control-plane/pkg/cache/v3"
	resource "github.com/envoyproxy/go-control-plane/pkg/resource/v3"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/anypb"
	"google.golang.org/protobuf/types/known/durationpb"
	"time"
)

func pack(m proto.Message) *anypb.Any {
	a, e := anypb.New(m)
	if e != nil {
		panic(e)
	}
	return a
}

// Clone the earlier snapshot, replace its fixture Lua boundary, retain transcoder and tenant routes.
func SecureSnapshot(version string, s transport.Service, cert, key, authzHost string, authzPort uint32) (*cache.Snapshot, error) {
	old, e := transport.BuildSnapshot(version, s)
	if e != nil {
		return nil, e
	}
	resources := map[resource.Type][]cachetypes.Resource{}
	for _, c := range old.GetResources(resource.ClusterType) {
		resources[resource.ClusterType] = append(resources[resource.ClusterType], proto.Clone(c.(proto.Message)))
	}
	authCluster := &cluster.Cluster{Name: "identity-authz", ConnectTimeout: durationpb.New(time.Second), ClusterDiscoveryType: &cluster.Cluster_Type{Type: cluster.Cluster_STATIC}, Http2ProtocolOptions: &core.Http2ProtocolOptions{}, LoadAssignment: &endpoint.ClusterLoadAssignment{ClusterName: "identity-authz", Endpoints: []*endpoint.LocalityLbEndpoints{{LbEndpoints: []*endpoint.LbEndpoint{{HostIdentifier: &endpoint.LbEndpoint_Endpoint{Endpoint: &endpoint.Endpoint{Address: &core.Address{Address: &core.Address_SocketAddress{SocketAddress: &core.SocketAddress{Address: authzHost, PortSpecifier: &core.SocketAddress_PortValue{PortValue: authzPort}}}}}}}}}}}}
	resources[resource.ClusterType] = append(resources[resource.ClusterType], authCluster)
	config := &ext.ExtAuthz{TransportApiVersion: core.ApiVersion_V3, Services: &ext.ExtAuthz_GrpcService{GrpcService: &core.GrpcService{TargetSpecifier: &core.GrpcService_EnvoyGrpc_{EnvoyGrpc: &core.GrpcService_EnvoyGrpc{ClusterName: "identity-authz"}}, Timeout: durationpb.New(2 * time.Second)}}, FailureModeAllow: false, ClearRouteCache: true}
	for _, r := range old.GetResources(resource.ListenerType) {
		l := proto.Clone(r.(*listener.Listener)).(*listener.Listener)
		l.Address.GetSocketAddress().PortSpecifier = &core.SocketAddress_PortValue{PortValue: 18445}
		for _, chain := range l.FilterChains {
			chain.TransportSocket = &core.TransportSocket{Name: "envoy.transport_sockets.tls", ConfigType: &core.TransportSocket_TypedConfig{TypedConfig: pack(&tls.DownstreamTlsContext{CommonTlsContext: &tls.CommonTlsContext{TlsCertificates: []*tls.TlsCertificate{{CertificateChain: &core.DataSource{Specifier: &core.DataSource_Filename{Filename: cert}}, PrivateKey: &core.DataSource{Specifier: &core.DataSource_Filename{Filename: key}}}}}})}}
			for _, filter := range chain.Filters {
				manager := new(hcm.HttpConnectionManager)
				if e = filter.GetTypedConfig().UnmarshalTo(manager); e != nil {
					return nil, e
				}
				newFilters := []*hcm.HttpFilter{{Name: "envoy.filters.http.ext_authz", ConfigType: &hcm.HttpFilter_TypedConfig{TypedConfig: pack(config)}}}
				for _, f := range manager.HttpFilters {
					if f.Name != "envoy.filters.http.lua" {
						newFilters = append(newFilters, f)
					}
				}
				manager.HttpFilters = newFilters
				filter.ConfigType = &listener.Filter_TypedConfig{TypedConfig: pack(manager)}
				if e = manager.ValidateAll(); e != nil {
					return nil, e
				}
			}
		}
		if e = l.ValidateAll(); e != nil {
			return nil, e
		}
		resources[resource.ListenerType] = append(resources[resource.ListenerType], l)
	}
	if e = authCluster.ValidateAll(); e != nil {
		return nil, e
	}
	if e = config.ValidateAll(); e != nil {
		return nil, e
	}
	snapshot, e := cache.NewSnapshot(version, resources)
	if e != nil {
		return nil, e
	}
	return snapshot, snapshot.Consistent()
}
```

### `configs/envoy.yaml`

```yaml
node: {id: course-envoy, cluster: course}
admin:
  address: {socket_address: {address: 127.0.0.1, port_value: 19000}}
dynamic_resources:
  ads_config:
    api_type: GRPC
    transport_api_version: V3
    grpc_services: [{envoy_grpc: {cluster_name: xds_control}}]
  cds_config: {ads: {}, resource_api_version: V3}
  lds_config: {ads: {}, resource_api_version: V3}
static_resources:
  clusters:
  - name: xds_control
    type: STATIC
    connect_timeout: 2s
    typed_extension_protocol_options:
      envoy.extensions.upstreams.http.v3.HttpProtocolOptions:
        '@type': type.googleapis.com/envoy.extensions.upstreams.http.v3.HttpProtocolOptions
        explicit_http_config: {http2_protocol_options: {}}
    load_assignment:
      cluster_name: xds_control
      endpoints:
      - lb_endpoints:
        - endpoint:
            address: {socket_address: {address: 127.0.0.1, port_value: 18000}}
```

## Địa chỉ cho Compose và kiểm tra thực tế

Command có các bind override XDS_ADDR, AUTHZ_ADDR, GRPC_ADDR và USER_HTTPS_ADDR, mặc định loopback như bảng trên. BACKEND_HOST/BACKEND_PORT chọn endpoint backend trong xDS; AUTHZ_HOST/AUTHZ_PORT chọn endpoint mà Envoy dùng gọi Check. REDIS_ADDR chọn Redis, COURSE_TLS_CERT/COURSE_TLS_KEY chọn file certificate, COURSE_DESCRIPTOR_PATH chọn descriptor. Với hostname Docker DNS, chọn địa chỉ phù hợp từ góc nhìn Envoy; không dùng 127.0.0.1 của container này để chỉ một container khác. Recipe đơn giản ở đây chạy Go/Envoy trên host; Linux host-network profile trong buổi ops cũng giữ các địa chỉ loopback đó nhất quán. TLS listener business của bản SecureSnapshot hiện bind loopback:18445.

Suite đã chạy `go test -mod=mod -race -v ./...` với dependency cache pin sẵn, GOSUMDB/GOPROXY tắt trong môi trường offline. Đây không phải yêu cầu tắt checksum verification trên máy học viên: trên máy có network, `go mod tidy` tạo go.sum rồi `go test -race -v ./...` là workflow thông thường. go.mod trong lời giải chứa phiên bản cụ thể và relative replace; go.sum của bạn cần được giữ trong source control của lab.

Các test đã kiểm tra JWT/JWKS HTTP, issuer/audience/signature/expiry, cross-realm tenant binding, pending transaction qua hai instance, mã hóa Redis, cookie flags, local logout/CSRF, trusted gRPC metadata, foundation HTTP provider/cache và cấu trúc LDS snapshot có authz/TLS. SQL flow bị Skip khi không có COURSE_DATABASE_DSN. Không có bằng chứng đã chạy live Keycloak, Redis cluster, PostgreSQL, Envoy ACK hay Authorino CRD; các bước đó là checklist smoke thủ công ở trên.

Shutdown hủy context, dừng HTTP với deadline và join kết quả của cả bốn goroutine server trước khi đóng DB/Redis; nếu quá deadline thì Stop gRPC. Profile mới không mở lại registration HTTP 18001: nó Register descriptor và publish snapshot khi startup. Đây là phạm vi có chủ ý của một command milestone, không phải tuyên bố đã giữ toàn bộ lifecycle/module discovery của sản phẩm hiện tại.
