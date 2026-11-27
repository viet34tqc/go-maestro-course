# 04 — Một request raw-data đi và về qua từng hàm

[Quay lại bản đồ](../LUONG-BEN-TRONG-MAESTRO.md)

Đối chiếu mã nguồn local ngày **23/11/2026**, checkout `420b7654`. Các đoạn “Code thật” được trích nguyên văn; phần import hoặc helper có thể nằm ngoài đoạn trích. Ví dụ đầu vào dùng để lần theo code, không phải kết quả gọi môi trường thật.

## 1. Ví dụ đầu vào và kết quả mong chờ

Caller hỏi raw-data của `cpe-1`, đường dẫn `Device.WiFi`, bỏ `singleLayer`. Giả sử tenant đã được xác minh và chọn AO, handler sẽ mặc định `singleLayer = true`, gọi AO rồi đưa bytes trả về thành `HttpBody`.

```text
HTTP /tech-toolbox/v1/devices/cpe-1/raw-data?jsonPath=Device.WiFi
  → Envoy → RPC GetDeviceRawData
  → Handler.GetDeviceRawData
      → rawDataRepository → chọn AO adapter theo tenant
      → domain.Query
      → adapter.GetDeviceRawData
          → Client.GetTechToolboxRawData
              → extapi.Get[RawResponse] → Client.doRequest → http.Client.Do
          ← RawResponse → domain.Response
      ← domain.Response → newRawHTTPBody
  ← HttpBody → gRPC runtime → Envoy → HTTP caller
```

## 2. Dữ liệu đang có ở từng chặng

| Chặng | Giá trị minh họa | Mạng đã được gọi chưa? |
| --- | --- | --- |
| Protobuf request vào handler | Device `cpe-1`, path `Device.WiFi`, `SingleLayer == nil` | Request đã tới module, chưa gọi AO. |
| Sau kiểm tra/default | Device đã trim, `singleLayer = true` | Chưa. |
| Domain query | `Query{DeviceID: "cpe-1", JSONPath: "Device.WiFi", SingleLayer: true}` | Chưa. |
| Query của AO client | Cùng giá trị, kiểu `TechToolboxRawDataQuery` | Chưa. |
| `url.Values` | `deviceUniqueId=cpe-1`, `jsonPath=Device.WiFi`, `singleLayer=true` | Mới chuẩn bị tham số. |
| `http.Client.Do` trong extapi | Request đến AO `/cpe-control-service/raw-data` | Đây là bước thực hiện HTTP. |
| Kết quả thành công | Bytes và `Content-Type` | Các hàm phía trên nhận kết quả trả về. |

## 3. Handler kiểm tra gì trước khi gọi repository?

Code thật — [Handler.GetDeviceRawData](/home/viet/apps/maestro-api-gateway/modules/core/techtoolbox/internal/handlers/raw_data.go:17):

```go
func (h *Handler) GetDeviceRawData(
	ctx context.Context,
	req *pb.GetDeviceRawDataRequest,
) (*httpbody.HttpBody, error) {
	ctx, span := h.tracer.Start(ctx, "GetDeviceRawData")
	defer span.End()

	deviceID := strings.TrimSpace(req.GetDeviceId())
	if deviceID == "" {
		return nil, status.Error(codes.InvalidArgument, "deviceId is required")
	}
	repository, err := h.rawDataRepository(ctx)
	if err != nil {
		return nil, err
	}

	singleLayer := true
	if req.SingleLayer != nil {
		singleLayer = req.GetSingleLayer()
	}
	response, err := repository.GetDeviceRawData(ctx, domain.Query{
		DeviceID:    deviceID,
		JSONPath:    req.GetJsonPath(),
		SingleLayer: singleLayer,
	})
	if err != nil {
		return nil, techToolboxErrorToStatus("get device raw data", err)
	}
	if response == nil {
		return newRawHTTPBody("", nil), nil
	}
	return newRawHTTPBody(response.ContentType, response.Data), nil
}
```

Handler tạo span, trim device ID và từ chối ID rỗng. Sau đó gọi `rawDataRepository(ctx)` để lấy đúng implementation theo tenant. Optional bool được đọc theo cả sự hiện diện của field:

- Không gửi: `req.SingleLayer == nil` → giữ mặc định `true`.
- Gửi `false`: pointer khác nil → dùng `false`.
- Gửi `true`: pointer khác nil → dùng `true`.

Getter đơn lẻ không đủ phân biệt “không gửi” với “gửi false”. Đây là lý do code kiểm tra pointer trước khi đọc getter.

## 4. Interface và adapter nối hai kiểu dữ liệu nào?

Code thật — [entity.go](/home/viet/apps/maestro-api-gateway/modules/core/techtoolbox/internal/domain/rawdata/entity.go:1):

```go
package rawdata

type Query struct {
	DeviceID    string
	JSONPath    string
	SingleLayer bool
}

type Response struct {
	ContentType string
	Data        []byte
}
```

Code thật — [repository.go](/home/viet/apps/maestro-api-gateway/modules/core/techtoolbox/internal/domain/rawdata/repository.go:1):

