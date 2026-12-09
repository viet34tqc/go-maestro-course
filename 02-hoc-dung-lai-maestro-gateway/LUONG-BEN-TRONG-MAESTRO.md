# Hiểu luồng bên trong Maestro Gateway

**Cập nhật develop 09/12/2026:** [Vì sao bỏ Authorino/k3s nhưng vẫn giữ Envoy?](THAY-DOI-AUTH-AUTHORINO-K3S.md) Bản merge `0e676212` thay phía trả lời ext_authz bằng user service; không bỏ gateway Envoy.

Muốn nối các flow backend bên dưới với người dùng và frontend, đọc [read flow Data Tree](hieu-he-thong/03-read-flow.md), [Domain/ownership](hieu-he-thong/04-domain-data.md) và [write/realtime flow](hieu-he-thong/05-write-flow.md). Phần runtime nối tiếp tại [bài 06](hieu-he-thong/06-runtime-operations.md).

Đọc trước: [kiến trúc hệ thống và vai trò từng thành phần](KIEN-TRUC-HE-THONG-MAESTRO.md). Tham khảo thêm [các tài liệu Maestro đã dịch](tai-lieu-maestro/README.md).

Bộ bài lần theo code này nằm trong lộ trình 40 sessions dựng lại Maestro Gateway. Mục tiêu là đọc một tình huống cụ thể rồi hiểu **bộ phận nào xử lý, dữ liệu đổi thế nào, ai gọi ai, lỗi dừng ở đâu và vì sao thiết kế như vậy**. Bạn chỉ cần đọc Markdown; code thật được đặt ngay trong từng bài.

Các bài đi từ khởi động và nối dependency đến nhận RPC, chọn provider theo tenant, gọi upstream và trả kết quả. Những bài sau mở rộng sang auth, ghép nhiều lần đọc, cache/database, tác vụ chạy lâu và proxy notification. Với mỗi luồng, bạn sẽ biết object nào gọi object nào và bước nào thực sự đi qua mạng hoặc database.

## Bắt đầu thế nào?

Đọc bài 01 để biết app được lắp ra sao, rồi bài 02–05 để đi hết một request đơn giản. Sau đó đọc 06–10 để hiểu những kiểu flow phức tạp hơn. Mỗi bài bắt đầu bằng tình huống cụ thể, chỉ rõ hàm nào nhận input, gọi tiếp ai, dữ liệu/lỗi quay về thế nào và có phần tự lần theo kèm lời giải.

Nếu thấy khó theo dõi vì nhiều tên package, đọc phần “Trước khi đọc sơ đồ” ngay dưới đây rồi đọc bài 04. Giữ ba giá trị `tenantID`, `deviceID`, `singleLayer` trên giấy và lần theo chúng; sau đó quay lại startup để tìm object thực sự thực hiện từng method.

## Trước khi đọc sơ đồ: vì sao cần những bộ phận này?

Giả sử bạn bấm “xem dữ liệu thiết bị”. Maestro phải làm được hai việc: **đưa request đến đúng module**, rồi **module lấy dữ liệu từ đúng hệ thống phía sau**. Module ở đây là một chương trình backend phụ trách một nhóm chức năng, chẳng hạn Tech Toolbox. AO là hệ thống phía sau cung cấp dữ liệu thiết bị trong ví dụ này.

Hãy đọc các tên kỹ thuật dưới đây như tên của những công việc cụ thể. Bạn chưa cần thuộc tên package để hiểu luồng.

### 1. Request vào thì ai chuyển đến đúng module?

**Envoy** là chương trình đứng ở cửa vào, nhận request và chuyển tiếp đến backend phù hợp. Để chuyển đúng, nó cần cấu hình cho biết đường dẫn/API nào thuộc module nào và module đó có địa chỉ gì.

**Control** là chương trình quản lý cấu hình đó. **Control registry** là “sổ địa chỉ” mà Control giữ: tên service, host, port, thông tin đường dẫn và mô tả API. Registry nghĩa thông thường là nơi lưu danh sách đã đăng ký; bản thân cái tên chưa nói danh sách lưu gì.

Ví dụ, thông tin mặc định của Tech Toolbox có host `rpc-techtoolbox`, port `9007` và route prefix `/tech-toolbox`. Đây là giá trị config mặc định trong source, không khẳng định địa chỉ của mọi deployment.

