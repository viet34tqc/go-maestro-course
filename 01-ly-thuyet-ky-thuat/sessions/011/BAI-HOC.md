# Session 011 — Comma-ok idiom

**Nhóm:** Nền tảng. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Sau bài học này, bạn sẽ biết cách phân biệt key thiếu với key chứa 0 bằng kết quả bool của phép tra map.

## 2. Fundamental concepts

Khi tra map, bạn có thể nhận một kết quả là giá trị hoặc hai kết quả gồm giá trị và bool. Cách viết v, ok := m[key] thường được gọi là comma-ok. Trong phép tra này, ok cho biết key có tồn tại, còn v là dữ liệu đã lưu hoặc giá trị mặc định nếu không có key.

Sự khác nhau ấy quan trọng khi số 0 cũng là dữ liệu hợp lệ. Chẳng hạn, retry bằng 0 có thể nghĩa là không thử lại, trong khi thiếu key retry có thể nghĩa là dùng mặc định. Nếu chỉ đọc v rồi kiểm tra v != 0, chương trình đã bỏ mất thông tin giúp phân biệt hai trường hợp.

Ví dụ sau lưu số 0 cho key retry và tra thêm một key chưa tồn tại. Bạn hãy quan sát cả số được trả về lẫn cờ bool đi kèm, vì hai số giống nhau không có nghĩa hai lần tra có cùng tình trạng. Chương trình có thể chạy độc lập.

## 3. Mental model

Comma-ok đưa về hai thông tin riêng: kết quả và việc thao tác có tìm thấy đúng thứ cần không. Đọc ok trước khi quyết định value có ý nghĩa, thay vì đoán từ value rỗng.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

func main() {
	m := map[string]int{"retry": 0}
	a, found := m["retry"]
	b, missing := m["other"]
	fmt.Println(a, found, b, missing)
}

// Output:
// 0 true 0 false
```

Cả a và b đều bằng 0, nhưng found là true còn missing là false. Map thực sự có key retry nên lần tra đầu giữ được thông tin rằng bên cấu hình đã chọn 0. Lần tra thứ hai chỉ trả 0 như giá trị mặc định của int vì key other không có.

Cú pháp hai kết quả cũng xuất hiện khi nhận từ channel, nhưng bool ở đây mang ý nghĩa khác. Sau khi đóng channel có dữ liệu đệm, lần nhận đầu vẫn lấy dữ liệu đã gửi với ok=true; chỉ sau khi nhận hết, lần nhận mới trả false. Đoạn bổ sung dùng import fmt và chạy trong main.

```go
ch := make(chan int, 1)
ch <- 0
close(ch)
v, ok := <-ch // 0, true
_, done := <-ch // 0, false
fmt.Println(v, ok, done) // 0 true false
```

## 5. Why & Trade-offs

Bạn nên nhận thêm bool khi việc có dữ liệu hay không ảnh hưởng quyết định của chương trình. Với type assertion, bool cho biết giá trị đáp ứng kiểu được hỏi; với channel, bool cho biết đã đóng và nhận hết hay chưa. Cần đọc ý nghĩa theo thao tác đang dùng, không gán cho mọi biến ok cùng một cách hiểu.

Map nil có thể đọc mà không chặn, nhưng nhận từ channel nil sẽ chờ mãi nếu không có nhánh khác giúp thoát. Việc cả hai đều dùng nil không khiến cách vận hành của chúng giống nhau.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

[Go chính thức: Index_expressions](https://go.dev/ref/spec#Index_expressions); [Effective Go](https://go.dev/doc/effective_go).

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết mã:** Bạn hãy viết Lookup để trả cả giá trị và cờ cho biết key có tồn tại. Khi map có một key lưu số 0, kết quả vẫn phải có cờ true. Nếu key không có hoặc map là nil, hàm cần trả 0,false. Đừng dùng v != 0 để suy ra sự tồn tại, vì cách đó sẽ nhầm số 0 thật với dữ liệu thiếu.
2. **Giải thích:** Sau khi thử viết mã, hãy trả lời các câu hỏi sau và chỉ rõ điều gì trong cách hoạt động của Go dẫn đến kết quả đó. ok trong tra map, kiểm tra kiểu và nhận từ channel khác nhau thế nào? Channel đã đóng có còn trả dữ liệu trong bộ đệm không?



### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

```go
// Package a12 contains an intentionally unfinished student exercise.
package a12

type Config map[string]int

func Lookup(c Config, key string) (int, bool) {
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

Lookup thực hiện phép tra v, ok := c[key] rồi trả cả hai kết quả cho bên gọi. Go đã cung cấp đúng thông tin cần thiết nên hàm không cần tự kiểm tra v có khác 0 hay không. Với map nil hoặc key thiếu, kết quả tự nhiên là 0,false.

Nếu key có lưu số 0, ok vẫn là true vì phép tra xét sự tồn tại của key chứ không xét giá trị có rỗng hay không. Đây là phần yêu cầu mà một lời giải chỉ trả c[key] != 0 sẽ không đáp ứng được.

Đoạn dưới tập trung vào function cần viết. Toàn bộ types, imports và tests có ở phần Code lời giải đầy đủ ngay trong file này.

```go
func Lookup(c Config, key string) (int, bool) { v, ok := c[key]; return v, ok }
```

### Đáp án bài tập 2

Comma-ok có cùng hình thức nhưng bool được định nghĩa bởi từng thao tác. Trong map, nó nói key có tồn tại; trong assertion, nó nói kiểu có phù hợp; trong channel, nó chỉ false khi channel đã đóng và không còn dữ liệu đã gửi nào để nhận. Vì vậy bạn cần giải thích ok theo ngữ cảnh cụ thể.

Đóng channel không xóa phần dữ liệu còn trong bộ đệm. Các giá trị ấy vẫn được nhận với true, kể cả khi chính giá trị là 0. Khi chúng đã hết, nhận tiếp mới cho giá trị mặc định và false; nil channel lại là trường hợp chờ, không phải channel đã đóng.




### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session011

go 1.25.0
```

#### `reference.go`

```go
package a12

type Config map[string]int

func Lookup(c Config, key string) (int, bool) { v, ok := c[key]; return v, ok }
```


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `reference_test.go`

```go
package a12

import (
	"fmt"
	"testing"
)

func TestLookup(t *testing.T) {
	c := Config{"disabled": 0, "workers": 4}
	if v, ok := Lookup(c, "disabled"); !ok || v != 0 {
		t.Fatal(v, ok)
	}
	if v, ok := Lookup(c, "workers"); !ok || v != 4 {
		t.Fatal(v, ok)
	}
	for _, c := range []Config{nil, {}, c} {
		if v, ok := Lookup(c, "missing"); ok || v != 0 {
			t.Fatal(v, ok)
		}
	}
}

func Example() {
	v, ok := Lookup(Config{"disabled": 0}, "disabled")
	fmt.Println(v, ok)
	// Output:
	// 0 true
}
```


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
