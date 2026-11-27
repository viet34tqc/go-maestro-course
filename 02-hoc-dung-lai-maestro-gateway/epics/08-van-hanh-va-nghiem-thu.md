# E08 — Vận hành, phát hành và chứng minh hệ thống đáp ứng yêu cầu

[Các epic](README.md) · [Trước: E07](07-action-va-realtime.md) · [Đề bài toàn dự án](../DE-BAI-DU-AN.md)

## 1. Requirement được giao

“Đội vận hành phải biết request chậm/lỗi ở đâu, triển khai đúng phiên bản, phát hiện service chưa sẵn sàng và khôi phục khi release có vấn đề. Đội giao hàng phải chỉ ra chức năng nào đã được kiểm chứng, ở môi trường nào và còn thiếu gì.”

Một test pass hoặc Docker image build được chưa đáp ứng requirement này. Epic cuối dạy biến các mảnh đã học thành artifact có thể chạy và một bảng acceptance trung thực. Observability/security/deployment được phân tích từ đầu dự án; đây là nơi đào sâu implementation và nghiệm thu của chúng.

## 2. Phân tích và chốt tiêu chí

| Câu hỏi | Quyết định cho bản học | Hệ quả |
| --- | --- | --- |
| Khi chậm, cần biết tầng nào? | Trace context nối gateway/backend/provider, metric tổng hợp và log có correlation | Cần kiểm tra instrumentation, không chỉ mở dashboard |
| Liveness khác readiness ra sao? | Process sống khác khả năng nhận request hợp lệ | Dependency lỗi có thể chặn readiness mà không buộc restart vòng lặp |
| Artifact nào được phát hành? | Ghi revision/digest và config tương ứng | “latest” hoặc máy dev chạy được không đủ tái lập |
| Một lab là full stack chưa? | Chỉ nhận theo đường request đã ghép/test | Tách mock, in-process, local network, Envoy và external dependencies |
| Load bao nhiêu thì đủ? | Định nghĩa workload/budget trước khi đo | Không công bố SLA hoặc chịu tải production từ một probe nhỏ |

Số replica, latency/error budget và lịch rollout của sản phẩm phải có dữ liệu/nhu cầu thực tế. Khóa học dạy cách lập phép đo và xem kết quả, không tự đặt cam kết kinh doanh.

## 3. Chia story và task

| Story | Task theo thứ tự | Bằng chứng |
| --- | --- | --- |
| S1: quan sát hành vi | Span context, bounded metric labels, health checks | Trace có parent; metrics scrape được; health phản ánh dependency đúng |
| S2: chạy stack nhỏ có kiểm soát | Build application từ source, thêm dependency, DNS/ports/readiness | `compose config` đúng và smoke runtime riêng khi Docker khả dụng |
| S3: release artifact | Codegen drift, test từng Go module, immutable image, manifests/probes/drain | Có artifact revision và evidence rollout; YAML hợp lệ chưa phải deploy pass |
| S4: acceptance/recovery | Matrix requirement→case→environment→result; load/failure/recovery plan | Liệt kê rõ pass/fail/skipped/not-run và lý do |

Làm telemetry trước khi thử lỗi để biết quan sát gì. Làm Compose trước Kubernetes để phân biệt lỗi application với lỗi scheduling/config cluster. Lập acceptance từ requirement đã có thay vì chỉ gom những test đang xanh.

## 4. Trade-off được giảng

**Log mọi payload:** có vẻ debug nhanh nhưng gây volume lớn và có thể lộ credential/dữ liệu nhạy cảm. **Structured log có correlation và redaction:** cần chọn field nhưng đủ truy request. Metric cũng cần label hữu hạn; device ID và URL tùy ý không nên trở thành mỗi series một label.

**Compose local:** ít hạ tầng, phù hợp kiểm tra packaging và wiring; không thay bằng chứng HA/rollout cluster. **Kubernetes:** hỗ trợ orchestration nhưng thêm probes/resources/networking/rollout cần vận hành. Ta đi theo từng mức, không nhảy từ compose syntax pass tới tuyên bố production-ready.

**Build lúc deploy bằng nguồn thay đổi:** khó biết binary/config có cùng revision. **Build một artifact rồi promote:** dễ tái lập, đổi lại cần quản lý digest, secret runtime và compatibility. Descriptor/generated code phải xuất phát cùng contract revision.

**Rollback image:** hữu ích với lỗi binary nhưng không tự đảo tác động ngoài hoặc migration phá hủy dữ liệu. Ta xem schema compatibility và side effect cùng kế hoạch recovery, không chỉ viết một lệnh rollback.

## 5. Plan tới code và cấu hình

1. [037](../sessions/037/BAI-HOC.md): trace/metric/health với SDK và assertion, giải thích điều mỗi tín hiệu chứng minh.
2. [038](../sessions/038/BAI-HOC.md): ghép dependency và application từng giai đoạn; kiểm tra config rồi runtime theo môi trường.
3. [039](../sessions/039/BAI-HOC.md): đọc manifests/CI từ góc artifact, readiness, drain và rollback compatibility.
4. [040](../sessions/040/BAI-HOC.md): tổng hợp acceptance/parity/load/recovery và ghi giới hạn từng phép kiểm tra.

Source tổng hợp ở [milestone system](../MILESTONE-SYSTEM.md); [scope/parity](../PHAM-VI-VA-PARITY.md) quản lý phần chưa bao phủ. Đọc hướng dẫn có thể hoàn tất mà không deploy tới môi trường công ty.

## 6. Mẫu kết luận nghiệm thu có nội dung

Ví dụ cách ghi, không phải kết quả chạy trong lần sửa tài liệu này: “Case tenant sai bị từ chối đã qua test in-process; HTTP xuyên Envoy chưa chạy vì thiếu runtime; PostgreSQL test bị skip vì chưa có DSN. Phần lookup không được đánh dấu end-to-end hoàn tất.”

E08-AC1: quan sát có correlation và giới hạn cardinality; E08-AC2: artifact/config có nguồn xác định; E08-AC3: health/drain phân biệt đúng vai trò; E08-AC4: acceptance trace về requirement và môi trường; E08-AC5: kết luận không vượt bằng chứng.

Kết thúc khóa, bạn được thấy cách một requirement tạo ra backlog, vì sao từng quyết định xuất hiện và cách plan được chuyển thành code. Dùng [bản đồ 40 session](../LO-TRINH-40-SESSION.md) để quay lại một quyết định hoặc [luồng Maestro](../LUONG-BEN-TRONG-MAESTRO.md) để đối chiếu sản phẩm.
