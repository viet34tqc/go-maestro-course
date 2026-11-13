# Session 043 — PostgreSQL, SQL và database/sql

**Nhóm:** Backend thường dùng. Bạn nên đọc trước [Session 042](../042/BAI-HOC.md); [Session 031](../031/BAI-HOC.md). Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Qua bài này, bạn sẽ viết được `TenantQuery` và giải thích vì sao các bước xử lý được đặt theo thứ tự đó. Bạn cũng sẽ dùng ví dụ và test để phân biệt kết quả đúng với những lỗi thường gặp khi áp dụng kỹ thuật này.

## 2. Fundamental concepts

Trong hệ thống có nhiều khách hàng, một truy vấn đúng cú pháp vẫn có thể sai nghiêm trọng nếu đọc nhầm dữ liệu tenant khác. Tenant là phạm vi khách hàng mà request được phép xử lý. SQL cần giữ điều kiện tenant đồng thời truyền dữ liệu người dùng qua tham số, thay vì ghép chúng vào câu lệnh.

Với PostgreSQL, $1, $2 và $3 là chỗ dành cho các giá trị driver sẽ truyền riêng. Ví dụ đầu cố ý dùng tenant trông giống một đoạn SQL để cho thấy sự tách biệt giữa câu lệnh và dữ liệu.

## 3. Mental model

SQL text mô tả thao tác, còn args chứa dữ liệu của request. Tenant condition giới hạn phạm vi đọc; cursor và ORDER BY cùng xác định cách trang sau tiếp nối trang trước.

## 4. Worked examples

```go
package main

import (
	"fmt"
	"strings"
)

func main() {
	query := "SELECT id FROM devices WHERE tenant_id = $1 AND id > $2 ORDER BY id LIMIT $3"
	args := []any{"a' OR true --", int64(0), 2}
	fmt.Println(strings.Contains(query, "OR true"))
	fmt.Println(args[0])
}

// Output:
// false
// a' OR true --
```

Biến query chỉ chứa các placeholder cùng điều kiện đã định sẵn. Chuỗi a' OR true -- nằm trong args[0], nên strings.Contains không tìm thấy OR true trong query và in false. Dòng tiếp theo in nguyên tenant, cho thấy việc dùng tham số không cần sửa hoặc xóa nội dung đầu vào để tránh nối thành SQL.

Phân trang của bài dùng id > after và ORDER BY id, vì trang sau cần bắt đầu sau mốc đã đọc. Limit giới hạn số dòng mỗi trang; after phải không âm. Hàm builder chỉ tạo query và args, còn driver cùng DB thật mới thực thi việc đọc.

Ví dụ thứ hai: Với trang trước kết thúc ở id 10, trang sau đặt after=10 để tiếp tục lấy các id lớn hơn theo thứ tự. Khi mở rộng truy vấn có JOIN, cần ghép theo cả tenant_id và ID: chỉ lọc tenant ở bảng chính vẫn có thể nối với dòng cùng ID thuộc tenant khác. Tham số SQL chỉ đại diện cho giá trị; tên cột hoặc hướng sort do người dùng chọn cần được kiểm tra qua danh sách cho phép.

## 5. Why & Trade-offs

