# Kiến trúc hệ thống Maestro: thành phần nào làm việc gì?

> **Mốc auth 09/12/2026:** develop đã merge `0e676212` (MR !630). Envoy vẫn giữ; user service ext_authz thay Authorino/k3s. Đọc [thay đổi, lý do và trade-offs](THAY-DOI-AUTH-AUTHORINO-K3S.md). Trích dẫn/thiết kế cũ còn giữ mốc nguồn được ghi trong bài; không dùng phần lịch sử để kết luận stack hiện tại còn Authorino.

Đọc [Business Understanding](hieu-he-thong/01-business.md) trước sơ đồ, rồi [System Context](hieu-he-thong/02-system-context.md) để phân biệt trách nhiệm và network boundaries. Tài liệu kiến trúc bên dưới giữ mốc source ghi trong bài; nhóm bài mới đối chiếu source ngày 02/12/2026.

> Để hiểu đề bài trước khi xem kiến trúc, bắt đầu từ [Đề bài dự án](DE-BAI-DU-AN.md) và [8 epic có hướng dẫn](epics/README.md). Tài liệu này là bản đồ đối chiếu vai trò các thành phần khi bạn cần tra cứu.

[Mục lục khóa học](README.md) · [Tài liệu Maestro đã dịch](tai-lieu-maestro/README.md) · [Lần theo code thật](LUONG-BEN-TRONG-MAESTRO.md)

Bài này là bản đồ để đọc trước các session. Bạn sẽ biết chương trình nào nhận request, chương trình nào xác minh danh tính, nơi quyết định quyền, nơi chọn provider và cách response quay về. Sau đó dùng các bài walkthrough để xem từng hàm thực hiện công việc ấy.

Bản gốc biên soạn ngày **25/11/2026**, checkout `420b7654`. Phần auth được cập nhật ngày **09/12/2026** theo develop `0e676212` (MR !630): Envoy vẫn giữ, Authorino/k3s đã được thay bằng ext_authz trong user service. Các phần không liên quan giữ phạm vi đối chiếu gốc. Đọc [lý do và thay đổi trước/sau](THAY-DOI-AUTH-AUTHORINO-K3S.md). Nội dung dựa trên tài liệu kiến trúc của dự án và các điểm nối trong source hiện tại. Đây là mô tả cấu trúc và các nhánh cấu hình, không phải kết quả đã chạy toàn bộ stack. Các file nguồn dùng để đối chiếu nằm ở cuối bài.

## 1. Maestro giải quyết vấn đề gì?

Giả sử frontend cần xem dữ liệu thiết bị. Khách hàng A dùng AO, khách hàng B dùng CloudCheck, còn một nhóm API về đường truyền dùng Expresse. Nếu frontend tự gọi tất cả hệ thống đó, nó phải biết từng URL, cách đăng nhập và schema dữ liệu riêng.

Maestro cung cấp một cửa API chung. Hệ thống xác minh người gọi, kiểm tra quyền, đưa request vào đúng module rồi chọn provider phù hợp với khách hàng. Code Go chuyển dữ liệu riêng của provider về contract mà API công khai quy định.

**Tenant** là khách hàng hoặc tổ chức có phạm vi cấu hình và dữ liệu riêng. **Provider** là hệ thống cung cấp dữ liệu/chức năng phía sau, ví dụ AO, CloudCheck hoặc Expresse. Hai tenant gọi cùng URL có thể dùng provider khác nhau và nhận dữ liệu thuộc phạm vi khác nhau.

Có ba nhóm công việc:

| Nhóm | Câu hỏi phải trả lời | Thành phần chính |
| --- | --- | --- |
| Xử lý lưu lượng — data plane | Request vào đâu, qua filter nào, đến backend nào? | Envoy |
| Cấp cấu hình lưu lượng — control plane | Envoy cần listener, route và địa chỉ backend nào? | Chức năng xDS của `rpc-control` |
| Danh tính, quyền và nghiệp vụ | Ai gọi, có được phép không, dữ liệu lấy từ đâu? | `rpc-user/ext_authz`, PDP trong `rpc-control`, backend và provider |

`rpc-control` đảm nhiệm cả cấp cấu hình xDS lẫn quyết định quyền. Cấp cấu hình thường xảy ra khi khởi động/thay đổi cấu hình; quyết định quyền có thể được hỏi trong từng request. Cần phân biệt hai công việc dù chúng nằm trong một chương trình.

