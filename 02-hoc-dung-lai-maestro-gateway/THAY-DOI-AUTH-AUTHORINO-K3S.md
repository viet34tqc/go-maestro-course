# Vì sao bỏ Authorino/k3s nhưng vẫn giữ Envoy?

[Mục lục Maestro](README.md) · [Kiến trúc hệ thống](KIEN-TRUC-HE-THONG-MAESTRO.md) · [Trace auth hiện tại](luong-maestro/06-auth-va-trust-boundary.md)

## 1. Learning objectives

Bạn phân biệt được Envoy, giao thức ext_authz, Authorino, user service và Control PDP; hiểu trách nhiệm nào được chuyển và trách nhiệm nào giữ nguyên. Bạn giải thích được lợi ích, chi phí của thay đổi và không nhầm trạng thái merge với trạng thái deployment.

## 2. Fundamental concepts

### Đã merge vào đâu, khi nào?

Đã kiểm tra remote ngày **09/12/2026**: `develop` trỏ tới `0e6762122e2fc9ed21278b1d8bc296a95fc14a96`. [MR !630](https://gitlab.com/axon-networks2/maestro/maestro-api-gateway/-/merge_requests/630) có state merged, target develop, merged lúc **10:34:26 ngày 09/12/2026, Asia/Bangkok**. Merge commit là [0e676212](https://gitlab.com/axon-networks2/maestro/maestro-api-gateway/-/commit/0e6762122e2fc9ed21278b1d8bc296a95fc14a96), từ branch `feature/oaas-5087-remove-k3s`.

Branch `feature/oaas-5087-remove-k3s-v26.9.51` được xem hôm 08/12 là bản port trước đó. Không kiểm tra merge chỉ bằng cách tìm SHA của branch cũ: bản vào develop dùng các commit khác, bổ sung identity assertion và OIDC client token. Tiêu đề/description MR vẫn mô tả bước opt-in đầu tiên, nên phải đọc các commit cuối và source của merge commit để biết trạng thái cuối.

**Envoy không bị bỏ.** Trong Compose ở merge commit, service gateway vẫn chạy image Envoy. Cấu hình Envoy vẫn lấy xDS từ Control, dùng auth filters, transcoding và chuyển request vào backend.

### Các tên dễ nhầm

| Thành phần | Công việc | Sau thay đổi |
|---|---|---|
| Envoy | Data plane nhận traffic, route, filters, HTTP/JSON ↔ gRPC | Giữ lại |
| ext_authz | API/filter contract để Envoy hỏi một dịch vụ kiểm tra request | Giữ contract, đổi implementation phía trả lời |
| Authorino | Implementation auth trước đây, dùng AuthConfig/Kubernetes resources | Được gỡ khỏi stack của bản merge |
| k3s/k3s-init local | Runtime/bootstrap để chạy Authorino trong Compose | Được gỡ khỏi profile local này |
| user service / rpc-user | Login/session/assertion và nay phục vụ ext_authz trên listener riêng | Nhận thêm trách nhiệm xử lý auth check trực tiếp |
| rpc-control PDP | Quyết định permission/policy theo route/principal/mode | Vẫn có filter/check riêng |
| Keycloak | OIDC Identity Provider | Không bị thay bằng ext_authz |

Bỏ k3s local để chạy auth không đồng nghĩa bỏ Kubernetes deployment của toàn ứng dụng. Bản merge vẫn có manifests, user Service/Deployment và gateway Envoy.

### Timeline có bằng chứng

| Commit | Ý nghĩa |
|---|---|
| [f06738bc](https://gitlab.com/axon-networks2/maestro/maestro-api-gateway/-/commit/f06738bc6dcf85a18244fea6ce2cedaff754c4c0) | Thêm listener opt-in, ban đầu mới cover session/platform key; chưa đủ để thay Authorino |
| [57b09c1b](https://gitlab.com/axon-networks2/maestro/maestro-api-gateway/-/commit/57b09c1b6161011684c00a62a3c3b6c7740baa3b) | Ký identity assertion cho session/platform/tenant keys để các tầng enforce có bằng chứng cần thiết |
| [d2bf6d67](https://gitlab.com/axon-networks2/maestro/maestro-api-gateway/-/commit/d2bf6d67a5c09206fd6755e0de3fb46cde3dc20a) | Bổ sung OIDC client token theo cấu hình; chuyển auth_cluster, default listener và gỡ Authorino/k3s |
| [0e676212](https://gitlab.com/axon-networks2/maestro/maestro-api-gateway/-/commit/0e6762122e2fc9ed21278b1d8bc296a95fc14a96) | Merge toàn bộ thay đổi vào develop |

Không lấy mô tả “chưa support” của commit đầu làm kết luận về source cuối.

## 3. Mental model

Envoy giống nơi tiếp nhận request; ext_authz là hợp đồng để hỏi bên kiểm tra danh tính. Trước đây Authorino nhận lời hỏi rồi phối hợp với user service. Nay user service tự trả lời hợp đồng đó. Đổi bên trả lời không có nghĩa bỏ nơi tiếp nhận request.

```text
Trước:
Client → Envoy → Authorino trong k3s → user verification/assertion
              → Control PDP → transcoder/backend guard → handler

Sau, ở merge commit 0e676212:
Client → Envoy → user service ext_authz
              → Control PDP → transcoder/backend guard → handler
```

Đây là sơ đồ các bước kiểm tra cho protected business routes. User trả auth response cho Envoy; không phải user proxy nguyên business payload qua Control. Route public/login/proxy và mode cấu hình cần xem theo route cụ thể.

## 4. Worked examples

### Thay đích auth_cluster, không bỏ gateway

Compose đặt service key `rpc-user`, hostname `user`. Vì vậy bootstrap Envoy ở bản merge dùng **user:50051**, không phải endpoint k3s cũ. Kubernetes ConfigMap dùng **user.gateway.svc.cluster.local:50051**. Không thay một chuỗi host vào mọi môi trường mà bỏ qua DNS/service name.

Nguồn [envoy.yaml](https://gitlab.com/axon-networks2/maestro/maestro-api-gateway/-/blob/0e6762122e2fc9ed21278b1d8bc296a95fc14a96/gateway/envoy.yaml#L74) tại commit `0e676212`:

```yaml
    # External Authorization — the user service's ext_authz listener. Must be static
    # so the LDS listener can reference it before CDS delivers the dynamic clusters.
    - name: auth_cluster
      connect_timeout: 0.25s
      type: STRICT_DNS
      lb_policy: ROUND_ROBIN
      typed_extension_protocol_options:
        envoy.extensions.upstreams.http.v3.HttpProtocolOptions:
          "@type": type.googleapis.com/envoy.extensions.upstreams.http.v3.HttpProtocolOptions
          explicit_http_config:
            http2_protocol_options: {}
      load_assignment:
        cluster_name: auth_cluster
        endpoints:
          - lb_endpoints:
              - endpoint:
                  address:
                    socket_address:
                      address: user
                      port_value: 50051
```

### User service nhận loại credential nào?

Nguồn [extauthz.go](https://gitlab.com/axon-networks2/maestro/maestro-api-gateway/-/blob/0e6762122e2fc9ed21278b1d8bc296a95fc14a96/modules/infra/user/internal/extauthz/extauthz.go#L126) tại commit `0e676212`:

```go
	switch {
	case hasSession:
		return s.checkSession(ctx, cookie, httpReq.GetMethod(), headers), nil
	case hasAPI && strings.HasPrefix(apiKeyHeader, tenantKeyPrefix):
		return s.checkTenantKey(ctx, apiKeyHeader), nil
	case hasAPI:
		return s.checkPlatformKey(ctx, apiKeyHeader), nil
	case hasBearer && s.tokens != nil:
		return s.checkClientToken(ctx, strings.TrimPrefix(authorization, bearerAuthScheme)), nil
	default:
		return deny(typev3.StatusCode_Unauthorized, "unauthorized"), nil
	}
```

Đoạn trích trên nằm trong `Check`; phần còn lại của function và các helpers nằm trong source liên kết. Trước switch có kiểm tra từ chối khi request trộn nhiều loại credential.

| Credential | Implementation hiện tại | Điều kiện không được bỏ qua |
|---|---|---|
| Maestro session cookie | VerifySession với request evidence | Session validation/CSRF/origin theo method/config; không phải login Keycloak lại mỗi request |
| Platform API key | Match key cấu hình rồi lấy assertion của principal | Đọc từ x-api-key; còn chịu policy/mode ở tầng sau |
| Tenant API key `mk_` | TenantKeyAssertion | Validate principal/tenant và ký assertion theo logic user service |
| OIDC client bearer token | TokenVerifier khi cấu hình audience | Kiểm tra token và principal/assertion theo nhánh; không đồng nghĩa chấp nhận mọi user ID/access token |

Khi có assertion, auth response ghi đè x-maestro-identity cùng trusted headers. Khi không có assertion, code loại assertion client tự gửi; ở một số nhánh platform/client, credential có thể được auth chấp nhận nhưng assertion trống để PDP quyết định theo mode. Vì vậy không khẳng định mọi auth allow đều qua PDP/backend enforce. Chỉ x-user-id/x-user-roles/x-tenant-id không tự thay thế signed assertion.

### Cấu hình và rollout thay đổi gì?

- `AUTH_EXT_AUTHZ_ADDR` có default :50051 trong user config; Compose truyền listener và expose port.
- Platform API keys được cấp qua cấu hình runtime/Secret thay cho việc dựa vào AuthConfig/Secrets của Authorino cũ. Không ghi key thật vào bài.
- OIDC client token được bật theo `OIDC_CLIENT_AUDIENCE` và cấu hình issuer liên quan; không suy mọi loại bearer đều được hỗ trợ.
- Commit d2bf6d67 yêu cầu triển khai user và Envoy images cùng nhau, và sửa Compose đặt ngoài repo nếu còn giữ stack k3s cũ. Đừng đổi auth_cluster trước khi user listener thực sự sẵn sàng.

## 5. Why & Trade-offs

### Lý do nào đã được ghi nhận?

Commit d2bf6d67 ghi rõ: user service đã trả lời ext_authz cho các protected routes, nên gỡ k3s cluster, bootstrap và Authorino manifests. Commit 57b09c1b còn nêu vấn đề cụ thể: nếu thiếu x-maestro-identity thì PDP/backend ở enforce sẽ từ chối. Đây là lý do bản opt-in ban đầu chưa đủ để cutover.

### Vì sao thiết kế này có thể đơn giản hơn?

Các điểm dưới là **phân tích kỹ thuật từ code/diff**, không phải nguyên văn ADR hay kết quả đo performance:

1. **Giảm runtime phải vận hành:** local không phải dựng k3s/operator/AuthConfig chỉ để chạy auth trước gateway; bớt bootstrap, cấu hình và image build tương ứng.
2. **Tái sử dụng logic user service:** verification/assertion được gọi trong process qua interface, thay cho một tầng Authorino gọi user endpoint. Điều này giảm một hop ở nhánh đó nhưng chưa có phép đo để khẳng định nhanh hơn bao nhiêu.
3. **Giữ integration contract với Envoy:** vẫn là ext_authz, nên traffic data plane/transcoding và Control PDP không bị thay bằng một HTTP server tự viết.

Chưa tìm thấy ADR xác nhận toàn bộ lịch sử lựa chọn hoặc yêu cầu kinh doanh gốc. Không kết luận đã tối ưu latency/RAM/availability hoặc đã rollout production chỉ từ việc merge.

### Đổi lại phải chịu gì?

User service nhận thêm auth traffic và trách nhiệm duy trì credential parsing, status/error contract, trusted header handling và identity assertions. Đội phát triển phải duy trì tests và compatibility trước đây do tích hợp Authorino đảm nhiệm. Deploy/config phải đồng bộ, và khi user auth listener lỗi, protected requests không thể đơn giản bỏ qua xác thực.

Authorino vẫn có thể là một phương án hợp lý cho hệ thống cần cấu hình auth declarative/multiple mechanisms/operator và chấp nhận chi phí vận hành đó. Thay đổi này không chứng minh Authorino luôn thừa hoặc Envoy nên bị bỏ. Nếu thật sự bỏ Envoy, phải thay cả routing, transcoding, filters, xDS integration và các hành vi khác — đó là bài toán khác, không nằm trong MR này.

## 6. Bài tập đối chiếu

1. Vì sao đổi auth_cluster sang user:50051 không làm Envoy biến mất?
2. Vì sao không cutover ngay từ commit opt-in đầu tiên?
3. Có x-user-roles=viewer sau authentication có đủ để kết luận request được thực hiện không?
4. Merge vào develop có chứng minh production đã chạy kiến trúc mới chưa?

## 7. Lời giải

<details>
<summary>Mở đáp án</summary>

1. auth_cluster là dependency mà Envoy gọi. Envoy vẫn nhận business traffic, nhận xDS và route/transcode request.
2. Chưa cover đủ credential/identity assertion cho PDP/backend enforce. Các commit sau bổ sung các phần này trước khi gỡ stack cũ.
3. Không. Cần assertion, route policy, role binding và backend checks theo mode. AuthN khác AuthZ.
4. Chưa. Cần deployment revision, runtime config, listener và smoke/negative tests trên môi trường cụ thể.

</details>

## Nguồn và giới hạn kiểm tra

Đã đối chiếu remote head, MR metadata, commit history và source tại merge commit. Không checkout/pull/merge vào working tree; không deploy, không đọc .env, không gọi provider, không chạy auth/application tests trong lần cập nhật tài liệu này. Việc merge đã xác nhận; các hành vi runtime được giải thích từ source, chưa được chạy end-to-end trong lần kiểm tra.

Nguồn source có version: [docker-compose.yaml](https://gitlab.com/axon-networks2/maestro/maestro-api-gateway/-/blob/0e6762122e2fc9ed21278b1d8bc296a95fc14a96/docker-compose.yaml); [envoy.yaml](https://gitlab.com/axon-networks2/maestro/maestro-api-gateway/-/blob/0e6762122e2fc9ed21278b1d8bc296a95fc14a96/gateway/envoy.yaml); [extauthz.go](https://gitlab.com/axon-networks2/maestro/maestro-api-gateway/-/blob/0e6762122e2fc9ed21278b1d8bc296a95fc14a96/modules/infra/user/internal/extauthz/extauthz.go); [extauthz_test.go](https://gitlab.com/axon-networks2/maestro/maestro-api-gateway/-/blob/0e6762122e2fc9ed21278b1d8bc296a95fc14a96/modules/infra/user/internal/extauthz/extauthz_test.go); [main.go](https://gitlab.com/axon-networks2/maestro/maestro-api-gateway/-/blob/0e6762122e2fc9ed21278b1d8bc296a95fc14a96/modules/infra/user/cmd/server/main.go); [config.go](https://gitlab.com/axon-networks2/maestro/maestro-api-gateway/-/blob/0e6762122e2fc9ed21278b1d8bc296a95fc14a96/modules/infra/user/internal/config/config.go); [snapshot.go](https://gitlab.com/axon-networks2/maestro/maestro-api-gateway/-/blob/0e6762122e2fc9ed21278b1d8bc296a95fc14a96/modules/infra/control/internal/xds/snapshot.go); [configmaps.yaml](https://gitlab.com/axon-networks2/maestro/maestro-api-gateway/-/blob/0e6762122e2fc9ed21278b1d8bc296a95fc14a96/deploy/base/configmaps.yaml); [services.yaml](https://gitlab.com/axon-networks2/maestro/maestro-api-gateway/-/blob/0e6762122e2fc9ed21278b1d8bc296a95fc14a96/deploy/base/services.yaml).
