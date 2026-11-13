# Session 039 — Automated quality gates

**Nhóm:** Backend thường dùng. Bạn nên đọc trước [Session 038](../038/BAI-HOC.md). Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Qua bài này, bạn sẽ viết được `Check` và giải thích vì sao các bước xử lý được đặt theo thứ tự đó. Bạn cũng sẽ dùng ví dụ và test để phân biệt kết quả đúng với những lỗi thường gặp khi áp dụng kỹ thuật này.

## 2. Fundamental concepts

Một pipeline xanh chỉ có ý nghĩa khi biết các bước nào đã thực sự chạy. go vet tìm một số lỗi đáng ngờ qua phân tích mã, go test chạy các test, còn go test -race quan sát việc truy cập bộ nhớ khi chạy. Chúng bổ sung cho nhau chứ không cùng chứng minh một điều.

Hàm Check của bài không chạy các công cụ ấy. Nó nhận kết quả đã có và tạo báo cáo ổn định, để người đọc dễ biết bước kiểm tra nào bị lỗi.

## 3. Mental model

Quality gates là các phép kiểm tra có phạm vi khác nhau. Compiler, unit tests và race detector tìm những loại lỗi khác nhau; một lệnh xanh không có nghĩa mọi thuộc tính của hệ thống đều đúng.

## 4. Worked examples

```go
package main

import (
	"fmt"
	"sort"
	"strings"
)

func main() {
	failed := []string{"vet", "tests"}
	sort.Strings(failed)
	fmt.Println("failed gates: " + strings.Join(failed, ", "))
}

// Output:
// failed gates: tests, vet
```

Biến failed chứa tên hai bước kiểm tra chưa đạt. sort.Strings sắp tên theo thứ tự tăng dần, còn strings.Join ghép các tên bằng dấu phẩy và một khoảng trắng. Nhờ sắp trước, báo cáo luôn là failed gates: tests, vet dù nơi thu thập kết quả đưa tên theo thứ tự khác.

Thứ tự ổn định làm test và việc so sánh báo cáo dễ hơn. Tuy nhiên, đoạn ví dụ chưa kiểm tra danh sách có rỗng, tên có hợp lệ hay bị trùng; những trường hợp đó là phần việc của Check.

Ví dụ thứ hai: Danh sách kết quả rỗng có thể là do cấu hình CI bỏ qua tất cả bước kiểm tra. Trả nil trong trường hợp đó sẽ làm người đọc tưởng chất lượng đã được xác minh. Check cần báo lỗi rõ, đồng thời từ chối tên rỗng hoặc trùng để báo cáo không gây nhầm lẫn.

## 5. Why & Trade-offs

Dùng Check khi cần tổng hợp kết quả đã chạy thành một báo cáo dễ so sánh. Trước khi tin một kết quả CI, hãy xem lệnh và phạm vi package thật sự được kiểm tra. Không coi vet, unit test và race detector là những bước thay thế hoàn toàn cho nhau, vì mỗi bước quan sát một loại vấn đề khác.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu Go về chủ đề này](https://go.dev/doc/articles/race_detector)
- [Các lệnh go](https://pkg.go.dev/cmd/go)
