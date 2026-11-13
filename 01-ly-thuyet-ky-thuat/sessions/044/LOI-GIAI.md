# Session 044 — Lời giải: GORM repositories và Goose migrations

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Hàm cần giữ nguyên tên, tham số và kiểu trả về sau:

```go
func MigrationPlan(phase string, oldReaders, backfilled bool) ([]string, error)
```

Dùng switch theo phase để mỗi giai đoạn có đường xử lý rõ. Với expand, trả đúng hai bước ADD nullable column và deploy dual-write. Với backfill, trả batch update missing values rồi verify no missing values, để việc điền dữ liệu luôn đi cùng bước kiểm tra.

Với contract, từ chối nếu oldReaders còn true hoặc backfilled còn false. Chỉ khi an toàn mới trả set NOT NULL và drop old column. Phase không nhận ra phải trả lỗi thay vì kế hoạch rỗng thành công. Những chuỗi trong danh sách là kết quả mà test đối chiếu, không phải SQL được hàm thực thi.

```sh
GOWORK=off GOTOOLCHAIN=local go test -tags exercise ./exercises/b21
```

## Đáp án bài tập 2

Nếu repository đổi mọi lỗi DB thành nil,nil, bên gọi không phân biệt được “không có dòng này” với “DB đang mất kết nối”. Chỉ trường hợp errors.Is với gorm.ErrRecordNotFound mới nên được xử lý như thiếu dữ liệu theo quy tắc repository; các lỗi khác cần được bọc bằng %w và trả lên.

AutoMigrate không biết còn bản ứng dụng cũ nào đang đọc cột sắp bỏ. Nó không thay được việc xem xét tương thích, thứ tự triển khai và thử migration. Test nên tách trường hợp thiếu dòng khỏi lỗi kết nối để bảo vệ sự khác biệt này.

## Đáp án dự đoán output

Kết quả của đoạn trong bài tập là Hai dòng `true` và `2 <nil>`.

Contract bị từ chối vì vẫn còn reader cũ. Expand được phép và trả hai bước, nên lời gọi sau có độ dài 2 cùng lỗi nil.

## Đáp án tìm và sửa lỗi

Đừng đổi mọi db.Error thành nil,nil. Chỉ tách nhánh gorm.ErrRecordNotFound theo quy tắc thiếu dòng, còn các lỗi khác bọc bằng %w và trả lên. Dùng hai test riêng cho không tìm thấy và lỗi DB để xác nhận sự cố không bị che thành dữ liệu trống.

Bạn có thể đối chiếu [bài học](../044/BAI-HOC.md) và [code đầy đủ và tests](LOI-GIAI.md) để chọn trường hợp kiểm tra tương ứng.


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session044

go 1.25.0
```

### `main.go`

```go
package main

import (
	"errors"
	"fmt"
)

func MigrationPlan(phase string, oldReaders, backfilled bool) ([]string, error) {
	switch phase {
	case "expand":
		return []string{"ADD nullable column", "deploy dual-write"}, nil
	case "backfill":
		return []string{"batch update missing values", "verify no missing values"}, nil
	case "contract":
		if oldReaders || !backfilled {
			return nil, errors.New("contract unsafe")
		}
		return []string{"set NOT NULL", "drop old column"}, nil
	default:
		return nil, errors.New("unknown phase")
	}
}

func main() { p, err := MigrationPlan("contract", false, true); fmt.Println(p, err) }
```


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `main_test.go`

```go
package main

import (
	"reflect"
	"testing"
)

func TestMigrationPlan(t *testing.T) {
	p, err := MigrationPlan("expand", true, false)
	if err != nil || !reflect.DeepEqual(p, []string{"ADD nullable column", "deploy dual-write"}) {
		t.Fatal(p, err)
	}
	p, err = MigrationPlan("backfill", true, false)
	if err != nil || len(p) != 2 {
		t.Fatal(p, err)
	}
	p, err = MigrationPlan("contract", false, true)
	if err != nil || !reflect.DeepEqual(p, []string{"set NOT NULL", "drop old column"}) {
		t.Fatal(p, err)
	}
	for _, tc := range []struct {
		phase       string
		old, filled bool
	}{{"contract", true, true}, {"contract", false, false}, {"contract", true, false}, {"typo", false, true}} {
		if _, err := MigrationPlan(tc.phase, tc.old, tc.filled); err == nil {
			t.Fatal(tc)
		}
	}
}
```


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
