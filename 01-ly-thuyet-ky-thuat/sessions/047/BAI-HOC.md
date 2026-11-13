# Session 047 — Configuration defaults, validation và reload

**Nhóm:** Backend thường dùng. Bạn nên đọc trước [Session 029](../029/BAI-HOC.md); [Session 033](../033/BAI-HOC.md). Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Qua bài này, bạn sẽ viết được `ParseConfig` và giải thích vì sao các bước xử lý được đặt theo thứ tự đó. Bạn cũng sẽ dùng ví dụ và test để phân biệt kết quả đúng với những lỗi thường gặp khi áp dụng kỹ thuật này.

## 2. Fundamental concepts

Khi service đọc lại cấu hình trong lúc đang nhận request, từng request cần một bộ giá trị nhất quán. Nếu sửa Timeout trước rồi mới sửa BaseURL trên cùng struct, request có thể đọc được nửa cũ nửa mới. Snapshot là một bản cấu hình hoàn chỉnh mà request chỉ đọc trong suốt công việc của nó.

Cách làm là tạo bản mới riêng, kiểm tra đầy đủ rồi thay con trỏ một lần. Ví dụ đầu dùng atomic.Pointer để thấy người đang giữ bản cũ vẫn có thể đọc nguyên bản đó sau khi bản mới đã được công bố.

## 3. Mental model

Reload cấu hình giống thay một snapshot đang phục vụ. Chuẩn bị và validate bản mới trước; chỉ publish khi toàn bộ bản đó hợp lệ để request không nhìn thấy trạng thái đang sửa dở.

## 4. Worked examples

```go
package main

import (
	"fmt"
	"sync/atomic"
)

type Config struct {
	URL     string
	Timeout int
}

func main() {
	var current atomic.Pointer[Config]
	current.Store(&Config{URL: "https://a.test", Timeout: 2})
	old := current.Load()
	current.Store(&Config{URL: "https://b.test", Timeout: 3})
	fmt.Println(old.URL, old.Timeout)
	fmt.Println(current.Load().URL, current.Load().Timeout)
}

// Output:
// https://a.test 2
// https://b.test 3
```

Lần Store đầu đặt con trỏ tới cấu hình a.test với timeout 2. Biến old giữ địa chỉ của bản này, rồi lần Store sau chuyển current tới bản b.test với timeout 3. Vì chương trình không sửa nội dung bản cũ, old vẫn cho cặp a.test/2 trong khi Load mới cho b.test/3.

Atomic.Pointer bảo vệ thao tác thay địa chỉ, không tự biến object phía sau thành bất biến. Nếu Config có map hoặc slice và nơi khác sửa nội dung dùng chung, dữ liệu vẫn có thể đổi hoặc bị race. Request nên Load một lần rồi dùng bản đó, còn nơi publish phải giữ quy tắc không sửa hoặc sao chép sâu khi cần.

Ví dụ thứ hai: File đặt timeout 3s nhưng APP_TIMEOUT có giá trị 0s thì giá trị sau cùng là 0s và phải bị từ chối. Không được âm thầm quay về 3s, vì như vậy người vận hành sẽ tưởng override đã có tác dụng. Lab dùng encoding/json để đọc tập con JSON của YAML 1.2, không đọc được mọi cú pháp YAML như timeout: 3s.

## 5. Why & Trade-offs

Bản snapshot đã publish phải được coi là chỉ đọc. Với Config chỉ có string và duration, copy theo giá trị là đủ; nếu thêm map hoặc slice thì cần xét sao chép sâu để tránh chia sẻ vùng nhớ bị sửa. Khi cấu hình điều khiển client hoặc pool, reload còn phải quản lý vòng đời tài nguyên cũ, không chỉ thay địa chỉ cấu hình.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu chính thức 1](https://pkg.go.dev/sync/atomic)
- [Tài liệu chính thức 2](https://yaml.org/spec/1.2.2/)
- [Tài liệu chính thức 3](https://pkg.go.dev/gopkg.in/yaml.v3)
