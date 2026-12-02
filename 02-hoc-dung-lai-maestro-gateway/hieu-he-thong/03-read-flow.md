# 03 — Read flow: từ Data Tree tới AO và trở lại UI

[Lộ trình 5 nhóm kiến thức](README.md) · [Mục lục Maestro](../README.md)

Đối chiếu source local ngày **02/12/2026**. “Đã thấy trong source” mô tả code đọc được; chưa có nghĩa đã chạy qua môi trường thật. Vai trò nghiệp vụ dùng để học được phân biệt với role kỹ thuật cấu hình trong policy. Tài liệu không dùng environment hoặc credentials của dự án.

## 1. Learning objectives

Bạn trace được một lần mở nhánh Data Tree từ route/component đến request, RPC, adapter và response. Bạn giải thích loading, success, empty, error, retry và cache theo code thực tế; không gán realtime update của Watch List cho Data Tree.

## 2. Fundamental concepts

### Chốt điểm bắt đầu và điều kiện trước

Shell có route `${TECHTOOLBOX_PATH}/*`; constant hiện là `/techtoolbox`. Route bọc `ProtectedRoute` và tải remote Tech Toolbox. App gọi session/realtime hooks và render Layout/Main. Đây không phải route `/devices/:id` được giả định từ tên feature. Khi chạy app standalone, bootstrap của remote cũng dựng App với QueryClientProvider.

Trong Sidebar, người dùng chọn/load device. `ParamsTree` chỉ bật root query khi `loadedDevice.id` trùng `sessionReadyDeviceId`. Bài này bắt đầu khi data session đã ready; [bài 05](05-write-flow.md) giải thích các request để đạt điều kiện đó.

### Mỗi bước đổi dữ liệu gì?

| Bước | Input → output | Nơi thực hiện |
|---|---|---|
| Mở branch | `isOpen=false` → true, có JSON path | BranchNode |
| Chuẩn bị query | Trim device/path, tạo query key, truyền signal | RawData.query |
| Gửi HTTP | GET `/tech-toolbox/v1/devices/{deviceId}/raw-data`, `singleLayer=true`, JSON path khi có | RawData.api và MaestroService |
| Auth/route/transcode | Request được kiểm tra rồi chuyển tới RPC | Gateway filters + descriptor |
| Nhận RPC | Validate device ID, lấy tenant từ trusted context, resolve capability | GetDeviceRawData |
| Gọi AO | Device ID đổi thành query `deviceUniqueId`; giữ jsonPath/singleLayer | Adapter và AO client |
| Trả kết quả | AO bytes/content type → HttpBody → HTTP response | Client/adapter/handler/transcoder |
| Hiển thị | Kiểm tra object, build tree nodes và render | API guard, query, BranchNode/ParamsTree |

`MaestroService` hiện dùng cookie với `withCredentials`; response interceptor còn kiểm tra content type và một số response code. Do đó AO trả body không có nghĩa frontend chắc chắn chấp nhận nó. Nhánh raw-data giữ payload qua HttpBody; không ép mọi endpoint vào một DTO chuẩn hóa giống nhau.

## 3. Mental model

Giữ ba giá trị trên giấy: **deviceId, jsonPath, sessionReadyDeviceId**. Ở mỗi bước hỏi: giá trị được đổi tên, validate, làm key hay gửi đi? Làm vậy sẽ thấy cache key và readiness phục vụ cùng mục tiêu: không hiển thị dữ liệu nhầm thiết bị.

## 4. Worked examples

```mermaid
sequenceDiagram
    actor User
    participant UI as BranchNode / Query
    participant GW as Envoy + auth
    participant Core as Tech Toolbox handler
    participant AO as AO
    User->>UI: Mở nhánh trên device đã ready
    UI->>GW: GET raw-data với JSON path
    GW->>Core: GetDeviceRawData
    Core->>Core: Validate + resolve tenant capability
    Core->>AO: GET cpe-control-service/raw-data
    AO-->>Core: Payload + content type hoặc lỗi
    Core-->>GW: HttpBody hoặc gRPC status
    GW-->>UI: HTTP response
    UI-->>User: Nodes / empty / error + Retry
```

Điều kiện bật root query được giữ ngay ở UI:

Code trích từ [ParamsTree.tsx](/home/viet/apps/vedge-ui-v2/apps/techtoolbox/src/components/layout/Sidebar/DataTree/ParamsTree.tsx:12). Đây là đoạn đọc cơ chế; imports và phần còn lại nằm trong source.

```tsx
  const deviceId = loadedDevice?.id?.trim() ?? '';
  const enabled = Boolean(deviceId && sessionReadyDeviceId === deviceId);
  const rootQuery = useGetTechToolboxRawData({ deviceId, jsonPath: '', enabled });
```

Root hiển thị session loading trước, rồi query loading. Error có nút Retry; response object không có node tạo empty state. BranchNode cũng có loading/error/empty riêng để một nhánh lỗi không bị diễn giải thành toàn bộ tree rỗng.