```go
package rawdata

import "context"

type Repository interface {
	GetDeviceRawData(context.Context, Query) (*Response, error)
}
```

Code thật — [adapter.GetDeviceRawData](/home/viet/apps/maestro-api-gateway/modules/core/techtoolbox/internal/adapters/ao/raw_data.go:12):

```go
func (a *adapter) GetDeviceRawData(
	ctx context.Context,
	query domain.Query,
) (*domain.Response, error) {
	response, err := a.client.GetTechToolboxRawData(ctx, extao.TechToolboxRawDataQuery{
		DeviceID:    query.DeviceID,
		JSONPath:    query.JSONPath,
		SingleLayer: query.SingleLayer,
	})
	if err != nil {
		return nil, fmt.Errorf("get Tech Toolbox device raw data: %w", err)
	}
	return rawDataResponse(response), nil
}
```

Handler biết `domain.Query` và method của `domain.Repository`. AO adapter nhận kiểu đó, tạo query của AO client rồi gọi `a.client.GetTechToolboxRawData`. Adapter là object Go trong cùng module, không phải một service mạng mới.

Nếu AO client đổi tên field/tham số, phần nối tương ứng có thể đổi ở adapter/client thay vì bắt handler dùng trực tiếp mọi kiểu dữ liệu của AO. Đổi lại, có thêm bước chép field. Với luồng đơn giản này code chưa có một usecase layer riêng; không cần tìm một function trung gian không tồn tại.

## 5. AO client tạo request như thế nào?

Code thật — [Client.GetTechToolboxRawData](/home/viet/apps/maestro-api-gateway/modules/core/pkg/extapi/ao/tech_toolbox.go:20):

```go
func (c *Client) GetTechToolboxRawData(
	ctx context.Context,
	query TechToolboxRawDataQuery,
) (*extapi.RawResponse, error) {
	values := url.Values{}
	values.Set("deviceUniqueId", query.DeviceID)
	values.Set("singleLayer", strconv.FormatBool(query.SingleLayer))
	if query.JSONPath != "" {
		values.Set("jsonPath", query.JSONPath)
	}

	out, err := extapi.Get[extapi.RawResponse](
		ctx,
		c.base,
		techToolboxRawDataPath,
		extapi.WithParams(values),
	)
	if err != nil {
		return nil, err
	}
	return &out, nil
}
```

`DeviceID` đổi tên thành query parameter `deviceUniqueId`. Bool được chuyển thành chuỗi bằng `strconv.FormatBool`. `jsonPath` chỉ được thêm khi chuỗi không rỗng. `extapi.Get[extapi.RawResponse]` chọn nhánh trả bytes/content type; bài 05 mở tiếp phần gửi HTTP và đọc body.

Thứ tự các parameter trong URL không phải thứ cần học thuộc. Cần giữ đúng tên và giá trị khi đối chiếu request AO.

## 6. Kết quả quay về qua những hàm nào?

Ví dụ AO trả body `[1,2]` và content type `application/json`:

```text
decodeResponse[RawResponse]: giữ ContentType và Data=[]byte("[1,2]")
  → Client.GetTechToolboxRawData trả *RawResponse
  → adapter.rawDataResponse: copy bytes sang domain.Response
  → Handler.GetDeviceRawData: newRawHTTPBody(ContentType, Data)
  → *httpbody.HttpBody
  → gRPC response về Envoy → HTTP body cho caller
```

Không có bước bắt buộc đổi `[1,2]` thành `map[string]any`. Handler cũng xử lý `response == nil` bằng body mặc định rỗng theo helper. Khi repository trả lỗi, handler không đi tiếp nhánh thành công mà gọi `techToolboxErrorToStatus`.

## Tự lần theo — có lời giải

**Câu 1. Không gửi `singleLayer`, AO nhận gì?**

Nếu request qua các bước kiểm tra và resolve thành công, AO nhận query `singleLayer=true`. Handler chủ động đặt mặc định `true` trước khi tạo domain query.

**Câu 2. Chủ động gửi `singleLayer=false` có bị đổi thành true không?**

Không. Presence của optional bool được giữ trong `req.SingleLayer`. Pointer khác nil làm handler đọc giá trị `false` và client gửi chuỗi `false`.

**Câu 3. Device ID chỉ có khoảng trắng có gọi AO không?**

Không. Handler trim thành rỗng và trả `InvalidArgument` ngay, trước `rawDataRepository` và trước HTTP.

**Câu 4. Bỏ `jsonPath` thì AO nhận chuỗi rỗng hay không có parameter?**

AO client chỉ thêm parameter nếu `query.JSONPath != ""`. Với chuỗi rỗng, URL không có query parameter `jsonPath` trong bước này.

**Câu 5. Response sai thì đặt breakpoint theo chuỗi nào?**

Handler input/default → repository đã resolve → query vào AO adapter → `url.Values` trong AO client → HTTP status/body trong extapi → `RawResponse` → `domain.Response` → `HttpBody`. Nếu bytes đã sai ở response AO, sửa formatter HTTP phía cuối sẽ không giải thích được nguyên nhân upstream.
