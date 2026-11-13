# Session 072 — Protobuf, presence và protojson

**Nhóm:** Architecture và nâng cao. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Bạn sẽ nhận ra lúc nào client bỏ field và lúc nào client gửi rõ zero, để PATCH không cập nhật ngoài ý muốn. Bạn cũng cần giải thích vì sao generated protobuf phải dùng cách kiểm tra presence và tạo JSON phù hợp với schema.

## 2. Fundamental concepts

Giả sử cấu hình thiết bị đang có limit=10 và người dùng chỉ muốn sửa tên thiết bị. Nếu request không gửi limit mà backend đọc nó như giá trị 0, giới hạn có thể bị xóa ngoài ý muốn. Protobuf presence là khả năng biết field, tức một thuộc tính của message, có thực sự được gửi hay không. Với PATCH, thông tin này quan trọng ngang với giá trị vì bỏ field và gửi rõ số 0 có thể là hai yêu cầu khác nhau.

Trong proto3, cách kiểm tra presence phụ thuộc cách khai báo field, chẳng hạn optional hoặc message; getter trả 0 một mình chưa nói được field có mặt. Lab dùng pointer trong struct JSON để minh họa sự khác nhau giữa thiếu và explicit zero, chứ không đọc protobuf wire. Với dữ liệu trên wire, field number nhận diện thuộc tính nên phải giữ ổn định và reserve phù hợp khi bỏ field. Sửa generated Go bằng tay sẽ không thay schema và dễ bị ghi đè ở lần generate tiếp theo.

Chương trình sau tách riêng cơ chế vừa giải thích để bạn theo dõi được dữ liệu trước và sau khi xử lý. Đây là chương trình Go độc lập, chỉ dùng standard library:

## 3. Mental model

Protobuf schema xác định ý nghĩa của field numbers và presence trên wire. JSON là một biểu diễn khác của message, nên hãy kiểm tra quy tắc protojson thay vì suy ra từ encoding/json của struct Go thông thường.

## 4. Worked examples

```go
package main

import (
	"encoding/json"
	"fmt"
)

func main() {
	type patch struct {
		Limit *int `json:"limit"`
	}
	for _, raw := range []string{`{}`, `{"limit":0}`} {
		var p patch
		if err := json.Unmarshal([]byte(raw), &p); err != nil {
			panic(err)
		}
		fmt.Println(p.Limit != nil)
	}
}

// Output:
// false
// true
```

Hai dòng false và true cho biết request đầu không gửi limit, còn request sau gửi limit=0 nên pointer khác nil. Mô hình pointer này thường gộp missing và null, vì thế không tự giải quyết API cần phân biệt cả ba trường hợp. Khi generated protobuf được đưa ra JSON, phải dùng ProtoJSON theo schema: int64 thường là chuỗi, Timestamp là chuỗi thời gian chuẩn và enum thường dùng tên. encoding/json trên struct generated không thay thế những quy tắc đó; test cần có số lớn và field có presence để bắt sai khác.

## 5. Why & Trade-offs

Protobuf phù hợp khi các service cần chia sẻ schema và tạo client từ cùng một mô tả. Nhóm phát triển vẫn phải quyết định field nào cần presence và giữ các artifact generated khớp schema. Với PATCH hoặc JSON công khai, sự tương thích không chỉ là code compile mà còn là client có phân biệt được missing, zero và những dạng ProtoJSON đã thống nhất hay không.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết code:** hoàn thành `func DecodePatch(data []byte) (Patch, error)` trong khung code bên dưới. Giữ nguyên tên hàm, tham số, kiểu trả về và tests. DecodePatch phải giữ Limit=nil khi request là {}, nhưng tạo pointer khác nil khi client gửi rõ limit=0. Số âm hoặc JSON sai cú pháp phải trả lỗi; bài này chỉ là mô hình presence bằng JSON, không phải parser protobuf.
2. **Giải thích:** Client gửi limit=0 để xóa giới hạn. Vì sao chỉ kiểm tra `GetLimit()==0` chưa đủ để biết yêu cầu này? Cho một ví dụ cụ thể và cách kiểm tra.
3. **Đoán kết quả:** trước khi hoàn thiện và chạy chương trình ở khung code bài tập, dự đoán output của `main` trong source. Giải thích nhánh code tạo từng giá trị, không dựa vào tốc độ goroutine.
4. **Tìm lỗi:** Handler dùng `encoding/json.Marshal(generatedDevice)`. Frontend nhận revision int64 và Timestamp khác dạng ProtoJSON đã thống nhất. Cần đổi serializer nào và test những trường hợp gì? Chỉ rõ nơi cần sửa và một test ngăn lỗi quay lại.

### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

```go
package main

import (
	"encoding/json"
	"fmt"
)

type Patch struct {
	Limit *int `json:"limit,omitempty"`
}

func DecodePatch(data []byte) (Patch, error) { panic("exercise not implemented") }
func main()                                  { p, _ := DecodePatch([]byte(`{"limit":0}`)); fmt.Println(p.Limit != nil, *p.Limit) }

var (
	_ = json.Valid
	_ = fmt.Sprint
)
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

Hàm cần viết: `func DecodePatch(data []byte) (Patch, error)`.

Bạn có thể đối chiếu với [code đầy đủ và tests](BAI-HOC.md#solutions); các kiểu và hàm phụ nằm cùng file để bạn xem chúng phối hợp ra sao. Đoạn hàm dưới cần đặt trong package của ví dụ, vì vậy không chạy độc lập như chương trình nhỏ ở phần lý thuyết:

```go
func DecodePatch(data []byte) (Patch, error) {
	var p Patch
	if err := json.Unmarshal(data, &p); err != nil {
		return Patch{}, err
	}
	if p.Limit != nil && *p.Limit < 0 {
		return Patch{}, fmt.Errorf("limit must be non-negative")
	}
	return p, nil
}
```

DecodePatch dùng pointer Limit để giữ được sự khác nhau giữa JSON không gửi limit và JSON gửi limit=0. Sau khi unmarshal, hàm chỉ kiểm tra giá trị khi pointer khác nil, rồi từ chối số âm thay vì để core dùng một giới hạn không hợp lệ. Đây là mô hình encoding/json, nên nil chưa phân biệt missing với null và chưa chứng minh protobuf presence. Với message generated, endpoint cần dùng API presence cùng serializer phù hợp schema thật.


### Đáp án bài tập 2

**Câu hỏi:** Client gửi limit=0 để xóa giới hạn; tại sao kiểm tra GetLimit()==0 chưa đủ?

Getter trả 0 không đủ vì nó có thể đang biểu diễn field vắng mặt hoặc một field được gửi rõ bằng 0. Trong PATCH, trường hợp đầu thường giữ giá trị cũ còn trường hợp sau là cập nhật, nên gộp chúng sẽ làm mất ý định của client. Cần kiểm tra presence bằng API generated phù hợp với schema đang dùng.

Quy định null cũng phải được ghi rõ cho đường HTTP, vì mô hình pointer đơn giản có thể gộp nó với missing. Test riêng request thiếu limit, limit=0 và null để biết handler áp dụng đúng yêu cầu. Khi thay schema, giữ field number, sửa proto rồi generate lại thay vì chỉnh generated Go bằng tay.

### Đáp án bài tập 3 — Đoán kết quả

```text
true 0
```

JSON gửi rõ limit=0. Vì vậy Limit khác nil và giá trị bên trong pointer là 0. Nếu gửi {} thì Limit sẽ nil, nhưng main không dùng trường hợp đó.

### Đáp án bài tập 4 — Tìm lỗi

Chuyển phần serialize generated protobuf sang protojson và chọn rõ các options. Không sửa generated struct để khớp encoding/json. Test int64 lớn vẫn ra chuỗi đúng, Timestamp đúng dạng thời gian và enum/presence theo ProtoJSON.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session072

go 1.25.0
```

#### `main.go`

```go
package main

import (
	"encoding/json"
	"fmt"
)

type Patch struct {
	Limit *int `json:"limit,omitempty"`
}

func DecodePatch(data []byte) (Patch, error) {
	var p Patch
	if err := json.Unmarshal(data, &p); err != nil {
		return Patch{}, err
	}
	if p.Limit != nil && *p.Limit < 0 {
		return Patch{}, fmt.Errorf("limit must be non-negative")
	}
	return p, nil
}
func main() { p, _ := DecodePatch([]byte(`{"limit":0}`)); fmt.Println(p.Limit != nil, *p.Limit) }
```


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `main_test.go`

```go
package main

import (
	"testing"
)

func TestPresence(t *testing.T) {
	a, e := DecodePatch([]byte(`{}`))
	if e != nil || a.Limit != nil {
		t.Fatal(a, e)
	}
	b, e := DecodePatch([]byte(`{"limit":0}`))
	if e != nil || b.Limit == nil || *b.Limit != 0 {
		t.Fatal(b, e)
	}
	if _, e = DecodePatch([]byte(`{"limit":-1}`)); e == nil {
		t.Fatal("negative accepted")
	}
	if _, e = DecodePatch([]byte(`broken`)); e == nil {
		t.Fatal("invalid JSON accepted")
	}
}
```


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
