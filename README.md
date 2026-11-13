# Học Go, backend và dựng Maestro Gateway

Bộ học có hai phần trong cùng một folder. Tất cả tài liệu, code mẫu, bài tập và code lời giải đều nằm trong Markdown.

## 1. Lý thuyết kỹ thuật

Mở [Go, backend engineering và system design](01-ly-thuyet-ky-thuat/README.md).

Phần này đi từ cách Go hoạt động tới cách tổ chức backend và lựa chọn architecture. Các ví dụ độc lập với repository của sản phẩm; bạn có thể dùng kiến thức cho API services, workers, integration services hoặc hệ thống khác.

Có 92 sessions, sắp theo prerequisites. Mỗi session chỉ có một `BAI-HOC.md`, gồm lý thuyết, code mẫu, Exercises và Solutions. [Session đầu tiên](01-ly-thuyet-ky-thuat/sessions/001/BAI-HOC.md) bắt đầu từ syntax và scope; nhóm system design bắt đầu ở [session 083](01-ly-thuyet-ky-thuat/sessions/083/BAI-HOC.md).

## 2. Học dựng lại Maestro Gateway bằng Go

Mở [lộ trình dựng Maestro Gateway](02-hoc-dung-lai-maestro-gateway/README.md).

Phần này có **40 sessions**, chia thành HTTP foundation, transport/control plane, identity/data và business/vận hành. Mỗi session gộp bài học, code mẫu, bài tập và code lời giải trong một file `BAI-HOC.md`; phần Solutions được thu gọn.

Bắt đầu từ domain model, provider interfaces, tenant routing, HTTP adapters, cache và shutdown. Sau đó dựng Protobuf/gRPC, Envoy/xDS, OIDC/JWT, Redis session, ext_authz, PostgreSQL, migrations, workflows và observability. Compose/Kubernetes/CI và acceptance có hướng dẫn riêng để tiếp tục kiểm chứng runtime.

Mở [lộ trình 40 sessions](02-hoc-dung-lai-maestro-gateway/LO-TRINH-40-SESSION.md) và [cách ghép các milestone](02-hoc-dung-lai-maestro-gateway/CACH-GHEP-CAC-MILESTONE.md). Code thực hành dùng dữ liệu và fixtures riêng, không cần credentials của repository. [Bảng phạm vi và parity](02-hoc-dung-lai-maestro-gateway/PHAM-VI-VA-PARITY.md) phân biệt các cơ chế đã học với toàn bộ API của Maestro hiện tại; bộ học chưa phải bản thay thế production.

Bạn có thể đọc phần lý thuyết và làm session thực hành tương ứng song song. Hãy theo dõi vì sao một kỹ thuật được thêm vào gateway, điều kiện nào nó bảo vệ và test nào giúp kiểm tra điều kiện ấy.

## Cách học một session

1. Đọc Learning objectives để biết mình cần hiểu gì.
2. Đọc Fundamental concepts và Mental model, rồi tự kể lại cơ chế bằng lời của mình.
3. Theo dõi code ở Worked examples; thử dự đoán kết quả trước khi xem giải thích.
4. Đọc Why & Trade-offs để hiểu khi nào cách làm này phù hợp.
5. Làm bài tập, sau đó mở mục Solutions ngay trong session ấy để đối chiếu code và cách suy nghĩ.

Mỗi session là một đơn vị kiến thức, không bắt buộc hoàn thành trong một ngày. Nếu chưa có thời gian thực hành, bạn có thể đọc toàn bộ bằng Markdown. Khi muốn chạy code, tự tạo thư mục thực hành theo hướng dẫn trong bài; không cần dựng môi trường của repository đang làm việc.


Mỗi session hiện dùng một file BAI-HOC.md. Bài tập ở mục 6. Exercises; lời giải và code đầy đủ ở mục 7. Solutions, trong phần thu gọn. Khi chép source để chạy, chỉ lấy các code blocks thuộc Solutions của session tương ứng; code mẫu và starter trong các mục trước có thể chưa đầy đủ. Các snapshot và milestone vẫn là tài liệu riêng.
