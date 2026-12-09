# 06 — Ai xác minh danh tính và ai quyết định quyền?

> **Mốc auth 09/12/2026:** develop đã merge `0e676212` (MR !630). Envoy vẫn giữ; user service ext_authz thay Authorino/k3s. Đọc [thay đổi, lý do và trade-offs](../THAY-DOI-AUTH-AUTHORINO-K3S.md). Trích dẫn/thiết kế cũ còn giữ mốc nguồn được ghi trong bài; không dùng phần lịch sử để kết luận stack hiện tại còn Authorino.

[Quay lại bản đồ](../LUONG-BEN-TRONG-MAESTRO.md)

Cập nhật auth theo **develop `0e676212`, ngày 09/12/2026**. Envoy vẫn giữ; user service ext_authz thay Authorino/k3s. Các code snippets bên dưới được so với source của merge commit; imports/helpers có thể nằm ngoài trích đoạn. [Bài trước/sau và lý do thay đổi](../THAY-DOI-AUTH-AUTHORINO-K3S.md) phân biệt bằng chứng commit với phân tích trade-off. Chưa chạy runtime trong lần cập nhật này.

## 1. Ví dụ: có `x-tenant-id` chưa có nghĩa được phép gọi API

Một request có thể ghi tenant A trong header nhưng caller không có quyền thực hiện tác vụ. Cần phân biệt ba câu hỏi: caller là ai, caller được làm operation nào, và tenant đó dùng provider nào. Câu cuối là việc của tenant router; hai câu đầu thuộc luồng auth.

| Khái niệm | Câu hỏi cụ thể |
| --- | --- |
| Authentication / AuthN | Đây có phải người dùng hoặc service đã được xác minh không? |
| Authorization / AuthZ | Danh tính đó có được thực hiện request này không? |
| Tenant routing | Khi đã cho xử lý, chọn object provider nào cho tenant? |
| Backend guard | Bằng chứng đi kèm lời gọi có hợp lệ cho service/method backend đang nhận không? |

## 2. Request đi qua các điểm kiểm tra nào?

```text
Request vào Envoy
  → Lua bỏ các identity/decision headers do caller tự gửi
  → extAuthzFilter: gọi user service ext_authz (:50051), xác minh credential/cấp assertion
  → controlAuthzFilter: gọi PDP quyết định quyền
      → Server.Check
          ├─ enforce: checkEnforced → decideEnforced → attest/attestDecision
          └─ legacy: nhánh API-key hoặc kiểm tra policy từ tenant/roles
  → transcoder → backend
  → backendauth.Guard.Unary theo mode cấu hình
  → handler → tenant router
```

Đây là bản đồ trách nhiệm. Route public, credential type và mode cấu hình có thể làm nhánh thực tế khác nhau. Không coi việc nhìn thấy hàm auth trong source là bằng chứng deployment đã bật mọi lớp kiểm tra.

## 2a. Bước AuthN nay chạy ở đâu?

User service mở listener ext_authz riêng với `AUTH_EXT_AUTHZ_ADDR` default :50051. Envoy auth_cluster trỏ tới hostname user:50051 của Compose; API HTTP/user gRPC là các listener khác. Trong process user, `extauthz.Server.Check` chọn nhánh session, tenant API key, platform key hoặc OIDC client token khi bật cấu hình.

