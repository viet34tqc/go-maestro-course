# Session 044 — GORM repositories và Goose migrations

**Nhóm:** Backend thường dùng. Bạn nên đọc trước [Session 043](../043/BAI-HOC.md). Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Qua bài này, bạn sẽ viết được `MigrationPlan` và giải thích vì sao các bước xử lý được đặt theo thứ tự đó. Bạn cũng sẽ dùng ví dụ và test để phân biệt kết quả đúng với những lỗi thường gặp khi áp dụng kỹ thuật này.

## 2. Fundamental concepts

Khi triển khai nhiều bản ứng dụng nối tiếp nhau, có thể bản cũ và bản mới cùng đọc một schema. Nếu xóa cột ngay khi bản mới được deploy, bản cũ còn chạy sẽ lỗi. Vì vậy migration cần tính tới khả năng tương thích trong suốt thời gian chuyển đổi, không chỉ schema cuối cùng.

GORM là thư viện ánh xạ struct Go với DB; Goose quản lý migration theo phiên bản. Ví dụ đầu tách riêng điều kiện được phép bỏ phần schema cũ, để quan sát quy tắc mà chưa chạy các thư viện này.

## 3. Mental model

Schema migration là thay đổi trong lúc nhiều version ứng dụng có thể cùng hoạt động. Hãy hỏi cả code cũ lẫn code mới có đọc và ghi được schema ở từng bước không.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

func canContract(oldReaders, backfilled bool) bool {
	return !oldReaders && backfilled
}
func main() {
	fmt.Println(canContract(true, true))
	fmt.Println(canContract(false, true))
}

// Output:
// false
// true
```

Hàm canContract chỉ trả true khi không còn oldReaders và backfilled đã hoàn tất. Lời gọi đầu vẫn còn bên đọc cũ nên in false dù dữ liệu đã chuyển xong. Lời gọi sau mới đủ cả hai điều kiện và in true.

Trong bài, expand là mở rộng schema bằng phần mới còn tương thích, backfill là điền dữ liệu lịch sử, còn contract là thu gọn phần cũ. MigrationPlan trả kế hoạch cho từng giai đoạn này. Nó không tự kiểm tra cluster còn bản cũ hay không; thông tin đó được bên gọi truyền vào.

Ví dụ thứ hai: Expand có thể thêm cột nullable và triển khai mã ghi cả cột cũ lẫn mới. Backfill điền dữ liệu lịch sử theo lô rồi xác nhận không còn dữ liệu thiếu. Chỉ sau khi không còn reader cũ mới đến contract để đặt NOT NULL và bỏ cột cũ.

## 5. Why & Trade-offs

Kế hoạch chuyển schema phải dựa trên cả dữ liệu lẫn các bản ứng dụng còn chạy. AutoMigrate không tự biết thời điểm an toàn để bỏ cột cũ, còn embed migration chỉ đóng gói tệp chứ không tự thực thi. Dùng test DB thật để xác minh migration và repository, thay vì suy ra từ test policy trong bộ nhớ.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu chính thức 1](https://gorm.io/docs/error_handling.html)
- [Tài liệu chính thức 2](https://gorm.io/docs/context.html)
- [Tài liệu chính thức 3](https://pressly.github.io/goose/documentation/provider/)

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

#### Bài tập 1 — Viết mã

Viết function theo tên, parameters và return types đã cho:

```go
func MigrationPlan(phase string, oldReaders, backfilled bool) ([]string, error)
```

Hãy giữ các hành vi sau khi triển khai:

- MigrationPlan chỉ mô phỏng kế hoạch tương thích, không gọi GORM hoặc Goose. Expand và backfill trả đúng danh sách bước đã định trong test.
- Contract chỉ được trả kế hoạch khi oldReaders là false và backfilled là true. Nếu còn bên đọc cũ hoặc dữ liệu chưa chuyển xong, phải trả lỗi.
- Phase không nhận ra cũng phải lỗi. Repository SQL/GORM và Goose thật ở phần tích hợp database được kiểm tra riêng với kế hoạch trong bộ nhớ này.


#### Bài tập 2 — Giải thích

Nếu repository đổi mọi lỗi DB thành nil,nil thì làm sao phân biệt thiếu dòng với DB mất kết nối? AutoMigrate có thay việc xem xét migration không?

Hãy giải thích bằng một tình huống cụ thể: dữ liệu hoặc công việc nào bị ảnh hưởng, rồi bạn sẽ kiểm tra điều gì để phát hiện vấn đề. So sánh với [đáp án](../044/BAI-HOC.md#solutions) sau khi tự trả lời.

#### Dự đoán output

Trước khi chạy đoạn dưới trong package của ví dụ, hãy viết ra từng dòng mà bạn nghĩ chương trình sẽ in. Giải thích kết quả dựa vào giá trị và thứ tự gọi hàm, thay vì đoán theo tốc độ chạy.

```go
_, err := MigrationPlan("quy tắc", true, true)
fmt.Println(err != nil)
steps, err := MigrationPlan("expand", true, false)
fmt.Println(len(steps), err)
```

#### Tìm và sửa lỗi

Đoạn sau cố ý có lỗi và chỉ là phần trích để bạn phân tích. Hãy tìm tình huống làm nó trả sai kết quả hoặc dùng tài nguyên sai, rồi đề xuất sửa ở đâu. Cuối cùng, nêu một test đủ cụ thể để lỗi đó không quay lại.

```go
err := db.WithContext(ctx).Where("tenant_id = ?", tenant).Take(&row).Error
if err != nil {
	return nil, nil
}
return &row, nil
```

### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

```go
package main