## 2. Sơ đồ toàn hệ thống

```mermaid
flowchart TB
    Client["Frontend / trình duyệt / API client"]
    Envoy["Envoy: cửa vào và định tuyến"]
    Control["rpc-control: xDS, registry và PDP"]
    User["rpc-user: đăng nhập, phiên, identity assertion"]
    Keycloak["Keycloak: nhà cung cấp danh tính OIDC"]
    Admin["rpc-admin: quản trị chính sách"]
    Core["Core: broadband, access, reporting, batchfw, techtoolbox"]
    Broadcast["rpc-broadcast: gọi nhiều target và gộp kết quả"]
    WS["rpc-websocket: proxy notification / WebSocket"]
    Provider["AO / CloudCheck / Expresse"]
    PG[("PostgreSQL: policy, audit và dữ liệu nghiệp vụ")]
    Redis[("Redis: phiên, thu hồi, cache theo chức năng")]
    Rate["Rate Limit Service: tùy cấu hình"]
    Telemetry["Prometheus / Jaeger / Loki / Grafana"]

    Client -->|"HTTP / JSON / WebSocket"| Envoy
    Control -.->|"Cấp cấu hình xDS"| Envoy
    Envoy -->|"ext_authz: xác minh / cấp assertion"| User
    Envoy -->|"HTTP đăng nhập / phiên"| User
    User -->|"Đăng nhập và cập nhật claims khi cần"| Keycloak
    Envoy -->|"Hỏi quyền qua ext_authz"| Control
    Envoy -->|"gRPC sau transcoding"| Core
    Envoy -->|"API quản trị"| Admin
    Envoy --> Broadcast
    Envoy -->|"Proxy HTTP / WebSocket"| WS
    Envoy -->|"Khi bật giới hạn"| Rate
    Core -.->|"Tự đăng ký địa chỉ và descriptor"| Control
    Core --> Provider
    Broadcast -->|"Các target đã cấu hình"| Provider
    WS -->|"Notification"| Provider
    Admin --> PG
    Control -->|"Đọc policy"| PG
    User --> Redis
    User -->|"Cấu hình realm / principal / role"| PG
    Control -->|"Kiểm tra thu hồi khi bật"| Redis
    Core -->|"Tùy nghiệp vụ"| PG
    Core -->|"Cache / kiểm tra thu hồi khi bật"| Redis
    Envoy -.-> Telemetry
    Core -.-> Telemetry
```

Mũi tên nét đứt tới Envoy và Control mô tả việc chuẩn bị/cập nhật cấu hình. Các mũi tên kiểm tra credential và hỏi quyền là lời gọi riêng; body nghiệp vụ đi từ Envoy tới backend được chọn. Sơ đồ gom nhiều luồng để thấy trách nhiệm; một request cụ thể không đi qua mọi ô.

## 3. Vai trò từng thành phần

