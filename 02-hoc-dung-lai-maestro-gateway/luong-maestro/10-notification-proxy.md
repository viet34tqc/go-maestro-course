# 10 — Notification đi qua HTTP/SockJS/WebSocket proxy thế nào?

[Quay lại bản đồ](../LUONG-BEN-TRONG-MAESTRO.md)

Đối chiếu mã nguồn local ngày **23/11/2026**, checkout `420b7654`. Các đoạn “Code thật” được trích nguyên văn; phần import hoặc helper có thể nằm ngoài đoạn trích. Ví dụ đầu vào dùng để lần theo code, không phải kết quả gọi môi trường thật.

## 1. Ví dụ: client Tech Toolbox nhận message từ AO

Client mở kết nối ở prefix `/tech-toolbox/v1/notification`. Envoy chuyển nhánh này đến websocket service; Go reverse proxy ghép path vào endpoint notification của AO và chuyển dữ liệu hai chiều. Message đi qua đây không gọi lại `Handler.GetDeviceRawData`.

```text
Client SockJS/STOMP
  → Envoy: notification route → websocket_cluster
  → HTTP mux của websocket service
  → handler tạo bởi NewNotificationHandler
      → kiểm tra Origin và prefix
      → trimNotificationPrefix
      → ReverseProxy.SetURL(target)
      → notificationRewrite: thay credential upstream
  → AO /notification-service/ws/connect + path còn lại

Response / dữ liệu stream:
AO → reverse proxy → Envoy → client
  → parser/callback phía FE → action → store → component
```

Đoạn cuối action/store/component thuộc frontend; proxy Maestro đang đọc không tự render hoặc sửa state React. Session register/keep-alive/deregister lại là các REST/RPC riêng trong module Tech Toolbox.

## 2. Envoy chọn nhánh proxy ở đâu?

Code thật — [snapshot.go, dòng 262](/home/viet/apps/maestro-api-gateway/modules/infra/control/internal/xds/snapshot.go:262):

```go
	// 2. Authenticated Tech Toolbox notification proxy. It must precede the
	// broader per-service /tech-toolbox route generated below.
	routes = append(routes, &routev3.Route{
		Match: &routev3.RouteMatch{
			PathSpecifier: &routev3.RouteMatch_PathSeparatedPrefix{
				PathSeparatedPrefix: "/tech-toolbox/v1/notification",
			},
		},
		Action: &routev3.Route_Route{Route: &routev3.RouteAction{
			ClusterSpecifier: &routev3.RouteAction_Cluster{Cluster: websocketClusterName},
			Timeout:          durationpb.New(0),
			UpgradeConfigs: []*routev3.RouteAction_UpgradeConfig{{
				UpgradeType: websocketUpgradeType,
			}},
		}},
	})
```

Route prefix notification đứng trước route `/tech-toolbox` rộng hơn. Nó chọn `websocket_cluster`, đặt route timeout bằng 0 và cho upgrade WebSocket. Route không tắt auth filters như route echo `/ws`; không lấy cấu hình của `/ws` để suy ra notification là public.

Trong [startup websocket service](/home/viet/apps/maestro-api-gateway/modules/infra/websocket/cmd/server/main.go:118), server tạo notification handler từ config rồi gắn cả prefix chính và prefix có dấu `/` vào HTTP mux.

## 3. Handler được tạo một lần, request kiểm tra gì?

Code thật — [NewNotificationHandler](/home/viet/apps/maestro-api-gateway/modules/infra/websocket/notification.go:19):

```go
func NewNotificationHandler(
	rawHost string,
	apiKey string,
	publicPrefix string,
	allowedOrigins map[string]struct{},
) (http.Handler, error) {
	target, publicPrefix, err := notificationTarget(rawHost, apiKey, publicPrefix)
	if err != nil {
		return nil, err
	}
	proxy := NewReverseProxy(target, notificationRewrite(target.Host, apiKey))

	return http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
		if !notificationOriginAllowed(request.Header.Get(notificationOriginHeader), allowedOrigins) {
			http.Error(w, http.StatusText(http.StatusForbidden), http.StatusForbidden)
			return
		}
		if request.URL.Path != publicPrefix && !strings.HasPrefix(request.URL.Path, publicPrefix+"/") {
			http.NotFound(w, request)
			return
		}
		proxy.ServeHTTP(w, trimNotificationPrefix(request, publicPrefix))
	}), nil
}
```

