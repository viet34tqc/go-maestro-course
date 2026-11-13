# Session 007 — Lời giải: Maps, lookup và shared state

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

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

## Đáp án bài tập 2

Không thể dựa vào thứ tự range map để khóa kết quả test, vì ngôn ngữ không hứa thứ tự đó ổn định. Nếu API trả danh sách có thứ tự, hãy sắp xếp rõ trước khi trả. Test khi ấy kiểm tra một yêu cầu thật của API thay vì một đặc điểm tình cờ của lần chạy.

Với map chứa struct, bạn lấy v := m[k], sửa v rồi gán m[k] = v. Dùng con trỏ làm value có thể sửa qua con trỏ, nhưng lúc copy map các con trỏ vẫn trỏ cùng đối tượng. Đó là lựa chọn chia sẻ dữ liệu cần được công bố, không chỉ là cách viết ngắn hơn.


## Đáp án bài tập 3 (đoán kết quả)

Chương trình in `0 true 0 false 1`. Key zero có tồn tại và lưu số 0, nên lần tra đầu cho giá trị 0 cùng true. Key missing không tồn tại, nên lần tra sau cho giá trị mặc định 0 cùng false.

Delete một key không có trong map là thao tác hợp lệ và không làm thay đổi các phần tử còn lại. Bởi vậy map vẫn chỉ có một key khi in len. Nếu chỉ giữ hai giá trị a và b mà bỏ okA, okB, bạn sẽ không còn phân biệt được hai lần tra.

## Đáp án bài tập 4 (tìm lỗi)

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


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session007

go 1.25.0
```

### `reference.go`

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


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `reference_test.go`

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


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
