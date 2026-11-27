# Cách ghép các milestone

> Mỗi session hiện gộp vào một BAI-HOC.md. Khi lấy source tổng hợp từ session, mở **7. Hướng dẫn triển khai và code đầy đủ** và chỉ chép các code blocks có tên file trong phần đó; không chép code mẫu hoặc starter của mục 6 (phạm vi triển khai). Source nằm trực tiếp trong milestone hoặc snapshot thì chép theo hướng dẫn của chính tài liệu ấy.

[Mục lục](README.md) · [Transport](MILESTONE-TRANSPORT.md) · [Identity/data](sessions/032/MILESTONE-IDENTITY-DATA.md) · [System](MILESTONE-SYSTEM.md)

Các buổi học dùng lab riêng để bạn tập trung vào một vấn đề. Source tổng hợp giúp nối các cơ chế thành chương trình; đừng chép toàn bộ code của mọi buổi vào một module.

## Liên hệ với lộ trình epic

Theo [8 epic](epics/README.md) để hiểu requirement và thứ tự quyết định; tài liệu này chỉ hướng dẫn ghép source khi muốn chạy. E01–E02 → foundation, E03 → transport/bridge, E04–E05 → identity/data, E06–E08 → business/system. Bạn có thể đọc hướng dẫn/code trực tiếp mà không cần tự hoàn thành bài tập trước.

## Workspace khi muốn chạy code

Tự tạo workspace thực hành ở nơi riêng, ngoài repository sản phẩm. Bộ tài liệu chỉ cung cấp Markdown; các file bên dưới do bạn tạo từ code block có tên file.

```text
workspace/
  foundation/
  transport/
  transport-foundation/
  identity/
  business/
```

| Folder | Lấy source ở đâu? | Cách dùng |
|---|---|---|
| foundation | Tất cả named code blocks trong [snapshot chặng 1](UNG-DUNG-HOAN-CHINH.md) | Module gateway, cmd/gateway và cmd/fixtures |
| transport | Tất cả named code blocks trong [lời giải 024](sessions/024/BAI-HOC.md#solutions) | Chạy protoc theo [transport milestone](MILESTONE-TRANSPORT.md) để có generated Go và descriptor; chạy cmd/control và một backend |
| transport-foundation | Các named source blocks trong [transport milestone](MILESTONE-TRANSPORT.md) | Bridge gọi foundation Service.Get và đổi domain result/error sang protobuf/gRPC |
| identity | Tất cả named code blocks trong [lời giải 032](sessions/032/BAI-HOC.md#solutions) | Dùng generated API từ transport; cmd/gateway ghép control, backend, authz và user HTTPS |
| business | Theo script trong [system milestone](MILESTONE-SYSTEM.md) | Các package labs/033…040 và cmd/probe, không phải một business server đã nối mọi RPC |

Các go.mod có local replace nên giữ đúng tên và vị trí sibling folders. Identity cần cả foundation, transport và transport-foundation ngay cả khi chọn SQL lookup. Không dùng đường dẫn riêng của máy người biên soạn và không import module private của Maestro.

## Chọn một composition root tại mỗi thời điểm

1. **HTTP foundation:** chạy fixtures và foundation/cmd/gateway theo snapshot. Đây là API HTTP stdlib, chưa qua Envoy.
2. **Transport fixture:** chạy transport/cmd/control và transport/cmd/backend. Dùng để học registration, xDS và transcoding. Lua gắn tenant-a công khai chỉ là fixture.
3. **Transport + foundation:** giữ cmd/control, thay backend fixture bằng transport-foundation/cmd/backend. Request gRPC đi vào provider adapters/cache thật của bản học. Đây vẫn là profile chưa có login thật.
4. **Identity/data:** dừng control/backend ở trên rồi chạy identity/cmd/gateway. Command này tự sở hữu xDS, business gRPC, ext_authz và user HTTPS. Dùng bootstrap/certificate/commands trong milestone 032.

Không chạy các composition root dùng chung port cùng lúc. Envoy chỉ lấy config từ control plane; business request đi qua listener của Envoy tới gRPC backend.

## Hai lookup modes của identity

Mode mặc định `COURSE_BACKEND_MODE=sql` đọc device trong PostgreSQL. Mode `foundation` dùng bridge để gọi AO/CloudCheck fixtures và cache của chặng 1. Cả hai vẫn cần PostgreSQL cho resource ownership/policy, Redis cho session và certificate cho HTTPS. Foundation mode không có nghĩa có thể bỏ database khỏi profile identity.

Để chạy foundation fixtures cùng Keycloak dev của chặng vận hành, chọn AO port 18083 và CC port 18084 bằng `AO_LISTEN`/`CC_LISTEN`; trỏ identity bằng `AO_URL`/`CC_URL` tương ứng. Lệnh đầy đủ nằm ở [buổi 038](sessions/038/BAI-HOC.md#solutions). Đừng giữ port fixtures mặc định 18081/18082 nếu chúng đã được profile khác dùng.

## Ports và profiles

| Thành phần | Port mặc định | Lưu ý |
|---|---|---|
| AO/CC foundation fixtures | 18081/18082 | Đổi thành 18083/18084 khi ghép với identity/infra |
| gRPC backend | 19090 | Chỉ một backend composition root |
| Registration HTTP | 18001 | Profile transport; endpoint demo chưa có auth |
| xDS | 18000 | Transport hoặc identity sở hữu, không chạy cả hai |
| Envoy HTTP/admin | 18080/19000 | Profile transport; admin giữ trong mạng lab |
| ext_authz | 19091 | Profile identity |
| User HTTPS / Envoy API HTTPS | 18444/18445 | Profile identity |
| Redis/PostgreSQL | 16379/15432 | Ports host của Compose lab |
| Keycloak HTTPS | 18443 | Identity milestone; issuer HTTPS |
| Keycloak HTTP dev | 18081 | Infra Compose buổi 038; cần cấu hình HTTPS riêng cho live OIDC |
| Probe demo | 18082 | Lab độc lập, có thể trùng CC fixture cũ |

Identity milestone và Compose vận hành là các profile khác nhau. Không trộn nguyên các file Compose rồi giả định issuer, certificate và ports tự khớp nhau. Buổi 038 hướng dẫn overlay và điều kiện ghép; profile host networking hiện nhắm Linux. Chưa có kết quả deploy thực tế cho các template này.

## Contract nào đang được kiểm tra?

HTTP foundation dùng `/devices/{id}`; transport/identity dùng `/v1/devices/{device_id}`. Đây là các contract mẫu để học cơ chế. Chúng chưa phải toàn bộ contract của Maestro. Protobuf field presence, ProtoJSON và HTTP error mapping cũng phải được đối chiếu, không chỉ status 200.

Khi đưa business lab vào core, bạn cần thêm RPC/schema/registration, gọi domain boundary từ handler và truyền verified principal. Source của lab 033–040 không tự làm tất cả các bước đó cho 312 HTTP operations. Theo dõi từng operation trong [bảng parity](PHAM-VI-VA-PARITY.md).

## Kiểm chứng theo từng boundary

Chạy module tests trước, rồi test bridge, sau đó mới chạy Envoy/identity/database smoke. Test Redis ở đây dùng miniredis cho các case component; nó không chứng minh Redis failover. SQL test không có DSN sẽ Skip. ACK/NACK test bằng gRPC client không thay cho kết quả Envoy thật nhận config. Xem [ghi nhận kiểm tra](KIEM-TRA-MO-RONG.md) trước khi đánh dấu một milestone đã chạy thành công.
