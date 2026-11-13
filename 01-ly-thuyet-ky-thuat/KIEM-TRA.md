# Kiểm tra bộ Go/backend/system design — 2026-11-13

> Ghi chú về bố cục: bài tập và lời giải hiện đã gộp vào BAI-HOC.md của từng session. Các ghi nhận số file hoặc cấu trúc trước đây bên dưới là lịch sử kiểm tra; code được giữ nguyên khi gộp. Riêng script trích source đã được cập nhật theo bố cục mới.

## Phần đã chạy

- Có 92 sessions; mỗi session có bài học, bài tập và lời giải.
- Trích code đầy đủ trực tiếp từ Markdown, dựng lại 92 modules độc lập trong thư mục tạm và chạy `go test -count=1 ./...`: 92/92 sessions đạt.
- Chạy chương trình Go độc lập trong Worked examples của cả 92 sessions. Output khớp phần `// Output:` ghi trong bài.
- Môi trường kiểm tra: Go 1.26.5; các modules mẫu khai báo Go 1.25.0. Không dùng source của repository sản phẩm.
- Test HTTP dùng cổng localhost tạm thời; không gọi provider thật hoặc yêu cầu một database đang chạy.

## Ý nghĩa và giới hạn

Kết quả trên chứng minh các ví dụ và tests cục bộ trong tài liệu có thể được dựng lại, không chứng minh một deployment đã đạt SLO. Chưa chạy PostgreSQL, Redis, identity provider, Envoy hay Kubernetes thật trong lần kiểm tra này. Những mô hình về transactions, distributed leases, gRPC hoặc protocols chỉ kiểm tra phần logic được code minh họa thể hiện.

Các bài system design dùng số liệu giả định và tính toán minh họa. Chúng không phải measurements của một hệ thống production. Khi áp dụng vào project thật, cần load tests, integration tests và recovery drills theo requirements của project ấy.

## Kết quả theo session

| Session | Code lời giải và tests | Worked example và output |
|---|---|---|
| 001 | Đạt | Đạt |
| 002 | Đạt | Đạt |
| 003 | Đạt | Đạt |
| 004 | Đạt | Đạt |
| 005 | Đạt | Đạt |
| 006 | Đạt | Đạt |
| 007 | Đạt | Đạt |
| 008 | Đạt | Đạt |
| 009 | Đạt | Đạt |
| 010 | Đạt | Đạt |
| 011 | Đạt | Đạt |
| 012 | Đạt | Đạt |
| 013 | Đạt | Đạt |
| 014 | Đạt | Đạt |
| 015 | Đạt | Đạt |
| 016 | Đạt | Đạt |
| 017 | Đạt | Đạt |
| 018 | Đạt | Đạt |
| 019 | Đạt | Đạt |
| 020 | Đạt | Đạt |
| 021 | Đạt | Đạt |
| 022 | Đạt | Đạt |
| 023 | Đạt | Đạt |
| 024 | Đạt | Đạt |
| 025 | Đạt | Đạt |
| 026 | Đạt | Đạt |
| 027 | Đạt | Đạt |
| 028 | Đạt | Đạt |
| 029 | Đạt | Đạt |
| 030 | Đạt | Đạt |
| 031 | Đạt | Đạt |
| 032 | Đạt | Đạt |
| 033 | Đạt | Đạt |
| 034 | Đạt | Đạt |
| 035 | Đạt | Đạt |
| 036 | Đạt | Đạt |
| 037 | Đạt | Đạt |
| 038 | Đạt | Đạt |
| 039 | Đạt | Đạt |
| 040 | Đạt | Đạt |
| 041 | Đạt | Đạt |
| 042 | Đạt | Đạt |
| 043 | Đạt | Đạt |
| 044 | Đạt | Đạt |
| 045 | Đạt | Đạt |
| 046 | Đạt | Đạt |
| 047 | Đạt | Đạt |
| 048 | Đạt | Đạt |
| 049 | Đạt | Đạt |
| 050 | Đạt | Đạt |
| 051 | Đạt | Đạt |
| 052 | Đạt | Đạt |
| 053 | Đạt | Đạt |
| 054 | Đạt | Đạt |
| 055 | Đạt | Đạt |
| 056 | Đạt | Đạt |
| 057 | Đạt | Đạt |
| 058 | Đạt | Đạt |
| 059 | Đạt | Đạt |
| 060 | Đạt | Đạt |
| 061 | Đạt | Đạt |
| 062 | Đạt | Đạt |
| 063 | Đạt | Đạt |
| 064 | Đạt | Đạt |
| 065 | Đạt | Đạt |
| 066 | Đạt | Đạt |
| 067 | Đạt | Đạt |
| 068 | Đạt | Đạt |
| 069 | Đạt | Đạt |
| 070 | Đạt | Đạt |
| 071 | Đạt | Đạt |
| 072 | Đạt | Đạt |
| 073 | Đạt | Đạt |
| 074 | Đạt | Đạt |
| 075 | Đạt | Đạt |
| 076 | Đạt | Đạt |
| 077 | Đạt | Đạt |
| 078 | Đạt | Đạt |
| 079 | Đạt | Đạt |
| 080 | Đạt | Đạt |
| 081 | Đạt | Đạt |
| 082 | Đạt | Đạt |
| 083 | Đạt | Đạt |
| 084 | Đạt | Đạt |
| 085 | Đạt | Đạt |
| 086 | Đạt | Đạt |
| 087 | Đạt | Đạt |
| 088 | Đạt | Đạt |
| 089 | Đạt | Đạt |
| 090 | Đạt | Đạt |
| 091 | Đạt | Đạt |
| 092 | Đạt | Đạt |
