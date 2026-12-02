# Buổi 01 — Định phạm vi: xây một lát cắt Maestro Gateway bằng Go

> **Đặt bài này vào hệ thống:** [business/actors](../../hieu-he-thong/01-business.md) · [system context](../../hieu-he-thong/02-system-context.md) · [read flow](../../hieu-he-thong/03-read-flow.md) · [ownership và dữ liệu](../../hieu-he-thong/04-domain-data.md). Các bài này nối actor, kết quả nghiệp vụ và flow thực tế trước khi đi sâu kỹ thuật.

[Epic: E01 — Tra cứu đúng thiết bị](../../epics/01-tra-cuu-thiet-bi.md) · [Đề bài dự án](../../DE-BAI-DU-AN.md) · [Session tiếp](../002/BAI-HOC.md)

## 0. Từ requirement đến bước triển khai này

**Yêu cầu đang giải quyết:** Nhân viên cần đọc đúng thiết bị khi đã biết ID.

**Người hướng dẫn phân tích:** Ta thu nhỏ nhu cầu hỗ trợ khách hàng thành một lookup để nhìn rõ input, output và điều kiện sai trước khi thêm mạng.

**Quyết định và trade-off:** Gộp validation và gọi nguồn trong HTTP handler ít lớp; tách use case giúp kiểm tra dữ liệu trả về mà không cần server. Ta chọn use case nhỏ vì còn nhiều nguồn dữ liệu.

**Plan của bước này:** Chốt Device và lỗi → mô tả Fetch cần gì → kiểm tra ID đầu vào → gọi provider → kiểm tra kết quả → đọc tests.

**Nghiệm thu và điều cần quan sát:** Provider trả B khi hỏi A phải bị từ chối; HTTP 200 từ nguồn không đủ chứng minh đúng nghiệp vụ.

