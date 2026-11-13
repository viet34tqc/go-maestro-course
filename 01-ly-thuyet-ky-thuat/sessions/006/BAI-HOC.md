# Session 006 — Arrays, slices và backing arrays

**Nhóm:** Nền tảng. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Sau bài học này, bạn sẽ biết cách phân biệt copy array với copy slice. Bạn cũng sẽ biết cách trả đoạn dữ liệu có mảng riêng.

## 2. Fundamental concepts

Array là tập phần tử có độ dài thuộc về kiểu dữ liệu, chẳng hạn [3]int luôn có ba phần tử. Khi gán array sang một biến mới, Go copy các phần tử của array ấy. Vì vậy sửa b sau b := a không sửa các phần tử trực tiếp của a.

Slice lại là phần mô tả một đoạn của mảng, gồm vị trí bắt đầu, độ dài và sức chứa. Mảng chứa các phần tử được gọi là backing array; gán hoặc cắt slice không tự copy mảng này. Hai slice nhìn vào cùng mảng có thể thấy những thay đổi mà bên kia ghi vào phần dùng chung.

len cho biết số phần tử hiện có thể đọc, còn cap cho biết slice còn có thể mở rộng bao nhiêu từ vị trí bắt đầu trước khi cần mảng mới. Append có thể tận dụng sức chứa còn lại và ghi thẳng vào mảng cũ. Do đó không nên đoán rằng append luôn tạo bản dữ liệu độc lập.

Chương trình sau đặt hai cách copy cạnh nhau: b nhận một array, còn s là slice nhìn vào a. Sau đó out được tạo bằng cách copy phần tử của s sang slice mới. Bạn hãy theo dõi lệnh sửa nào tác động đến a và lệnh sửa nào chỉ tác động bản mới.

## 3. Mental model

Slice là một cửa sổ nhìn vào backing array. Đổi phần tử là sửa dữ liệu qua cửa sổ; append có thể mở rộng trên mảng cũ hoặc chuyển sang mảng mới. Đừng suy ra quyền sở hữu dữ liệu chỉ từ tên biến slice.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

func main() {
	a := [3]int{1, 2, 3}
	b := a
	b[0] = 9
	s := a[:2]
	s[1] = 8
	fmt.Println(a, b, len(s), cap(s))
	out := append([]int{}, s...)
	out[0] = 7
	fmt.Println(a[0], out[0])
}

// Output:
// [1 8 3] [9 2 3] 2 3
// 1 7
```

Sửa b[0] không đổi a[0] vì b đã giữ một array riêng. Sửa s[1] lại đổi a[1] thành 8 vì s đang dùng mảng của a. Cuối cùng, out có mảng riêng nên sửa out[0] thành 7 vẫn để a[0] bằng 1; kết quả in ra phân biệt rõ ba quan hệ đó.

Đoạn bổ sung dùng cách cắt có ba chỉ số để giới hạn sức chứa của view. Tuy vậy, view[0] vẫn là phần tử của mảng a, nên phép gán làm a[0] đổi thành 6. Bạn chạy đoạn này sau khi đã có a trong main để thấy giới hạn cap chưa phải là copy.

```go
view := a[0:1:1]
view[0] = 6
fmt.Println(a[0]) // 6: giới hạn cap không tách phần tử
```

## 5. Why & Trade-offs

Một view, tức slice nhìn trực tiếp vào dữ liệu nguồn, phù hợp khi các bên chủ động đọc chung hoặc cùng quản lý việc sửa. Nó tạo nhanh nhưng có thể giữ cả mảng nguồn lớn còn sống dù bạn chỉ cần một đoạn nhỏ. Nếu kết quả sẽ được sửa độc lập hoặc giữ lâu, copy thường làm quyền sửa và thời gian giữ dữ liệu rõ hơn.

Cách cắt src[a:b:b] chặn append ghi tiếp vào phần sau của nguồn, nhưng không tách các phần tử hiện có. Muốn WindowCopy độc lập với src và tail, bạn phải tạo mảng mới rồi đưa các phần tử vào đó. Nếu phần tử lại là con trỏ, cần xét thêm mức dữ liệu bên trong được chia sẻ.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

[Go official: spec#Slice_types](https://go.dev/ref/spec#Slice_types); [Go official: slices-intro](https://go.dev/blog/slices-intro).
