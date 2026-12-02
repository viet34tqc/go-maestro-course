# Buổi 02 — Go module, domain model và ý nghĩa của field chưa biết

> **Đặt bài này vào hệ thống:** [business/actors](../../hieu-he-thong/01-business.md) · [system context](../../hieu-he-thong/02-system-context.md) · [read flow](../../hieu-he-thong/03-read-flow.md) · [ownership và dữ liệu](../../hieu-he-thong/04-domain-data.md). Các bài này nối actor, kết quả nghiệp vụ và flow thực tế trước khi đi sâu kỹ thuật.

[Epic: E01 — Tra cứu đúng thiết bị](../../epics/01-tra-cuu-thiet-bi.md) · [Đề bài dự án](../../DE-BAI-DU-AN.md) · [Session trước](../001/BAI-HOC.md) · [Session tiếp](../003/BAI-HOC.md)

## 0. Từ requirement đến bước triển khai này

**Yêu cầu đang giải quyết:** Thông tin trạng thái không được làm nhân viên tưởng thiết bị offline khi nguồn chưa biết.

**Người hướng dẫn phân tích:** Ta phân biệt ý nghĩa field trước khi chọn type; đồng thời xét ai có quyền sửa dữ liệu đã trả.

**Quyết định và trade-off:** Bool đơn giản nhưng mất trạng thái unknown. Pointer/optional giữ presence, đổi lại phải kiểm nil và ownership khi copy; bản học dùng pointer.

**Plan của bước này:** Tạo module/type → biểu diễn unknown và false → định nghĩa lỗi có identity → clone dữ liệu cần tách → theo dõi JSON và tests.

**Nghiệm thu và điều cần quan sát:** Unknown ra null, false vẫn là false; sửa bản clone không đổi dữ liệu gốc.

