# Buổi 03 — Provider port và fake để thử nghiệp vụ không cần mạng

> **Đặt bài này vào hệ thống:** [business/actors](../../hieu-he-thong/01-business.md) · [system context](../../hieu-he-thong/02-system-context.md) · [read flow](../../hieu-he-thong/03-read-flow.md) · [ownership và dữ liệu](../../hieu-he-thong/04-domain-data.md). Các bài này nối actor, kết quả nghiệp vụ và flow thực tế trước khi đi sâu kỹ thuật.

[Epic: E01 — Tra cứu đúng thiết bị](../../epics/01-tra-cuu-thiet-bi.md) · [Đề bài dự án](../../DE-BAI-DU-AN.md) · [Session trước](../002/BAI-HOC.md) · [Session tiếp](../004/BAI-HOC.md)

## 0. Từ requirement đến bước triển khai này

**Yêu cầu đang giải quyết:** Có thể thay nguồn lấy device và thử lỗi mà không cần AO thật.

**Người hướng dẫn phân tích:** Use case chỉ cần hành vi Fetch; URL, token và JSON provider không phải dữ kiện để quyết định đúng device.

**Quyết định và trade-off:** Fake qua interface giúp test nhanh nhưng không chứng minh serialization hay network. Ta dùng fake ở boundary nghiệp vụ, để HTTP tests ở bài sau.

**Plan của bước này:** Liệt kê input/output của Fetch → định nghĩa interface nhỏ → tạo fake có dữ liệu/lỗi → truyền context → nối vào use case.

**Nghiệm thu và điều cần quan sát:** Test kiểm dữ liệu, lỗi và cancellation; fake pass chưa có nghĩa adapter AO chạy đúng.