Builder chỉ bảo vệ câu SQL và thứ tự tham số, không xác nhận planner, pool hay lỗi đọc dữ liệu. Khi chạy QueryContext, đặt defer rows.Close sau khi truy vấn thành công và kiểm tra rows.Err sau vòng Next. Với JOIN, giữ điều kiện tenant ở cả quan hệ ghép cần thiết để tránh lấy dòng cùng ID của tenant khác.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu chính thức 1](https://go.dev/doc/database/querying)
- [Tài liệu chính thức 2](https://go.dev/doc/database/execute-transactions)
- [Tài liệu chính thức 3](https://go.dev/doc/database/manage-connections)
- [Tài liệu chính thức 4](https://www.postgresql.org/docs/current/indexes-multicolumn.html)

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

#### Bài tập 1 — Viết mã

Viết function theo tên, parameters và return types đã cho:

```go
func TenantQuery(tenant string, after int64, limit int) (string, []any, error)
```

Hãy giữ các hành vi sau khi triển khai:

- TenantQuery chỉ tạo SQL, không thực thi PostgreSQL. Tenant không được chỉ có khoảng trắng, after không âm và limit phải từ 1 đến 100.
- Câu SQL cần dùng $1/$2/$3, có điều kiện tenant, điều kiện cursor và ORDER BY. Args phải giữ nguyên tenant, sau đó là after kiểu int64 và limit kiểu int.
- Phần tích hợp database ở gốc khóa học mới chạy truy vấn trên DB thật; test builder không thay thế phần đó.


#### Bài tập 2 — Giải thích

Nếu chỉ kiểm tra Scan trong vòng rows.Next, không xét Rows.Err và không đóng rows, lỗi nào bị bỏ sót và pool kết nối bị ảnh hưởng thế nào?

Hãy giải thích bằng một tình huống cụ thể: dữ liệu hoặc công việc nào bị ảnh hưởng, rồi bạn sẽ kiểm tra điều gì để phát hiện vấn đề. So sánh với [đáp án](../043/BAI-HOC.md#solutions) sau khi tự trả lời.

#### Dự đoán output

Trước khi chạy đoạn dưới trong package của ví dụ, hãy viết ra từng dòng mà bạn nghĩ chương trình sẽ in. Giải thích kết quả dựa vào giá trị và thứ tự gọi hàm, thay vì đoán theo tốc độ chạy.

```go
q, args, err := TenantQuery("a' OR true --", 0, 2)
fmt.Println(strings.Contains(q, "OR true"), args[0], err)
```

#### Tìm và sửa lỗi

Đoạn sau cố ý có lỗi và chỉ là phần trích để bạn phân tích. Hãy tìm tình huống làm nó trả sai kết quả hoặc dùng tài nguyên sai, rồi đề xuất sửa ở đâu. Cuối cùng, nêu một test đủ cụ thể để lỗi đó không quay lại.

```go
rows, err := db.QueryContext(ctx, query, tenant)
if err != nil {
	return nil, err
}
for rows.Next() {
	if err := rows.Scan(&id); err != nil {
		return nil, err
	}
}
return ids, nil
```

### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

```go
package main

import (
	"errors"
	"fmt"
	"strings"
)

func TenantQuery(tenant string, after int64, limit int) (string, []any, error) {
	panic("exercise not implemented")
}

func main() { q, args, err := TenantQuery("acme", 10, 2); fmt.Println(q); fmt.Println(args, err) }

// References keep the intentional starter compiling before implementation.
var (
	_ = errors.New
	_ = fmt.Sprint
	_ = strings.TrimSpace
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
func TenantQuery(tenant string, after int64, limit int) (string, []any, error)
```

TenantQuery trước hết kiểm tra tenant không chỉ có khoảng trắng, after không âm và limit nằm trong 1..100. Có đầu vào sai thì trả query rỗng, args nil cùng lỗi. Nếu hợp lệ, trả đúng câu SELECT chứa tenant_id = $1, id > $2, ORDER BY id và LIMIT $3.

Args phải giữ nguyên tenant, rồi after kiểu int64 và limit kiểu int theo đúng thứ tự placeholder. Đừng thay tenant bằng chuỗi đã trim nếu yêu cầu chỉ dùng trim để kiểm tra. Builder này không mở DB, nên test của nó chỉ xác nhận hình dạng câu lệnh và tham số, không xác nhận kế hoạch truy vấn hoặc dữ liệu thực tế.

```sh
GOWORK=off GOTOOLCHAIN=local go test -tags exercise ./exercises/b20
```

### Đáp án bài tập 2

rows.Next trả false khi đã hết dòng nhưng cũng có thể do lỗi mạng hoặc context bị hủy giữa chừng. Nếu chỉ kiểm tra Scan bên trong vòng lặp, chương trình có thể trả một danh sách bị cắt ngắn như thể đã đọc đầy đủ. Sau vòng lặp phải xét rows.Err để phân biệt hai trường hợp đó.

Ngay khi QueryContext thành công, đặt defer rows.Close để kết nối được giải phóng kể cả khi Scan lỗi. Bỏ Close có thể giữ kết nối trong pool lâu hơn cần thiết, khiến request sau phải chờ và timeout. Đây là hành vi cần kiểm tra ở lớp thực thi DB; test SQL builder không tự bao phủ nó.

### Đáp án dự đoán output

Kết quả của đoạn trong bài tập là `false a' OR true -- <nil>`.

Tenant không xuất hiện trong văn bản SQL mà nằm ở args[0]. Vì vậy kiểm tra chứa OR true trả false, còn giá trị tham số vẫn in nguyên chuỗi đã cung cấp.

### Đáp án tìm và sửa lỗi

Ngay sau QueryContext thành công, đặt defer rows.Close để các nhánh Scan lỗi vẫn giải phóng tài nguyên. Sau vòng rows.Next, kiểm tra rows.Err rồi mới trả danh sách như một kết quả đầy đủ. Test cần mô phỏng lỗi trong lúc đọc, không chỉ lỗi ở lần gọi QueryContext ban đầu.

Bạn có thể đối chiếu [bài học](../043/BAI-HOC.md) và [code đầy đủ và tests](BAI-HOC.md#solutions) để chọn trường hợp kiểm tra tương ứng.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session043

go 1.25.0
```

#### `main.go`

```go
package main

import (
	"errors"
	"fmt"
	"strings"
)

func TenantQuery(tenant string, after int64, limit int) (string, []any, error) {
	if strings.TrimSpace(tenant) == "" || after < 0 || limit < 1 || limit > 100 {
		return "", nil, errors.New("invalid tenant/cursor/limit")
	}
	return "SELECT id, name FROM course_devices WHERE tenant_id = $1 AND id > $2 ORDER BY id LIMIT $3", []any{tenant, after, limit}, nil
}

func main() { q, args, err := TenantQuery("acme", 10, 2); fmt.Println(q); fmt.Println(args, err) }
```


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `main_test.go`

```go
package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestTenantQuery(t *testing.T) {
	q, args, err := TenantQuery("a' OR true --", 5, 10)
	if err != nil || strings.Contains(q, "OR true") || !strings.Contains(q, "tenant_id = $1") || !strings.Contains(q, "id > $2") || !strings.Contains(q, "ORDER BY id LIMIT $3") || !reflect.DeepEqual(args, []any{"a' OR true --", int64(5), 10}) {
		t.Fatal(q, args, err)
	}
	for _, tc := range []struct {
		tenant string
		after  int64
		limit  int
	}{{"", 0, 1}, {"  ", 0, 1}, {"a", -1, 1}, {"a", 0, 0}, {"a", 0, 101}} {
		if _, _, err := TenantQuery(tc.tenant, tc.after, tc.limit); err == nil {
			t.Fatal(tc)
		}
	}
}
```


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