Bạn có thể đọc hướng dẫn và code ngay tại [mục 7](#solutions), cùng tests ở phần ví dụ. Mục 6 là phạm vi triển khai để theo dõi, không yêu cầu tự giải trước. Các quyết định mẫu ở đây phục vụ bản học; contract và chính sách production cần đối chiếu riêng.


> Session này thuộc chặng HTTP foundation 001–016. “Ứng dụng cuối” trong chặng này là snapshot HTTP; các tầng gRPC/xDS, identity/data và vận hành được học tiếp ở 017–040. Xem [lộ trình mở rộng](../../LO-TRINH-40-SESSION.md).

[Mục lục](../../README.md) · [Phạm vi triển khai](BAI-HOC.md#exercises) · [Hướng dẫn và code](BAI-HOC.md#solutions)

Thời lượng gợi ý: 75–110 phút. Đây là một focused implementation lab độc lập; module của buổi này không import file của buổi khác. Sau khi làm, dùng integration map để tìm cơ chế tương ứng trong gateway cuối.

## 1. Learning objectives

Bạn vẽ được đường đi của một request đọc device, đặt ranh giới HTTP/service/provider và nói rõ phần nào thuộc Go BFF hoặc core module, phần nào thuộc Envoy data plane. Bạn viết một use case đọc dữ liệu không phụ thuộc HTTP.

## 2. Fundamental concepts

Gateway trong khóa học là một application Go nhận yêu cầu đọc device, chọn upstream theo tenant và trả model chung. Đây là một lát cắt giáo dục gần với trách nhiệm của lớp BFF/core module trong hệ Maestro; không phải viết lại mọi tính năng của gateway production.

Trong một hệ có Envoy, data plane là nơi xử lý traffic theo cấu hình route, cluster, filter và policy đã được nạp. Control plane cung cấp cấu hình cho data plane, có thể qua xDS. Go service đứng sau Envoy có thể thực hiện nghiệp vụ và adapter; nó không tự trở thành Envoy chỉ vì tên dự án có chữ gateway. Bài đầu tách rõ hai việc để người học không tưởng rằng thêm một net/http handler đã dựng xong toàn bộ hạ tầng.

Lab dùng Provider như một ranh giới nhỏ: use case Read chỉ yêu cầu Fetch và kiểm tra device ID có khớp yêu cầu không. Nó không biết JSON upstream, port, token hay cache. Nếu adapter trả nhầm device nhưng vẫn HTTP 200, use case vẫn cần từ chối. Kiểm tra này thể hiện sự khác nhau giữa thành công transport và dữ liệu đúng nghiệp vụ.

## 3. Mental model

Hãy tưởng tượng quầy tiếp nhận, người điều phối và bộ phận tra cứu. HTTP là quầy; service quyết định quy tắc; provider tra kho bên ngoài. Đổi cách liên lạc với kho không được làm quầy và quy tắc nghiệp vụ thay đổi hàng loạt.

## 4. Worked examples

Đoạn dưới là file `solution_test.go` đầy đủ, chạy cùng implementation của buổi này trong [lời giải](BAI-HOC.md#solutions). Đọc input và điều kiện lỗi cùng implementation để thấy từng yêu cầu được kiểm chứng thế nào. Đây cũng là bộ acceptance test cho bài tập; không cần tài khoản provider hoặc repository source.

```go
package solution

import (
	"context"
	"errors"
	"testing"
)

type providerFunc func(context.Context, string) (Device, error)

func (f providerFunc) Fetch(c context.Context, id string) (Device, error) { return f(c, id) }
func TestRead(t *testing.T) {
	p := providerFunc(func(_ context.Context, id string) (Device, error) { return Device{ID: id, Name: "Router"}, nil })
	d, e := Read(context.Background(), p, "x")
	if e != nil || d.Name != "Router" {
		t.Fatalf("%+v %v", d, e)
	}
	if _, e = Read(context.Background(), p, ""); !errors.Is(e, ErrInvalid) {
		t.Fatal(e)
	}
	wrong := providerFunc(func(context.Context, string) (Device, error) { return Device{ID: "other", Name: "Wrong"}, nil })
	if _, e = Read(context.Background(), wrong, "x"); !errors.Is(e, ErrInvalid) {
		t.Fatal(e)
	}
}
```

Mỗi nhánh test thay đổi một điều kiện ở ranh giới đang học. `t.Fatal` làm test thất bại ngay nếu invariant bị vi phạm; không chỉ in log rồi vẫn báo pass. Phần giải thích cơ chế phía trên cho biết vì sao output đó đúng. Hãy đổi một input sau khi chạy thành công để chứng minh bạn hiểu điều kiện đang bảo vệ.

## 5. Why & Trade-offs

Chia lớp tạo thêm tên và interface, nhưng ở đây nó giúp thử quy tắc mà không mở socket. Chưa có Envoy, gRPC, Redis, auth thật hoặc orchestrator. Các thành phần đó được đặt vào sơ đồ ở buổi 15–16, chỉ thêm khi có yêu cầu và contract rõ.

### Integration map vào gateway cuối

`domain.go` định nghĩa Device/Provider; `service.go` giữ Get và kiểm tra dữ liệu trước cache; `http.go` chỉ chuyển HTTP vào service. Read trong lab là phiên bản nhỏ để hiểu trách nhiệm, không phải hàm cần dán thêm vào snapshot.

[Chuẩn bị](../../CHUAN-BI.md) · [Buổi sau](../002/BAI-HOC.md)

<a id="exercises"></a>

## 6. Phạm vi triển khai và tiêu chí nghiệm thu

### Sản phẩm cần hoàn thành

Một module Go riêng gồm `go.mod`, `solution.go` và `solution_test.go`. Không chép source của buổi trước vào module này. Các type lặp tên là chủ ý để từng lab có thể đọc và kiểm tra độc lập.

### Nội dung sẽ được hướng dẫn

Viết Device, Provider và Read. Từ chối ID rỗng, truyền context, giữ lỗi provider và kiểm tra ID/name của kết quả. Test provider trả đúng và trả nhầm ID.

Dùng nguyên bộ acceptance test trong worked example của [bài học](BAI-HOC.md). Theo dõi implementation cùng bộ test; không thay assertion chỉ để có kết quả xanh. Nếu muốn tự viết lại sau khi đọc, dùng cùng tiêu chí nghiệm thu.

### Cách theo dõi hướng dẫn

1. Liệt kê input, output và invariant: trường hợp nào phải thành công, trường hợp nào phải lỗi, dữ liệu hoặc tài nguyên nào không được dùng chung.
2. Tìm đúng ranh giới đang học. Hãy giữ HTTP, identity, cache và context ở đúng nơi thay vì cho một function làm tất cả.
3. Đọc phần “Từng bước giải” ở mục 7, rồi theo từng function để nối requirement với code. Không cần tự viết trước khi xem hướng dẫn.

### Tiêu chí nghiệm thu

Code dùng standard library, `go test -count=1 -race -timeout 30s ./...` thành công trong module lab và bạn giải thích được từng case test. Nếu môi trường không cho mở socket ở buổi 14, ghi đúng giới hạn môi trường; không tuyên bố đã chạy HTTP integration.

Viết thêm ba câu: ranh giới nào được kiểm tra, lỗi nào chưa được kiểm tra, cơ chế này ở file nào trong snapshot cuối. Integration map trong bài học giúp đối chiếu nhưng không có nghĩa lab là một patch trực tiếp của snapshot.

<a id="solutions"></a>

## 7. Hướng dẫn triển khai và code đầy đủ

Mở phần dưới để theo dõi cách triển khai, code và tests ngay trong buổi học. Tự làm lại là tùy chọn; bạn không cần giải bài trước khi xem hướng dẫn.

<details>
<summary>Mở hướng dẫn triển khai và code đầy đủ</summary>

<!-- BEGIN SOLUTIONS -->

### Từng bước giải

Bắt đầu từ function signature để biết use case thật sự cần gì. Viết fake bằng function trong test rồi thêm validation trước và sau Fetch. Không thêm server vì bài này kiểm tra ranh giới, không kiểm tra routing.

Đây là toàn bộ code của lab, không có file ẩn hoặc import từ source Maestro. Chép ba khối dưới vào một thư mục thực hành trống. Tên package của lab là `solution`; snapshot cuối dùng package `gateway` và được lắp riêng.

#### `go.mod`

```text
module example.com/learn/maestro-lab/001

go 1.25.0
```

#### `solution.go`

```go
package solution

import (
	"context"
	"errors"
)

type Device struct {
	ID   string
	Name string
}
type Provider interface {
	Fetch(context.Context, string) (Device, error)
}

var ErrInvalid = errors.New("invalid device")

func Read(ctx context.Context, p Provider, id string) (Device, error) {
	if id == "" || p == nil {
		return Device{}, ErrInvalid
	}
	d, err := p.Fetch(ctx, id)
	if err != nil {
		return Device{}, err
	}
	if d.ID != id || d.Name == "" {
		return Device{}, ErrInvalid
	}
	return d, nil
}
```

#### `solution_test.go`

```go
package solution

import (
	"context"
	"errors"
	"testing"
)

type providerFunc func(context.Context, string) (Device, error)

func (f providerFunc) Fetch(c context.Context, id string) (Device, error) { return f(c, id) }
func TestRead(t *testing.T) {
	p := providerFunc(func(_ context.Context, id string) (Device, error) { return Device{ID: id, Name: "Router"}, nil })
	d, e := Read(context.Background(), p, "x")
	if e != nil || d.Name != "Router" {
		t.Fatalf("%+v %v", d, e)
	}
	if _, e = Read(context.Background(), p, ""); !errors.Is(e, ErrInvalid) {
		t.Fatal(e)
	}
	wrong := providerFunc(func(context.Context, string) (Device, error) { return Device{ID: "other", Name: "Wrong"}, nil })
	if _, e = Read(context.Background(), wrong, "x"); !errors.Is(e, ErrInvalid) {
		t.Fatal(e)
	}
}
```

### Chạy và đối chiếu

Từ thư mục lab đã chép file, dùng Go 1.25 trở lên. Không cần tải dependencies ngoài standard library:

```sh
GOWORK=off GOTOOLCHAIN=local go test -count=1 -race -timeout 30s ./...
```

Kết quả mong đợi: package có trạng thái `ok`, không có assertion failure hoặc báo cáo data race. Không so chính xác thời lượng chạy vì nó thay đổi theo máy. `-race` yêu cầu toolchain hỗ trợ race detector trên nền tảng đang dùng; nếu không hỗ trợ, chạy lại không có flag và ghi rõ chưa kiểm chứng data race.

### Đưa kiến thức vào ứng dụng cuối

`domain.go` định nghĩa Device/Provider; `service.go` giữ Get và kiểm tra dữ liệu trước cache; `http.go` chỉ chuyển HTTP vào service. Read trong lab là phiên bản nhỏ để hiểu trách nhiệm, không phải hàm cần dán thêm vào snapshot.

Đọc [hướng dẫn lắp ghép](../../CHUAN-BI.md) trước khi chuyển lab thành thay đổi thật. Đừng nối các `solution.go` vào cùng package: chúng là các mô hình độc lập để làm lộ cơ chế, còn snapshot cuối đã hợp nhất các trách nhiệm một cách nhất quán.

<!-- END SOLUTIONS -->

</details>
