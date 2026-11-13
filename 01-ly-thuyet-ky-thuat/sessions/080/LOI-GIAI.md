# Session 080 — Lời giải: Envoy, xDS và rate limiting

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Hàm cần viết: `func(p *Plane) Publish(next Snapshot) error`.

Bạn có thể đối chiếu với [code đầy đủ và tests](LOI-GIAI.md); các kiểu và hàm phụ nằm cùng file để bạn xem chúng phối hợp ra sao. Đoạn hàm dưới cần đặt trong package của ví dụ, vì vậy không chạy độc lập như chương trình nhỏ ở phần lý thuyết:

```go
func (p *Plane) Publish(next Snapshot) error {
	if next.Version == "" || next.Version == p.Active.Version {
		return errors.New("version")
	}
	for path, cluster := range next.Routes {
		if path == "" || next.Clusters[cluster] == "" {
			p.LastRejected = next.Version
			return errors.New("missing dependency")
		}
	}
	copy := Snapshot{Version: next.Version, Clusters: map[string]string{}, Routes: map[string]string{}}
	for k, v := range next.Clusters {
		copy.Clusters[k] = v
	}
	for k, v := range next.Routes {
		copy.Routes[k] = v
	}
	p.Active = copy
	return nil
}
```

Publish kiểm tra version trước, vì lỗi rỗng hoặc trùng version không được làm đổi LastRejected trong lab. Nếu route tham chiếu cluster không có địa chỉ, hàm ghi version bị từ chối nhưng giữ Active để dữ liệu tốt vẫn còn. Bản hợp lệ được copy cả hai map rồi mới thay Active, nên caller không giữ đường sửa ngược cấu hình đã publish. Các kiểm tra này diễn ra tại chỗ và chưa thay bước trao đổi ACK/NACK với Envoy.


## Đáp án bài tập 2

**Câu hỏi:** ACK của Envoy có chứng minh API end to end thành công không?

Không, ACK chỉ xác nhận Envoy chấp nhận response cấu hình tương ứng trong protocol xDS. Backend vẫn có thể chết, authentication có thể từ chối nhầm hoặc response không đúng schema. Vì vậy rollout cần cả kiểm tra upstream health và gọi route thực tế với danh tính cùng dữ liệu đại diện.

Khi có NACK, giữ phần cấu hình tốt còn hiệu lực và ghi version, nonce cùng lý do để tìm response bị bác bỏ. Test Publish chỉ chứng minh bản thiếu dependency không thay Active. LastRejected của lab không phải bằng chứng đã trao đổi ACK/NACK thật với Envoy.

## Đáp án bài tập 3 — Đoán kết quả

```text
v1
```

Route / trỏ rpc và rpc có địa chỉ. Publish kiểm tra xong, copy maps rồi đổi Active thành v1, nên main in v1.

## Đáp án bài tập 4 — Tìm lỗi

Build bản mới riêng, kiểm tra đủ cluster/route, copy maps rồi mới thay Active. Test bắt đầu bằng snapshot tốt, gửi bản mới thiếu cluster và xác nhận Active vẫn nguyên. Kiểm tra caller sửa map input sau publish không đổi Active.


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session080

go 1.25.0
```

### `main.go`

```go
package main

import (
	"errors"
	"fmt"
)

type Snapshot struct {
	Version  string
	Clusters map[string]string
	Routes   map[string]string
}
type Plane struct {
	Active       Snapshot
	LastRejected string
}

func (p *Plane) Publish(next Snapshot) error {
	if next.Version == "" || next.Version == p.Active.Version {
		return errors.New("version")
	}
	for path, cluster := range next.Routes {
		if path == "" || next.Clusters[cluster] == "" {
			p.LastRejected = next.Version
			return errors.New("missing dependency")
		}
	}
	copy := Snapshot{Version: next.Version, Clusters: map[string]string{}, Routes: map[string]string{}}
	for k, v := range next.Clusters {
		copy.Clusters[k] = v
	}
	for k, v := range next.Routes {
		copy.Routes[k] = v
	}
	p.Active = copy
	return nil
}
func main() {
	p := &Plane{}
	_ = p.Publish(Snapshot{"v1", map[string]string{"rpc": "localhost:9000"}, map[string]string{"/": "rpc"}})
	fmt.Println(p.Active.Version)
}
```


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `main_test.go`

```go
package main

import (
	"testing"
)

func TestSnapshot(t *testing.T) {
	p := &Plane{}
	n := Snapshot{"v1", map[string]string{"rpc": "host"}, map[string]string{"/": "rpc"}}
	if e := p.Publish(n); e != nil {
		t.Fatal(e)
	}
	n.Routes["/"] = "broken"
	if p.Active.Routes["/"] != "rpc" {
		t.Fatal("alias")
	}
	if e := p.Publish(Snapshot{"v2", nil, map[string]string{"/": "missing"}}); e == nil || p.Active.Version != "v1" || p.LastRejected != "v2" {
		t.Fatal(p, e)
	}
	if p.Publish(Snapshot{Version: "v1"}) == nil {
		t.Fatal("duplicate")
	}
}
```


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
