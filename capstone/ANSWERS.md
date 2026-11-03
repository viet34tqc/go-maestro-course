# Capstone answer guide

## 1. Request trace

`Handler` resolve identity trước khi gọi `Service.Get(ctx, tenant, id)`. Service tìm configured provider, tạo scoped key, thử cache, tìm/tạo flight. `load` sở hữu shared work context và gọi `Provider.Fetch`. `HTTPProvider` tạo request, đóng response body, kiểm tra status/body và map schema sang `Device`. Result đi qua flight completion về handler để serialize public response. HTTP errors không mang raw provider message; domain/application không biết status transport.

Tenant fixtures được map từ verified-by-fixture resolver trong local demo; arbitrary `X-Tenant-ID` không tham gia quyết định. Production cần authentication integration khác. Không coi thao tác trim header hoặc parse token là verification.

## 2. Cancellation và copy

A nhận `context.Canceled`, B vẫn nhận success vì fetch không thuộc A. C đọc cached value ban đầu; B sửa pointer trong bản clone của B. Cache key chỉ device ID sẽ khiến tenant B nhận cache của A; `TestTenantScopedCacheTTLAndDefensiveCopy` và HTTP test hai adapters sẽ fail. Nếu hai provider accounts có thể thay đổi trên cùng tenant, key/version cần phản ánh account/config epoch; demo giữ tenant configuration bất biến.

## 3. Debug

`Device` là struct nhưng `Online` chứa pointer. Assignment struct chỉ copy pointer address. Cần clone pointed-to bool; tương tự với slices/maps khi mở rộng model. Test phải sửa object nhận được rồi đọc lại từ service, không chỉ kiểm tra addresses của local variables.

Để bắt shared context bug: chặn fetch bằng release channel; khởi tạo caller đầu; đợi fetch-start; cho caller thứ hai join bằng synchronization barrier; cancel caller đầu; release fetch; assert caller hai success và upstream gọi đúng một lần. Test hiện tại dùng `observedContext` để quan sát lúc waiter đã vào select, tránh phụ thuộc scheduling.

## 4. Admission control

Điểm quyết định nằm dưới `Service.mu`, sau cache-hit/flight-join checks, trước tạo flight. Tăng active count chỉ khi chấp nhận unique flight; reject ngay nếu count=N. `load` decrement cùng critical section khi xóa flight, kể cả error. Constructor validate N>0. `ErrOverloaded` map 503 trong policy mẫu; 429 chỉ phù hợp nếu semantics là caller quota và contract định nghĩa rõ. `Close` không đóng một semaphore channel đang còn senders.

Một channel capacity N cũng được, nhưng nonblocking acquire phải chỉ áp dụng flight mới. Nếu acquire trước lookup flight, các waiters trùng key có thể bị reject vô ích. Nếu chờ acquire khi đang giữ mutex, load không thể release và bạn có deadlock. Thay đổi metric active/queued cần cùng ownership contract.

## 5. Write semantics

Key identity gồm tenant, operation scope và idempotency key; canonical payload fingerprint ngăn reuse sai input. Storage unique constraint/CAS đảm bảo competing requests không cùng tạo logical operation. Transaction có thể atomically lưu operation và outbox event. Worker xử lý dispatch và record outcome; downstream phải có idempotency hoặc reconciliation cho trường hợp send thành công nhưng local ack chưa lưu.

Client timeout không khẳng định upstream fail. Trả operation ID nếu đã persist và cho poll trạng thái `pending/running/succeeded/failed/unknown` theo contract. Nếu chưa biết commit outcome, lookup/reconcile trước retry. Dedupe window/expiry, authorization trên status lookup và retention đều là business decisions cần công bố. Mutex in-process không giải quyết multi-replica/crash.

## 6. Integration evidence

PostgreSQL test phải kiểm tra transaction rollback/constraints/tenant filters qua database thật; GORM DryRun chỉ kiểm tra SQL generation. Redis giả lập không chứng minh Redis cluster failover hoặc lease correctness. gRPC bufconn kiểm tra actual serialization/interceptors/status nhưng chưa chứng minh TLS/ingress. OIDC cần validate issuer/audience/signature/state/nonce/PKCE theo flow và library chính thức; không sửa fixture resolver thành tự chế token decoder.

Một submission tốt nêu rõ command đã chạy, dependencies, observed assertions, cleanup và limitations. Dùng báo cáo verification như evidence của lần chạy, không suy rộng thành production guarantees.
