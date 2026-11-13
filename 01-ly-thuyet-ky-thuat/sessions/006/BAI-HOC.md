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

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

[Go official: spec#Slice_types](https://go.dev/ref/spec#Slice_types); [Go official: slices-intro](https://go.dev/blog/slices-intro).

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết mã:** Bạn hãy viết WindowCopy và kiểm tra điều kiện 0 <= start <= end <= len(src) trước khi cắt dữ liệu. Khi hợp lệ, kết quả gồm phần src[start:end] rồi đến các phần tử tail trong một slice có mảng riêng. Hàm không được sửa src hoặc tail, và kết quả không được giữ mảng chứa phần tử của hai nguồn ấy. Nếu đầu vào không hợp lệ, hàm trả nil,error; nếu đoạn hợp lệ nhưng rỗng, hàm trả slice rỗng khác nil.
2. **Giải thích:** Sau khi thử viết mã, hãy trả lời các câu hỏi sau và chỉ rõ điều gì trong cách hoạt động của Go dẫn đến kết quả đó. src[a:b:b] có thay được copy slice không? Khi nào nên giữ đoạn nhìn vào dữ liệu nguồn thay vì tạo bản mới?
3. **Đoán kết quả:** Trước khi chạy, bạn hãy ghi từng dòng mà đoạn mã sẽ in ra và giải thích vì sao. Đoạn này sử dụng các import và kiểu dữ liệu của bài, nên cần đặt trong ngữ cảnh đã có những khai báo ấy.

```go
a := [3]int{1,2,3}
b := a
b[0] = 9
s := a[:2]
s[1] = 8
fmt.Println(a, b, len(s), cap(s))
```

4. **Tìm lỗi:** Đoạn dưới được viết sai có chủ ý. Bạn hãy nêu một đầu vào làm lỗi xuất hiện, giải thích câu lệnh nào gây lỗi, rồi đề xuất cách sửa vẫn giữ đúng yêu cầu của bài.

```go
src := make([]int, 3, 5)
copy(src, []int{1,2,3})
out := src[1:2]
out = append(out, 9)
fmt.Println(src)
```



### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

```go
// Package a21 contains the student exercise.
package a21

func WindowCopy(src []int, start, end int, tail ...int) ([]int, error) {
	panic("exercise not implemented")
}
```


### Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](BAI-HOC.md#solutions) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.

<a id="solutions"></a>

## 7. Solutions

Hãy thử làm bài tập trước, rồi mở phần dưới để đối chiếu cách làm, code và tests.

<details>
<summary>Xem lời giải và code đầy đủ</summary>

<!-- BEGIN SOLUTIONS -->

### Cách suy nghĩ và đáp án


### Đáp án bài tập 1

WindowCopy kiểm tra start và end trước khi cắt slice, để các chỉ số âm, đảo thứ tự hoặc vượt len(src) được trả bằng error thay vì panic. Khi hợp lệ, make tạo out có độ dài đủ cho cửa sổ và sức chứa đủ thêm tail. Copy đưa các phần tử src[start:end] sang mảng mới, rồi append thêm tail vào chính mảng ấy.

Vì phần đích được cấp phát riêng, out không giữ mảng của src hay tail và việc sửa các phần tử của out không làm đổi hai nguồn. Với cửa sổ rỗng và tail rỗng, make vẫn tạo slice rỗng khác nil theo yêu cầu. Đầu vào sai thì hàm trả nil,error và không sửa dữ liệu nào.

Đoạn dưới tập trung vào function cần viết. Toàn bộ types, imports và tests có ở phần Code lời giải đầy đủ ngay trong file này.

```go
func WindowCopy(src []int, start, end int, tail ...int) ([]int, error) {
	if start < 0 || end < start || end > len(src) {
		return nil, fmt.Errorf("invalid window [%d:%d] for len %d", start, end, len(src))
	}
	out := make([]int, end-start, len(src[start:end])+len(tail))
	copy(out, src[start:end])
	out = append(out, tail...)
	return out, nil
}
```

### Đáp án bài tập 2

Full slice expression như src[a:b:b] chỉ giới hạn sức chứa mà slice mới được nhìn thấy. Nếu append cần thêm chỗ, nó phải tạo mảng khác, nhưng phép gán view[0] trước đó vẫn sửa phần tử nằm trong src. Bởi vậy cách cắt này không thay được clone khi yêu cầu là mọi phần tử phải độc lập.

Giữ view hợp khi dữ liệu chỉ đọc hoặc khi các bên cùng một chủ quản lý và đã thống nhất việc sửa. Copy hợp khi muốn giao dữ liệu cho bên khác sửa, hoặc muốn giữ một đoạn nhỏ mà không giữ toàn bộ mảng lớn. Hãy xác định yêu cầu chia sẻ trước rồi mới cân nhắc chi phí bộ nhớ.


### Đáp án bài tập 3 (đoán kết quả)

Kết quả là `[1 8 3] [9 2 3] 2 3`. B được tạo bằng cách copy array a, nên sửa b[0] chỉ làm b trở thành [9 2 3]. Slice s lại nhìn vào hai phần tử đầu của a, nên sửa s[1] làm a[1] thành 8.

S có độ dài 2 vì cách cắt chỉ lấy hai phần tử. Sức chứa của nó là 3 vì từ vị trí bắt đầu vẫn còn chỗ tới cuối mảng a. Điều này giải thích vì sao len và cap có thể khác nhau dù cùng thuộc một slice.

### Đáp án bài tập 4 (tìm lỗi)

Đoạn sai in [1 2 9]. Out là slice nhìn vào src và vẫn còn sức chứa, nên append thêm 9 không cần tạo mảng mới mà ghi thẳng vào vị trí src[2]. Đó là lý do một thao tác tưởng chỉ nối vào out lại làm thay đổi src.

Muốn đáp ứng WindowCopy, bạn cần copy đoạn nguồn sang mảng riêng trước khi append. Dùng src[1:2:2] chỉ buộc append tạo chỗ khác khi thêm phần tử, nhưng sửa phần tử đang có trong view vẫn tác động nguồn. Vì vậy chỉ giảm cap chưa đủ cho yêu cầu độc lập hoàn toàn.

Một cách sửa cụ thể là:

```go
src := make([]int, 3, 5)
copy(src, []int{1,2,3})
out := append([]int{}, src[1:2]...)
out = append(out, 9)
fmt.Println(src, out) // [1 2 3] [2 9]
```

Bạn có thể chạy các test trong phần tests của [bài học](../006/BAI-HOC.md) để đối chiếu kết quả.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session006

go 1.25.0
```

#### `reference.go`

```go
// Package a21 demonstrates Arrays, slices, backing arrays và ownership.
package a21

import (
	"fmt"
)

func WindowCopy(src []int, start, end int, tail ...int) ([]int, error) {
	if start < 0 || end < start || end > len(src) {
		return nil, fmt.Errorf("invalid window [%d:%d] for len %d", start, end, len(src))
	}
	out := make([]int, end-start, len(src[start:end])+len(tail))
	copy(out, src[start:end])
	out = append(out, tail...)
	return out, nil
}
```


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `reference_test.go`

```go
package a21

import (
	"fmt"
	"reflect"
	"testing"
)

func TestWindow(t *testing.T) {
	src := []int{1, 2, 3, 4}
	tail := []int{8, 9}
	got, err := WindowCopy(src, 1, 3, tail...)
	if err != nil || !reflect.DeepEqual(got, []int{2, 3, 8, 9}) {
		t.Fatal(got, err)
	}
	got[0] = 99
	got[2] = 77
	if src[1] != 2 || tail[0] != 8 {
		t.Fatal("alias")
	}
	for _, p := range [][2]int{{-1, 1}, {2, 1}, {0, 5}} {
		if _, err := WindowCopy(src, p[0], p[1]); err == nil {
			t.Fatal(p)
		}
	}
	empty, err := WindowCopy(nil, 0, 0)
	if err != nil || empty == nil || len(empty) != 0 {
		t.Fatal(empty, err)
	}
	x, err := WindowCopy(src, 4, 4, 5)
	if err != nil || !reflect.DeepEqual(x, []int{5}) {
		t.Fatal(x, err)
	}
}

func Example() {
	src := []int{1, 2, 3}
	out, _ := WindowCopy(src, 1, 3, 9)
	out[0] = 7
	fmt.Println(src, out)
	// Output:
	// [1 2 3] [7 3 9]
}
```


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