Code thật — [notificationTarget](/home/viet/apps/maestro-api-gateway/modules/infra/websocket/notification.go:44):

```go
func notificationTarget(rawHost, apiKey, publicPrefix string) (*url.URL, string, error) {
	target, err := url.Parse(strings.TrimSpace(rawHost))
	if err != nil || target.Host == "" || (target.Scheme != "http" && target.Scheme != "https") {
		return nil, "", fmt.Errorf("AO_API_HOST must be an absolute HTTP(S) URL")
	}
	if target.User != nil {
		return nil, "", fmt.Errorf("AO_API_HOST must not contain credentials")
	}
	if strings.TrimSpace(apiKey) == "" {
		return nil, "", fmt.Errorf("AO_API_KEY must not be empty")
	}
	publicPrefix = strings.TrimRight(publicPrefix, "/")
	if publicPrefix == "" || !strings.HasPrefix(publicPrefix, "/") {
		return nil, "", fmt.Errorf("public notification prefix must be an absolute path")
	}

	target.Path = strings.TrimRight(target.Path, "/") + notificationUpstreamPath
	target.RawPath = ""
	return target, publicPrefix, nil
}
```

Lúc tạo handler, config AO host phải là URL HTTP(S) tuyệt đối, không chứa credential; API key không được rỗng; public prefix phải hợp lệ. Target được ghép sẵn với `/notification-service/ws/connect`, không lấy đích upstream tùy ý từ URL caller.

Mỗi request kiểm tra Origin trước, rồi kiểm tra đúng prefix hoặc đường con. Origin không được phép trả 403; path không thuộc prefix trả 404. Helper hiện cho phép Origin rỗng; kiểm tra Origin không thay thế AuthN/AuthZ của request.

## 4. Path từ public endpoint đổi thành path AO thế nào?

Code thật — [trimNotificationPrefix](/home/viet/apps/maestro-api-gateway/modules/infra/websocket/notification.go:91):

```go
func trimNotificationPrefix(request *http.Request, publicPrefix string) *http.Request {
	forwarded := request.Clone(request.Context())
	forwardedURL := *request.URL
	forwardedURL.Path = strings.TrimPrefix(request.URL.Path, publicPrefix)
	if forwardedURL.Path == "" {
		forwardedURL.Path = "/"
	}
	forwardedURL.RawPath = ""
	forwarded.URL = &forwardedURL
	return forwarded
}
```

Ví dụ host AO là `https://ao.example` và client gọi:

```text
Public:    /tech-toolbox/v1/notification/info
Sau trim:  /info
AO target: /notification-service/ws/connect
Outbound:  https://ao.example/notification-service/ws/connect/info
```

`request.Clone` và bản copy URL giữ việc sửa path ở request chuyển tiếp. `SetURL` trong proxy ghép phần path còn lại với target cố định. Các path SockJS như info/polling/streaming đi cùng cơ chế này; không phải mọi request SockJS đều đã là WebSocket.

## 5. Credential của caller và credential AO được xử lý ra sao?

Code thật — [notificationRewrite](/home/viet/apps/maestro-api-gateway/modules/infra/websocket/notification.go:65):

```go
func notificationRewrite(upstreamHost, apiKey string) func(*httputil.ProxyRequest) {
	return func(request *httputil.ProxyRequest) {
		for _, name := range []string{
			notificationCookieHeader,
			"Authorization",
			notificationCredentialHeader,
			"X-User-Id",
			"X-User-Roles",
			"X-Tenant-Id",
		} {
			request.Out.Header.Del(name)
		}
		request.Out.Header.Set(notificationCredentialHeader, apiKey)
		request.Out.Host = upstreamHost
	}
}
```

Rewrite xóa Cookie, Authorization, API key incoming và các header user/roles/tenant liệt kê trong code, rồi gắn AO API key từ cấu hình server và đặt Host upstream. Ví dụ browser có cookie phiên đăng nhập Maestro: cookie đó không tự được chuyển nguyên sang AO ở nhánh này.

