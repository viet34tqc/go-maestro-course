# Session 061 — TTL, LRU và shared cache

**Nhóm:** Architecture và nâng cao. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Bạn sẽ phân biệt TTL giữ độ mới với LRU giải phóng chỗ khi cache đầy. Qua CacheGet, bạn cần xử lý đúng thời điểm hết hạn, thứ tự sử dụng và phạm vi key để một lượt hit không trả dữ liệu của người khác.

## 2. Fundamental concepts

Cache giúp tránh lấy lại cùng dữ liệu liên tục, nhưng cần trả lời hai câu hỏi khác nhau: dữ liệu còn đủ mới không và còn bao nhiêu chỗ để giữ nó. TTL là thời gian sống của entry, dùng để quyết định độ mới. LRU là quy tắc bỏ entry lâu không được dùng khi capacity đầy. Một entry đọc rất thường xuyên vẫn có thể hết TTL, còn entry chưa hết TTL vẫn có thể bị LRU loại để nhường chỗ.

Giả sử ghi dữ liệu lúc 10:00 với TTL một phút. Theo quy tắc của lab, đọc lúc 10:00:59 còn hit, nhưng đúng 10:01 đã miss; Get không kéo dài expiry dù được gọi mỗi giây. Put dọn entry hết hạn trước khi loại entry còn sống theo LRU, để không bỏ dữ liệu dùng được trong khi entry cũ chiếm chỗ. Lab truyền thời gian vào từ caller giúp test đúng thời điểm mà không cần chờ đồng hồ thật.

Chương trình sau tách riêng cơ chế vừa giải thích để bạn theo dõi được dữ liệu trước và sau khi xử lý. Đây là chương trình Go độc lập, chỉ dùng standard library:

## 3. Mental model

TTL trả lời dữ liệu còn được xem là đủ mới không; LRU trả lời nên bỏ entry nào khi thiếu chỗ. Hai chính sách giải hai vấn đề khác nhau, và cả hai đều cần cache key đúng phạm vi dữ liệu.

## 4. Worked examples

```go
package main

import (
	"fmt"
	"time"
)

func main() {
	written := time.Unix(0, 0)
	expires := written.Add(time.Minute)
	for _, elapsed := range []time.Duration{59 * time.Second, time.Minute} {
		now := written.Add(elapsed)
		fmt.Println(now.Before(expires))
	}
}

// Output:
// true
// false
```

Hai dòng true và false trong chương trình đến từ việc so now có còn trước expires hay không. Ở thời điểm bằng expires, dữ liệu không còn hợp lệ; dùng dấu so sánh khác sẽ làm lệch quy tắc này. Key của cache cũng cần đủ tenant, subject, provider và device nếu dữ liệu phụ thuộc các phạm vi đó. Cache theo URL một mình có thể làm người dùng nhận kết quả của người khác, còn cache trong một pod không tự đồng bộ độ mới với các pod khác.

## 5. Why & Trade-offs

Cache phù hợp khi endpoint chấp nhận dữ liệu cũ trong khoảng thời gian đã chọn và chi phí fetch đủ đáng kể. TTL giúp thực hiện yêu cầu độ mới, còn LRU giúp giữ giới hạn số entry; thay cơ chế này không tự thay được cơ chế kia. Khi dữ liệu phụ thuộc quyền người dùng, key còn phải tách đủ phạm vi để một lượt hit không làm lộ response của người khác.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu gốc cho khái niệm của bài](https://redis.io/docs/latest/develop/reference/eviction/).
- [Go standard library](https://pkg.go.dev/std) cho các hàm dùng trong ví dụ.
