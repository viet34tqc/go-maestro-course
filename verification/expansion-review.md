# Review của phần mở rộng

Review độc lập các B14–B25, D01–D12, optional integrations, capstone và navigation/crosswalk. Reviewer chỉ đọc; không review chính phần foundations do mình viết. Parent cũng đọc mẫu A21/A24/A26, source/security recipes và test contracts. Đây không phải audit production Maestro.

Các findings đã xử lý:

1. Capstone shared-work cancellation có thể thành implicit HTTP 200 dù caller vẫn connected: map 503 khi request context chưa cancel. Regression được chạy đỏ trước fix rồi xanh với race.
2. Private error response thiếu Cache-Control: wrapper đặt no-store cho mọi response, gồm 401/404. Có regression.
3. Accepted base URL có trailing slash gây double-slash path: normalize Path/RawPath cùng nhau, giữ escaped prefix; regression cho origin/prefix/trailing slash và encoded slash được chạy đỏ rồi xanh.
4. B15 producer không được join khi cancel: coordinator đợi cả workers lẫn producerDone trước close(results). Thêm active cancellation test và mutation sau return dưới race detector.
5. GORM isolation test chưa lookup tenant thứ hai có cùng ID: thêm other/missing tenant lookups và private note cùng ID để khóa tenant predicates/composite JOIN.
6. D10 prose quá rộng về LastRejected: thu hẹp đúng contract — missing-dependency rejection được ghi; early empty/duplicate version rejection không thay bookkeeping. Model không tự nhận là xDS server.

Content polish: debug prompts ở D là flawed scenarios, acceptance/tradeoffs cụ thể theo bài; AES-GCM demo sinh key ngẫu nhiên; OIDC recipe chuyển thành compiled helper có error returns, không fall through sau verify/exchange failure. OIDC tests chỉ kiểm tra inputs/auth URL, không tuyên bố token verification live đã chạy.

Root checker có ba regression mới: copy embedded fixtures không ghi đè student tests; đủ 50 crosswalk rows; nhận đúng deliberate starter panic ở worker goroutine. Chín Python tests pass. Không sửa starters để né checker.

Không còn findings material đã biết trong phạm vi review. Tests chỉ chứng minh paths/invariants được chạy; infrastructure limitations được ghi trong verification report.
