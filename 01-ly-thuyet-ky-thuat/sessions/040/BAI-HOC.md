# Session 040 — Dependencies và repeatable builds

**Nhóm:** Backend thường dùng. Bạn nên đọc trước [Session 039](../039/BAI-HOC.md). Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Qua bài này, bạn sẽ viết được `Digest` và giải thích vì sao các bước xử lý được đặt theo thứ tự đó. Bạn cũng sẽ dùng ví dụ và test để phân biệt kết quả đúng với những lỗi thường gặp khi áp dụng kỹ thuật này.

## 2. Fundamental concepts

Muốn so sánh hai bộ tệp, ta có thể tính digest, tức dấu kiểm tra đại diện cho nội dung. Nhưng map Go không bảo đảm thứ tự duyệt, nên ghép nội dung theo thứ tự range có thể làm cùng dữ liệu cho kết quả khác. Trước khi băm, ta cần biến dữ liệu thành một chuỗi có thứ tự và cách phân tách rõ ràng.

Ví dụ đầu sắp tên tệp rồi ghi độ dài trước mỗi phần. Bước chuẩn bị này quan trọng không kém việc chọn hàm băm.

## 3. Mental model

Build là một phép biến đổi từ source cùng dependencies và toolchain thành artifact. Muốn lặp lại kết quả, bạn cần biết chính xác các đầu vào ấy, thay vì chỉ giữ lại source của ứng dụng.

## 4. Worked examples

```go
package main

import (
	"fmt"
	"sort"
)

func main() {
	files := map[string]string{"b": "two", "a": "one"}
	keys := make([]string, 0, len(files))
	for key := range files {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		fmt.Printf("%d:%s%d:%s;", len(key), key, len(files[key]), files[key])
	}
	fmt.Println()
}

// Output:
// 1:a3:one;1:b3:two;
```

Vòng range đầu chỉ thu tên vào keys; sort.Strings mới quyết định thứ tự a rồi b. Khi in mỗi cặp, chương trình ghi độ dài của key, key, độ dài của value và value. Vì vậy kết quả bắt đầu bằng 1:a3:one, cho biết key a dài một byte và nội dung one dài ba byte.

Ghi độ dài giúp phân biệt các phần dù chúng có chứa ký tự phân cách. Sau khi đã có chuỗi ổn định này, lab tính SHA-256 rồi định dạng thành 64 ký tự hex. Một digest giống nhau chỉ phản ánh dữ liệu được đưa vào băm, không chứng minh môi trường build cũng giống nhau.

Ví dụ thứ hai: Ghép ab với c và ghép a với bc đều tạo abc nếu không ghi ranh giới. Đặt độ dài trước từng phần giúp phân biệt hai bộ dữ liệu này trước khi tính SHA-256. Kết quả băm chỉ đáng tin cho mục đích so sánh khi cách tạo chuỗi đầu vào cũng đã được xác định rõ.

## 5. Why & Trade-offs

Digest hữu ích để so sánh nội dung hoặc phát hiện thay đổi, với điều kiện cách tạo chuỗi đầu vào được xác định rõ. Build tái lập còn phụ thuộc toolchain, biến môi trường và dependency, nên chỉ băm vài tệp chưa bảo đảm hai binary giống nhau. Khi kiểm tra module độc lập, tắt workspace để không vô tình dùng dependency cục bộ.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu Go về chủ đề này](https://go.dev/ref/mod)
- [Các lệnh go](https://pkg.go.dev/cmd/go)
