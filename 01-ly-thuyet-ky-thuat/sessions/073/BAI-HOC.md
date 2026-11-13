# Session 073 — gRPC services, metadata và interceptors

**Nhóm:** Architecture và nâng cao. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Bạn sẽ hiểu cách service được đăng ký và lỗi Go được đổi thành gRPC status mà client nhận. Qua MapError, bạn cần giữ mã lỗi đúng ngay cả khi adapter thêm bối cảnh bằng wrapping.

## 2. Fundamental concepts

Một adapter có thể không tìm thấy thiết bị và trả ErrMissing, rồi thêm bối cảnh bằng lỗi "lookup: missing" trước khi tới handler. Client gRPC vẫn cần nhận NotFound để biết tài nguyên không có, thay vì Internal khiến nó tưởng server bị hỏng. Vì vậy việc đổi lỗi Go sang gRPC status phải dựa vào nguyên nhân còn giữ bên trong, không chỉ so chuỗi thông báo. Bài này dùng Code là chuỗi để luyện quyết định trước khi dùng codes và status của gRPC thật.

Wrapping bằng %w giữ lỗi gốc, nên errors.Is có thể nhận ErrMissing qua một hoặc nhiều lớp bọc. Mapper cũng cần phân biệt deadline của thao tác với caller chủ động hủy, vì hai trạng thái này có mã khác nhau. Service gRPC phải được đăng ký bằng hàm generated trước khi server phục vụ; client gọi full method name gồm package, service và method. Metadata có thể mang trace hoặc credential, nhưng không tự đáng tin chỉ vì được truyền bằng gRPC.

Chương trình sau tách riêng cơ chế vừa giải thích để bạn theo dõi được dữ liệu trước và sau khi xử lý. Đây là chương trình Go độc lập, chỉ dùng standard library:

## 3. Mental model

gRPC biến lời gọi thành request/response qua boundary mạng. Metadata, deadline và interceptor đều thuộc đường đi ấy; việc handler chạy đúng chưa nói lên identity hoặc cancellation đã được truyền đúng.

## 4. Worked examples

```go
package main

import (
	"errors"
	"fmt"
)

func main() {
	missing := errors.New("missing")
	err := fmt.Errorf("lookup: %w", missing)
	fmt.Println(err == missing)
	fmt.Println(errors.Is(err, missing))
}

// Output:
// false
// true
```

Phép so trực tiếp err==missing trả false vì wrapper là một giá trị lỗi khác. errors.Is đi qua wrapper nên trả true và cho mapper giữ mã NotFound đúng với nguyên nhân. Trong đường gọi thật, cần trả thông điệp công khai an toàn thay vì nguyên chuỗi lỗi database hoặc token upstream. Test bằng client gRPC còn giúp biết interceptor hoặc bước serialize có giữ mã lỗi hay đã biến nó thành Internal.

## 5. Why & Trade-offs

gRPC phù hợp khi cần lời gọi có schema rõ và truyền deadline qua các service. Để caller xử lý đúng, server phải đăng ký đúng service và giữ mã lỗi ổn định qua adapter cùng interceptor. Một lỗi bị đổi nhầm từ NotFound thành Internal có thể làm UI báo sai hoặc caller retry không cần thiết dù bản thân logic lookup không đổi.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional