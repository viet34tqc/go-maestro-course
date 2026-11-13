# Session 080 — Envoy, xDS và rate limiting

**Nhóm:** Architecture và nâng cao. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Bạn sẽ hiểu route cần cluster tương ứng trong bản cấu hình và vì sao phải kiểm tra trước khi thay Active. Qua Publish, bạn cần phân biệt bản cập nhật hợp lệ trong lab với ACK/NACK thực sự từ Envoy.

## 2. Fundamental concepts

Khi địa chỉ backend hoặc route thay đổi, xDS cho phép control plane gửi cấu hình mới tới Envoy mà không restart proxy. Snapshot là một bản cấu hình gom những resource liên quan, chẳng hạn route cùng cluster mà route sử dụng. Nếu route xuất hiện trước cluster cần có, request có thể bị đẩy vào cấu hình chưa đầy đủ. Vì vậy phải tạo bản mới riêng và kiểm tra đủ tham chiếu trước khi đưa nó vào dùng.

Ví dụ Active đang là v1 với route /devices tới rpc, còn v2 có route trỏ missing nhưng không có cluster đó. Hàm phải từ chối v2 và giữ v1, không xóa Active rồi mới kiểm tra từng route. Khi nhận bản hợp lệ, copy maps để caller sửa input sau này không làm cấu hình đang phục vụ đổi theo. Với server nhiều goroutine, còn cần đồng bộ lúc thay bản cấu hình để người đọc không thấy trạng thái đang xây dở.

Chương trình sau tách riêng cơ chế vừa giải thích để bạn theo dõi được dữ liệu trước và sau khi xử lý. Đây là chương trình Go độc lập, chỉ dùng standard library:

## 3. Mental model

Proxy áp dụng policy trên traffic dựa vào cấu hình mà control plane gửi tới. Hãy tách tính hợp lệ của cấu hình, trạng thái rollout và sức khỏe backend; mỗi thứ cần một cách quan sát khác nhau.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

func main() {
	clusters := map[string]string{"rpc": "localhost:9000"}
	for _, cluster := range []string{"rpc", "missing"} {
		_, exists := clusters[cluster]
		fmt.Println(cluster, exists)
	}
}

// Output:
// rpc true
// missing false
```

Chương trình tìm được rpc nhưng không tìm được missing, minh họa điều kiện tham chiếu cần qua trước khi publish. Với protocol xDS thật, ACK và NACK liên quan response, version và nonce mà Envoy trao đổi với management server. ACK chỉ nói Envoy chấp nhận cấu hình tương ứng, không chứng minh upstream healthy, auth đúng hoặc response đúng schema. LastRejected của lab ghi lỗi kiểm tra tại chỗ, chưa phải một NACK từ Envoy.

## 5. Why & Trade-offs

xDS hữu ích khi route hoặc service thay đổi thường xuyên mà proxy cần tiếp tục phục vụ. Nhóm vận hành cần theo dõi cả version đang dùng lẫn lý do cấu hình bị từ chối để biết rollout thực sự đã tiến tới đâu. Hệ thống nhỏ ít thay đổi có thể dùng cấu hình tĩnh đơn giản hơn, còn việc chọn xDS không thay cho kiểm tra route và upstream sau khi Envoy ACK.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết code:** hoàn thành `func(p *Plane) Publish(next Snapshot) error` trong khung code bên dưới. Giữ nguyên tên hàm, tham số, kiểu trả về và tests. Publish chỉ nhận version không rỗng và không trùng Active, đồng thời mọi route phải tham chiếu cluster có địa chỉ. Dependency sai phải giữ Active và ghi LastRejected, còn version sai không đổi LastRejected; khi nhận bản hợp lệ, hàm phải copy maps để caller sửa input không làm đổi Active.
2. **Giải thích:** Envoy gửi ACK có chứng minh API hoạt động thành công từ HTTP client tới upstream và trở về không? Cho một ví dụ cụ thể và cách kiểm tra.
3. **Đoán kết quả:** trước khi hoàn thiện và chạy chương trình ở khung code bài tập, dự đoán output của `main` trong source. Giải thích nhánh code tạo từng giá trị, không dựa vào tốc độ goroutine.
4. **Tìm lỗi:** Builder xóa Active trước, rồi thêm route lần lượt. Gặp route thiếu cluster thì trả lỗi, nhưng cấu hình tốt đã mất. Cần kiểm tra và tạo bản mới theo thứ tự nào trước khi thay Active? Chỉ rõ nơi cần sửa và một test ngăn lỗi quay lại.

### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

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

func (p *Plane) Publish(next Snapshot) error { panic("exercise not implemented") }
func main() {
	p := &Plane{}
	_ = p.Publish(Snapshot{"v1", map[string]string{"rpc": "localhost:9000"}, map[string]string{"/": "rpc"}})
	fmt.Println(p.Active.Version)
}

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

Hàm cần viết: `func(p *Plane) Publish(next Snapshot) error`.

Bạn có thể đối chiếu với [code đầy đủ và tests](BAI-HOC.md#solutions); các kiểu và hàm phụ nằm cùng file để bạn xem chúng phối hợp ra sao. Đoạn hàm dưới cần đặt trong package của ví dụ, vì vậy không chạy độc lập như chương trình nhỏ ở phần lý thuyết:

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


### Đáp án bài tập 2

**Câu hỏi:** ACK của Envoy có chứng minh API end to end thành công không?

Không, ACK chỉ xác nhận Envoy chấp nhận response cấu hình tương ứng trong protocol xDS. Backend vẫn có thể chết, authentication có thể từ chối nhầm hoặc response không đúng schema. Vì vậy rollout cần cả kiểm tra upstream health và gọi route thực tế với danh tính cùng dữ liệu đại diện.

Khi có NACK, giữ phần cấu hình tốt còn hiệu lực và ghi version, nonce cùng lý do để tìm response bị bác bỏ. Test Publish chỉ chứng minh bản thiếu dependency không thay Active. LastRejected của lab không phải bằng chứng đã trao đổi ACK/NACK thật với Envoy.

### Đáp án bài tập 3 — Đoán kết quả

```text
v1
```

Route / trỏ rpc và rpc có địa chỉ. Publish kiểm tra xong, copy maps rồi đổi Active thành v1, nên main in v1.

### Đáp án bài tập 4 — Tìm lỗi

Build bản mới riêng, kiểm tra đủ cluster/route, copy maps rồi mới thay Active. Test bắt đầu bằng snapshot tốt, gửi bản mới thiếu cluster và xác nhận Active vẫn nguyên. Kiểm tra caller sửa map input sau publish không đổi Active.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session080

go 1.25.0
```

#### `main.go`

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


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `main_test.go`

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


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
