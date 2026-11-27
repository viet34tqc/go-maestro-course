# Cấu hình endpoint gọi song song nhiều API bằng Broadcast

[Mục lục bản dịch](README.md) · [Kiến trúc tổng quan](../KIEN-TRUC-HE-THONG-MAESTRO.md)

Nguồn: [broadcast_configuration.md](/home/viet/apps/maestro-api-gateway/docs/broadcast_configuration.md). Dịch và biên tập ngày **25/11/2026**, theo checkout `420b7654`. Tên API, identifier và code minh họa được giữ để đối chiếu source; các đoạn code rời cần ghép đúng package và dependencies khi thực hành.

Endpoint logic bên trong Broadcast khác với route HTTP mà Envoy phục vụ. Thêm cấu hình target chưa chứng minh route mới đã được phép truy cập: cần kiểm tra HTTP binding, manifest, rule của tenant và quyền hiện tại. Ví dụ dùng fixture, không gọi hệ thống thật.

Module `broadcast` cho phép định nghĩa endpoint logic để gọi nhiều API bên ngoài song song và gộp response.

---

### File cấu hình
Cấu hình nằm trong YAML:
`modules/infra/broadcast/etc/endpoints.yaml`.

Service kiểm tra và nạp lại cấu hình theo chu kỳ khoảng **5 giây**. Với cấu hình được mount vào container, thay đổi không cần khởi động lại service; với file đóng trong image, cần triển khai artifact chứa cấu hình mới.

---

### Cấu trúc một endpoint

Mỗi phần tử trong `endpoints` định nghĩa một endpoint logic cho cơ chế gọi nhiều target.

```yaml
endpoints:
  - name: my-combined-endpoint
    method: GET                # Chỉ nhận GET nếu được cấu hình
    targets:
      - key: cloudcheck        # Key trong JSON kết quả
        url: http://...        # URL của API đích
        method: GET
      - key: ao-data
        url: http://...
        method: POST
        body: '{"ref":"123"}'  # Body cố định, tùy chọn
        auth:                  # Cấu hình xác thực, tùy chọn
          api_key: "${COURSE_API_KEY}"
```

---

### Ví dụ: gọi CloudCheck, AO và Expresse

Để tạo endpoint lấy dữ liệu từ ba service giả lập:

1. **Mở** `modules/infra/broadcast/etc/endpoints.yaml`.
2. **Thêm** cấu hình sau:

```yaml
  - name: maestro-full-fetch
    targets:
      - key: cloudcheck
        url: http://mock-api-1:9100/v1/mock/data
        method: GET
      - key: ao
        url: http://mock-api-2:9200/v1/mock/data
        method: GET
      - key: expresse
        url: http://expresse-service:8080/v1/data
        method: GET
```

3. **Lưu** file.
4. **Gọi** qua gateway, dùng cổng host của cấu hình local:
   - URL mẫu: `GET http://localhost:8081/broadcast/maestro-full-fetch`. Trong container Envoy, listener mặc định là `8080`; cổng host lấy từ `GATEWAY_PORT`.

---

### Tùy chỉnh request

#### 1. Xác thực với API đích
Có thể cung cấp token `bearer` hoặc `api_key`. Giá trị dưới đây chỉ là placeholder; loader hỗ trợ tham chiếu biến môi trường:
```yaml
auth:
  bearer: "${COURSE_BEARER_TOKEN}"
  # Hoặc
  api_key: "${COURSE_API_KEY}"
```

#### 2. Body POST cố định
Nếu target yêu cầu POST với body cụ thể:
```yaml
method: POST
body: '{"action":"sync","source":"gateway"}'
```

---

### Response trả về
Service trả object JSON gồm kết quả từng target, danh sách lỗi và trace ID. Dấu `...` trong ví dụ là ký hiệu lược bỏ, không phải JSON hợp lệ để chép nguyên vào file:
```json
{
  "results": {
    "cloudcheck": { ... },
    "ao": { ... },
    "expresse": { ... }
  },
  "errors": [],
  "traceId": "..."
}
```
Nếu một target lỗi, lỗi được thêm vào `errors`; các kết quả thành công khác vẫn được giữ.
