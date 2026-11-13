# Session 072 — Lời giải: Protobuf, presence và protojson

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Hàm cần viết: `func DecodePatch(data []byte) (Patch, error)`.

Bạn có thể đối chiếu với [code đầy đủ và tests](LOI-GIAI.md); các kiểu và hàm phụ nằm cùng file để bạn xem chúng phối hợp ra sao. Đoạn hàm dưới cần đặt trong package của ví dụ, vì vậy không chạy độc lập như chương trình nhỏ ở phần lý thuyết:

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


## Đáp án bài tập 2

**Câu hỏi:** Client gửi limit=0 để xóa giới hạn; tại sao kiểm tra GetLimit()==0 chưa đủ?

Getter trả 0 không đủ vì nó có thể đang biểu diễn field vắng mặt hoặc một field được gửi rõ bằng 0. Trong PATCH, trường hợp đầu thường giữ giá trị cũ còn trường hợp sau là cập nhật, nên gộp chúng sẽ làm mất ý định của client. Cần kiểm tra presence bằng API generated phù hợp với schema đang dùng.

Quy định null cũng phải được ghi rõ cho đường HTTP, vì mô hình pointer đơn giản có thể gộp nó với missing. Test riêng request thiếu limit, limit=0 và null để biết handler áp dụng đúng yêu cầu. Khi thay schema, giữ field number, sửa proto rồi generate lại thay vì chỉnh generated Go bằng tay.

## Đáp án bài tập 3 — Đoán kết quả

```text
true 0
```

JSON gửi rõ limit=0. Vì vậy Limit khác nil và giá trị bên trong pointer là 0. Nếu gửi {} thì Limit sẽ nil, nhưng main không dùng trường hợp đó.

## Đáp án bài tập 4 — Tìm lỗi

Chuyển phần serialize generated protobuf sang protojson và chọn rõ các options. Không sửa generated struct để khớp encoding/json. Test int64 lớn vẫn ra chuỗi đúng, Timestamp đúng dạng thời gian và enum/presence theo ProtoJSON.


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session072

go 1.25.0
```

### `main.go`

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


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `main_test.go`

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


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