**Mục đích:** Control tập hợp thông tin các module để tạo cấu hình cho Envoy. Nếu không có registry này, Control vẫn cần lấy và tập hợp thông tin tương đương từ một nơi khác, chẳng hạn cấu hình viết sẵn.

### 2. Control biết địa chỉ module bằng cách nào?

Khi Tech Toolbox khởi động, code trong package **`xdsregistration`** gửi thông tin đến Control, tương tự báo: “Tôi là Tech Toolbox; đây là địa chỉ và các API của tôi”. Có thể đọc tên package này thành **“code báo danh module với Control”**.

Control ghi thông tin vào registry rồi tạo một bộ cấu hình mới cho Envoy. **xDS** là cơ chế Envoy dùng để nhận các cập nhật cấu hình trong lúc đang chạy. Cần phân biệt hai chặng: module gửi thông tin đăng ký đến Control bằng gRPC; Control cung cấp cấu hình cho Envoy qua xDS.

**Mục đích:** module tự cung cấp thông tin của mình, giảm việc chép tay cấu hình Envoy. Nếu bỏ cơ chế tự đăng ký, phải cung cấp các thông tin ấy bằng cách khác để Envoy vẫn biết đường chuyển request. Bỏ riêng package này không có nghĩa mọi request chắc chắn lỗi: còn tùy đã có cấu hình tương đương hay chưa.

Đây là luồng chuẩn bị đường đi khi module khởi động. Một request lấy dữ liệu thiết bị không thực hiện lại bước báo danh này.

### 3. Đã vào module, ai nối cách gọi của Maestro với AO?

**Handler** là đoạn code nhận lời gọi API trong module và bắt đầu xử lý. **AO adapter** là đoạn code nối yêu cầu nội bộ của Maestro với cách gọi AO. **AO client** là phần biết API của AO; nó dùng code HTTP dùng chung để gửi request qua mạng.

Ví dụ, handler cần tác vụ `GetDeviceRawData` và đưa vào `DeviceID`, `JSONPath`, `SingleLayer`. Adapter chuyển các giá trị ấy sang kiểu tham số của AO client. Client tiếp tục đổi `DeviceID` thành query parameter `deviceUniqueId` rồi gọi AO. Khi nhận kết quả, adapter đưa dữ liệu về kiểu mà handler sử dụng.

**Mục đích:** giữ chi tiết riêng của AO ở một chỗ để handler ít phụ thuộc vào AO. Nếu bỏ adapter trong thiết kế này, handler hoặc một phần code khác phải đảm nhiệm việc nối kiểu dữ liệu và cách gọi đó. Adapter có ích vì trách nhiệm này; không phải cứ thêm một tầng là tốt hơn.

Adapter là object Go trong module, không phải một chương trình riêng. Handler gọi method của adapter ngay trong cùng process; bước gọi HTTP đến AO mới đi qua mạng.

### Hai tên gần giống nhưng lưu thông tin khác nhau

| Tên | Lưu thông tin gì? | Giúp quyết định việc gì? |
|---|---|---|
| Control registry | Địa chỉ và thông tin API của các module | Envoy chuyển request đến backend nào? |
| Tenant registry | Cấu hình khách hàng/tenant dùng provider nào | Trong module, chọn phần xử lý cho AO, CC hay hệ thống khác? |

**Tenant** có thể hiểu là một khách hàng/tổ chức dùng hệ thống. **Provider** là bên cung cấp chức năng/dữ liệu, chẳng hạn AO. **Tenant router** đọc cấu hình tenant rồi tìm object adapter đã được lắp sẵn trong module và trả cho handler sử dụng. Hai registry trên có nhiệm vụ khác nhau; tenant router không gọi Control để tra sổ địa chỉ module trong luồng raw-data này.

Khi đọc sơ đồ tiếp theo, hãy giữ hai câu hỏi: **“Hệ thống đang chuẩn bị đường đi?”** hay **“Hệ thống đang xử lý một yêu cầu cụ thể?”**. Bài 01 giải thích việc chuẩn bị; bài 03–05 lần theo việc xử lý.

## Hai bản đồ cần tách ra