Bạn có thể đọc hướng dẫn và code ngay tại [mục 7](#solutions), cùng tests ở phần ví dụ. Mục 6 là phạm vi triển khai để theo dõi, không yêu cầu tự giải trước. Các quyết định mẫu ở đây phục vụ bản học; contract và chính sách production cần đối chiếu riêng.


> Session này thuộc chặng HTTP foundation 001–016. “Ứng dụng cuối” trong chặng này là snapshot HTTP; các tầng gRPC/xDS, identity/data và vận hành được học tiếp ở 017–040. Xem [lộ trình mở rộng](../../LO-TRINH-40-SESSION.md).

[Mục lục](../../README.md) · [Phạm vi triển khai](BAI-HOC.md#exercises) · [Hướng dẫn và code](BAI-HOC.md#solutions)

Thời lượng gợi ý: 75–110 phút. Đây là một focused implementation lab độc lập; module của buổi này không import file của buổi khác. Sau khi làm, dùng integration map để tìm cơ chế tương ứng trong gateway cuối.

## 1. Learning objectives

Bạn tạo một module Go độc lập, mô tả Device và lỗi có identity. Bạn giữ được ba trạng thái online=true, online=false và chưa biết; clone pointer để caller không sửa dữ liệu dùng chung.

## 2. Fundamental concepts

Module là đơn vị định danh import và phiên bản của Go. Lab chỉ dùng standard library nên go.mod không cần dependencies và không cần go.sum. Package solution gom bài thực hành nhỏ; package gateway trong snapshot cuối là một ứng dụng khác, không phải nơi nối thẳng 16 lab cùng tên.

Một bool chỉ có true/false. Upstream có thể chưa biết trạng thái online hoặc không trả field; biến nó thành false sẽ nói sai rằng thiết bị offline. Domain dùng *bool: nil giữ ý nghĩa chưa biết, pointer tới false giữ ý nghĩa đã biết là offline. JSON của bản học vẫn có field online với giá trị null khi chưa biết, để contract rõ ràng.

Copy struct không copy dữ liệu phía sau pointer. Hai Device có thể trỏ cùng một bool, khiến caller đổi kết quả trả về và vô tình sửa cache. Clone tạo một bool mới khi cần, vẫn giữ nil. Cách này là defensive copy ở ranh giới ownership, không phải yêu cầu sao chép mọi dữ liệu ở mọi function.

ErrInvalid là một sentinel error. fmt.Errorf với %w thêm ngữ cảnh mà errors.Is vẫn nhận ra loại lỗi. Không so sánh error bằng chuỗi vì message có thể đổi khi thêm chi tiết chẩn đoán.

## 3. Mental model

Nil là ô còn để trống trong hồ sơ; false là ô đã được đánh dấu “không”. Sao chép hồ sơ mà vẫn dùng chung một tờ ghi chú khiến người sau sửa cả bản gốc; clone tách tờ ghi chú đó.

## 4. Worked examples

Đoạn dưới là file `solution_test.go` đầy đủ, chạy cùng implementation của buổi này trong [lời giải](BAI-HOC.md#solutions). Đọc input và điều kiện lỗi cùng implementation để thấy từng yêu cầu được kiểm chứng thế nào. Đây cũng là bộ acceptance test cho bài tập; không cần tài khoản provider hoặc repository source.

```go
package solution

import (
	"encoding/json"
	"errors"
	"testing"
)

func TestPresenceAndCopy(t *testing.T) {
	offline := false
	d, e := NewDevice("x", "Router", &offline)
	if e != nil {
		t.Fatal(e)
	}
	copy := Clone(d)
	*copy.Online = true
	if *d.Online {
		t.Fatal("pointer shared")
	}
	unknown, e := NewDevice("y", "Unknown", nil)
	if e != nil || unknown.Online != nil {
		t.Fatal("unknown lost")
	}
	raw, e := json.Marshal(unknown)
	if e != nil || string(raw) != `{"id":"y","displayName":"Unknown","online":null}` {
		t.Fatalf("%s %v", raw, e)
	}
	if _, e = NewDevice("", "Bad", nil); !errors.Is(e, ErrInvalid) {
		t.Fatal(e)
	}
}
```

Mỗi nhánh test thay đổi một điều kiện ở ranh giới đang học. `t.Fatal` làm test thất bại ngay nếu invariant bị vi phạm; không chỉ in log rồi vẫn báo pass. Phần giải thích cơ chế phía trên cho biết vì sao output đó đúng. Hãy đổi một input sau khi chạy thành công để chứng minh bạn hiểu điều kiện đang bảo vệ.

## 5. Why & Trade-offs

Pointer truyền presence tốt nhưng cần cẩn thận khi copy và so sánh. Một type Optional riêng có thể rõ hơn khi model lớn. Bản học không có mọi biến thể schema upstream; dùng type vừa đủ để không đánh mất thông tin quan trọng.

### Integration map vào gateway cuối

`domain.go` có Device, clone và các sentinel error. Constructor NewDevice của lab minh họa validation; snapshot đặt phần validation cần ID khớp yêu cầu trong service/provider. Không tự thêm field tenant vào public Device nếu contract không yêu cầu.

[Buổi trước](../001/BAI-HOC.md) · [Buổi sau](../003/BAI-HOC.md)

<a id="exercises"></a>

## 6. Phạm vi triển khai và tiêu chí nghiệm thu

### Sản phẩm cần hoàn thành

Một module Go riêng gồm `go.mod`, `solution.go` và `solution_test.go`. Không chép source của buổi trước vào module này. Các type lặp tên là chủ ý để từng lab có thể đọc và kiểm tra độc lập.

### Nội dung sẽ được hướng dẫn

Tạo go.mod, Device, NewDevice, Clone và ErrInvalid. Test unknown ra JSON null, false không bị biến mất và sửa bản clone không làm đổi bản gốc.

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

Định nghĩa contract JSON trước; sau đó kiểm tra required field và clone Online tại constructor. Test pointer bằng cách sửa bản trả về chứ không chỉ so địa chỉ.

Đây là toàn bộ code của lab, không có file ẩn hoặc import từ source Maestro. Chép ba khối dưới vào một thư mục thực hành trống. Tên package của lab là `solution`; snapshot cuối dùng package `gateway` và được lắp riêng.

#### `go.mod`

```text
module example.com/learn/maestro-lab/002

go 1.25.0
```

#### `solution.go`

```go
package solution

import (
	"errors"
	"fmt"
	"strings"
)

var ErrInvalid = errors.New("invalid device")

type Device struct {
	ID     string `json:"id"`
	Name   string `json:"displayName"`
	Online *bool  `json:"online"`
}

func NewDevice(id, name string, online *bool) (Device, error) {
	if strings.TrimSpace(id) == "" || strings.TrimSpace(name) == "" {
		return Device{}, fmt.Errorf("required field: %w", ErrInvalid)
	}
	return Clone(Device{ID: id, Name: name, Online: online}), nil
}
func Clone(d Device) Device {
	if d.Online != nil {
		v := *d.Online
		d.Online = &v
	}
	return d
}
```

#### `solution_test.go`

```go
package solution

import (
	"encoding/json"
	"errors"
	"testing"
)

func TestPresenceAndCopy(t *testing.T) {
	offline := false
	d, e := NewDevice("x", "Router", &offline)
	if e != nil {
		t.Fatal(e)
	}
	copy := Clone(d)
	*copy.Online = true
	if *d.Online {
		t.Fatal("pointer shared")
	}
	unknown, e := NewDevice("y", "Unknown", nil)
	if e != nil || unknown.Online != nil {
		t.Fatal("unknown lost")
	}
	raw, e := json.Marshal(unknown)
	if e != nil || string(raw) != `{"id":"y","displayName":"Unknown","online":null}` {
		t.Fatalf("%s %v", raw, e)
	}
	if _, e = NewDevice("", "Bad", nil); !errors.Is(e, ErrInvalid) {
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

`domain.go` có Device, clone và các sentinel error. Constructor NewDevice của lab minh họa validation; snapshot đặt phần validation cần ID khớp yêu cầu trong service/provider. Không tự thêm field tenant vào public Device nếu contract không yêu cầu.

Đọc [hướng dẫn lắp ghép](../../CHUAN-BI.md) trước khi chuyển lab thành thay đổi thật. Đừng nối các `solution.go` vào cùng package: chúng là các mô hình độc lập để làm lộ cơ chế, còn snapshot cuối đã hợp nhất các trách nhiệm một cách nhất quán.

<!-- END SOLUTIONS -->

</details>
