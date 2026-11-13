# Session 069 — Control plane và data plane

**Nhóm:** Architecture và nâng cao. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Bạn sẽ phân biệt được phần tạo cấu hình với phần dùng cấu hình để chuyển request. Khi viết ApplySnapshot, bạn cần giữ bản tốt đang phục vụ nếu bản cập nhật mới sai, đồng thời tránh để caller sửa lại dữ liệu đã đưa vào dùng.

## 2. Fundamental concepts

Giả sử gateway đang chuyển request `/devices` tới service devices, rồi người vận hành muốn đổi địa chỉ của service đó. Nếu mỗi lần đổi đều phải dừng Envoy, những request đang chạy có thể bị ảnh hưởng. Control plane là phần tạo và phân phối cấu hình, còn data plane là phần dùng cấu hình đó để xử lý từng request. Tách hai phần giúp Envoy tiếp tục phục vụ bằng cấu hình tốt đã có ngay cả khi tạm mất kết nối với nơi quản lý cấu hình.

Cấu hình thường được gom thành snapshot, tức một bản dữ liệu mô tả các route và nơi chúng trỏ tới tại một thời điểm. Khi nhận bản mới, hệ thống cần kiểm tra toàn bộ bản đó trước khi thay bản đang dùng. Chẳng hạn, bản v2 có route trỏ tới cluster chưa tồn tại thì phải bị từ chối, còn v1 tiếp tục phục vụ. Việc tạo bản sao cũng quan trọng: nếu caller sửa map đầu vào sau khi lưu, cấu hình đang chạy không được đổi theo.

Chương trình sau tách riêng cơ chế vừa giải thích để bạn theo dõi được dữ liệu trước và sau khi xử lý. Đây là chương trình Go độc lập, chỉ dùng standard library:

## 3. Mental model

Control plane quyết định cấu hình; data plane dùng cấu hình để phục vụ traffic. Một bản cập nhật lỗi không nên làm mất bản tốt đang chạy, và việc gửi cấu hình thành công chưa chứng minh request thực sự đi được.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

func main() {
	routes := map[string]string{"/devices": "devices"}
	next := map[string]string{}
	for path, backend := range routes {
		next[path] = backend
	}
	routes["/devices"] = "broken"
	fmt.Println(next["/devices"])
}