```mermaid
flowchart LR
    subgraph Startup[Startup và cấu hình]
        S[Module main] --> D[Config + registry + dependencies]
        S --> R[Đăng ký service + descriptor]
        R --> X[Control tạo xDS snapshot]
        X --> E[Envoy nhận cấu hình]
    end
    subgraph Request[Một request raw-data]
        Q[Envoy auth/transcode/route] --> G[gRPC interceptor]
        G --> H[Handler]
        H -->|1. Resolve capability theo tenant| T[Tenant router trong memory]
        T -->|2. Trả repository interface| H
        H -->|3. Gọi method qua interface| A[AO adapter]
        A --> C[AO client + extapi]
        C --> U[AO HTTP upstream]
    end
```

Ở luồng raw-data, dữ liệu thiết bị được lấy từ module qua AO client, không đi xuyên qua bước đăng ký xDS. Tuy nhiên Envoy vẫn có thể gọi PDP của Control để kiểm tra quyền request. Cùng chương trình Control có thể cung cấp cấu hình xDS và trả lời AuthZ Check; đó là hai công việc khác nhau.

**Đọc đúng nhánh tenant routing:** handler gọi router để lấy repository interface, router trả object phù hợp, rồi handler gọi method của adapter qua interface đó. Router không gọi upstream thay handler.

Ví dụ handler gọi tenant router, router trả adapter, rồi handler gọi adapter: các bước này chạy trong cùng process Go. Đến lời gọi HTTP trong extapi mới có trao đổi với AO qua mạng. Tách thành nhiều thư mục giúp tổ chức code, không có nghĩa mỗi thư mục là một service độc lập.

## Chọn luồng để đọc

| Bài | Câu hỏi cần trả lời | Mã nguồn chính |
|---|---|---|
| [01 — Startup: Maestro được lắp lại như thế nào?](luong-maestro/01-startup-va-xds.md) | Module khởi động, báo danh với Control và Envoy nhận cấu hình ra sao? | `techtoolbox/cmd/server`, `control/internal/xds` |
| [02 — Từ transport tới Go method: ai gọi handler?](luong-maestro/02-http-grpc-va-interceptor.md) | HTTP trở thành lời gọi method Go ở đâu? | `pb`, filters, handlers registration |
| [03 — Tenant router: chọn đúng implementation trong process](luong-maestro/03-tenant-va-capability.md) | Cùng handler chọn đúng provider thế nào? | `pkg/tenant`, metadata helpers |
| [04 — Một request raw-data đi hết bên trong module](luong-maestro/04-raw-data-end-to-end.md) | Một request raw-data đi qua những giá trị nào? | Tech Toolbox handler/domain/AO adapter |
| [05 — HTTP client và chiều quay về: bytes, lỗi, context](luong-maestro/05-http-client-response-error-context.md) | Ai gọi network, đọc body và chuyển lỗi? | `pkg/extapi`, response/error helpers |
| [06 — Auth: request được tin cậy từ lúc nào?](luong-maestro/06-auth-va-trust-boundary.md) | Danh tính và quyền được xác minh ở bước nào? | Control PDP + `backendauth` |
| [07 — BFF: nhiều lần đọc được ghép theo dependency như thế nào?](luong-maestro/07-bff-orchestration.md) | Lần đọc nào chạy cùng lúc, lần nào phải chờ rồi mới ghép kết quả? | BFF realtime LAN ports controller/model |
| [08 — Shared data: cache miss, singleflight và chiều ghi](luong-maestro/08-shared-config-cache.md) | Cache chưa có dữ liệu hoặc nhiều request đọc cùng lúc thì xử lý thế nào? | Widget config service/cache |
| [09 — Async job: trigger, lưu mapping, rồi poll ở request sau](luong-maestro/09-async-job-va-database.md) | Job sống qua nhiều request bằng cách nào? | IP ping handler/adapter + PostgreSQL job mapping |
| [10 — Realtime notification: nhánh proxy bên trong Maestro](luong-maestro/10-notification-proxy.md) | Notification đi theo nhánh proxy nào? | xDS route + websocket notification proxy |

## Một component ở FE tương ứng với gì khi đọc backend?

Không ánh xạ máy móc một component thành một layer. Hãy ánh xạ theo **trách nhiệm**:

