# Session 085 — Bài tập

[Bài học](BAI-HOC.md) · [Lời giải](LOI-GIAI.md)

1. Thiết kế endpoint đọc một device và query SQL tương ứng. Tenant được lấy từ đâu?
2. Implement `Lookup(data map[DeviceKey]string, tenant,id string)(string,bool)`, với DeviceKey gồm Tenant và ID. Không được fallback sang tenant khác; input tenant hoặc ID rỗng trả false.
3. Tại sao index theo ID đơn lẻ không thay được quy tắc tenant isolation?

## Tiêu chí hoàn thành

Giữ đúng contract của hàm; giải thích ít nhất một điều kiện biên. Với phần thiết kế, ghi giả định, lựa chọn, phương án khác và tình huống làm lựa chọn hiện tại không còn phù hợp. Không cần cài service hoặc tạo file để trả lời.
