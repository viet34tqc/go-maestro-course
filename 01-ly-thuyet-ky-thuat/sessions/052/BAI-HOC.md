# Session 052 — Ports, adapters và anti-corruption layer

**Nhóm:** Architecture và nâng cao. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Bạn sẽ viết một mapper chuyển dữ liệu provider thành Device mà không làm mất khác biệt giữa tốc độ bằng 0 và tốc độ không đọc được. Từ đó, bạn có thể giải thích adapter đang bảo vệ phần nghiệp vụ khỏi những cách biểu diễn riêng của upstream như thế nào.

## 2. Fundamental concepts

Giả sử một màn hình cần tốc độ đường truyền, nhưng provider A trả chuỗi "100" còn provider B dùng tên field và đơn vị khác. Nếu handler xử lý trực tiếp từng payload, mỗi lần upstream đổi cách trả dữ liệu sẽ làm nhiều nơi phải sửa. Port là interface nhỏ diễn tả việc ứng dụng cần, chẳng hạn đọc một Device. Adapter là phần gọi provider rồi đổi dữ liệu về kiểu mà ứng dụng đã chọn.

Lớp chuyển đổi này cần giữ ý nghĩa dữ liệu, không chỉ đổi tên field cho khớp. Trong lab, rate là chuỗi số nguyên theo Mbps và Device giữ nó thành số nguyên không âm. Chuỗi "0" nghĩa là tốc độ đã biết bằng 0, còn "unknown" nghĩa là không đọc được tốc độ; biến cả hai thành 0 sẽ làm UI đưa ra kết luận sai. Nếu upstream dùng Kbps, adapter phải đổi đơn vị theo tài liệu, kiểm tra làm tròn và tràn số thay vì đoán từ độ lớn con số.

Chương trình sau tách riêng cơ chế vừa giải thích để bạn theo dõi được dữ liệu trước và sau khi xử lý. Đây là chương trình Go độc lập, chỉ dùng standard library:

## 3. Mental model

Port mô tả điều ứng dụng cần; adapter chuyển nhu cầu đó thành lời gọi tới hệ thống bên ngoài. Mapping giữ định dạng hoặc lỗi đặc thù của provider khỏi lan khắp business code.

## 4. Worked examples

```go
package main

import (
	"fmt"
	"strconv"
)

func main() {
	for _, raw := range []string{"100", "0", "unknown"} {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 0 {
			fmt.Println("invalid")
			continue
		}
		fmt.Println(n)
	}
}

// Output:
// 100
// 0
// invalid
```

Chương trình in 100 và 0 vì hai chuỗi đầu đọc được thành số hợp lệ. Với unknown, nó in invalid thay vì trả số 0 mặc định, nhờ vậy người gọi còn phân biệt được dữ liệu bằng không với dữ liệu bị lỗi. Bài tập còn kiểm tra ID, vì một tốc độ đúng nhưng không biết thuộc thiết bị nào vẫn chưa tạo được Device hợp lệ. Interface dùng chung chỉ thống nhất cách gọi; vẫn cần test mẫu dữ liệu của từng provider để biết chúng giữ cùng cách hiểu hay không.

## 5. Why & Trade-offs

Adapter đặc biệt có ích khi sản phẩm dùng nhiều provider hoặc đang thay upstream. Nhóm phát triển phải duy trì mapping và dữ liệu mẫu cho từng nguồn, nhưng đổi lại handler không phải hiểu mọi tên field, đơn vị và lỗi riêng. Khi một quy tắc chuyển đổi chưa rõ, cần đối chiếu API và người dùng dữ liệu trước; đoán cho ra một giá trị có thể nguy hiểm hơn báo rằng dữ liệu chưa hợp lệ.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu gốc cho khái niệm của bài](https://go.dev/doc/effective_go#interfaces_and_types).
- [Go standard library](https://pkg.go.dev/std) cho các hàm dùng trong ví dụ.