| Thành phần | Công việc cụ thể | Vị trí trong source Maestro |
| --- | --- | --- |
| **Envoy** | Nhận traffic, CORS, loại header identity tự khai, hỏi xác thực/quyền, chuyển HTTP/JSON sang gRPC, chuyển tiếp và xử lý response | `gateway/envoy.yaml`, cấu hình động từ `control/internal/xds` |
| **`rpc-control` — xDS** | Giữ registry service/route, nhận địa chỉ và protobuf descriptor từ backend, tạo snapshot cấu hình cho Envoy | `modules/infra/control/internal/{registry,registration,xds}` |
| **`rpc-control` — PDP** | Kiểm tra identity assertion, route class, principal, policy, role và trạng thái thu hồi theo mode; ký quyết định được phép khi đã cấu hình | `modules/infra/control/internal/authz` |
| **User ext_authz listener** | Nhận auth check từ Envoy trên :50051; xác minh credential và cấp trusted headers/assertion theo cấu hình | `modules/infra/user/internal/extauthz` tại develop `0e676212` |
| **`rpc-user`** | Sở hữu login/session/logout/refresh/assertion/role sync, đồng thời phục vụ listener ext_authz riêng cho Envoy | `modules/infra/user` |
| **Keycloak** | Nhà cung cấp danh tính: tài khoản, realm, OIDC và role nguồn. `user` tích hợp Keycloak rồi tạo phiên Maestro | Cấu hình identity trong `rpc-user`, deployment tương ứng |
| **`rpc-admin` — PAP** | Cung cấp API quản trị rule/grant và chính sách RBAC, kiểm tra quyền actor và ghi audit khi thay đổi | `modules/infra/admin` |
| **`rpc-broadband`** | API nghiệp vụ broadband, device/CPE và các response BFF phục vụ frontend | `modules/core/broadband` |
| **`rpc-access`** | API về đường truyền, provisioning, cấu hình và thông tin mạng truy nhập | `modules/core/access` |
| **`rpc-reporting`** | API báo cáo và thống kê thiết bị | `modules/core/reporting` |
| **`rpc-batchfw`** | API model, firmware, thiết bị và các batch nâng cấp firmware | `modules/core/batchfw` |
| **`rpc-techtoolbox`** | Dataset, đăng ký/duy trì/hủy data session, raw-data và trạng thái subscription | `modules/core/techtoolbox` |
| **`rpc-broadcast`** | Gọi song song các target API trong YAML và trả kết quả thành công cùng lỗi theo target | `modules/infra/broadcast` |
| **`rpc-websocket`** | Phục vụ nhánh HTTP/WebSocket; proxy notification Tech Toolbox tới AO khi có cấu hình | `modules/infra/websocket` |
| **`core/pkg`** | Thư viện dùng chung: client API ngoài, tenant registry/router, cấu hình và helper của core | `modules/core/pkg` |
| **`infra/pkg`** | Thư viện dùng chung: database, assertion, backend guard, decision, revocation, registration và hạ tầng khác | `modules/infra/pkg` |

**PDP** là nơi quyết định quyền, **PAP** là nơi quản trị chính sách, còn **PEP** là nơi thực thi quyết định, ví dụ filter Envoy hoặc guard backend. `core/pkg` và `infra/pkg` là các Go module thư viện được import vào service; chúng không tự chạy thành container riêng.

Từ bản merge `0e676212`, local Compose không còn k3s/k3s-init cho Authorino. User service tự trả lời ext_authz; gateway Envoy và deployment Kubernetes của ứng dụng vẫn còn. Bootstrap Envoy dùng hostname `user:50051` trong Compose; Kubernetes ConfigMap dùng `user.gateway.svc.cluster.local:50051`. Phải đối chiếu DNS/runtime config, không sao chép host giữa môi trường.

## 4. Các công nghệ nối với nhau thế nào?

| Công nghệ | Vai trò trong Maestro |
| --- | --- |
| Go và Go workspace | Mỗi service/thư viện có `go.mod`; `modules/go.work` nối các module khi phát triển |
| Protobuf | Định nghĩa message và RPC; HTTP annotations mô tả HTTP request tương ứng |
| gRPC | Cơ chế gọi RPC vào service; generated code đưa request tới method Go đã đăng ký |
| Envoy `grpc_json_transcoder` | Đổi HTTP/JSON thành gRPC và response trở lại, dựa vào descriptor |
| xDS / ADS | Cơ chế Envoy nhận cấu hình động từ Control; ADS gom các luồng tài nguyên cấu hình trên kết nối gRPC |
| OpenAPI và Scalar | Contract để tra cứu API, thử gọi và phục vụ công cụ; YAML không tự tạo handler đang chạy |
| OIDC và session | Keycloak hỗ trợ đăng nhập; `user` đổi kết quả đăng nhập lấy phiên Maestro |
| PostgreSQL | Policy, bindings, audit và dữ liệu nghiệp vụ tùy module |
| Redis | Phiên, trạng thái thu hồi, thông báo đổi policy hoặc cache tùy chức năng và cấu hình |
| Docker Compose / Kubernetes | Lắp và vận hành các process/container; không thay thế logic nghiệp vụ Go |

**Descriptor** là mô tả protobuf ở dạng dữ liệu để chương trình đọc được. Backend thu thập descriptor từ package generated rồi gửi Control. Control đưa thông tin ấy vào cấu hình transcoder của Envoy; không cần coi một file `.pb` thủ công là bước bắt buộc cho mọi lần chạy.

## 5. Khi hệ thống khởi động

