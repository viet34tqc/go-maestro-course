# Session 071 — Cách đọc và định hướng một Go repository

**Nhóm:** Architecture và nâng cao. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Bạn sẽ tìm nơi bắt đầu đọc một API từ cấu trúc thư mục backend service rồi lần theo request tới phần ra quyết định. Hàm Owner giúp luyện cách so segment chính xác, còn việc chọn nơi sửa thật vẫn cần nhìn cả caller và test.

## 2. Fundamental concepts

Khi gặp một endpoint trả dữ liệu tenant sai, bạn cần tìm nơi đưa ra quyết định trước khi sửa. Trong repository giả lập của bài này, `modules/core` chứa các module nghiệp vụ như devices, access và reporting; `modules/infra` chứa phần hạ tầng. Cấu trúc này chỉ là một ví dụ, không phải quy chuẩn bắt buộc cho Go. Code dùng chung về kỹ thuật không nhất thiết nên chứa cả quy tắc riêng của từng domain.

Bài tập dùng đường dẫn để luyện cách đọc cấu trúc repository mà không cần chạy toàn bộ hệ thống. Đường dẫn được tách thành segment, tức từng phần giữa hai dấu slash, rồi so các phần như modules, core và access. Điều này khác với so đầu chuỗi: access là đầu của accessory nhưng hai tên thư mục không có cùng ý nghĩa. Hàm Owner chỉ phân loại theo cấu trúc đã biết, không đọc nội dung file hoặc tự suy ra nơi sửa nghiệp vụ.

Chương trình sau tách riêng cơ chế vừa giải thích để bạn theo dõi được dữ liệu trước và sau khi xử lý. Đây là chương trình Go độc lập, chỉ dùng standard library:

## 3. Mental model

Đọc repository theo đường đi của một request giúp nối cấu trúc thư mục với trách nhiệm thật. Tên folder chỉ gợi ý; hãy lần theo caller, dependency và tests trước khi chọn nơi sửa.

## 4. Worked examples

```go
package main

import (
	"fmt"
	"strings"
)

func main() {
	for _, path := range []string{"modules/core/access/a.go", "modules/core/accessory/a.go"} {
		parts := strings.Split(path, "/")
		fmt.Println(parts[2] == "access")
	}
}

// Output:
// true
// false
```

Chương trình trả true cho segment access và false cho accessory, nên không gán nhầm một tên gần giống vào module đã biết. Khi đọc source thật, kết quả phân loại chỉ là điểm bắt đầu: bạn còn cần lần theo handler, dữ liệu danh tính, router tenant và provider để tìm nơi quy tắc bị sai. Một thay đổi ở helper chung có thể ảnh hưởng caller ngoài endpoint đang sửa. Vì vậy, hãy nối đường đi của request với test của phần ra quyết định thay vì quyết định chỉ từ tên thư mục.

## 5. Why & Trade-offs

Bản đồ repository hữu ích khi mới đọc một module hoặc theo dấu request qua nhiều service. Nó giúp tìm nơi bắt đầu, nhưng có thể cũ khi source chuyển chỗ và không thay việc đọc caller cùng test. Trước khi đưa một sửa đổi vào package chung, cần kiểm tra các caller có thật sự dùng cùng quy tắc nghiệp vụ hay chỉ tình cờ dùng chung thao tác kỹ thuật.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional