# 01 — Business Understanding: người dùng cần đạt kết quả gì?

[Lộ trình 5 nhóm kiến thức](README.md) · [Mục lục Maestro](../README.md)

Đối chiếu source local ngày **02/12/2026**. “Đã thấy trong source” mô tả code đọc được; chưa có nghĩa đã chạy qua môi trường thật. Vai trò nghiệp vụ dùng để học được phân biệt với role kỹ thuật cấu hình trong policy. Tài liệu không dùng environment hoặc credentials của dự án.

## 1. Learning objectives

Bạn kể lại được vì sao Maestro tồn tại, ai gọi nó và công việc nào cần hoàn thành. Bạn phân biệt actor nghiệp vụ, principal kỹ thuật và tenant; từ đó chọn được use case nhỏ để đọc thay vì mở toàn bộ source.

## 2. Fundamental concepts

### Bắt đầu từ công việc của người dùng

Một nhân viên hỗ trợ đang xử lý phản ánh về mạng. Họ cần chọn đúng thiết bị của đúng khách hàng, đọc thông tin, theo dõi thay đổi và thực hiện thao tác khi có quyền. Kết quả hữu ích là có thông tin đáng tin để tiếp tục chẩn đoán; HTTP 200 riêng lẻ chưa phải kết quả nghiệp vụ.

Đây là câu chuyện giảng dạy được biên soạn từ các chức năng hiện có, không phải tài liệu phỏng vấn khách hàng gốc. Maestro là backend/gateway nằm giữa ứng dụng và các provider như AO, CloudCheck, Expresse. Nó cũng có dữ liệu và service riêng. Không phải mọi request đều gọi mọi provider, và không phải mọi provider đều hỗ trợ cùng capability.

### Actor khác principal và tenant thế nào?

**Actor** là người hoặc hệ thống tham gia một công việc. **Principal** là danh tính kỹ thuật được xác minh khi gọi API. **Tenant** là phạm vi tổ chức/cấu hình/dữ liệu. Một người làm công việc hỗ trợ không tự động có mọi quyền chỉ vì ta gọi họ là operator.

| Actor để hiểu nghiệp vụ | Công việc | Dấu vết để đối chiếu | Điều không được tự suy |
|---|---|---|---|
| Nhân viên hỗ trợ | Chọn thiết bị, xem raw-data, theo dõi metric/log | Tech Toolbox UI và API | Không khẳng định role có literal `operator` hoặc được phép mọi action |
| Người quản trị | Quản lý cấu hình và policy trong phạm vi được cấp | `modules/infra/admin`, policy API | Có giao diện admin không đồng nghĩa có global access |
| API consumer tự động | Gọi business API bằng credential phù hợp | Route manifest cho phép user/service-key ở các route mẫu | Service key vẫn phải chịu role/tenant/route policy |
| Đội vận hành | Triển khai, theo dõi health, điều tra lỗi | Deployment, metrics và startup | Quyền vận hành hạ tầng khác quyền dữ liệu của người dùng |
| Provider AO | Cấp dữ liệu và xử lý data session | AO client của Tech Toolbox | AO không phải một component React hay một bảng trong DB Maestro |

Các actor này là cách phân loại để đọc hệ thống. Danh sách role/quyền thật cần đọc policy của deployment, không cố định theo tên actor trong bảng.

### Các use case cần phân biệt

| Công việc | Input | Kết quả quan sát được | Failure cần hiểu |
|---|---|---|---|
| Load thiết bị để xem Data Tree | Device đã chọn, dataset, identity hợp lệ | Data session ready, cây tham số có dữ liệu hoặc empty state đúng nghĩa | Thiết bị inactive, session không ready, provider lỗi |
| Mở một nhánh tham số | Device ID và JSON path | Một tầng dữ liệu của nhánh được hiển thị | Missing/error khác danh sách rỗng |
| Theo dõi metric | Device, JSON path và widget | Snapshot ban đầu, rồi các update được áp vào đúng entry | Socket đứt không có nghĩa giá trị bằng 0 |
| Unload/chuyển thiết bị | Lifecycle cũ đang tồn tại | Dừng công việc cũ, không áp late result sang thiết bị mới | Abort local chưa chắc đã hủy side effect ở AO |
| Thực hiện action khác như ping | Thiết bị và tham số action | Có tham chiếu job, rồi trạng thái/kết quả | Accepted không đồng nghĩa completed |