### Giữ một input cụ thể khi lần theo

Ví dụ học tập: device `cpe-1`, mở nhánh `Device.WiFi`. API frontend tạo request tương đương bên dưới; đây không phải kết quả gọi provider thật.

```http
GET /tech-toolbox/v1/devices/cpe-1/raw-data?singleLayer=true&jsonPath=Device.WiFi
```

Handler nhận device ID và JSON path qua protobuf. AO client gửi chúng tới `/cpe-control-service/raw-data` với `deviceUniqueId=cpe-1`, `jsonPath=Device.WiFi`, `singleLayer=true`. Tenant không được thêm vào ví dụ như một header tùy ý do người học tự khai.

`single_layer` trong protobuf có presence: bỏ field thì handler mặc định true; gửi false rõ ràng thì handler giữ false. Frontend của flow này luôn gửi true. Phân biệt contract backend hỗ trợ với lựa chọn frontend đang sử dụng giúp bạn tránh suy ra false là không hợp lệ chỉ vì UI không gửi nó.

### Cache, retry và realtime

Query key gồm device và JSON path. Options đặt staleTime/gcTime là Infinity, tắt refetch khi mount/focus/reconnect. Retry riêng của raw-data cho phép tối đa một retry với Axios network error hoặc HTTP >=500; không suy từ default QueryClient `retry:3` sang query này. Khi chuyển device, session hook cancel/remove raw-data queries của device cũ.

Data Tree ở đây là snapshot đọc khi cần; không có bằng chứng nó tự patch từ mỗi STOMP frame. Watch List/Graph là nhánh khác: `TechToolboxRealtimeClient` parse metric frame, lifecycle hook gọi action, action sửa store, bảng đọc store render lại. Nếu socket đứt, React Query snapshot không tự trở thành dữ liệu realtime mới.

## 5. Why & Trade-offs

Lazy branch fetch giảm lượng dữ liệu ban đầu nhưng người dùng có thể thấy loading nhiều lần. Cache lâu giúp tránh gọi lặp nhưng cần lifecycle/invalidation rõ để không trình bày snapshot như dữ liệu luôn mới. Retry một read có thể hữu ích; tự retry một write có side effect cần hợp đồng khác.

## 6. Bài tập đọc hệ thống

1. Server log không thấy GET raw-data khi UI hiện “session loading”: kiểm tra bước nào trước?
2. HTTP thành công nhưng UI error: nêu hai điểm có thể reject response.
3. Vì sao mất socket chưa đủ kết luận Data Tree query bị lỗi?
4. Hãy trace một branch theo device ID, JSON path, query key, AO query parameter và render state.

## 7. Lời giải

<details>
<summary>Mở giải thích và đáp án</summary>

1. Kiểm tra loaded device, readiness ID và session lifecycle. Query có thể chưa được enable, chưa tới network.
2. Shared response interceptor có thể reject content type/business code; raw-data API còn yêu cầu body là object. Cần xem response và nhánh code thật, không đoán từ status 200.
3. Socket là đường update metric/log; Data Tree GET có lifecycle và cache riêng. Một đường hoạt động không chứng minh đường kia hoạt động.
4. Mở BranchNode → hook query → API → gateway → handler → AO adapter/client. Giữ ID/path xuyên các bước rồi đi ngược response về buildParamsTree. Nếu dữ liệu không xuất hiện, tìm checkpoint đầu tiên khác expected.

</details>

## Đọc tiếp và nguồn đối chiếu

[Bài 04 — Domain & Data](04-domain-data.md) · [Backend raw-data chi tiết](../luong-maestro/04-raw-data-end-to-end.md) · [Session 008](../sessions/008/BAI-HOC.md).

Nguồn: [App.tsx](/home/viet/apps/vedge-ui-v2/main/src/App.tsx); [index.ts](/home/viet/apps/vedge-ui-v2/main/src/constants/index.ts); [index.tsx](/home/viet/apps/vedge-ui-v2/apps/techtoolbox/src/components/layout/Sidebar/DataTree/BranchNode/index.tsx); [TechToolboxRawData.api.ts](/home/viet/apps/vedge-ui-v2/apps/techtoolbox/src/queries/TechToolboxRawData/TechToolboxRawData.api.ts); [TechToolboxRawData.query.ts](/home/viet/apps/vedge-ui-v2/apps/techtoolbox/src/queries/TechToolboxRawData/TechToolboxRawData.query.ts); [maestroService.ts](/home/viet/apps/vedge-ui-v2/services/src/api/maestroService.ts); [raw_data.go](/home/viet/apps/maestro-api-gateway/modules/core/techtoolbox/internal/handlers/raw_data.go); [tech_toolbox.go](/home/viet/apps/maestro-api-gateway/modules/core/pkg/extapi/ao/tech_toolbox.go).