| Khi đọc FE bạn hỏi | Khi đọc Maestro bạn hỏi |
|---|---|
| Event nào làm state thay đổi? | Request/RPC nào kích hoạt flow? |
| Component lấy data từ hook/store nào? | Handler nhận dependency nào từ startup? |
| Action gọi service nào? | Handler/model gọi capability/provider nào? |
| Adapter biến dữ liệu để render ra sao? | AO/CC adapter và BFF mapper biến upstream response ra sao? |
| Loading/error state xuất hiện ở đâu? | Branch nào trả gRPC/HTTP error hoặc job pending/running? |
| Effect cleanup khi unmount ra sao? | Context, defer, shutdown hoặc connection lifecycle kết thúc ra sao? |

Ví dụ ở FE bạn lần từ action ghi store đến component đọc lại. Ở backend bạn lần từ handler gọi dependency đến hàm trả kết quả/lỗi về caller; không cần tìm một component tương đương trong Go.

## Khi bắt đầu từ một yêu cầu mới

Với yêu cầu “đọc raw-data cho một thiết bị”, có thể bắt đầu bằng những câu hỏi sau:

1. **Đầu vào/đầu ra:** caller gửi gì, field bỏ trống được hiểu thế nào, trả raw JSON hay schema cố định? Ví dụ bỏ `singleLayer` có khác gửi `false` không?
2. **Danh tính/phạm vi:** request thuộc tenant nào, ai kiểm tra quyền thực hiện tác vụ? Device ID rỗng dừng ở đâu?
3. **Nguồn dữ liệu:** dữ liệu ở AO, database của Maestro hay cần nhiều nguồn? Có thực sự cần ghi/cache không?
4. **Dependency:** handler cần những method nào; object thực hiện được tạo và nối ở startup ra sao?
5. **Chuyển dữ liệu:** field request, domain và upstream có cùng tên/ý nghĩa không? Có cần giữ nguyên bytes và độ chính xác của số không?
6. **Khi lỗi:** upstream lỗi, hết thời gian, body thiếu, provider không hỗ trợ thì caller nhận gì? Retry có gây tác dụng phụ lặp không?
7. **Vòng đời:** hoàn thành trong một request, nhiều lần hỏi trạng thái hay một kết nối dài?
8. **Kiểm chứng:** dùng stub ở phần nào để kiểm tra các nhánh quan trọng, và bước nào cần kiểm tra thêm qua Envoy?

Ví dụ raw-data chỉ cần chuyển một tác vụ xuống provider. LAN ports phải đợi và ghép nhiều lần đọc. IP ping cần bản ghi để request sau tìm đúng job. Notification cần chuyển tiếp kết nối lâu dài. Đọc từng nhu cầu giúp hiểu vì sao các luồng dùng cấu trúc khác nhau.

## Quy trình đọc một function bất kỳ

Trước khi mở tiếp hàm được gọi, ghi lại: nhận input gì, dùng object nào, kiểm tra/default gì, có gọi mạng/DB không, trả gì và dọn gì khi kết thúc. Ví dụ bạn chưa biết HTTP được gửi ở đâu thì mở AO client/extapi; chưa cần đọc toàn bộ code xDS.

Ví dụ đọc `Handler.GetDeviceRawData`:

- Input: protobuf request và incoming context.
- Dependency: tracer, tenant router đã inject từ startup.
- Validation/default: device trim/rỗng, tenant/capability, optional bool mặc định true.
- I/O: gọi repository interface; network thật nằm sâu trong extapi.
- Output: raw bytes/content type qua `HttpBody`.
- Error/cleanup: status mapping và `defer span.End()`; HTTP response body đóng tại client.

Ví dụ handler raw-data kiểm tra device ID và đổi lỗi thành gRPC status, còn extapi gửi HTTP và đóng body. Khi tìm lỗi AO URL thì đọc client; khi tìm mặc định `singleLayer` thì đọc handler. Phân chia có ích khi giúp xác định đúng nơi cần kiểm tra hoặc sửa, không chỉ làm mỗi file ngắn hơn.

## Bảng lần nhanh: vào ở đâu, trả về qua đâu?