```mermaid
sequenceDiagram
    participant E as Envoy
    participant C as rpc-control
    participant B as Backend Go
    C->>C: Đọc cấu hình và registry runtime đã lưu
    E->>C: Kết nối ADS/xDS bằng bootstrap config
    B->>B: Tạo client, router, handler và gRPC server
    B->>C: RegisterService với host, port, descriptor
    C->>C: Cập nhật registry và tạo snapshot
    C-->>E: Cung cấp listener, route, cluster và transcoder config
    E-->>C: ACK hoặc NACK cấu hình
```

Các bước có thể chạy đồng thời và được retry. Service mở cổng gRPC chưa chứng minh request HTTP đã đi qua Envoy được; còn cần registration, cấu hình được chấp nhận và upstream kết nối thành công.

Ba thuật ngữ hay gặp trong xDS:

- **Listener — LDS:** Envoy nghe trên cổng nào, dùng chuỗi filter gì.
- **Route — RDS:** request nào được chuyển tới cluster nào.
- **Cluster — CDS:** nhóm backend đích và cách kết nối tới chúng.

Service registration là backend báo địa chỉ/API cho Control. xDS là Control cung cấp cấu hình cho Envoy. Chúng là hai chặng riêng. Đọc tiếp [Startup và xDS](luong-maestro/01-startup-va-xds.md).

## 6. Một request đọc raw-data đi và về thế nào?

Ví dụ: `GET /tech-toolbox/v1/devices/cpe-1/raw-data`. `cpe-1` là ID minh họa. Các bước auth dưới đây mô tả nhánh RBAC v2 được cấu hình enforce; route public hoặc các mode legacy/shadow có nhánh khác.

1. **Client gọi Envoy.** Envoy nhận HTTP request. Lua loại các header identity/decision do client tự gửi; CORS và các filter hoạt động theo cấu hình route.
2. **Xác thực danh tính.** Envoy gọi listener ext_authz của user service; implementation kiểm tra credential, tạo trusted metadata và identity assertion theo cấu hình. Với browser session, không hiểu bước này là đăng nhập Keycloak lại ở mỗi request.
3. **Quyết định quyền.** Envoy gọi PDP trong `rpc-control`. PDP đối chiếu route manifest, identity và policy. Request bị từ chối ở đây chưa chạy handler nghiệp vụ.
4. **Giới hạn lưu lượng nếu bật.** Envoy gọi Rate Limit Service theo cấu hình. Local Compose mặc định để rate limiting tắt; service này thuộc profile tùy chọn.
5. **Chuyển HTTP sang gRPC.** Transcoder dùng HTTP binding để tạo RPC `TechToolboxService/GetDeviceRawData`; router của Envoy chuyển tới cluster Tech Toolbox.
6. **Kiểm tra tại backend.** Interceptor/guard kiểm tra identity, decision và trạng thái thu hồi theo mode backend trước khi chạy nghiệp vụ. Interceptor là code trong process Go; filter là code chạy ở Envoy.
7. **Chọn capability/provider.** Handler lấy tenant đã xác minh, nhờ tenant router chọn adapter hỗ trợ raw-data, rồi gọi adapter. Trong luồng minh họa, đó là adapter AO.
8. **Gọi hệ thống ngoài.** Adapter chuyển tham số domain sang client AO. Client tạo HTTP request, truyền context/deadline và nhận response từ AO.
9. **Trả kết quả ngược về.** Client → adapter → handler → gRPC runtime → Envoy → caller. RPC raw-data dùng `google.api.HttpBody`, nên cần đọc content type/body của contract, không mặc định mọi response đều là cùng một protobuf envelope.

Handler gọi adapter là gọi method Go trong cùng process. Đến HTTP client mới đi qua mạng tới AO. Không có một request mạng riêng cho mỗi thư mục `domain`, `adapters` hay `handlers`.

```text
Đường đi nghiệp vụ sau khi được phép:
Client → Envoy → gRPC handler → tenant router → adapter → HTTP client → AO

Đường về:
Client ← Envoy ← gRPC response/status ← handler ← adapter ← HTTP client ← AO
```

Nếu provider lỗi, code phải chuyển lỗi theo contract của endpoint. Nếu request bị guard từ chối, không tiếp tục gọi provider. Nếu client hủy, context cần được truyền xuyên qua các lớp để việc gọi mạng có thể dừng. Xem [raw-data end-to-end](luong-maestro/04-raw-data-end-to-end.md) và [HTTP client, response, error, context](luong-maestro/05-http-client-response-error-context.md).