Tech Toolbox data session là một ví dụ write có side effect ở provider. Nó không phải thao tác đổi Wi-Fi configuration. Nếu học thêm cấu hình thiết bị, cần trace endpoint và business rule riêng.

## 3. Mental model

Luôn nối bốn câu: **Ai đang làm gì? → Cần kết quả gì? → Điều gì có thể làm kết quả sai? → Thành phần nào bảo vệ điều đó?**

Ví dụ: nhân viên load thiết bị A → cần dữ liệu của A → kết quả muộn của B có thể làm UI sai → lifecycle/readiness/query key cần giữ đúng device. Interface, context và cancellation có ý nghĩa vì bảo vệ công việc ấy.

## 4. Worked examples

### Một nút UI tạo ra nhiều công việc

Nhìn tên `Load` có thể tưởng đây chỉ là GET. Nhưng event đổi `loadedDevice`; hook chuẩn bị data session, có thể POST register, poll rồi mới cho raw-data query chạy. Vì vậy phải mô tả user intent trước khi phân loại từng HTTP call.

Code trích từ [AddedDeviceItem.tsx](/home/viet/apps/vedge-ui-v2/apps/techtoolbox/src/components/layout/Sidebar/DeviceSelector/AddedDeviceList/AddedDeviceItem.tsx:28). Đây là đoạn đọc cơ chế; imports và phần còn lại nằm trong source.

```tsx
  const handleLoadClick = () => {
    if (isLoadedDevice) {
      unloadDevice();
      return;
    }

    loadDevice(device);
  };
```

Nút này chỉ đổi trạng thái phía frontend. Các request được kích hoạt tiếp bởi hook ở App. Người dùng nhận một trải nghiệm “load thiết bị”, trong khi hệ thống thực hiện cả read và write.

### Khi nào xem là hiểu use case?

Bạn cần kể được happy path và ít nhất một nhánh lỗi, chỉ ra thành phần sở hữu dữ liệu và phân biệt thành công kỹ thuật với thành công nghiệp vụ. Không cần nhớ mọi tên package để làm được việc đó.

## 5. Why & Trade-offs

Bắt đầu từ một use case giúp thấy quan hệ nhân quả, nhưng có thể bỏ sót chức năng khác. Vì vậy giữ bản đồ actor/use case toàn hệ thống rồi đào sâu từng nhánh. Các con số latency, SLA và retention chưa có bằng chứng cần giữ là câu hỏi mở; không tự thêm một cam kết cho sản phẩm.

## 6. Bài tập đọc hệ thống

1. Người dùng bấm Load nhưng raw-data chưa được GET: hệ thống chắc chắn hỏng chưa?
2. Operator trong câu chuyện có đồng nghĩa principal có mọi quyền không?
3. Hãy viết một câu mô tả kết quả nghiệp vụ của “theo dõi metric”, không dùng tên thư viện.

## 7. Lời giải

<details>
<summary>Mở giải thích và đáp án</summary>

1. Chưa. UI có thể đang đợi data session ready. Cần kiểm tra register/poll và `sessionReadyDeviceId` trước raw-data.
2. Không. Actor mô tả công việc; principal, role và policy quyết định API được phép trong tenant/resource cụ thể.
3. Ví dụ: “Nhân viên thấy giá trị mới của đúng tham số trên đúng thiết bị và biết khi dữ liệu đang mất kết nối.” Giá trị và trạng thái freshness/connection cùng quan trọng.

</details>

## Đọc tiếp và nguồn đối chiếu

[Bài 02 — System Context](02-system-context.md) · [Đề bài dự án](../DE-BAI-DU-AN.md) · [Epic 01](../epics/01-tra-cuu-thiet-bi.md).

Nguồn: [App.tsx](/home/viet/apps/vedge-ui-v2/apps/techtoolbox/src/App.tsx); [route-manifest.yaml](/home/viet/apps/maestro-api-gateway/gateway/route-manifest.yaml); [tech_toolbox.go](/home/viet/apps/maestro-api-gateway/modules/core/pkg/extapi/ao/tech_toolbox.go).
