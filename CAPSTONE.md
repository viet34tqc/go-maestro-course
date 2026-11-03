# Capstone — thiết kế một tenant-aware device lookup service

Bản mở rộng đã có [application runnable, source và tests](capstone/README.md), [bài tập](capstone/EXERCISES.md) và [đáp án](capstone/ANSWERS.md). Đây là application học tập; phần bên dưới giữ đề bài thiết kế ban đầu, không phải một deployment production. Dùng các reference labs làm nguyên liệu; các links bên dưới chỉ đến bài có implementation và tests của từng cơ chế.

## Prerequisites

Hoàn thành [A04](01-go-idioms/lessons/a04.md), [B06](02-go-project/lessons/b06.md), [C04](03-architecture/lessons/c04.md), [C08](03-architecture/lessons/c08.md). Đọc C13–C19 khi bổ sung shared loading và compatibility.

## Đề bài

Thiết kế read-only endpoint `GET /devices/{id}`. Tenant A và tenant B có thể có cùng device ID nhưng khác dữ liệu; mỗi tenant được cấu hình provider. Hai providers có wire schemas khác nhau. Nhiều callers có thể cùng đọc một resource và một caller có thể cancel khi callers khác vẫn chờ. Provider có lúc trả busy, not found hoặc invalid payload.

## Contract cần giữ

1. Public response dùng model thống nhất: device ID, display name, observed state; contract phân biệt false, unknown và absent khi cần.
2. Business service không import HTTP transport hoặc provider-specific wire structs.
3. Tenant identity phải đến từ authentication boundary đáng tin. Trong unit labs, inject một verified identity fixture qua dependency/context; không coi raw `x-tenant-id` là bằng chứng xác thực. Production auth cần integration thật, không tự chế token format.
4. Cache key phải chứa toàn bộ identity scope ảnh hưởng kết quả: tenant/provider account/resource. Chỉ accepted data được cache theo policy rõ ràng.
5. Shared fetch không bị caller đầu tiên cancel, có deadline riêng, và việc chờ của từng caller vẫn cancel được.
6. Retry chỉ áp dụng lỗi được phân loại transient theo contract, nằm trong total deadline; read-only scope không cho phép suy rộng sang writes.
7. Readiness phản ánh khả năng phục vụ; dependency outage không tự làm liveness fail.
8. Shutdown ngừng nhận thêm work, giới hạn thời gian chờ và đóng resources theo ownership.

## Việc cần nộp

- Package/dependency diagram và wiring trong composition root.
- Public/domain/provider contracts, error taxonomy và cache-key definition.
- Code cho service, hai adapters, shared loader và fake dependencies.
- Tests tương ứng ma trận bên dưới; commands chạy được từ README.
- Một trang design decisions ghi điều kiện khiến bạn phải đổi lựa chọn.

## Acceptance matrix

| Tình huống | Kết quả phải chứng minh |
|---|---|
| A và B có cùng device ID | Không dùng nhầm cached data hoặc provider identity |
| Hai callers cùng resource | Chia sẻ in-flight work đúng phạm vi key |
| Caller đầu cancel | Caller đó dừng chờ; caller khác vẫn nhận được kết quả |
| Shared deadline hết | Work kết thúc có giới hạn và không cache error |
| Provider trả busy | Retry theo policy, không vượt budget |
| Provider trả malformed data | Error classification rõ ràng, không coi là not found |
| Value false/null/absent | Serialization giữ đúng contract |
| Một dependency outage | Readiness phù hợp; không tạo restart loop do policy sai |
| Shutdown | Dừng nhận request mới, chờ hoặc cancel work theo policy rồi cleanup |
| Chạy tests nhiều lần/race | Không phụ thuộc arbitrary sleep hoặc shared mutation ngoài kiểm soát |

## Đáp án thiết kế tham khảo

Dependency direction nên là transport → application/domain ← adapters. Composition root sở hữu provider clients, caches và server lifecycle. Dùng interfaces theo capability mà consumer cần thay vì một universal provider interface cho mọi tính năng. [B01](02-go-project/lessons/b01.md), [B02](02-go-project/lessons/b02.md), [C03](03-architecture/lessons/c03.md) chứa code và đáp án tương ứng.

Router resolve tenant configuration trước rồi chọn provider theo policy explicit. Primary provider, fallback và fan-out là những chính sách khác nhau. Contract domain không chứa HTTP status hoặc CloudCheck wrapper codes. Adapter map provider errors thành domain/application errors, transport mới map public HTTP response. Xem [C04](03-architecture/lessons/c04.md), [B04](02-go-project/lessons/b04.md), [C18](03-architecture/lessons/c18.md).

Shared loader nên nhận một normalized scoped key và chỉ xử lý acquisition/caching/coalescing. Projection tạo view riêng từ source data, không cache một view làm mất fields mà consumer khác cần. Với một process, keyed in-flight coordination đủ cho bài cơ bản; nhiều replicas có thể cần shared cache và lease nhưng lease không bảo đảm exactly-once. Xem [C13](03-architecture/lessons/c13.md), [C14](03-architecture/lessons/c14.md), [C15](03-architecture/lessons/c15.md).

Caller context kiểm soát thời gian chờ của caller. Shared work có context/deadline riêng, và mọi network/DB operation phải honor context để cancellation thực sự có tác dụng. Budget phải bao gồm các attempts và delays; không tạo goroutine vô hạn cho mỗi cache miss. Xem [C16](03-architecture/lessons/c16.md), [C07](03-architecture/lessons/c07.md), [C08](03-architecture/lessons/c08.md).

Wire fidelity cần quyết định rõ fields nào typed, fields nào phải giữ raw representation. Pointer đơn lẻ không phân biệt cả absent và null nếu decoder không lưu presence. Pure mapper nhận dữ liệu và trả model/error, để tests tập trung được vào compatibility semantics. Xem [A15](01-go-idioms/lessons/a15.md), [C17](03-architecture/lessons/c17.md), [C19](03-architecture/lessons/c19.md).

Lifecycle và observability phải được wiring cùng application thay vì thêm sau: requests có deadline, resources có owner, workers có stop/wait path, metrics labels có bounded cardinality và shutdown có total limit. Xem [B05](02-go-project/lessons/b05.md), [B11](02-go-project/lessons/b11.md), [C09](03-architecture/lessons/c09.md).

## Những quyết định vẫn phụ thuộc yêu cầu

Không có một TTL, concurrency limit hoặc retry count đúng cho mọi project. Chọn theo freshness requirement, upstream capacity, traffic và latency budget; ghi assumptions và phép đo cần thu. Tương tự, partial success chỉ phù hợp khi public contract mô tả phần thiếu và consumer xử lý được. Khởi đầu với configuration tĩnh nếu chưa có nhu cầu runtime topology changes; chỉ thêm control plane khi áp lực thay đổi đủ lớn.

## Rubric tự chấm

Mỗi acceptance row được chứng minh bằng test thì ghi tên test và command. Với guarantee phụ thuộc infrastructure, ghi integration check chưa chạy thay vì dùng kết quả simulation để thay thế. Một solution tốt còn giải thích được ít nhất ba kỹ thuật đã chủ động không dùng và trigger cụ thể để cân nhắc chúng sau này.
