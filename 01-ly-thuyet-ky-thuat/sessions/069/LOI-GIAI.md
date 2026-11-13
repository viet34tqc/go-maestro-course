# Session 069 — Lời giải: Control plane và data plane

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Hàm cần viết: `func ApplySnapshot(p *Plane, next Snapshot) error`.

Bạn có thể đối chiếu với [code đầy đủ và tests](LOI-GIAI.md); các kiểu và hàm phụ nằm cùng file để bạn xem chúng phối hợp ra sao. Đoạn hàm dưới cần đặt trong package của ví dụ, vì vậy không chạy độc lập như chương trình nhỏ ở phần lý thuyết:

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


## Đáp án bài tập 2

**Tình huống:** Control plane nhận route trỏ tới cluster chưa tồn tại. Có nên publish để tiến version rồi sửa cluster sau? Data plane nên làm gì khi NACK?

Không nên đưa route đó vào phục vụ chỉ để version tiến lên, vì request tới route có thể không còn nơi nhận hợp lệ. Hãy kiểm tra đủ cluster rồi tạo bản cấu hình hoàn chỉnh; nếu bản mới sai thì giữ bản tốt đang dùng. Khi Envoy gửi NACK, control plane ghi lại version, nonce và lý do từ chối để biết chính xác response nào bị bác bỏ.

Điều cần giữ đúng là một cập nhật lỗi không được làm mất cấu hình vẫn phục vụ được. Unit test có thể chứng minh Active không đổi khi thiếu cluster, nhưng muốn biết Envoy đang dùng bản nào phải xem config dump và gọi route qua proxy. Ngay cả ACK cũng chỉ xác nhận cấu hình được chấp nhận, chưa xác nhận upstream healthy hoặc API trả đúng dữ liệu.


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session069

go 1.25.0
```

### `main.go`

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


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `main_test.go`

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


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
