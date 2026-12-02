# 04 — Domain Model & Data Flow: dữ liệu thuộc về ai?

[Lộ trình 5 nhóm kiến thức](README.md) · [Mục lục Maestro](../README.md)

Đối chiếu source local ngày **02/12/2026**. “Đã thấy trong source” mô tả code đọc được; chưa có nghĩa đã chạy qua môi trường thật. Vai trò nghiệp vụ dùng để học được phân biệt với role kỹ thuật cấu hình trong policy. Tài liệu không dùng environment hoặc credentials của dự án.

## 1. Learning objectives

Bạn lập được glossary, quan hệ và ownership map cho use case. Bạn phân biệt login session, provider data session, query cache và UI subscription; không gán một lifecycle giả định cho mọi Device.

## 2. Fundamental concepts

### Cùng một từ có thể chỉ những thứ khác nhau

**Entity** có identity/lifecycle cần theo dõi. **Value/query** mô tả dữ liệu hoặc yêu cầu; nó không nhất thiết có bản ghi DB. Một struct Go không mặc nhiên là một table. Domain Model là cách mô tả ý nghĩa và quy tắc, còn database schema chỉ là một cách lưu một phần dữ liệu đó.

| Khái niệm | Identity/scope quan trọng | Owner/authority của thông tin | Nơi giữ bản đang dùng |
|---|---|---|---|
| Tenant | Tenant ID từ identity/context tin cậy | Cấu hình tenant/policy của hệ thống | Registry/config và storage theo chức năng |
| Principal | User/service-key và tenant/roles đã xác minh | Identity/policy services | Trusted assertion/context, session storage khi dùng |
| Device được chọn | Device ID trong scope provider/tenant | Dữ liệu thiết bị do provider quản lý trong flow này | Frontend giữ selection/view model |
| Login session | Opaque session ID | Maestro user service | Redis/session implementation theo cấu hình |
| AO data session | Device, dataset, service, clientSession | AO session manager; frontend điều phối lifecycle | AO có trạng thái; frontend giữ identity trong controller |
| Raw-data snapshot | Device ID + JSON path ở client hiện tại | AO response là nguồn đọc của nhánh này | React Query cache và UI nodes |
| Watch List entry | Widget + device + parameter | Frontend quản lý subscription/view hiện tại | Zustand store; metric value được cập nhật từ snapshot/frame |
| Tenant widget visibility config | Tenant và component key | Maestro config service/database | PostgreSQL; Redis cache là bản phục vụ đọc |
| Async ping job mapping | Job/device/tenant/provider theo contract job | Maestro giữ mapping, provider thực hiện job | PostgreSQL mapping và provider job state |

Hai hàng cuối mở rộng ra flow khác để đối chiếu; chúng không nằm trong raw-data request chỉ vì cùng ứng dụng có PostgreSQL.

### Quan hệ không nhất thiết là foreign key

Một principal có tenant scope. Tenant router chọn adapter hỗ trợ capability cho tenant. Một device có nhiều parameter paths; một data session gắn dataset và client session; nhiều UI entries có thể cùng quan sát một metric. Các quan hệ này không chứng minh có bảng `devices`, `parameters` và foreign keys tương ứng trong Maestro production.

```mermaid
flowchart LR
    P[Principal] -->|Trusted tenant scope| T[Tenant]
    T -->|Capability config| A[Provider adapter]
    A --> D[Device tại provider]
    D --> S[Dataset / data session]
    D --> R[Raw snapshot theo JSON path]
    R --> V[UI tree / Watch List view]
    F[Realtime frames] --> V
```

Đây là conceptual relationship diagram cho flow, không phải ERD database.

### Lifecycle phải gắn đúng owner

Device online/offline là thông tin hoạt động của thiết bị. Loaded/unloaded là selection phía UI. Data-session ready là điều kiện thu thập dữ liệu. Socket connected là trạng thái kết nối. Bốn trạng thái có thể khác nhau; device online không chứng minh socket đã connected.

Không có bằng chứng từ các file đang đọc cho lifecycle toàn sản phẩm `Created → Provisioning → Online → Offline → Decommissioned`. Nếu cần lifecycle đó, phải tìm feature provisioning, authority và rule chuyển trạng thái riêng.

### State transitions của lifecycle phía frontend

Sơ đồ dưới đặt tên trạng thái để giải thích code; không phải enum database hay state machine chính thức của AO:

```mermaid
stateDiagram-v2
    [*] --> Idle
    Idle --> Checking: Load device và lấy dataset
    Checking --> ReadyReused: Precheck thấy done
    Checking --> Registering: Chưa done
    Registering --> Polling: Register resolve
    Polling --> ReadyOwned: Đúng dataset đạt done
    Checking --> Failed: Request lỗi
    Registering --> Failed: Request lỗi hoặc timeout
    Polling --> Failed: Provider timeout hoặc request lỗi
    ReadyOwned --> Stopping: Unload hoặc switch
    ReadyReused --> Stopping: Unload hoặc switch
    Failed --> Stopping: Cleanup
    Stopping --> Idle: Local cleanup kết thúc
```

