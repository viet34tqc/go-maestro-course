# Session 066 — Strangler migration và compatibility

**Nhóm:** Architecture và nâng cao. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Bạn sẽ định tuyến nhóm tenant pilot sang backend mới mà không làm request lỗi âm thầm chạy thêm ở legacy. Qua RouteMigration, bạn cần phân biệt quay traffic về đường cũ với phục hồi dữ liệu đã thay đổi.

## 2. Fundamental concepts

Khi thay hệ thống cũ bằng hệ thống mới, chuyển toàn bộ khách hàng trong một lần có thể làm phạm vi sự cố quá lớn. Strangler migration là cách chuyển dần từng phần traffic, chẳng hạn chỉ bật backend mới cho tenant pilot. Các tenant còn lại tiếp tục dùng legacy trong lúc nhóm phát triển so dữ liệu và theo dõi lỗi của đường mới. Flag điều khiển nơi nhận request, nên lựa chọn tenant phải đến từ danh tính đáng tin.

Việc chuyển dần không có nghĩa cứ gặp lỗi ở backend mới là tự gọi backend cũ. Ví dụ modern đã nhận POST rồi response bị mất, legacy nhận thêm request có thể làm tác vụ được thực hiện hai lần. Lab cố ý trả nguyên lỗi modern để không che mất kết quả chưa xác định. Với read, có thể thiết kế fallback riêng nếu quyền truy cập, độ mới dữ liệu và cách hiểu response đều phù hợp, nhưng đó phải là quyết định rõ ràng của endpoint.

Chương trình sau tách riêng cơ chế vừa giải thích để bạn theo dõi được dữ liệu trước và sau khi xử lý. Đây là chương trình Go độc lập, chỉ dùng standard library:

## 3. Mental model

Strangler migration chuyển từng phần traffic sang implementation mới. Ranh giới chuyển đổi và cách quay lại phải rõ; cùng response shape chưa đủ nếu legacy có quy tắc dữ liệu khác.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

func main() {
	enabled := map[string]bool{"pilot": true}
	for _, tenant := range []string{"pilot", "normal"} {
		backend := "legacy"
		if enabled[tenant] {
			backend = "modern"
		}
		fmt.Println(tenant, backend)
	}
}

// Output:
// pilot modern
// normal legacy
```

Output cho thấy pilot chỉ được chọn modern, còn normal chỉ được chọn legacy. Ví dụ này không thực hiện tác dụng phụ, nhưng hàm bài tập phải bảo đảm mỗi request chỉ gọi đúng backend đã chọn và giữ lỗi từ nơi đó. Tắt flag chỉ đổi traffic tương lai, không xóa những gì backend mới đã ghi trước đó. Vì vậy rollback cần cả kế hoạch đối chiếu dữ liệu hoặc theo dõi operation, không chỉ một nút đổi route.

## 5. Why & Trade-offs

Chuyển traffic theo nhóm pilot giúp nhóm phát triển so hành vi của hệ thống mới trước khi ảnh hưởng nhiều khách hàng. Cách này chỉ giảm phạm vi rủi ro nếu theo dõi được lỗi và xác định rõ dữ liệu đã ghi ở mỗi nơi. Người vận hành có thể dùng flag đưa request sau về legacy, nhưng việc khôi phục dữ liệu trước đó vẫn cần kế hoạch riêng.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu gốc cho khái niệm của bài](https://martinfowler.com/bliki/StranglerFigApplication.html).
- [Go standard library](https://pkg.go.dev/std) cho các hàm dùng trong ví dụ.

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết code:** hoàn thành `func RouteMigration(tenant, key string, enabled map[string]bool, legacy, modern Backend) (string, error)` trong khung code bên dưới. Giữ nguyên tên hàm, tham số, kiểu trả về và tests. Tenant pilot chỉ được gọi modern, còn tenant khác chỉ được gọi legacy. Nếu modern lỗi, RouteMigration phải giữ lỗi đó thay vì fallback; tenant rỗng phải bị từ chối trước khi một backend được gọi.
2. **Giải thích:** Có thể fallback sang legacy khi modern POST timeout để bảo đảm availability không? Rollback flag có phục hồi data chưa? Cho một ví dụ cụ thể và cách kiểm tra.

### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

```go
// Educational standard-library model; see lesson for integration limits.
package main

import (
	"errors"
	"fmt"
)

var (
	_ = errors.New
	_ = fmt.Sprint
)

