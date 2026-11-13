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

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

[Go official: spec#Map_types](https://go.dev/ref/spec#Map_types); [Go official: maps](https://go.dev/blog/maps).

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết mã:** Bạn hãy hoàn thành Increment, Snapshot và Without. Increment cần tạo map khi đầu vào nil, sửa trực tiếp map nếu nó đã tồn tại và trả map để bên gọi nhận lại bằng phép gán. Snapshot cần trả slice khác nil, sắp xếp key tăng dần và giữ mọi giá trị, kể cả 0 hoặc số âm. Without phải tạo map mới rồi bỏ key được chọn, không sửa map nguồn. Nếu nguồn nil, Without vẫn trả map rỗng khác nil để kết quả có thể dùng tiếp.
2. **Giải thích:** Sau khi thử viết mã, hãy trả lời các câu hỏi sau và chỉ rõ điều gì trong cách hoạt động của Go dẫn đến kết quả đó. Có thể dựa vào thứ tự range map để viết test không? Nếu value trong map là struct, có thể gán trực tiếp field của m[key] không?
3. **Đoán kết quả:** Trước khi chạy, bạn hãy ghi từng dòng mà đoạn mã sẽ in ra và giải thích vì sao. Đoạn này sử dụng các import và kiểu dữ liệu của bài, nên cần đặt trong ngữ cảnh đã có những khai báo ấy.

```go
m := map[string]int{"zero":0}
a, okA := m["zero"]
b, okB := m["missing"]
delete(m,"missing")
fmt.Println(a, okA, b, okB, len(m))
```

4. **Tìm lỗi:** Đoạn dưới được viết sai có chủ ý. Bạn hãy nêu một đầu vào làm lỗi xuất hiện, giải thích câu lệnh nào gây lỗi, rồi đề xuất cách sửa vẫn giữ đúng yêu cầu của bài.

```go
func brokenIncrement(m map[string]int) {
    if m == nil { m = make(map[string]int) }
    m["up"]++
}
var m map[string]int
brokenIncrement(m)
fmt.Println(m == nil)
```



### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

```go
// Package a22 contains the student exercise.
package a22

type Count struct {
	Key   string
	Value int
}

func Increment(counts map[string]int, key string) map[string]int {
	panic("exercise not implemented")
}
func Snapshot(counts map[string]int) []Count {
	panic("exercise not implemented")
}
func Without(counts map[string]int, key string) map[string]int {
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

Increment tạo map khi counts đang nil, tăng counts[key] rồi trả counts. Bên gọi phải gán lại kết quả để nhận map vừa được tạo; nếu map đã tồn tại, việc tăng phần tử được nhìn thấy qua các bản cùng dùng map đó. Một key chưa có được đọc như 0 trước khi tăng, nên lần tăng đầu tạo giá trị 1.

Snapshot và Without trong mã đầy đủ tạo kết quả mới thay vì trả thẳng nguồn. Snapshot đưa mọi cặp, kể cả 0 và số âm, sang slice rồi sắp xếp key tăng dần. Without tạo map rỗng khác nil và copy mọi key trừ key bị bỏ, nên nguồn nil cũng cho kết quả rỗng dùng được.

Đoạn dưới tập trung vào function cần viết. Toàn bộ types, imports và tests có ở phần Code lời giải đầy đủ ngay trong file này.

```go
func Increment(counts map[string]int, key string) map[string]int {
	if counts == nil {
		counts = make(map[string]int)
	}
	counts[key]++
	return counts
}
```

### Đáp án bài tập 2

Không thể dựa vào thứ tự range map để khóa kết quả test, vì ngôn ngữ không hứa thứ tự đó ổn định. Nếu API trả danh sách có thứ tự, hãy sắp xếp rõ trước khi trả. Test khi ấy kiểm tra một yêu cầu thật của API thay vì một đặc điểm tình cờ của lần chạy.

Với map chứa struct, bạn lấy v := m[k], sửa v rồi gán m[k] = v. Dùng con trỏ làm value có thể sửa qua con trỏ, nhưng lúc copy map các con trỏ vẫn trỏ cùng đối tượng. Đó là lựa chọn chia sẻ dữ liệu cần được công bố, không chỉ là cách viết ngắn hơn.


### Đáp án bài tập 3 (đoán kết quả)

Chương trình in `0 true 0 false 1`. Key zero có tồn tại và lưu số 0, nên lần tra đầu cho giá trị 0 cùng true. Key missing không tồn tại, nên lần tra sau cho giá trị mặc định 0 cùng false.

Delete một key không có trong map là thao tác hợp lệ và không làm thay đổi các phần tử còn lại. Bởi vậy map vẫn chỉ có một key khi in len. Nếu chỉ giữ hai giá trị a và b mà bỏ okA, okB, bạn sẽ không còn phân biệt được hai lần tra.

### Đáp án bài tập 4 (tìm lỗi)

Đoạn sai in true vì make chỉ gán map mới vào biến tham số m bên trong hàm. Tham số là bản sao của giá trị map nguồn, nên thay nó bằng một map khác không gán lại biến m ở nơi gọi. Bên gọi do đó vẫn giữ map nil.

Hãy trả map từ hàm và nhận lại bằng m = fixedIncrement(m), hoặc yêu cầu bên gọi tạo map trước. Với map đã tồn tại, sửa phần tử qua tham số vẫn được chia sẻ vì hai biến cùng truy cập một dữ liệu map. Cần phân biệt thay map đang trỏ tới với sửa một phần tử của map.

Một cách sửa cụ thể là:

```go
func fixedIncrement(m map[string]int) map[string]int {
    if m == nil { m = make(map[string]int) }
    m["up"]++
    return m
}
// Caller: m = fixedIncrement(m). Now m["up"] == 1.
```

Bạn có thể chạy các test trong phần tests của [bài học](../007/BAI-HOC.md) để đối chiếu kết quả.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session007

go 1.25.0
```

#### `reference.go`

```go
// Package a22 demonstrates Maps: initialization, lookup, ordering và sharing.
package a22

import (
	"sort"
)

type Count struct {
	Key   string
	Value int
}

func Increment(counts map[string]int, key string) map[string]int {
	if counts == nil {
		counts = make(map[string]int)
	}
	counts[key]++
	return counts
}
func Snapshot(counts map[string]int) []Count {
	out := make([]Count, 0, len(counts))
	for k, v := range counts {
		out = append(out, Count{k, v})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out
}
func Without(counts map[string]int, key string) map[string]int {
	out := make(map[string]int, len(counts))
	for k, v := range counts {
		if k != key {
			out[k] = v
		}
	}
	return out
}
```


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `reference_test.go`

```go
package a22

import (
	"fmt"
	"reflect"
	"testing"
)

func TestMaps(t *testing.T) {
	var counts map[string]int
	counts = Increment(counts, "a")
	if counts["a"] != 1 {
		t.Fatal(counts)
	}
	alias := counts
	Increment(counts, "a")
	if alias["a"] != 2 {
		t.Fatal("existing map not shared")
	}
	counts["zero"] = 0
	counts["b"] = -1
	got := Snapshot(counts)
	want := []Count{{"a", 2}, {"b", -1}, {"zero", 0}}
	if !reflect.DeepEqual(got, want) {
		t.Fatal(got)
	}
	got[0].Value = 99
	if counts["a"] != 2 {
		t.Fatal("snapshot mutation leaked")
	}
	copy := Without(counts, "a")
	if _, ok := copy["a"]; ok {
		t.Fatal(copy)
	}
	copy["b"] = 8
	if counts["b"] != -1 {
		t.Fatal("shared copy")
	}
	if _, ok := counts["zero"]; !ok {
		t.Fatal("stored zero lost")
	}
	if Without(nil, "x") == nil || Snapshot(nil) == nil {
		t.Fatal("empty contract")
	}
}

func Example() {
	m := Increment(nil, "b")
	m = Increment(m, "a")
	fmt.Println(Snapshot(m))
	fmt.Println(Snapshot(Without(m, "a")), len(m))
	// Output:
	// [{a 1} {b 1}]
	// [{b 1}] 2
}

func TestWithoutAbsent(t *testing.T) {
	in := map[string]int{"a": 0}
	out := Without(in, "missing")
	out["a"] = 7
	if in["a"] != 0 || len(out) != 1 {
		t.Fatal(in, out)
	}
}
```


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