Nguồn [extauthz.go](https://gitlab.com/axon-networks2/maestro/maestro-api-gateway/-/blob/0e6762122e2fc9ed21278b1d8bc296a95fc14a96/modules/infra/user/internal/extauthz/extauthz.go#L116) tại commit `0e676212`:

```go
	hasSession := strings.Contains(cookie, config.SessionCookieName+"=")
	hasBearer := strings.HasPrefix(authorization, bearerAuthScheme)
	// An API key is read from x-api-key and nowhere else.
	hasAPI := apiKeyHeader != ""

	// Mixed credential types are ambiguous and always refused.
	if (hasSession && hasBearer) || (hasSession && hasAPI) || (hasBearer && hasAPI) {
		return deny(typev3.StatusCode_Forbidden, "forbidden"), nil
	}
```

Đoạn trên cho thấy credential trộn bị từ chối; phần dispatch nằm trong source. Session verification nhận method/origin/CSRF evidence. API keys chỉ đọc từ x-api-key. Signed identity assertion được cấp theo credential/config; thiếu assertion ở một số nhánh không tự biến thành quyền truy cập: PDP/backend enforce vẫn phải đánh giá bằng chứng.

Tách hai filter: user ext_authz xác minh credential/cấp identity, Control PDP quyết định quyền operation. Đã AuthN thành công không có nghĩa được reboot hay đọc mọi tenant. Không cần Authorino làm trung gian nữa; không hề bỏ Envoy, Keycloak hoặc backend guard.

## 3. Header tự khai được loại bỏ ở đâu?

Code thật — [snapshot.go, dòng 892](https://gitlab.com/axon-networks2/maestro/maestro-api-gateway/-/blob/0e6762122e2fc9ed21278b1d8bc296a95fc14a96/modules/infra/control/internal/xds/snapshot.go):

```lua
  -- Identity headers are trusted only when injected by ext-authz. Remove any
  -- caller-supplied values before ext-authz evaluates the request.
  request_handle:headers():remove("x-user-id")
  request_handle:headers():remove("x-user-role")
  request_handle:headers():remove("x-user-roles")
  request_handle:headers():remove("x-tenant-id")
  -- The identity assertion is signed by the user service and forwarded by ext-authz only after
  -- authentication; a value supplied by the caller is never trusted.
  request_handle:headers():remove("x-maestro-identity")
  -- The roles of the tenant that the PDP attests for an allowed user are set by the PDP alone, after authorization.
  request_handle:headers():remove("x-maestro-roles")
  request_handle:headers():remove("x-maestro-roles-sig")
  -- The PDP's signed decision for the operation (Q30) is likewise set by the PDP alone.
  request_handle:headers():remove("x-maestro-decision")
  request_handle:headers():remove("x-maestro-decision-token")
  request_handle:headers():remove("x-maestro-operation")
```

Lua xóa `x-user-id`, roles, tenant, identity assertion và decision headers do caller gửi trước bước ext-authz. Thông tin identity đáng tin phải do thành phần xác minh cấp vào lại theo chuỗi đã cấu hình.

Ví dụ caller tự thêm `x-user-roles: admin`: đoạn xóa header cho thấy không nên dùng nguyên giá trị đó để kết luận caller là admin. Cần lần tiếp đến nơi cấp và kiểm tra assertion/roles.

## 4. Control PDP quyết định nhánh nào?

Code thật — [Server.Check](https://gitlab.com/axon-networks2/maestro/maestro-api-gateway/-/blob/0e6762122e2fc9ed21278b1d8bc296a95fc14a96/modules/infra/control/internal/authz/server.go):

```go
func (s *Server) Check(ctx context.Context, req *pb.CheckRequest) (*pb.CheckResponse, error) {
	headers := req.GetAttributes().GetRequest().GetHttp().GetHeaders()
	if s.enforce {
		return s.checkEnforced(ctx, req, headers)
	}

	// Bypass authorization if x-api-key is present
	if apiKey, exists := headers[legacyAPIKeyHeader]; exists && apiKey != "" {
		slog.Debug("Bypassing permission check due to API key")
		if s.observer != nil {
			s.observer.Observe(
				ctx,
				headers,
				kindAPIKey,
				strings.TrimSpace(headers["x-tenant-id"]),
				splitRoles(headers["x-user-roles"]),
			)
		}
		return allowResponse(), nil
	}

	rawPath := req.GetAttributes().GetRequest().GetHttp().GetPath()
	method := req.GetAttributes().GetRequest().GetHttp().GetMethod()

	parsedPath := rawPath
	if u, err := url.Parse(rawPath); err == nil {
		parsedPath = u.Path
	}

	module := s.findModule(parsedPath)
	tenantID := strings.TrimSpace(headers["x-tenant-id"])

	roles := splitRoles(headers["x-user-roles"])
	if s.observer != nil {
		s.observer.Observe(ctx, headers, kindSession, tenantID, roles)
	}

	slog.Info(
		"Checking permission",
		"path", parsedPath,
		"method", method,
		"module", module,
		"tenant_id", tenantID,
		"roles", roles,
	)

	allowed, err := s.policy.CheckPermission(ctx, tenantID, roles, module, parsedPath, method)
	if err != nil {
		slog.Error("Database check failed", "error", err)
		return denyResponse("Internal Server Error during auth check"), nil
	}

	if !allowed {
		slog.Warn("Access denied", "path", parsedPath, "roles", roles)
		return denyResponse("Insufficient permissions"), nil
	}

	return allowResponse(), nil
}
```

Code thật — [Server.checkEnforced](https://gitlab.com/axon-networks2/maestro/maestro-api-gateway/-/blob/0e6762122e2fc9ed21278b1d8bc296a95fc14a96/modules/infra/control/internal/authz/server.go):

```go
func (s *Server) checkEnforced(
	ctx context.Context,
	req *pb.CheckRequest,
	headers map[string]string,
) (*pb.CheckResponse, error) {
	var identity Identity
	resp, err := s.decideEnforced(ctx, req, headers, &identity)
	return s.attestDecision(s.attest(resp, headers, identity), req, headers, identity), err
}
```

`Server.Check` kiểm tra `s.enforce` trước. Trong nhánh enforced, `decideEnforced` resolve identity, kiểm tra các điều kiện phù hợp với loại principal/route và cấu hình, rồi chọn policy. Khi route policy bật, nó dùng `checkRoute`; khi không bật thì có nhánh policy cũ dựa trên path/method. Các kết quả được đưa qua bước attest; khi đủ điều kiện, PDP ký thông tin về quyết định cho operation để backend kiểm tra.

Nguồn nhánh đầy đủ: [decideEnforced](https://gitlab.com/axon-networks2/maestro/maestro-api-gateway/-/blob/0e6762122e2fc9ed21278b1d8bc296a95fc14a96/modules/infra/control/internal/authz/server.go) và [attestDecision](https://gitlab.com/axon-networks2/maestro/maestro-api-gateway/-/blob/0e6762122e2fc9ed21278b1d8bc296a95fc14a96/modules/infra/control/internal/authz/server.go).

Trong nhánh legacy của `Check`, header API key hiện diện có thể đi qua nhánh bỏ permission check ở PDP; nhánh session lấy tenant/roles rồi hỏi `CheckPermission`. Điều này mô tả riêng code của PDP legacy, không chứng minh một header API key bất kỳ từ internet vượt qua toàn bộ chuỗi auth.

## 5. Backend guard chặn trước handler như thế nào?

Code thật — [ServerOptions](https://gitlab.com/axon-networks2/maestro/maestro-api-gateway/-/blob/0e6762122e2fc9ed21278b1d8bc296a95fc14a96/modules/infra/pkg/backendauth/backendauth.go):

```go
func ServerOptions(service string) ([]grpc.ServerOption, error) {
	unary, stream, interceptorsErr := Interceptors(service, prometheus.DefaultRegisterer)
	if interceptorsErr != nil || len(unary) == 0 {
		return nil, interceptorsErr
	}
	return []grpc.ServerOption{grpc.ChainUnaryInterceptor(unary...), grpc.ChainStreamInterceptor(stream...)}, nil
}
```

Code thật — [Guard.Unary](https://gitlab.com/axon-networks2/maestro/maestro-api-gateway/-/blob/0e6762122e2fc9ed21278b1d8bc296a95fc14a96/modules/infra/pkg/backendauth/backendauth.go):

```go
func (g *Guard) Unary() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, next grpc.UnaryHandler) (any, error) {
		if exempt(info.FullMethod) {
			return next(ctx, req)
		}
		result := g.check(ctx, info.FullMethod)
		if decideErr := g.decide(ctx, info.FullMethod, result); decideErr != nil {
			return nil, decideErr
		}
		return next(g.withRoles(ctx, result), req)
	}
}
```

Guard nhận full RPC method. Nếu method exempt thì gọi tiếp ngay; nếu không, `check` tạo kết quả và `decide` quyết định trả lỗi hay cho `next` chạy. `withRoles` chỉ đưa thông tin đã xác minh phù hợp vào context khi có kết quả hợp lệ.

| Mode backend | Ví dụ thiếu bằng chứng identity hợp lệ |
| --- | --- |
| `off` | Không bật phần kiểm tra identity tương ứng. |
| `shadow` | Ghi nhận/log điều lẽ ra bị từ chối, vẫn cho đi tiếp theo nhánh này. |
| `enforce` | Trả lỗi theo kết quả kiểm tra thay vì gọi handler. |

Mode identity và mode kiểm tra decision có cấu hình riêng trong package; cần đọc cấu hình cụ thể. Mặc định không cấu hình mode identity là `off` trong `Load`. Xem [Guard.decide](https://gitlab.com/axon-networks2/maestro/maestro-api-gateway/-/blob/0e6762122e2fc9ed21278b1d8bc296a95fc14a96/modules/infra/pkg/backendauth/backendauth.go) để thấy việc ghi metric/log và rẽ nhánh enforce.

## 6. Kết quả auth đi về caller theo đường nào?

Nếu Envoy filter/PDP từ chối, filter trả response lỗi tại gateway; business handler chưa chạy. Nếu backend guard từ chối, module trả gRPC error và Envoy xử lý chuyển về HTTP. Nếu được phép, handler mới đọc tenant metadata để chọn provider và thực hiện nghiệp vụ.

Vì vậy, khi endpoint không vào handler, cần xác định lỗi từ filter/PDP hay interceptor. Một lỗi đọc AO chỉ có thể xuất hiện sau khi request đã đi đến bước gọi upstream tương ứng.

Kiểm tra tập trung ở gateway giúp nhiều module dùng chung policy. Kiểm tra bằng chứng ở backend giúp module không chỉ dựa vào giả định “request chắc đã qua gateway”. Đổi lại cần giữ đồng bộ key, service/method, route policy và mode rollout.

## Tự lần theo — có lời giải

**Câu 1. `RequiredTenantIDFromCtx` thành công có chứng minh được quyền reboot không?**

Không. Nó chỉ lấy tenant không rỗng từ metadata. Quyền reboot phải đến từ quyết định auth cho danh tính và operation tương ứng; router chỉ chọn implementation.

**Câu 2. Thấy `ServerOptions` có nghĩa mọi request thiếu assertion đều bị backend chặn?**

Không. Cần kiểm tra mode thực tế, method exempt và điều kiện check. Shadow có thể ghi nhận lỗi mà vẫn cho qua; off không bật kiểm tra identity đó. Source có cơ chế chưa chứng minh runtime đang enforce.

**Câu 3. Vì sao Lua xóa header rồi các handler vẫn có thể đọc tenant?**

Lua loại giá trị caller tự khai. Bước xác thực/ủy quyền phía sau có thể cấp lại thông tin đã xác minh để gửi đến backend. Handler đọc metadata cuối chuỗi; giá trị đáng tin hay không phải được chứng minh từ cả chuỗi cấu hình đó.

**Câu 4. Tenant router resolve thành công nhưng AO trả 403 có mâu thuẫn không?**

Không. Resolve chỉ chứng minh có object thực hiện capability cho tenant. Lần HTTP đến AO dùng credential upstream và AO có kiểm tra quyền riêng. Cần phân biệt lỗi quyền ở gateway/backend với lỗi 403 do AO trả về.