## 7. Hai lớp định tuyến và route manifest

| Cơ chế | Dữ liệu giữ | Quyết định |
| --- | --- | --- |
| Control service registry | Tên service, host, port, descriptor, route | Envoy đưa request tới backend nào? |
| Tenant registry/router | Tenant có thứ tự provider nào, adapter nào đã đăng ký | Trong module, dùng implementation nào? |
| Route manifest RBAC | Method/path, operation ID, class, principal types, serving RPC | Route thuộc nhóm kiểm soát quyền nào? |

Ví dụ cấu hình tenant của Maestro tại checkout được đối chiếu:

```yaml
tenants:
  - name: BSPD
    id: bspd
    providers: [ao]
  - name: DT
    id: dt
    providers: [cc, expresse]
  - name: Lumen
    id: lumen
    providers: [ao]
```

Đó là danh sách lựa chọn theo cấu hình, không có nghĩa mỗi endpoint tự gọi tất cả provider. `ResolveAsFromRouter` chọn provider đầu tiên rồi kiểm tra capability; nếu provider ấy không hỗ trợ, không tự giả định router sẽ thử lần lượt provider sau. Các helper BFF giải quyết trường hợp gọi nhiều provider có hỗ trợ capability.

Tenant router không cấp quyền và không xác minh tenant do caller tự khai. Xem [tenant và provider](tai-lieu-maestro/TENANT-VA-PROVIDER.md) và [nguyên tắc RBAC v2](tai-lieu-maestro/RBAC-V2-NGUYEN-TAC.md).

## 8. Bên trong một module Go

```text
cmd/server/main.go              Tạo và nối dependency, khởi động/dừng service
pb/                            Contract protobuf và code Go sinh tự động
internal/handlers/<feature>/    Nhận RPC, validation, lấy capability, map response
internal/domain/<feature>/      Query, entity và interface nghiệp vụ
internal/adapters/<provider>/   Nối interface domain với client của provider
```

Domain là contract được adapter triển khai; không phải mọi request đều có một object “domain service” riêng để đi qua. Một số luồng Broadband có thêm BFF controller/model để ghép dữ liệu cho frontend. Các module infra có layout khác theo nhiệm vụ, không cần ép tất cả theo đúng cây thư mục này.

| Phần code | Biết gì? | Ví dụ |
| --- | --- | --- |
| Handler | Contract RPC và capability cần dùng | Nhận `GetDeviceRawDataRequest` |
| Domain | Dữ liệu và chức năng nội bộ | Query/raw-data interface |
| Adapter | Cách chuyển model và gọi provider tương ứng | Chuyển `DeviceID` thành tham số client AO |
| Client `extapi` | HTTP path, header, schema và xác thực của hệ ngoài | Gửi HTTP đến AO |
| Composition root | Concrete object nào được lắp vào đâu | Tạo client/adapter/router ở `main.go` |

Đọc [gọi API và gộp dữ liệu](tai-lieu-maestro/GOI-API-VA-GOP-DU-LIEU.md), sau đó [tạo endpoint mới](tai-lieu-maestro/TAO-ENDPOINT-MOI.md).

## 9. File nào do thành phần nào đọc?

| File trong repository sản phẩm | Bên sử dụng | Mục đích |
| --- | --- | --- |
| `docker-compose.yaml` | Docker Compose | Lắp service, environment, volume và network local |
| `gateway/envoy.yaml` | Envoy | Bootstrap để kết nối Control và các cluster hạ tầng |
| `gateway/control-config.yaml` | `rpc-control` | Cấu hình service/route ban đầu, các upstream đặc biệt và tenant policy |
| `REGISTRY_DB`, thường `/data/registry.json` | `rpc-control` | Lưu registry runtime từ registration/management API |
| `gateway/route-manifest.yaml` | PDP và công cụ kiểm tra | Danh tính route và contract kiểm soát quyền |
| `gateway/rule-seed.default.yaml` | Công cụ nạp/kiểm tra policy | Rule seed mặc định; không thay thế policy đang lưu trong database |
| `modules/core/pkg/resources/tenant.yaml` | Backend dùng tenant router | Tenant chọn provider nào |
| `modules/infra/user/internal/config/config.go` + runtime config/Secrets | user service | Listener ext_authz, credential settings, signing và OIDC client config |
| `apiSpecs/src/` | Build OpenAPI, Scalar và công cụ liên quan | Contract/tài liệu API |
| Proto và generated descriptors | Backend, rồi Control/Envoy | RPC, message và HTTP binding |

