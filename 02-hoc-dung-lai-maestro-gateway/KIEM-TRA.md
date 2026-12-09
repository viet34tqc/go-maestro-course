# Kiểm tra phần dựng Maestro Gateway bằng Go — 2026-11-13

> **Mốc auth 09/12/2026:** develop đã merge `0e676212` (MR !630). Envoy vẫn giữ; user service ext_authz thay Authorino/k3s. Đọc [thay đổi, lý do và trade-offs](THAY-DOI-AUTH-AUTHORINO-K3S.md). Ghi nhận kiểm tra cũ bên dưới giữ mốc lịch sử; lần cập nhật tài liệu này không chạy lại tests/deployment.

> Ghi chú về bố cục: bài tập và lời giải hiện đã gộp vào BAI-HOC.md của từng session. Các ghi nhận số file hoặc cấu trúc trước đây bên dưới là lịch sử kiểm tra; code được giữ nguyên khi gộp. Riêng script trích source đã được cập nhật theo bố cục mới.

[Mục lục](README.md) · [Ứng dụng hoàn chỉnh](UNG-DUNG-HOAN-CHINH.md)

## Code đã được dựng lại từ Markdown

16 lab được trích từ chính BAI-HOC.md, tạo thành các modules độc lập trong thư mục tạm. Cả 16 modules chạy đạt `go test -race -count=1 -timeout 30s ./...`. Các tests gồm kiểm tra domain/presence, provider port, tenant routing, identity, body ownership, adapters, retries, config, cache, coalescing, drain và boundary behavior.

Bản ứng dụng tổng hợp cũng được trích từ chính UNG-DUNG-HOAN-CHINH.md. Nội dung 10 source/config files khớp bản source đã kiểm tra. `go test -race -count=1 -timeout 45s ./...` và `go vet ./...` đều đạt; hai commands gateway và fixtures build được.

## Binary smoke test

Kiểm tra khởi chạy hai upstream fixtures và gateway bằng Go trên các ports localhost tạm thời. Hai tenant fixtures đọc cùng device ID nhưng nhận response từ đúng provider. False của AO được giữ nguyên, còn state thiếu của CloudCheck trở thành online:null. Header tự khai tenant không có identity bị từ chối với 401. Gateway và upstream fixtures đều thoát thành công khi nhận SIGTERM; processes của kiểm tra đã được dọn.

Môi trường: Go 1.26.5 trên Linux; module mẫu khai báo Go 1.25.0. Không dùng provider accounts, production credentials hoặc file .env của repository.

## Phạm vi của bằng chứng

Lab buổi 15 kiểm tra semantic mapping/presence bằng structs Go viết tay. Proto và OpenAPI là contract minh họa; lần kiểm tra này chưa sinh generated code, chạy gRPC/transcoding, Envoy/xDS hoặc deploy cluster. Identity dùng public fixtures; chưa thực hiện OIDC/Keycloak, Authorino hoặc Redis integration.

Race detector và tests chứng minh các tình huống đã chạy, không thay load testing hoặc chứng minh production parity. Cache/coalescing của app nằm trong một process; chưa có distributed coordination hoặc global concurrency limit. Khi mở rộng, cần bổ sung requirements và tests cho boundary mới thay vì suy ra các guarantee ấy từ bản demo.

## Kết quả từng lab

| Session | go test -race |
|---|---|
| 001 | Đạt |
| 002 | Đạt |
| 003 | Đạt |
| 004 | Đạt |
| 005 | Đạt |
| 006 | Đạt |
| 007 | Đạt |
| 008 | Đạt |
| 009 | Đạt |
| 010 | Đạt |
| 011 | Đạt |
| 012 | Đạt |
| 013 | Đạt |
| 014 | Đạt |
| 015 | Đạt |
| 016 | Đạt |