Load thiết bị khác hoặc unmount cũng có thể hủy bước Checking/Registering/Polling; các nhánh đó được lược khỏi sơ đồ cho dễ đọc. “Local cleanup kết thúc” không chứng minh provider đã hủy resource. Chỉ nhánh đã attempt register mới thử deregister; ReadyReused không có quyền sở hữu session mới của lifecycle này.

## 3. Mental model

Với mỗi field, hỏi: **Ai tạo? Ai được sửa? Lưu ở đâu? Ai chỉ giữ bản sao? Khi nào hết hiệu lực?**

“Source of truth” không có nghĩa một database giữ tất cả. AO có thể là authority cho dữ liệu thiết bị, PostgreSQL cho widget config, Redis cho trạng thái session và frontend cho selection tạm của người dùng.

## 4. Worked examples

Một identity được dùng lại cho data-session operations:

Code trích từ [TechToolboxSession.type.ts](/home/viet/apps/vedge-ui-v2/apps/techtoolbox/src/queries/TechToolboxSession/TechToolboxSession.type.ts:19). Đây là đoạn đọc cơ chế; imports và phần còn lại nằm trong source.

```ts
export type TechToolboxSessionIdentity = {
  deviceId: string;
  service: 'vedge_client';
  clientSession: string;
  datasetId: number;
};
```

`clientSession` ở đây không phải cookie đăng nhập và không phải trusted tenant ID. Nó giúp liên hệ các request register/keep-alive/deregister của cùng lifecycle.

| Dữ liệu thay đổi | Bên thay đổi | Các thành phần bị ảnh hưởng |
|---|---|---|
| loadedDevice | UI action/store | Hook cleanup/start, readiness, raw-data cache, metric activation |
| subscription state đạt done | AO; frontend đọc qua API | Hook publish readiness, ParamsTree bật GET |
| Metric frame mới | Provider phát, client parse | Metric action cập nhật entry; table/chart render |
| Widget visibility config | Admin/service theo quyền | DB update, cache sync/invalidation, lần đọc runtime tiếp theo |

Một rule quan trọng: chỉ publish readiness cho device còn đang được chọn. Với dữ liệu lâu bền, rule khác là update trong đúng tenant scope. Không dùng một invariant chung chung cho mọi entity.

## 5. Why & Trade-offs

Lưu local state giúp UI nhanh và dễ cleanup, nhưng nó không bền qua restart và không xác minh quyền. Lưu mapping trong PostgreSQL giúp request sau/replica khác tra cứu được, nhưng không biến side effect của AO thành transaction của Maestro. Cache giúp giảm đọc, đổi lại cần hiểu stale data và invalidation.

## 6. Bài tập đọc hệ thống

1. Nếu logout thành công, có thể kết luận AO data session đã deregister thành công không?
2. Nếu query cache có raw-data, nó có phải nguồn quyết định quyền truy cập không?
3. Hãy lập ownership map cho widget config: ai ghi bền, ai giữ cache, ai render?
4. “Device đã load nhưng socket disconnected” có mâu thuẫn không?

## 7. Lời giải

<details>
<summary>Mở giải thích và đáp án</summary>

1. Không. Đây là hai lifecycle/owner khác nhau. Muốn kết luận cleanup AO phải có evidence của flow đó.
2. Không. Cache không tự tạo authority cho identity/policy. Đổi tenant/logout cần kiểm tra lifecycle/invalidation tương ứng; query key chỉ có device/path không tự chứng minh tenant isolation trên cùng browser session.
3. Admin/service kiểm tra quyền và cập nhật qua repository; PostgreSQL giữ config, cache giữ bản phục vụ đọc, frontend render theo runtime config. Xem flow shared-config cho thứ tự và nhánh lỗi cụ thể.
4. Không. Loaded là selection, disconnected là trạng thái transport. UI cần thể hiện khác biệt đó thay vì sửa giá trị metric thành 0 hoặc coi device bị xóa.

</details>

## Đọc tiếp và nguồn đối chiếu

[Bài 05 — Write flow](05-write-flow.md) · [Widget DB/cache](../luong-maestro/08-shared-config-cache.md) · [Ping mapping/lifecycle](../luong-maestro/09-async-job-va-database.md) · [Epic data](../epics/05-du-lieu-va-tich-hop.md).

Nguồn: [TechToolboxSession.type.ts](/home/viet/apps/vedge-ui-v2/apps/techtoolbox/src/queries/TechToolboxSession/TechToolboxSession.type.ts); [techToolboxStore.ts](/home/viet/apps/vedge-ui-v2/apps/techtoolbox/src/stores/techToolboxStore.ts); [service.go](/home/viet/apps/maestro-api-gateway/modules/infra/user/internal/session/service.go); [entity.go](/home/viet/apps/maestro-api-gateway/modules/infra/pkg/widget/entity.go); [repository.go](/home/viet/apps/maestro-api-gateway/modules/infra/pkg/widget/pgrepo/repository.go).
