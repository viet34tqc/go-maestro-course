# Session 007 — Maps, lookup và shared state

**Nhóm:** Nền tảng. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Sau bài học này, bạn sẽ biết cách khởi tạo map, copy map và sắp xếp dữ liệu để có kết quả ổn định.

## 2. Fundamental concepts

Map lưu các cặp key và value để tra dữ liệu theo key. Map nil có thể được đọc nhưng chưa có nơi lưu phần tử, nên cần make trước lần ghi đầu. Khi truyền map vào hàm, Go copy giá trị map nhưng các bản sao ấy vẫn cùng truy cập dữ liệu của map đã tồn tại.

Điều này tạo một khác biệt cần theo dõi: sửa phần tử của map có sẵn sẽ được bên gọi nhìn thấy, nhưng gán một map mới vào biến tham số không đổi biến map của bên gọi. Vì vậy Increment phải trả map sau khi khởi tạo, và bên gọi phải nhận lại giá trị ấy. Nếu chỉ tạo map trong hàm rồi bỏ kết quả, biến nguồn có thể vẫn nil.

Map không bảo đảm thứ tự khi range. Để Snapshot trả một danh sách ổn định, bạn cần đưa các cặp ra slice rồi sắp xếp theo key. Quy tắc sắp xếp phải nằm trong hàm tạo kết quả thay vì dựa vào việc lần chạy trước tình cờ cho cùng thứ tự.

Ví dụ sau gán alias := m rồi sửa một phần tử qua alias. Sau đó chương trình tự sắp xếp danh sách key trước khi in dữ liệu, nên kết quả dễ so sánh qua các lần chạy. Bạn hãy chú ý map được chia sẻ nhưng thứ tự in được tạo ra riêng.

## 3. Mental model

Map là một vùng dữ liệu được nhiều biến có thể cùng truy cập. Lookup phải trả lời cả hai câu hỏi: key có tồn tại không và value là gì; zero value một mình không trả lời được câu đầu.

## 4. Worked examples

```go
package main

import (
	"fmt"
	"sort"
)

func main() {
	m := map[string]int{"b": 0, "a": 2}
	alias := m
	alias["a"]++
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Println(k, m[k])
	}
}

// Output:
// a 3
// b 0
```

Giá trị a thành 3 trong cả m lẫn alias vì chúng cùng truy cập một map. Key b vẫn được giữ dù value của nó là 0; số 0 là dữ liệu chứ không phải lý do bỏ key. Hai dòng in theo a rồi b là do sort.Strings, không phải do map hứa duyệt theo thứ tự ấy.

Đoạn bổ sung tra và xóa một key không có trong map. Phép tra trả 0,false, còn delete không làm thay đổi số key vì không có gì để xóa. Bạn dùng lại m trong main với import fmt.

```go
v, ok := m["missing"]
delete(m, "missing")
fmt.Println(v, ok, len(m)) // 0 false 2
```

## 5. Why & Trade-offs

Without cần tạo map mới nếu mục đích là bỏ một key mà không sửa nguồn. Copy từng cặp đủ cho value int của bài, nhưng nếu value là slice hoặc con trỏ thì các giá trị bên trong có thể vẫn dùng chung dữ liệu. Không nên gọi một bản copy map là bản sao sâu khi chưa xét kiểu value.

Nếu value trong map là struct, bạn không thể gán trực tiếp m[k].Name vì phần tử map không phải một biến có thể lấy địa chỉ như vậy. Hãy lấy value ra, sửa bản đó rồi gán lại, hoặc chọn value con trỏ với quy tắc sửa dữ liệu rõ ràng. Việc dùng chung map giữa goroutine vẫn cần đồng bộ riêng.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

[Go official: spec#Map_types](https://go.dev/ref/spec#Map_types); [Go official: maps](https://go.dev/blog/maps).
