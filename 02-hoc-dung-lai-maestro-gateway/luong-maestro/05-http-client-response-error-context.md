# 05 — HTTP client gửi request, đọc body và trả lỗi về thế nào?

[Quay lại bản đồ](../LUONG-BEN-TRONG-MAESTRO.md)

Đối chiếu mã nguồn local ngày **23/11/2026**, checkout `420b7654`. Các đoạn “Code thật” được trích nguyên văn; phần import hoặc helper có thể nằm ngoài đoạn trích. Ví dụ đầu vào dùng để lần theo code, không phải kết quả gọi môi trường thật.

## 1. Ví dụ: cùng một call AO có ba kiểu kết thúc

Với cùng request raw-data, AO có thể trả HTTP 200 kèm `[1,2]`, HTTP 409 kèm `{"message":"already running"}`, hoặc network lỗi trước khi có response. Ba trường hợp đi qua các nhánh khác nhau trong `extapi`.

```text
extapi.Get[RawResponse]
  → Client.doRequest
      → tạo URL/body → http.NewRequestWithContext
      → applyAuth → gắn headers/trace
      → c.http.Do(req)
          ├─ lỗi network: trả error, không decode response
          ├─ status không được chấp nhận: StatusError
          └─ thành công: decodeResponse[RawResponse]
  → AO adapter: wrap lỗi hoặc map response
  → handler: techToolboxErrorToStatus hoặc newRawHTTPBody
```

## 2. Đâu là bước gọi mạng và ai đóng body?

Code thật — [Client.doRequest](/home/viet/apps/maestro-api-gateway/modules/core/pkg/extapi/client.go:425):

```go
func (c *Client) doRequest(ctx context.Context, opts requestOptions, handle func(*http.Response) error) (retErr error) {
	start := time.Now()
	requestURL := c.requestURL(opts)
	ctx, span := tracer.Start(ctx, opts.method+" "+opts.path,
		trace.WithAttributes(
			attribute.String("http.method", opts.method),
			attribute.String("http.url", requestURL),
		),
	)
	defer span.End()

	var r io.Reader
	if opts.body != nil {
		b, err := json.Marshal(opts.body)
		if err != nil {
			return spanErr(span, fmt.Errorf("extapi marshal: %w", err))
		}
		r = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(ctx, opts.method, requestURL, r)
	if err != nil {
		return spanErr(span, fmt.Errorf("extapi new request: %w", err))
	}
	if r != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	c.applyAuth(req)
	for key, value := range opts.headers {
		req.Header.Set(key, value)
	}

	otel.GetTextMapPropagator().Inject(ctx, propagation.HeaderCarrier(req.Header))

	var resp *http.Response
	var respBodyBuf bytes.Buffer
	defer func() {
		c.emitOutgoingLog(ctx, span, opts.method, requestURL, req.Header, opts.body, resp, respBodyBuf.String(), start, retErr)
	}()

	resp, err = c.http.Do(req)
	if err != nil {
		c.observeDuration(opts, "error", start)
		retErr = spanErr(span, fmt.Errorf("extapi %s %s: %w", opts.method, opts.path, err))
		return retErr
	}
	defer resp.Body.Close()

	if c.ingester != nil {
		origBody := resp.Body
		resp.Body = struct {
			io.Reader
			io.Closer
		}{
			Reader: io.TeeReader(origBody, NewLimitWriter(&respBodyBuf, 64<<10)),
			Closer: origBody,
		}
	}

	span.SetAttributes(attribute.Int("http.status_code", resp.StatusCode))
	c.observeDuration(opts, strconv.Itoa(resp.StatusCode), start)

	if resp.StatusCode < 200 || resp.StatusCode >= 300 ||
		(opts.expectedStatus != 0 && resp.StatusCode != opts.expectedStatus) {
		b, readErr := readStatusErrorBody(resp.Body)
		if readErr != nil {
			retErr = spanErr(span, readErr)
			return retErr
		}
		retErr = spanErr(span, &StatusError{
			Method:     opts.method,
			Path:       opts.path,
			StatusCode: resp.StatusCode,
			Body:       b,
		})
		return retErr
	}

	if handle != nil {
		if err := handle(resp); err != nil {
			retErr = spanErr(span, err)
			return retErr
		}
	}

	span.SetStatus(codes.Ok, "")
	return nil
}
```