Bạn có thể đọc hướng dẫn và code ngay tại [mục 7](#solutions), cùng tests ở phần ví dụ. Mục 6 là phạm vi triển khai để theo dõi, không yêu cầu tự giải trước. Các quyết định mẫu ở đây phục vụ bản học; contract và chính sách production cần đối chiếu riêng.


> Session này thuộc chặng HTTP foundation 001–016. “Ứng dụng cuối” trong chặng này là snapshot HTTP; các tầng gRPC/xDS, identity/data và vận hành được học tiếp ở 017–040. Xem [lộ trình mở rộng](../../LO-TRINH-40-SESSION.md).

[Mục lục](../../README.md) · [Phạm vi triển khai](BAI-HOC.md#exercises) · [Hướng dẫn và code](BAI-HOC.md#solutions)

Thời lượng gợi ý: 75–110 phút. Đây là một focused implementation lab độc lập; module của buổi này không import file của buổi khác. Sau khi làm, dùng integration map để tìm cơ chế tương ứng trong gateway cuối.

## 1. Learning objectives

Bạn viết Provider interface nhỏ do consumer cần, dùng fake có dữ liệu/lỗi và kiểm tra cancellation. Bạn phân biệt fake với mock HTTP server và biết khi nào chưa cần socket.

## 2. Fundamental concepts

Port là ranh giới hành vi mà application yêu cầu từ phần bên ngoài. Provider.Fetch nhận context và device ID, trả domain Device hoặc error. Interface không chứa chi tiết như URL, HTTP status hay tên field CloudCheck, vì những thứ đó thuộc adapter.

FakeProvider là implementation nhỏ có hành vi thật ở mức đơn giản: tra map, trả not found hoặc lỗi được cấu hình. Nó không mô phỏng đầy đủ upstream và không kiểm tra serialization. Nhờ không có mạng, test chạy nhanh và input rõ ràng. Khi cần kiểm tra path/header/body/timeout của adapter, ta sẽ dùng HTTP boundary test thay vì bắt fake đảm nhiệm mọi chuyện.

Context truyền deadline và cancellation, không mang tham số nghiệp vụ tùy tiện. Fake kiểm tra ctx.Err trước khi làm việc để case đã hủy được xác định. Provider thật phải gắn context vào request; đặt context trong signature nhưng không dùng là chưa thực hiện contract.

Interface nhỏ giúp dễ thay bằng AO, CloudCheck hoặc fake. Không tạo interface cho mọi struct theo thói quen: nó hữu ích ở nơi cần thay implementation hoặc cô lập side effect để test.

## 3. Mental model

Port là lời hứa “tôi cần tìm device theo ID”, fake là một cuốn sổ tra thử lời hứa ấy. Nó không cần đóng vai cả hệ thống upstream để giúp bạn kiểm chứng service.

## 4. Worked examples

Đoạn dưới là file `solution_test.go` đầy đủ, chạy cùng implementation của buổi này trong [lời giải](BAI-HOC.md#solutions). Đọc input và điều kiện lỗi cùng implementation để thấy từng yêu cầu được kiểm chứng thế nào. Đây cũng là bộ acceptance test cho bài tập; không cần tài khoản provider hoặc repository source.

```go
package solution

import (
	"context"
	"errors"
	"testing"
)

func TestFake(t *testing.T) {
	p := FakeProvider{Devices: map[string]Device{"x": {ID: "x", Name: "AO device"}}}
	name, e := DisplayName(context.Background(), p, "x")
	if e != nil || name != "AO device" {
		t.Fatal(name, e)
	}
	if _, e = p.Fetch(context.Background(), "missing"); !errors.Is(e, ErrNotFound) {
		t.Fatal(e)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, e = p.Fetch(ctx, "x"); !errors.Is(e, context.Canceled) {
		t.Fatal(e)
	}
	failure := errors.New("upstream")
	p.Failure = failure
	if _, e = p.Fetch(context.Background(), "x"); !errors.Is(e, failure) {
		t.Fatal(e)
	}
}
```

Mỗi nhánh test thay đổi một điều kiện ở ranh giới đang học. `t.Fatal` làm test thất bại ngay nếu invariant bị vi phạm; không chỉ in log rồi vẫn báo pass. Phần giải thích cơ chế phía trên cho biết vì sao output đó đúng. Hãy đổi một input sau khi chạy thành công để chứng minh bạn hiểu điều kiện đang bảo vệ.

## 5. Why & Trade-offs

Fake không phát hiện lỗi decode, giới hạn body hay connection cleanup. Đừng dùng test fake để tuyên bố HTTP adapter đã đúng. Trong lab, map và Failure được cấu hình trước khi dùng; chưa hỗ trợ thay đổi đồng thời từ nhiều goroutine.

### Integration map vào gateway cuối

Provider trong `domain.go` là port; fake trong tests của snapshot giúp thử `Service.Get` không cần HTTP. NewHTTPProvider ở `provider.go` là implementation mạng của cùng port.

[Buổi trước](../002/BAI-HOC.md) · [Buổi sau](../004/BAI-HOC.md)

<a id="exercises"></a>

## 6. Phạm vi triển khai và tiêu chí nghiệm thu

### Sản phẩm cần hoàn thành

Một module Go riêng gồm `go.mod`, `solution.go` và `solution_test.go`. Không chép source của buổi trước vào module này. Các type lặp tên là chủ ý để từng lab có thể đọc và kiểm tra độc lập.

### Nội dung sẽ được hướng dẫn

Viết Provider, FakeProvider và DisplayName. Kiểm tra success, missing, lỗi được truyền nguyên và context đã canceled. Không dùng time.Sleep để tạo lỗi cancellation.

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

Tạo dữ liệu map nhỏ, kiểm tra context trước, rồi tìm ID. Tách lỗi not found có identity để test bằng errors.Is. Chỉ sau khi các case nghiệp vụ rõ ràng mới chuyển sang adapter mạng.

Đây là toàn bộ code của lab, không có file ẩn hoặc import từ source Maestro. Chép ba khối dưới vào một thư mục thực hành trống. Tên package của lab là `solution`; snapshot cuối dùng package `gateway` và được lắp riêng.

#### `go.mod`

```text
module example.com/learn/maestro-lab/003

go 1.25.0
```

#### `solution.go`

```go
package solution

import (
	"context"
	"errors"
)

type Device struct{ ID, Name string }
type Provider interface {
	Fetch(context.Context, string) (Device, error)
}
type FakeProvider struct {
	Devices map[string]Device
	Failure error
}

var ErrNotFound = errors.New("not found")

func (f FakeProvider) Fetch(ctx context.Context, id string) (Device, error) {
	if e := ctx.Err(); e != nil {
		return Device{}, e
	}
	if f.Failure != nil {
		return Device{}, f.Failure
	}
	d, ok := f.Devices[id]
	if !ok {
		return Device{}, ErrNotFound
	}
	return d, nil
}
func DisplayName(ctx context.Context, p Provider, id string) (string, error) {
	d, e := p.Fetch(ctx, id)
	return d.Name, e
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

func TestFake(t *testing.T) {
	p := FakeProvider{Devices: map[string]Device{"x": {ID: "x", Name: "AO device"}}}
	name, e := DisplayName(context.Background(), p, "x")
	if e != nil || name != "AO device" {
		t.Fatal(name, e)
	}
	if _, e = p.Fetch(context.Background(), "missing"); !errors.Is(e, ErrNotFound) {
		t.Fatal(e)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, e = p.Fetch(ctx, "x"); !errors.Is(e, context.Canceled) {
		t.Fatal(e)
	}
	failure := errors.New("upstream")
	p.Failure = failure
	if _, e = p.Fetch(context.Background(), "x"); !errors.Is(e, failure) {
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

Provider trong `domain.go` là port; fake trong tests của snapshot giúp thử `Service.Get` không cần HTTP. NewHTTPProvider ở `provider.go` là implementation mạng của cùng port.

Đọc [hướng dẫn lắp ghép](../../CHUAN-BI.md) trước khi chuyển lab thành thay đổi thật. Đừng nối các `solution.go` vào cùng package: chúng là các mô hình độc lập để làm lộ cơ chế, còn snapshot cuối đã hợp nhất các trách nhiệm một cách nhất quán.

<!-- END SOLUTIONS -->

</details>
