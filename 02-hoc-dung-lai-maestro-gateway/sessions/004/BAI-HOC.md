# Buổi 04 — Tenant registry và định tuyến không trộn dữ liệu khách hàng

> **Đặt bài này vào hệ thống:** [business/actors](../../hieu-he-thong/01-business.md) · [system context](../../hieu-he-thong/02-system-context.md) · [read flow](../../hieu-he-thong/03-read-flow.md) · [ownership và dữ liệu](../../hieu-he-thong/04-domain-data.md). Các bài này nối actor, kết quả nghiệp vụ và flow thực tế trước khi đi sâu kỹ thuật.

[Epic: E01 — Tra cứu đúng thiết bị](../../epics/01-tra-cuu-thiet-bi.md) · [Đề bài dự án](../../DE-BAI-DU-AN.md) · [Session trước](../003/BAI-HOC.md) · [Session tiếp](../005/BAI-HOC.md)

## 0. Từ requirement đến bước triển khai này

**Yêu cầu đang giải quyết:** Hai tổ chức có cùng device ID vẫn phải nhận đúng dữ liệu của mình.

**Người hướng dẫn phân tích:** ID chỉ có nghĩa trong scope. Ta cần một nơi sở hữu cấu hình tenant và chọn provider theo identity đã tin cậy.

**Quyết định và trade-off:** Switch tenant ở từng handler dễ bắt đầu nhưng phân tán mapping; registry thêm một dependency và validation nhưng tập trung cấu hình. Lab chọn registry nhỏ.

**Plan của bước này:** Chốt mapping → validate/copy cấu hình → resolve tenant/provider → gọi lookup → kiểm hai tenant cùng ID.

**Nghiệm thu và điều cần quan sát:** Tenant thiếu/không tồn tại bị từ chối; sửa map bên ngoài không âm thầm đổi registry.