Đây là thay thông tin dùng để gọi hệ thống phía sau. Nó không phải parse STOMP frame hoặc quyết định quyền cho từng device được subscribe trong frame.

## 6. Response, timeout và lỗi quay về client ở đâu?

Code thật — [NewReverseProxy](/home/viet/apps/maestro-api-gateway/modules/infra/websocket/proxy.go:18):

```go
func NewReverseProxy(target *url.URL, rewrite func(*httputil.ProxyRequest)) http.Handler {
	fixedTarget := *target
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.ResponseHeaderTimeout = upstreamResponseHeaderTimeout
	return &httputil.ReverseProxy{
		Transport: transport,
		Rewrite: func(request *httputil.ProxyRequest) {
			request.SetURL(&fixedTarget)
			if rewrite != nil {
				rewrite(request)
			}
		},
		FlushInterval: -1,
		ErrorHandler: func(w http.ResponseWriter, request *http.Request, err error) {
			slog.ErrorContext(
				request.Context(),
				"upstream proxy request failed",
				"failure_class",
				proxyFailureClass(err),
			)
			http.Error(w, http.StatusText(http.StatusBadGateway), http.StatusBadGateway)
		},
	}
}
```

`ReverseProxy` xử lý request/response và upgrade transport. `FlushInterval: -1` yêu cầu flush dữ liệu ngay theo cơ chế proxy. `ResponseHeaderTimeout` trong transport là 45 giây; route timeout bằng 0 không loại bỏ giới hạn chờ response headers đó.

Khi proxy gặp lỗi, `ErrorHandler` ghi failure class rồi trả HTTP 502. Trong response thành công hoặc stream đang hoạt động, bytes được chuyển về phía client qua proxy/Envoy; proxy này không đổi message thành `RawResponse` hay `HttpBody` của module gRPC.

## 7. Giữ proxy trong suốt được gì, thiếu điều gì?

Giữ transport proxy giúp tương thích các kiểu kết nối SockJS và WebSocket mà không phải tự viết lại protocol message. Đổi lại, đoạn code này không hiểu các STOMP destination/device để áp quyền riêng theo từng frame. Handshake đã qua auth không chứng minh mọi subscription bên trong đã được authorize.

Muốn biết một subscription của device được kiểm tra thế nào, cần theo nơi xử lý protocol/business subscription. File proxy chỉ cung cấp bằng chứng về route, target, headers, Origin và chuyển tiếp transport.

## Tự lần theo — có lời giải

**Câu 1. Vì sao notification route cần đứng trước prefix `/tech-toolbox` rộng?**

Route rộng có thể khớp trước và gửi request vào cluster gRPC Tech Toolbox, trong khi notification cần websocket HTTP proxy. Thứ tự route quyết định request có đến đúng transport service không.

**Câu 2. `notification.go` có chứng minh từng STOMP subscription được kiểm tra quyền device không?**

Không. File này không parse STOMP destination/body. Nó kiểm tra HTTP request/Origin và chuyển tiếp transport; quyền theo subscription phải được kiểm tra ở nơi xử lý message tương ứng.

**Câu 3. `/notification/info` có bắt buộc là một WebSocket đã upgrade không?**

Không. SockJS có các request HTTP thăm dò/thông tin và các fallback transport. Proxy cần giữ đường đi cho chúng, ngoài khả năng upgrade WebSocket.

**Câu 4. Route timeout 0 có nghĩa không còn timeout nào không?**

Không. Proxy transport đặt `ResponseHeaderTimeout` 45 giây. Hai cấu hình giới hạn hai phần khác nhau: timeout toàn route và chờ headers từ upstream.

**Câu 5. Notification về tới browser rồi UI Watch đổi qua đâu?**

Client FE parse message và gọi handler đã gắn trong `useTechToolboxRealtimeLifecycle`; action cập nhật store, rồi bảng/chart đọc state mới. Đó là luồng phía FE đã giải thích ở bộ TechToolbox, không phải callback render nằm trong Go proxy.