Sửa file có hiệu lực thế nào phụ thuộc ai đọc file và artifact đang chạy. Local Compose có thể mount YAML; image production có thể đóng file lúc build. Không suy ra mọi YAML đều hot reload. Trong source Control, chu kỳ kiểm tra `control-config.yaml` mặc định là 2 giây và có thể cấu hình lại.

Khi đổi danh tính endpoint hoặc access policy trong sản phẩm, đồng bộ OpenAPI/proto, route manifest và rule seed theo hướng dẫn repository. Khi chỉ sửa bài học Markdown như tài liệu này thì không tạo route mới.

## 10. Quan sát, tài liệu API và công cụ

| Thành phần | Dùng để trả lời câu hỏi gì? |
| --- | --- |
| Prometheus | Bao nhiêu request, latency, lỗi và trạng thái service ra sao? |
| Jaeger / OpenTelemetry | Request đi qua đâu và tốn thời gian ở bước nào? |
| Loki / bộ thu log | Log của service cho biết gì tại thời điểm lỗi? |
| Grafana | Xem các nguồn metrics/log/trace qua dashboard |
| Scalar | API có contract gì, tham số nào và response ra sao? |
| Maestro MCP | Công cụ tùy chọn để MCP client tra cứu/gọi API theo policy; không bắt buộc để frontend gọi API |

Các cổng dưới đây là ví dụ trong cấu hình local của sản phẩm, không phải cổng lab khóa học. Có thể đổi bằng environment/deployment:

| Đích | Cổng mặc định hoặc thường dùng |
| --- | --- |
| Envoy | Listener container `8080`; cổng host lấy từ `GATEWAY_PORT`, ví dụ `8081` |
| Control | gRPC/xDS/ext_authz `18000`; management nghe container `8080`, publish theo `API_CONTROL_PORT` |
| Core gRPC | Broadband `9001`, Access `9002`, Reporting `9005`, BatchFW `9006`, Tech Toolbox `9007` |
| Admin và User | Admin gRPC `9008`; User HTTP `8082`, gRPC `9004` |
| Broadcast / WebSocket | Mỗi service nghe `9003` trong container riêng; không xung đột vì khác địa chỉ container |
| Giao diện quan sát | Jaeger `16686`, Prometheus `9090`, Grafana `3200` theo Compose local |

## 11. Liên hệ với các chặng học

| Chặng | Phần kiến trúc được dựng trong lab |
| --- | --- |
| 001–016 | HTTP handler, domain, provider, tenant routing, cache và lifecycle; [bản foundation](UNG-DUNG-HOAN-CHINH.md) |
| 017–024 | Protobuf/gRPC, transcoding, registration và xDS; [milestone transport](MILESTONE-TRANSPORT.md) |
| 025–032 | OIDC/JWT, Redis session, authz, PostgreSQL; [milestone identity/data](sessions/032/MILESTONE-IDENTITY-DATA.md) |
| 033–040 | Business workflow, fan-out, async job, realtime và vận hành; [milestone system](MILESTONE-SYSTEM.md) |

Bản lab có thể gộp nhiều trách nhiệm vào một executable để dễ thực hành. Không suy ra việc lab dùng một `cmd/gateway` nghĩa là Maestro sản phẩm cũng gộp Envoy, Control và business handler vào một process. Xem [phạm vi/parity](PHAM-VI-VA-PARITY.md) trước khi đánh giá mức tương đương.

Thứ tự đọc đề nghị: bài tổng quan này → [tenant/provider](tai-lieu-maestro/TENANT-VA-PROVIDER.md) → [gọi API](tai-lieu-maestro/GOI-API-VA-GOP-DU-LIEU.md) → [tạo endpoint](tai-lieu-maestro/TAO-ENDPOINT-MOI.md). Khi đọc auth, dùng [RBAC v2](tai-lieu-maestro/RBAC-V2-NGUYEN-TAC.md) cùng [walkthrough auth](luong-maestro/06-auth-va-trust-boundary.md). Với việc gộp nhiều API bằng cấu hình, đọc [Broadcast](tai-lieu-maestro/CAU-HINH-BROADCAST.md).

