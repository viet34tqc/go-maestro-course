# 05 — Write flow: Load tạo data session, poll và cleanup ra sao?

[Lộ trình 5 nhóm kiến thức](README.md) · [Mục lục Maestro](../README.md)

Đối chiếu source local ngày **02/12/2026**. “Đã thấy trong source” mô tả code đọc được; chưa có nghĩa đã chạy qua môi trường thật. Vai trò nghiệp vụ dùng để học được phân biệt với role kỹ thuật cấu hình trong policy. Tài liệu không dùng environment hoặc credentials của dự án.

## 1. Learning objectives

Bạn theo được side effect từ click Load đến AO session manager, readiness và UI; hiểu reuse/ownership, timeout, cancellation và partial failure. Bạn không coi response register, browser abort hay beforeunload là bằng chứng kết thúc toàn bộ công việc ở server.

## 2. Fundamental concepts

### Một user action, nhiều API calls

Write flow là luồng có thay đổi trạng thái hoặc side effect. Ví dụ này là tạo/duy trì/hủy AO data session; không giả định endpoint cấu hình Wi-Fi hoặc một DB update không tồn tại trong nhánh này.

App gắn `useTechToolboxSessionLifecycle`. Khi loaded device đổi, hook reset readiness, chờ cleanup lifecycle cũ, lấy full dataset ID qua query cache rồi tạo lifecycle mới. Lifecycle tạo clientSession bằng random UUID và dùng cùng identity cho các action.

| Thứ tự | Điều kiện/request | Kết quả |
|---|---|---|
| 1 | GET datasets/full | Có dataset ID hữu hạn theo API guard |
| 2 | GET device subscription-state | Tìm state của đúng dataset |
| 3a | State đã done | Reuse: start trả về; không register, không keep-alive/deregister session không do mình tạo |
| 3b | Chưa done | Đánh dấu registrationAttempted rồi POST sessions/register |
| 4 | Register resolve | Poll subscription-state; chưa được publish ready ngay |
| 5 | Dataset state done | start hoàn tất; hook publish sessionReadyDeviceId nếu effect còn hiện hành |
| 6 | Với session tự register | Lập lịch keep-alive sau request trước kết thúc, tránh overlap |
| 7 | Unload/switch/failure | Reset readiness, cancel/remove query cũ, stop lifecycle, thử deregister khi đã attempt register |

Các field `service`, `clientSession`, `devices`, `datasetIds` và timeout được builder tạo theo contract. Đọc source type để biết operation nào có field nào; keep-alive không gửi nguyên payload register.

### Payload minh họa và điều kiện validation

Payload register được builder tạo tương đương như sau với các giá trị fixture:

```json
{
  "devices": ["cpe-1"],
  "service": "vedge_client",
  "clientSession": "example-session-id",
  "datasetIds": [7],
  "timeoutMinutes": 5
}
```

Code thực dùng `crypto.randomUUID()` cho clientSession; chuỗi trên chỉ để đọc cho dễ. Dataset ID thực lấy từ API, không hardcode 7. Backend generic body handler yêu cầu body có mặt rồi chuyển map sang repository; không tự kiểm tra sâu từng business field trong helper này. TypeScript type giúp call site đúng kiểu nhưng không thay server/provider validation.

### Backend có thật sự lưu data session vào DB không?

Ở nhánh này handler resolve tenant repository, chuyển body tới AO adapter, client POST tới `/session-manager-service/session-manager/register/data`. Body response đi ngược bằng HttpBody. Các file này không tạo một database transaction hay enqueue một job trong Maestro. Side effect nằm ở AO; identity/auth storage có thể được dùng ở boundary khác trước đó.

## 3. Mental model

Tách ba thời điểm: **đã gửi yêu cầu → nguồn đã xử lý đến đâu → UI được phép sử dụng kết quả khi nào**. Register HTTP thành công chỉ kết thúc một bước. Polling `done` của dataset và guard effect/device mới cho phép UI chuyển sang ready.

## 4. Worked examples

```mermaid
sequenceDiagram
    actor U as Người dùng
    participant FE as Store / Session hook
    participant GW as Gateway / Core
    participant AO as AO session manager
    U->>FE: Load device A
    FE->>GW: GET dataset và subscription-state
    GW->>AO: Gọi các API tương ứng
    AO-->>FE: State qua gateway
    alt Dataset đã done
        FE->>FE: Reuse và publish readiness
    else Chưa done
        FE->>GW: POST register với clientSession
        GW->>AO: POST register/data
        AO-->>FE: Response qua gateway
        loop Khi chưa stopped và chưa done/timeout
            FE->>GW: GET subscription-state
            GW->>AO: Đọc trạng thái
            AO-->>FE: State qua gateway
        end
        FE->>FE: Publish ready nếu effect còn hiện hành
    end
    U->>FE: Unload hoặc chuyển thiết bị
    FE->>FE: Clear readiness, abort, dừng timer
    opt Lifecycle đã attempt register
        FE->>GW: POST deregister
        GW->>AO: POST deregister/data
    end
```

Đoạn code giữ đúng ranh giới “attempt”:

Code trích từ [TechToolboxSession.lifecycle.ts](/home/viet/apps/vedge-ui-v2/apps/techtoolbox/src/queries/TechToolboxSession/TechToolboxSession.lifecycle.ts:175). Đây là đoạn đọc cơ chế; imports và phần còn lại nằm trong source.