type Backend func(string) (string, error)

func RouteMigration(tenant, key string, enabled map[string]bool, legacy, modern Backend) (string, error) {
	panic("exercise not implemented")
}

func main() {
	v, err := RouteMigration("pilot", "device", map[string]bool{"pilot": true}, func(string) (string, error) { return "old", nil }, func(string) (string, error) { return "new", nil })
	fmt.Println(v, err)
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

Hàm cần viết: `func RouteMigration(tenant, key string, enabled map[string]bool, legacy, modern Backend) (string, error)`.

Bạn có thể đối chiếu với [code đầy đủ và tests](BAI-HOC.md#solutions); các kiểu và hàm phụ nằm cùng file để bạn xem chúng phối hợp ra sao. Đoạn hàm dưới cần đặt trong package của ví dụ, vì vậy không chạy độc lập như chương trình nhỏ ở phần lý thuyết:

```go
func RouteMigration(tenant, key string, enabled map[string]bool, legacy, modern Backend) (string, error) {
	if tenant == "" {
		return "", errors.New("tenant required")
	}
	if enabled[tenant] {
		return modern(key)
	}
	return legacy(key)
}
```

RouteMigration từ chối tenant rỗng trước khi gọi bất kỳ backend nào vì chưa có phạm vi để chọn đường đi. Với tenant hợp lệ, flag quyết định một trong hai backend và hàm trả nguyên kết quả của nơi được chọn. Nhánh modern lỗi không gọi thêm legacy, nên một request không âm thầm trở thành hai thao tác. Test đếm lời gọi ở cả hai backend giúp kiểm tra điều này rõ hơn chỉ so chuỗi kết quả.


### Đáp án bài tập 2

**Tình huống:** Có thể fallback sang legacy khi modern POST timeout để bảo đảm availability không? Rollback flag có phục hồi data chưa?

Không nên fallback POST sang legacy chỉ để lấy được một response thành công. Modern có thể đã thực hiện thao tác trước khi timeout, nên lần gọi legacy trở thành một tác dụng phụ thứ hai. Lab giữ lỗi modern để caller còn biết kết quả chưa xác định thay vì che nó bằng một lần gọi khác.

Tắt flag chỉ chuyển những request tiếp theo về legacy, không xóa hoặc khôi phục dữ liệu modern đã ghi. Kế hoạch rollback cần theo dõi operation và đối chiếu dữ liệu còn chưa rõ. Với read, có thể thiết kế fallback riêng nhưng phải kiểm tra quyền, độ mới và cách hiểu dữ liệu của hai hệ thống trước khi dùng.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session066

go 1.25.0
```

#### `main.go`

```go
// Educational standard-library model; see lesson for integration limits.
package main

import (
	"errors"
	"fmt"
)

var (
	_ = errors.New
	_ = fmt.Sprint
)

type Backend func(string) (string, error)

func RouteMigration(tenant, key string, enabled map[string]bool, legacy, modern Backend) (string, error) {
	if tenant == "" {
		return "", errors.New("tenant required")
	}
	if enabled[tenant] {
		return modern(key)
	}
	return legacy(key)
}

func main() {
	v, err := RouteMigration("pilot", "device", map[string]bool{"pilot": true}, func(string) (string, error) { return "old", nil }, func(string) (string, error) { return "new", nil })
	fmt.Println(v, err)
}
```


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `main_test.go`

```go
package main

import "testing"
import (
	"errors"
	"fmt"
)

var (
	_ = errors.New
	_ = fmt.Sprint
)

func TestContracts(t *testing.T) {
	oldCalls, newCalls := 0, 0
	boom := errors.New("modern down")
	old := func(string) (string, error) { oldCalls++; return "old", nil }
	new := func(string) (string, error) { newCalls++; return "", boom }
	if v, err := RouteMigration("other", "x", map[string]bool{"pilot": true}, old, new); err != nil || v != "old" {
		t.Fatal(v, err)
	}
	if _, err := RouteMigration("pilot", "x", map[string]bool{"pilot": true}, old, new); !errors.Is(err, boom) {
		t.Fatal(err)
	}
	if oldCalls != 1 || newCalls != 1 {
		t.Fatal("implicit fallback", oldCalls, newCalls)
	}
	if _, err := RouteMigration("", "x", nil, old, new); err == nil {
		t.Fatal("empty tenant accepted")
	}
}
```


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