Bạn có thể đọc hướng dẫn và code ngay tại [mục 7](#solutions), cùng tests ở phần ví dụ. Mục 6 là phạm vi triển khai để theo dõi, không yêu cầu tự giải trước. Các quyết định mẫu ở đây phục vụ bản học; contract và chính sách production cần đối chiếu riêng.


> Session này thuộc chặng HTTP foundation 001–016. “Ứng dụng cuối” trong chặng này là snapshot HTTP; các tầng gRPC/xDS, identity/data và vận hành được học tiếp ở 017–040. Xem [lộ trình mở rộng](../../LO-TRINH-40-SESSION.md).

[Mục lục](../../README.md) · [Phạm vi triển khai](BAI-HOC.md#exercises) · [Hướng dẫn và code](BAI-HOC.md#solutions)

Thời lượng gợi ý: 75–110 phút. Đây là một focused implementation lab độc lập; module của buổi này không import file của buổi khác. Sau khi làm, dùng integration map để tìm cơ chế tương ứng trong gateway cuối.

## 1. Learning objectives

Bạn xây registry tenant→provider, copy cấu hình đầu vào và route hai tenant cùng device ID tới upstream khác nhau. Bạn không chọn tenant từ một header chưa được xác minh.

## 2. Fundamental concepts

Tenant là phạm vi sở hữu dữ liệu, không chỉ là một nhãn để chọn màu giao diện. Hai tenant có thể cùng gọi device x nhưng nói về hai thiết bị khác nhau. Registry ánh xạ tenant đã xác định sang ProviderID và Provider. ProviderID phân biệt account hoặc cấu hình upstream ngay cả khi cùng loại AO.

Constructor kiểm tra registry không rỗng, tenant ID không rỗng và provider tồn tại. Nó copy map đầu vào để code ngoài không xóa tenant khi service đang chạy. Copy map không deep-copy provider vì provider được dùng như dependency có vòng đời rõ; không nên tự sao chép http.Client hoặc mutex bên trong nó.

Get nhận tenantID như một tham số đã vượt qua trust boundary. Lab này chỉ kiểm tra routing; nó không xác thực người dùng. Ở buổi 6, IdentityResolver mới quyết định tenant nào người gọi được đại diện. Nếu nhận trực tiếp X-Tenant-ID từ client rồi route, một client có thể tự chuyển phạm vi dữ liệu.

Tenant không tìm thấy trả lỗi rõ ràng và không gọi provider mặc định. Tự fallback sang tenant đầu tiên sẽ biến một lỗi cấu hình hoặc quyền truy cập thành khả năng đọc nhầm dữ liệu.

## 3. Mental model

Registry giống danh bạ đã duyệt: mã khách hàng dẫn đến đúng kho và account. Không ai ở quầy được tự viết một tên khách khác lên phiếu rồi coi đó là bằng chứng quyền truy cập.

## 4. Worked examples

Đoạn dưới là file `solution_test.go` đầy đủ, chạy cùng implementation của buổi này trong [lời giải](BAI-HOC.md#solutions). Đọc input và điều kiện lỗi cùng implementation để thấy từng yêu cầu được kiểm chứng thế nào. Đây cũng là bộ acceptance test cho bài tập; không cần tài khoản provider hoặc repository source.

```go
package solution

import (
	"context"
	"errors"
	"testing"
)

type named string

func (p named) Fetch(_ context.Context, id string) (Device, error) {
	return Device{ID: id, Name: string(p)}, nil
}
func TestRouting(t *testing.T) {
	input := map[string]Tenant{"a": {ProviderID: "ao", Provider: named("AO")}, "b": {ProviderID: "cc", Provider: named("CC")}}
	r, e := NewRegistry(input)
	if e != nil {
		t.Fatal(e)
	}
	delete(input, "a")
	a, e := r.Get(context.Background(), "a", "same")
	if e != nil || a.Name != "AO" {
		t.Fatal(a, e)
	}
	b, e := r.Get(context.Background(), "b", "same")
	if e != nil || b.Name != "CC" {
		t.Fatal(b, e)
	}
	if _, e = r.Get(context.Background(), "unknown", "same"); !errors.Is(e, ErrUnknownTenant) {
		t.Fatal(e)
	}
}
```

Mỗi nhánh test thay đổi một điều kiện ở ranh giới đang học. `t.Fatal` làm test thất bại ngay nếu invariant bị vi phạm; không chỉ in log rồi vẫn báo pass. Phần giải thích cơ chế phía trên cho biết vì sao output đó đúng. Hãy đổi một input sau khi chạy thành công để chứng minh bạn hiểu điều kiện đang bảo vệ.

## 5. Why & Trade-offs

Registry immutable sau startup đơn giản và tránh race. Hot reload tenant cần version cấu hình, thay snapshot atomically và nghĩ lại cache key/invalidation. Bản học chưa hỗ trợ dynamic tenant onboarding hoặc policy từng resource.

### Integration map vào gateway cuối

`domain.go` có Tenant; `NewService` trong `service.go` copy map tenants. Key cache của snapshot thêm cả tenant/provider/device; registry đúng mà cache key sai vẫn có thể làm lộ dữ liệu.

[Buổi trước](../003/BAI-HOC.md) · [Buổi sau](../005/BAI-HOC.md)

<a id="exercises"></a>

## 6. Phạm vi triển khai và tiêu chí nghiệm thu

### Sản phẩm cần hoàn thành

Một module Go riêng gồm `go.mod`, `solution.go` và `solution_test.go`. Không chép source của buổi trước vào module này. Các type lặp tên là chủ ý để từng lab có thể đọc và kiểm tra độc lập.

### Nội dung sẽ được hướng dẫn

Tạo Tenant, Registry và NewRegistry. Copy input map; route a sang AO, b sang CC. Dùng cùng ID để kiểm tra isolation; unknown tenant phải lỗi và không fallback.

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

Viết validation constructor trước. Trong Get chỉ lookup tenant rồi gọi port; không nhét HTTP status vào registry. Test xóa input map sau constructor để chứng minh ownership cấu hình.

Đây là toàn bộ code của lab, không có file ẩn hoặc import từ source Maestro. Chép ba khối dưới vào một thư mục thực hành trống. Tên package của lab là `solution`; snapshot cuối dùng package `gateway` và được lắp riêng.

#### `go.mod`

```text
module example.com/learn/maestro-lab/004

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
type Tenant struct {
	ProviderID string
	Provider   Provider
}
type Registry struct{ tenants map[string]Tenant }

var ErrUnknownTenant = errors.New("unknown tenant")

func NewRegistry(input map[string]Tenant) (*Registry, error) {
	if len(input) == 0 {
		return nil, errors.New("empty registry")
	}
	out := make(map[string]Tenant, len(input))
	for id, t := range input {
		if id == "" || t.ProviderID == "" || t.Provider == nil {
			return nil, errors.New("invalid tenant")
		}
		out[id] = t
	}
	return &Registry{tenants: out}, nil
}
func (r *Registry) Get(ctx context.Context, tenant, id string) (Device, error) {
	t, ok := r.tenants[tenant]
	if !ok {
		return Device{}, ErrUnknownTenant
	}
	return t.Provider.Fetch(ctx, id)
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

type named string

func (p named) Fetch(_ context.Context, id string) (Device, error) {
	return Device{ID: id, Name: string(p)}, nil
}
func TestRouting(t *testing.T) {
	input := map[string]Tenant{"a": {ProviderID: "ao", Provider: named("AO")}, "b": {ProviderID: "cc", Provider: named("CC")}}
	r, e := NewRegistry(input)
	if e != nil {
		t.Fatal(e)
	}
	delete(input, "a")
	a, e := r.Get(context.Background(), "a", "same")
	if e != nil || a.Name != "AO" {
		t.Fatal(a, e)
	}
	b, e := r.Get(context.Background(), "b", "same")
	if e != nil || b.Name != "CC" {
		t.Fatal(b, e)
	}
	if _, e = r.Get(context.Background(), "unknown", "same"); !errors.Is(e, ErrUnknownTenant) {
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

`domain.go` có Tenant; `NewService` trong `service.go` copy map tenants. Key cache của snapshot thêm cả tenant/provider/device; registry đúng mà cache key sai vẫn có thể làm lộ dữ liệu.

Đọc [hướng dẫn lắp ghép](../../CHUAN-BI.md) trước khi chuyển lab thành thay đổi thật. Đừng nối các `solution.go` vào cùng package: chúng là các mô hình độc lập để làm lộ cơ chế, còn snapshot cuối đã hợp nhất các trách nhiệm một cách nhất quán.

<!-- END SOLUTIONS -->

</details>