```ts
    // Track the attempt before sending: the provider may register even if its response fails.
    registrationAttempted = true;
    await runSessionRequest((signal) => registerTechToolboxSession(buildRegisterRequest(identity), signal));
    if (stopped) return;

    if (await pollUntilReady()) scheduleKeepAlive();
```

### Failure và cleanup phải đọc kỹ

- Provider trả state `timeout` thì lifecycle báo lỗi. Các state chưa kết thúc hoặc chưa tìm thấy dataset tiếp tục poll; code không có tổng deadline cho toàn bộ polling loop. Poll trong loop không dùng wrapper session-request timeout, nhưng vẫn có AbortSignal để stop.
- Register/keep-alive có wrapper timeout. Response bị mất hoặc abort phía client không chứng minh AO chưa đăng ký, nên `registrationAttempted` được đặt trước khi gửi để còn thử cleanup.
- `stop()` dùng cùng stopPromise, dừng timer và abort request đang theo dõi. Nó bắt đầu deregister ngay; không có bước chờ pending request promise hoàn tất trước khi gửi deregister. Đọc comment về “wait” phải đối chiếu thân hàm.
- Deregister lỗi được catch để việc chuyển device vẫn tiếp tục. Điều này giúp UI không bị kẹt, nhưng không chứng minh resource ở provider đã được dọn thành công.
- `beforeunload` chỉ là best effort: browser có thể đóng trước khi async request hoàn tất. Không dùng nó làm bảo đảm cleanup bền vững.

### Từ readiness tới realtime và UI

Sau readiness, ParamsTree được phép query. Realtime hook activate Watch List/Graph cho đúng device; khi nhận metric frame, client parse và gọi action, action update store rồi table/chart render. Notification proxy là đường stream riêng, không phải register RPC phát response liên tục. “Chuyển metric vào Watch List” còn có snapshot/subscription policy riêng trong metric actions.

## 5. Why & Trade-offs

Polling dễ quan sát trạng thái và không buộc provider push mọi transition, đổi lại có độ trễ và thêm tải. Reuse dataset đã ready tránh tạo session dư; phải giữ ownership để không keep-alive/deregister session của người khác. Best-effort cleanup giữ thao tác chuyển device tiếp tục được, đổi lại cần tìm chính sách timeout/expiry ở provider nếu muốn bảo đảm resource được thu hồi.

## 6. Bài tập đọc hệ thống

1. POST register thành công nhưng UI vẫn loading có hợp lý không?
2. Vì sao không retry register vô điều kiện sau network timeout?
3. Khi state đã done từ precheck, lifecycle này có sở hữu một session vừa tạo không?
4. Khi chuyển A sang B, dữ liệu muộn của A được ngăn ảnh hưởng readiness bằng cách nào?
5. Nêu một giới hạn của cleanup hiện tại mà test frontend pass cũng không xóa bỏ được.

## 7. Lời giải

<details>
<summary>Mở giải thích và đáp án</summary>

1. Có. Còn bước poll đúng dataset tới done trước khi hook publish readiness.
2. Provider có thể đã thực hiện side effect nhưng response mất. Cần contract idempotency/reconciliation thực sự; không suy ra chỉ từ clientSession có UUID.
3. Không. Nhánh reuse không register, không tự duy trì hoặc deregister session không do lifecycle này tạo.
4. Cleanup reset readiness, cancel/remove queries cũ và stop lifecycle; effectCancelled/device guards ngăn publish late readiness. Cần phân biệt điều này với việc hủy side effect ở AO.
5. Deregister là best effort và beforeunload có thể bị ngắt. Test local có thể kiểm tra request được gọi, không chứng minh AO đã cleanup trong browser/network thật.

</details>

## Đọc tiếp và nguồn đối chiếu

[Bài 06 — Runtime](06-runtime-operations.md) · [Backend notification](../luong-maestro/10-notification-proxy.md) · [Async job khác: ping](../luong-maestro/09-async-job-va-database.md) · [Epic action/realtime](../epics/07-action-va-realtime.md).

Nguồn: [useTechToolboxSessionLifecycle.ts](/home/viet/apps/vedge-ui-v2/apps/techtoolbox/src/hooks/useTechToolboxSessionLifecycle.ts); [TechToolboxSession.lifecycle.ts](/home/viet/apps/vedge-ui-v2/apps/techtoolbox/src/queries/TechToolboxSession/TechToolboxSession.lifecycle.ts); [TechToolboxSession.api.ts](/home/viet/apps/vedge-ui-v2/apps/techtoolbox/src/queries/TechToolboxSession/TechToolboxSession.api.ts); [useTechToolboxRealtimeLifecycle.ts](/home/viet/apps/vedge-ui-v2/apps/techtoolbox/src/hooks/useTechToolboxRealtimeLifecycle.ts); [watchListMetricActions.ts](/home/viet/apps/vedge-ui-v2/apps/techtoolbox/src/watchList/watchListMetricActions.ts); [WatchListTable.tsx](/home/viet/apps/vedge-ui-v2/apps/techtoolbox/src/components/Main/WatchList/WatchListTable.tsx); [session.go](/home/viet/apps/maestro-api-gateway/modules/core/techtoolbox/internal/handlers/session.go); [tech_toolbox.go](/home/viet/apps/maestro-api-gateway/modules/core/pkg/extapi/ao/tech_toolbox.go).