`http.NewRequestWithContext` tạo request gắn với context, chưa phải thao tác gửi. `c.http.Do(req)` mới bắt đầu trao đổi HTTP. Khi có response dùng được, `defer resp.Body.Close()` đảm nhiệm đóng body khi hàm kết thúc.

`applyAuth` dùng cấu hình credential upstream của client. Nó không mặc định lấy nguyên cookie/token của FE gửi sang AO. Trace được inject vào headers trước khi gửi.

Khi bật ingester, `TeeReader` vừa cho phần đọc response tiếp tục nhận bytes vừa sao chép một phần sang buffer log. Buffer log bị giới hạn 64 KiB; đó là giới hạn phần log, khác với giới hạn body được phép đọc để trả cho caller.

## 3. Body thành công được decode theo type nào?

Code thật — [decodeResponse](/home/viet/apps/maestro-api-gateway/modules/core/pkg/extapi/client.go:365):

```go
func decodeResponse[T any](resp *http.Response, maxBody int64) (T, error) {
	var out T

	switch v := any(&out).(type) {
	case *string:
		data, err := readBufferedResponse(resp.Body, maxBody)
		if err != nil {
			return out, err
		}
		*v = string(data)
	case *[]byte:
		data, err := readBufferedResponse(resp.Body, maxBody)
		if err != nil {
			return out, err
		}
		*v = data
	case *RawResponse:
		data, err := readBufferedResponse(resp.Body, maxBody)
		if err != nil {
			return out, err
		}
		*v = RawResponse{
			ContentType: resp.Header.Get("Content-Type"),
			Data:        data,
		}
	case **RawResponse:
		data, err := readBufferedResponse(resp.Body, maxBody)
		if err != nil {
			return out, err
		}
		*v = &RawResponse{
			ContentType: resp.Header.Get("Content-Type"),
			Data:        data,
		}
	default:
		if err := json.NewDecoder(resp.Body).Decode(&out); err != nil && !errors.Is(err, io.EOF) {
			return out, fmt.Errorf("extapi decode: %w", err)
		}
	}
	return out, nil
}
```

Generic type của lời gọi quyết định nhánh:

| Type đầu ra | Xử lý body |
| --- | --- |
| `string` | Đọc bytes có giới hạn rồi tạo chuỗi. |
| `[]byte` | Đọc và trả bytes. |
| `RawResponse` / `*RawResponse` | Giữ bytes và content type. |
| Kiểu struct khác | Dùng JSON decoder để điền dữ liệu. |

Raw-data dùng `RawResponse`, nên JSON array/scalar hoặc số lớn được giữ trong bytes thay vì chuyển qua map số thực rồi encode lại. Tuy nhiên body raw vẫn chịu giới hạn của `readBufferedResponse`; giữ bytes không có nghĩa đọc không giới hạn.

## 4. Bytes đi ngược đến `HttpBody` như thế nào?

Code thật — [rawDataResponse](/home/viet/apps/maestro-api-gateway/modules/core/techtoolbox/internal/adapters/ao/raw_data.go:27):

```go
func rawDataResponse(response *extapi.RawResponse) *domain.Response {
	if response == nil {
		return &domain.Response{}
	}
	return &domain.Response{
		ContentType: response.ContentType,
		Data:        append([]byte(nil), response.Data...),
	}
}
```

Code thật — [newRawHTTPBody](/home/viet/apps/maestro-api-gateway/modules/core/techtoolbox/internal/handlers/session.go:152):

```go
func newRawHTTPBody(contentType string, data []byte) *httpbody.HttpBody {
	contentType = strings.TrimSpace(contentType)
	if contentType == "" {
		contentType = defaultContentType
	}
	return &httpbody.HttpBody{
		ContentType: contentType,
		Data:        append([]byte(nil), data...),
	}
}
```

`rawDataResponse` copy `response.Data` sang slice của domain response. `newRawHTTPBody` copy tiếp vào body trả về, đồng thời default content type rỗng thành `application/json`. Copy slice giúp các bước không vô tình cùng sửa backing array.

Ví dụ AO trả `[1,2]`: bytes qua các bước vẫn biểu diễn mảng đó; handler không tự bọc thành `{"data":[1,2]}`. Cách này giữ response gần upstream nhưng gateway ít có thông tin schema để kiểm tra hoặc biến đổi từng field.

## 5. Body lỗi đi đường nào?

Code thật — [techToolboxErrorToStatus](/home/viet/apps/maestro-api-gateway/modules/core/techtoolbox/internal/handlers/session.go:163):