## 12. Tự kiểm tra

1. **Control ngừng hoạt động sau khi Envoy đã nhận route, request có chắc vẫn chạy không?** Cấu hình lưu lượng cuối có thể vẫn còn, nhưng request cần hỏi PDP trong cùng service Control sẽ bị ảnh hưởng. Phải xét cả hai trách nhiệm.
2. **Thêm path vào OpenAPI đã có API chạy chưa?** Chưa. Cần handler, RPC/HTTP binding, descriptor, cấu hình route và policy phù hợp.
3. **Gửi `x-tenant-id` đã chứng minh được tenant chưa?** Chưa. Danh tính tenant phải đi từ credential đã xác minh; enforce còn kiểm tra assertion tại PDP/backend.
4. **Broadcast có phải WebSocket không?** Broadcast gọi và gộp nhiều target API. WebSocket là kênh giao tiếp/stream; service websocket của Maestro có nhánh proxy notification riêng.
5. **Adapter có phải microservice riêng không?** Trong cấu trúc này, adapter là object Go được tạo và gọi trong module; client HTTP mà nó dùng mới gọi qua mạng tới provider.

## Nguồn đối chiếu

- [Tổng quan gateway](/home/viet/apps/maestro-api-gateway/docs/maestro_gateway_concept.md) và [tech stack/request flow](/home/viet/apps/maestro-api-gateway/docs/tech_stack_and_request_flow.md): bố cục và các nhóm thành phần.
- [Nạp cấu hình và call flow](/home/viet/apps/maestro-api-gateway/docs/gateway_config_load_and_call_flow.md): tham khảo đường đi cấu hình. Phần mô tả quyền legacy cần đọc cùng RBAC v2.
- [RBAC v2 normative](/home/viet/apps/maestro-api-gateway/docs/rbac-architecture-design.v2.normative.en.md) và [implementation status](/home/viet/apps/maestro-api-gateway/docs/rbac-v2-implementation-status.en.md): trách nhiệm auth và khác biệt giữa thiết kế/triển khai.
- [Go workspace](/home/viet/apps/maestro-api-gateway/modules/go.work), [Compose](/home/viet/apps/maestro-api-gateway/docker-compose.yaml) và [bootstrap service config](/home/viet/apps/maestro-api-gateway/gateway/control-config.yaml): danh sách module/service hiện tại.
- [Control main](/home/viet/apps/maestro-api-gateway/modules/infra/control/cmd/server/main.go), [authorization server](/home/viet/apps/maestro-api-gateway/modules/infra/control/internal/authz/server.go), [xDS builder](/home/viet/apps/maestro-api-gateway/modules/infra/control/internal/xds/snapshot.go): xDS, PDP và filter chain.
- [Proto Tech Toolbox](/home/viet/apps/maestro-api-gateway/modules/core/techtoolbox/pb/techtoolbox.proto), [tenant router](/home/viet/apps/maestro-api-gateway/modules/core/pkg/tenant/router.go), [tenant YAML](/home/viet/apps/maestro-api-gateway/modules/core/pkg/resources/tenant.yaml): ví dụ request và chọn provider.

Link `/home/viet/apps/...` mở source trên máy hiện tại. Khi chuyển khóa học sang máy khác, dùng đường dẫn tương ứng trong checkout Maestro của bạn. Nội dung giải thích vẫn đọc độc lập trong Markdown.


Nguồn bổ sung cho auth ở develop `0e676212`: [envoy.yaml](https://gitlab.com/axon-networks2/maestro/maestro-api-gateway/-/blob/0e6762122e2fc9ed21278b1d8bc296a95fc14a96/gateway/envoy.yaml); [extauthz.go](https://gitlab.com/axon-networks2/maestro/maestro-api-gateway/-/blob/0e6762122e2fc9ed21278b1d8bc296a95fc14a96/modules/infra/user/internal/extauthz/extauthz.go); [configmaps.yaml](https://gitlab.com/axon-networks2/maestro/maestro-api-gateway/-/blob/0e6762122e2fc9ed21278b1d8bc296a95fc14a96/deploy/base/configmaps.yaml). Links local trong phần source gốc có thể trỏ tới checkout cũ; dùng links có commit khi đối chiếu auth mới.
