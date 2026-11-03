# Capstone exercises

Code reference đã hoàn chỉnh. Hãy copy module sang một folder luyện tập bên ngoài repositories trước khi sửa nếu muốn giữ nguyên đáp án. Không dùng `make exercise-contracts` để đánh giá module này; đó là checker cho các starters từng bài.

## 1. Trace một request

Vẽ chuỗi gọi từ `GET /devices/x` tới HTTP upstream. Ghi bên cạnh mỗi boundary: input/output type, ai sở hữu context/resource, error được xử lý ở đâu. So sánh tenant A và B cùng ID.

## 2. Dự đoán behavior

Một caller A bắt đầu fetch; B cùng key tới sau; A cancel, B còn chờ. Sau khi fetch thành công, B sửa `*device.Online`. Caller C đọc cache. A/B/C nhận gì? Nếu đổi key thành chỉ device ID thì test nào sẽ bắt bug?

## 3. Tìm và sửa bug

Trong bản copy, đổi `return clone(c.device), nil` thành `return c.device, nil`. Chạy test defensive-copy, ghi nguyên nhân và sửa. Tiếp theo đổi shared context thành caller context: nên viết regression test nào trước khi sửa tiếp? Không làm các mutations này trong bản reference dùng để đối chiếu.

## 4. Thêm global admission control

Giới hạn tối đa N unique fetches trong cả service, vẫn cho các callers cùng flight join mà không chiếm thêm slot. Policy là reject ngay khi đầy, không queue vô hạn. Caller canceled và cache hit không chiếm slot. Release slot đúng một lần kể cả upstream error; shutdown không leak. Thêm sentinel error và HTTP mapping phù hợp.

Acceptance: ba keys khác nhau với N=2 chỉ có hai fetches bắt đầu; key trùng join một flight; sau completion slot được dùng lại; cancellation và Close không giữ slot. Tests dùng barriers/counters, không sleep.

## 5. Bổ sung write endpoint

Thiết kế `POST /devices/{id}/actions` với idempotency key. Cùng tenant/key/payload phải có một logical operation; cùng key khác payload bị conflict. Nếu HTTP timeout sau khi upstream accepted action thì response và retry có semantics gì? Không tuyên bố exactly-once chỉ vì dùng mutex hoặc Redis lease.

Nộp state machine, storage schema, transaction boundary và tests; tham khảo B25, D05. Không thêm blind retry vào provider read client rồi dùng nguyên client đó cho writes.

## 6. Chuyển sang infrastructure thật

Chọn một extension: PostgreSQL operation store, Redis shared cache, gRPC provider hoặc verified OIDC identity. Viết một integration test thật cùng prerequisites/cleanup, và ghi rõ behavior nào unit tests không chứng minh. Dùng modules [database](../integrations/database/README.md) và [Maestro stack](../integrations/maestro-stack/README.md) làm điểm khởi đầu.