```go
func techToolboxErrorToStatus(operation string, err error) error {
	var statusErr *extapi.StatusError
	if errors.As(err, &statusErr) {
		code := codes.Internal
		switch statusErr.StatusCode {
		case http.StatusBadRequest:
			code = codes.InvalidArgument
		case http.StatusUnauthorized:
			code = codes.Unauthenticated
		case http.StatusForbidden:
			code = codes.PermissionDenied
		case http.StatusNotFound:
			code = codes.NotFound
		case http.StatusConflict:
			code = codes.AlreadyExists
		}
		return status.Errorf(code, "%s: %s", operation, providerMessage(statusErr))
	}
	return status.Errorf(codes.Internal, "%s: %v", operation, err)
}
```

Code thật — [providerMessage](/home/viet/apps/maestro-api-gateway/modules/core/techtoolbox/internal/handlers/session.go:184):

```go
func providerMessage(statusErr *extapi.StatusError) string {
	var response struct {
		Message string `json:"message"`
	}
	if err := json.Unmarshal(statusErr.Body, &response); err == nil {
		if message := strings.TrimSpace(response.Message); message != "" {
			return message
		}
	}
	return fmt.Sprint(statusErr)
}
```

Status không được chấp nhận trong `doRequest` tạo `*extapi.StatusError`. AO adapter dùng `%w` để giữ nguyên nguyên nhân khi thêm thông tin. Handler dùng `errors.As` tìm lại `StatusError` qua các lớp wrap:

| HTTP status từ AO | gRPC code handler tạo |
| --- | --- |
| 400 | `InvalidArgument` |
| 401 | `Unauthenticated` |
| 403 | `PermissionDenied` |
| 404 | `NotFound` |
| 409 | `AlreadyExists` |
| Các status khác qua mapper này | `Internal` |

`providerMessage` ưu tiên field JSON `message` không rỗng. Nếu không dùng được thì lấy text của error. Mapper thêm prefix operation, nên đây là chuyển đổi lỗi chứ không chuyển nguyên status/body AO tới HTTP caller. Envoy còn thực hiện phần chuyển gRPC status về HTTP.

## 6. Caller hủy hoặc hết thời gian thì context làm gì?

Handler truyền `ctx` xuống adapter, AO client và `NewRequestWithContext`. Nếu context bị hủy/hết hạn, HTTP I/O có thể dừng theo context. Nhưng **dừng I/O** và **chọn mã lỗi trả về** là hai bước riêng.

Trong mapper raw-data hiện tại, lỗi không phải `StatusError`, kể cả context error qua nhánh này, được chuyển thành `Internal`. Không thể chỉ thấy `ctx` được truyền đầy đủ rồi kết luận caller luôn nhận `Canceled` hay `DeadlineExceeded`.

## Tự lần theo — có lời giải

**Câu 1. AO trả 409 kèm `{"message":"already running"}` thì raw-data handler trả gì?**

`doRequest` tạo `StatusError`; adapter giữ error chain bằng `%w`; mapper tìm được status 409 và trả gRPC `AlreadyExists` với message `get device raw data: already running`. Sau đó gateway xử lý phần chuyển về HTTP.

**Câu 2. Đổi `%w` thành `%v` trong adapter làm mất gì?**

Chuỗi lỗi vẫn còn để đọc, nhưng wrapper không còn giữ nguyên nguyên nhân trong error chain. `errors.As` ở handler không tìm được `StatusError` qua wrapper đó, nên có thể rơi vào nhánh `Internal` thay vì mapping theo status AO.

**Câu 3. AO trả `[1,2]` có bắt buộc chuyển thành object không?**

Không. Lời gọi dùng `RawResponse`; decode giữ bytes rồi adapter/handler đưa chúng vào `HttpBody`.

**Câu 4. `http.Client.Do` lỗi thì có đọc `resp.Body` như trường hợp HTTP 500 không?**

Không trong nhánh lỗi của hàm này. `Do` lỗi được wrap rồi trả ngay. HTTP 500 có response/status/body và đi nhánh `StatusError`; hai trường hợp cần được quan sát riêng.

**Câu 5. Cancellation có chứng minh AO chưa thực hiện tác vụ không?**

Không. Nó có thể kết thúc việc chờ/gửi/đọc ở client, nhưng server có thể đã xử lý request trước đó. Với thao tác gây thay đổi, cần hiểu cơ chế chống lặp trước khi retry; riêng luồng raw-data này là lần đọc dữ liệu.