import (
	"errors"
	"fmt"
)

func MigrationPlan(phase string, oldReaders, backfilled bool) ([]string, error) {
	panic("exercise not implemented")
}

func main() { p, err := MigrationPlan("contract", false, true); fmt.Println(p, err) }

// References keep the intentional starter compiling before implementation.
var (
	_ = errors.New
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

Hàm cần giữ nguyên tên, tham số và kiểu trả về sau:

```go
func MigrationPlan(phase string, oldReaders, backfilled bool) ([]string, error)
```

Dùng switch theo phase để mỗi giai đoạn có đường xử lý rõ. Với expand, trả đúng hai bước ADD nullable column và deploy dual-write. Với backfill, trả batch update missing values rồi verify no missing values, để việc điền dữ liệu luôn đi cùng bước kiểm tra.

Với contract, từ chối nếu oldReaders còn true hoặc backfilled còn false. Chỉ khi an toàn mới trả set NOT NULL và drop old column. Phase không nhận ra phải trả lỗi thay vì kế hoạch rỗng thành công. Những chuỗi trong danh sách là kết quả mà test đối chiếu, không phải SQL được hàm thực thi.

```sh
GOWORK=off GOTOOLCHAIN=local go test -tags exercise ./exercises/b21
```

### Đáp án bài tập 2

Nếu repository đổi mọi lỗi DB thành nil,nil, bên gọi không phân biệt được “không có dòng này” với “DB đang mất kết nối”. Chỉ trường hợp errors.Is với gorm.ErrRecordNotFound mới nên được xử lý như thiếu dữ liệu theo quy tắc repository; các lỗi khác cần được bọc bằng %w và trả lên.

AutoMigrate không biết còn bản ứng dụng cũ nào đang đọc cột sắp bỏ. Nó không thay được việc xem xét tương thích, thứ tự triển khai và thử migration. Test nên tách trường hợp thiếu dòng khỏi lỗi kết nối để bảo vệ sự khác biệt này.

### Đáp án dự đoán output

Kết quả của đoạn trong bài tập là Hai dòng `true` và `2 <nil>`.

Contract bị từ chối vì vẫn còn reader cũ. Expand được phép và trả hai bước, nên lời gọi sau có độ dài 2 cùng lỗi nil.

### Đáp án tìm và sửa lỗi

Đừng đổi mọi db.Error thành nil,nil. Chỉ tách nhánh gorm.ErrRecordNotFound theo quy tắc thiếu dòng, còn các lỗi khác bọc bằng %w và trả lên. Dùng hai test riêng cho không tìm thấy và lỗi DB để xác nhận sự cố không bị che thành dữ liệu trống.

Bạn có thể đối chiếu [bài học](../044/BAI-HOC.md) và [code đầy đủ và tests](BAI-HOC.md#solutions) để chọn trường hợp kiểm tra tương ứng.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session044

go 1.25.0
```

#### `main.go`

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


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `main_test.go`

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


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