| Luồng | Điểm bắt đầu → các hàm chính | Dữ liệu được giữ/đổi ở đâu? | Chiều trả về |
| --- | --- | --- | --- |
| Startup | `run` → `configDynamicRouters` → `handlers.Register` | Router/client/handler được tạo và nối trong process module | Server phục vụ RPC, dùng lại dependency cho các request sau. |
| xDS | `startXDSRegistration` → RPC Control → `RegisterService` → `Push` | Control registry → snapshot cache | Envoy nhận cấu hình xDS; cần kiểm tra việc nhận/chấp nhận riêng. |
| HTTP → Go | Transcoder → generated `_..._Handler` → interceptor → method Go | Protobuf request và incoming context | Method → gRPC status/response → Envoy → HTTP. |
| Tenant | `rawDataRepository` → `ResolveAsFromRouter` | Tenant config và map object provider trong memory | Trả repository interface cho handler gọi. |
| Raw-data | `GetDeviceRawData` → adapter → AO client → extapi | Query đổi kiểu/tên field, default optional bool | Raw bytes → domain response → `HttpBody` → caller. |
| Auth | Lua → ext-authz/PDP → backend guard | Identity/decision được xác minh theo mode và route | Từ chối trước nghiệp vụ hoặc cho handler chạy tiếp. |
| BFF LAN | Controller → `models.GetRealtimeLanPorts` → các method provider | Đợi dữ liệu line và nhánh AP/version/diagnostics, rồi map ports | Ports → protobuf envelope → caller. |
| Widget config | `widgetConfig` → `RuntimeConfig`; ghi qua `UpdateTenantConfig` | Cache/DB và flight theo tenant; ghi DB trước sync cache | Config map → JSON HTTP; lỗi cache sau commit được log/count. |
| IP ping | `TriggerIpPing` → AO → `jobaction.Save`; request sau gọi `GetActionJob` | Mapping tenant/device/job lưu trong PostgreSQL | Trigger trả job/status URL; poll trả trạng thái/kết quả. |
| Notification | Envoy route → `NewNotificationHandler` → reverse proxy | Sửa path/headers, dùng target AO cố định từ config | Response/stream AO → proxy → Envoy → client. |

Ví dụ đọc raw-data: đi đến `http.Client.Do` mới là lần gọi HTTP tới AO. Tạo `domain.Query`, tìm object trong tenant router hay đổi query type trong adapter đều là code chạy trong cùng module. Khi AO trả, kết quả quay ngược qua những hàm đang chờ; không cần một callback UI trong backend để “đẩy response” qua từng package.

## Phạm vi và bằng chứng

Đã đối chiếu mã nguồn local ngày **23/11/2026**, checkout `420b7654`. Bộ cập nhật gồm 10 bài, bảng gọi hàm hai chiều, ví dụ cụ thể và lời giải từng câu. Code trích dẫn có link trực tiếp đến file/số dòng hiện tại.

Các bài mô tả những luồng cụ thể có code hiện tại; không phải một chuỗi bước áp dụng cho mọi endpoint. Ví dụ raw-data dùng module Tech Toolbox/AO; LAN ports dùng Broadband BFF; widget config dùng shared service/cache; IP ping có PostgreSQL job mapping; notification đi qua HTTP reverse proxy.

Đây là phần giải thích theo mã nguồn local ngày 23/11/2026, không phải báo cáo đã chạy stack hay gọi thiết bị thật. Input `cpe-1` và các trường hợp lỗi là ví dụ để suy luận. Code trong block “Code thật” được trích nguyên văn; import/type/helper không liên quan có thể nằm ngoài block.

Package shared có helper gọi nhiều provider như `CallAllAsFromRouter` và `CallPartialAsFromRouter`. Tuy nhiên endpoint LAN ports trong bài 07 không gọi chúng; model gọi nhiều method của một provider đã chọn. Cache/widget và IP ping cũng là các luồng riêng, không được thêm vào sơ đồ raw-data chỉ vì chúng cùng nằm trong Maestro.

Phạm vi kiểm tra: [phạm vi kiểm tra](luong-maestro/KIEM-TRA-VA-PHAM-VI.md).

Đi cùng lộ trình thực hành: [40 sessions](LO-TRINH-40-SESSION.md), [cách ghép milestone](CACH-GHEP-CAC-MILESTONE.md), [liên hệ với source Maestro](LIEN-HE-MAESTRO.md) và [phạm vi/parity](PHAM-VI-VA-PARITY.md). Bộ bài này mô tả code sản phẩm thật; code lab trong sessions là các bước học để dựng lại cơ chế tương ứng.