// Output:
// devices
```

Trong chương trình, map `next` là bản sao dùng để phục vụ, còn `routes` là dữ liệu mà caller vẫn giữ. Sau khi caller đổi route sang broken, kết quả vẫn in devices vì hai map không dùng chung vùng lưu entry. Ví dụ này chạy tuần tự; server có nhiều goroutine còn cần cách đồng bộ khi thay bản cấu hình. Với xDS thật, ACK chỉ nói Envoy chấp nhận response cấu hình tương ứng, chưa chứng minh backend sống hoặc request đi hết đường thành công.

## 5. Why & Trade-offs

Việc tách control plane có ích khi người vận hành thường xuyên đổi route hoặc địa chỉ backend mà vẫn muốn proxy tiếp tục phục vụ. Đổi lại, một bản cấu hình cần thời gian tới các data plane nên các pod có thể tạm dùng version khác nhau. Khi theo dõi rollout, hãy xem version đang phục vụ và tuổi cấu hình của từng pod để biết thay đổi đã tới đâu, thay vì chỉ nhìn lần gửi thành công của control plane.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu gốc cho khái niệm của bài](https://www.envoyproxy.io/docs/envoy/latest/api-docs/xds_protocol).
- [Go standard library](https://pkg.go.dev/std) cho các hàm dùng trong ví dụ.

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết code:** hoàn thành `func ApplySnapshot(p *Plane, next Snapshot) error` trong khung code bên dưới. Giữ nguyên tên hàm, tham số, kiểu trả về và tests. ApplySnapshot chỉ được nhận version mới hơn bản đang dùng và phải lưu một bản copy của map. Nếu version cũ, path rỗng hoặc target rỗng, hàm cần trả lỗi mà không làm đổi cấu hình hiện tại.
2. **Giải thích:** Control plane nhận route trỏ tới cluster chưa tồn tại. Có nên publish để tiến version rồi sửa cluster sau? Data plane nên làm gì khi NACK? Cho một ví dụ cụ thể và cách kiểm tra.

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

type Snapshot struct {
	Version int
	Routes  map[string]string
}
type Plane struct{ Active Snapshot }

// ApplySnapshot models validation before publication, not the xDS wire protocol.
func ApplySnapshot(p *Plane, next Snapshot) error {
	panic("exercise not implemented")
}

func main() {
	p := &Plane{}
	err := ApplySnapshot(p, Snapshot{1, map[string]string{"/v1": "backend"}})
	fmt.Println(p.Active.Routes["/v1"], err)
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

Hàm cần viết: `func ApplySnapshot(p *Plane, next Snapshot) error`.

Bạn có thể đối chiếu với [code đầy đủ và tests](BAI-HOC.md#solutions); các kiểu và hàm phụ nằm cùng file để bạn xem chúng phối hợp ra sao. Đoạn hàm dưới cần đặt trong package của ví dụ, vì vậy không chạy độc lập như chương trình nhỏ ở phần lý thuyết:

```go
func ApplySnapshot(p *Plane, next Snapshot) error {
	if next.Version <= p.Active.Version {
		return errors.New("stale version")
	}
	copyRoutes := make(map[string]string, len(next.Routes))
	for path, target := range next.Routes {
		if path == "" || target == "" {
			return errors.New("invalid route")
		}
		copyRoutes[path] = target
	}
	p.Active = Snapshot{Version: next.Version, Routes: copyRoutes}
	return nil
}
```

Trong lời giải, ApplySnapshot kiểm tra version trước để một bản cũ không thay thế cấu hình mới hơn. Hàm tạo map riêng trong lúc duyệt và kiểm tra từng route, nên gặp path hoặc target rỗng thì có thể trả lỗi mà Active chưa bị chạm tới. Khi toàn bộ bản mới hợp lệ, hàm mới thay Active bằng bản copy; vì vậy lỗi cập nhật không làm mất cấu hình tốt và caller sửa input cũng không làm đổi cấu hình đã lưu.


### Đáp án bài tập 2

**Tình huống:** Control plane nhận route trỏ tới cluster chưa tồn tại. Có nên publish để tiến version rồi sửa cluster sau? Data plane nên làm gì khi NACK?

Không nên đưa route đó vào phục vụ chỉ để version tiến lên, vì request tới route có thể không còn nơi nhận hợp lệ. Hãy kiểm tra đủ cluster rồi tạo bản cấu hình hoàn chỉnh; nếu bản mới sai thì giữ bản tốt đang dùng. Khi Envoy gửi NACK, control plane ghi lại version, nonce và lý do từ chối để biết chính xác response nào bị bác bỏ.

Điều cần giữ đúng là một cập nhật lỗi không được làm mất cấu hình vẫn phục vụ được. Unit test có thể chứng minh Active không đổi khi thiếu cluster, nhưng muốn biết Envoy đang dùng bản nào phải xem config dump và gọi route qua proxy. Ngay cả ACK cũng chỉ xác nhận cấu hình được chấp nhận, chưa xác nhận upstream healthy hoặc API trả đúng dữ liệu.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session069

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

type Snapshot struct {
	Version int
	Routes  map[string]string
}
type Plane struct{ Active Snapshot }

// ApplySnapshot models validation before publication, not the xDS wire protocol.
func ApplySnapshot(p *Plane, next Snapshot) error {
	if next.Version <= p.Active.Version {
		return errors.New("stale version")
	}
	copyRoutes := make(map[string]string, len(next.Routes))
	for path, target := range next.Routes {
		if path == "" || target == "" {
			return errors.New("invalid route")
		}
		copyRoutes[path] = target
	}
	p.Active = Snapshot{Version: next.Version, Routes: copyRoutes}
	return nil
}

func main() {
	p := &Plane{}
	err := ApplySnapshot(p, Snapshot{1, map[string]string{"/v1": "backend"}})
	fmt.Println(p.Active.Routes["/v1"], err)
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
	p := &Plane{}
	routes := map[string]string{"/v1": "a"}
	if err := ApplySnapshot(p, Snapshot{1, routes}); err != nil {
		t.Fatal(err)
	}
	routes["/v1"] = "mutated"
	if p.Active.Routes["/v1"] != "a" {
		t.Fatal("snapshot aliases caller map")
	}
	for _, s := range []Snapshot{{1, map[string]string{"/v1": "b"}}, {2, map[string]string{"": "bad"}}} {
		if ApplySnapshot(p, s) == nil {
			t.Fatal("accepted invalid snapshot")
		}
		if p.Active.Version != 1 || p.Active.Routes["/v1"] != "a" {
			t.Fatal("invalid config changed active state")
		}
	}
}
```


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
