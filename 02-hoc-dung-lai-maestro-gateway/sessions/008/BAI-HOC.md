# Buổi 08 — AO và CloudCheck adapters: normalize mà không mất presence

> **Đặt bài này vào hệ thống:** [business/actors](../../hieu-he-thong/01-business.md) · [system context](../../hieu-he-thong/02-system-context.md) · [read flow](../../hieu-he-thong/03-read-flow.md) · [ownership và dữ liệu](../../hieu-he-thong/04-domain-data.md). Các bài này nối actor, kết quả nghiệp vụ và flow thực tế trước khi đi sâu kỹ thuật.

[Epic: E02 — Provider và độ tin cậy](../../epics/02-provider-va-do-tin-cay.md) · [Đề bài dự án](../../DE-BAI-DU-AN.md) · [Session trước](../007/BAI-HOC.md) · [Session tiếp](../009/BAI-HOC.md)

## 0. Từ requirement đến bước triển khai này

**Yêu cầu đang giải quyết:** Các tenant dùng AO/CloudCheck vẫn nhận dữ liệu đúng contract của lookup mẫu.

**Người hướng dẫn phân tích:** Ta đọc ý nghĩa field upstream trước khi map, đặc biệt missing, false và ID của kết quả.

**Quyết định và trade-off:** Map tự do từ JSON linh hoạt nhưng dễ mất presence; adapter typed có code nhiều hơn nhưng chỉ rõ validation/mapping. Lab normalize model nhỏ, không ép mọi API production theo nó.

**Plan của bước này:** Đọc fixture mỗi nguồn → tạo DTO phù hợp → map field/presence → kiểm ID và dữ liệu bắt buộc → trả domain/lỗi.

**Nghiệm thu và điều cần quan sát:** Nguồn thiếu field không biến thành giá trị giả; dữ liệu khác schema vẫn được xử lý theo policy rõ.

Bạn có thể đọc hướng dẫn và code ngay tại [mục 7](#solutions), cùng tests ở phần ví dụ. Mục 6 là phạm vi triển khai để theo dõi, không yêu cầu tự giải trước. Các quyết định mẫu ở đây phục vụ bản học; contract và chính sách production cần đối chiếu riêng.


> Session này thuộc chặng HTTP foundation 001–016. “Ứng dụng cuối” trong chặng này là snapshot HTTP; các tầng gRPC/xDS, identity/data và vận hành được học tiếp ở 017–040. Xem [lộ trình mở rộng](../../LO-TRINH-40-SESSION.md).

[Mục lục](../../README.md) · [Phạm vi triển khai](BAI-HOC.md#exercises) · [Hướng dẫn và code](BAI-HOC.md#solutions)

Thời lượng gợi ý: 75–110 phút. Đây là một focused implementation lab độc lập; module của buổi này không import file của buổi khác. Sau khi làm, dùng integration map để tìm cơ chế tương ứng trong gateway cuối.

## 1. Learning objectives

Bạn chuyển hai wire schema khác nhau về Device chung, giữ nil/false/true và từ chối enum lạ hoặc field bắt buộc bị thiếu. Bạn không để tên field upstream lan vào handler.

## 2. Fundamental concepts

AO và CloudCheck trong bài là hai HTTP fixtures có shape cố ý khác nhau. AO gửi id/name/online; CloudCheck gửi serial/label/state. Public contract không nên thay đổi theo tenant đang dùng provider nào, nên adapter chuyển cả hai về Device trước khi service hoặc HTTP layer sử dụng.

Normalization không chỉ đổi tên field. State up/down có ý nghĩa tương ứng true/false, còn field không có nghĩa là chưa biết. Nếu switch có default v=false rồi chấp nhận mọi chuỗi lạ, upstream thêm trạng thái mới có thể bị diễn giải sai là offline. Bài học chọn reject unknown enum để không xuất bản dữ liệu sai nghĩa.

JSON unmarshal vào bool thường làm missing và false cùng thành false. Pointer giữ được presence nhưng vẫn cần required-field validation cho ID/name. Kiểm tra đúng device ID yêu cầu còn thuộc service vì decoder không biết caller đang đọc ID nào; adapter và use case cùng kiểm tra các invariant mà mỗi bên có đủ context.

Tên AO/CloudCheck ở đây chỉ mô tả vai trò upstream trong bài học. Schema fixture là bản giáo dục tối giản; không được dùng như tài liệu API chính thức của provider production.

## 3. Mental model

Adapter là người dịch hai mẫu phiếu khác nhau về một mẫu nội bộ. Ô trống phải vẫn là ô trống; không được tự đánh dấu “offline” chỉ để đủ giá trị.

## 4. Worked examples

Đoạn dưới là file `solution_test.go` đầy đủ, chạy cùng implementation của buổi này trong [lời giải](BAI-HOC.md#solutions). Đọc input và điều kiện lỗi cùng implementation để thấy từng yêu cầu được kiểm chứng thế nào. Đây cũng là bộ acceptance test cho bài tập; không cần tài khoản provider hoặc repository source.

```go
package solution

import "testing"

func TestNormalization(t *testing.T) {
	cases := []struct {
		schema, raw   string
		known, online bool
	}{{"ao", `{"id":"x","name":"A","online":false}`, true, false}, {"cc", `{"serial":"x","label":"C","state":"up"}`, true, true}, {"cc", `{"serial":"x","label":"C"}`, false, false}}
	for _, c := range cases {
		d, e := Decode(c.schema, []byte(c.raw))
		if e != nil || d.ID != "x" {
			t.Fatal(d, e)
		}
		if (d.Online != nil) != c.known {
			t.Fatal("presence lost")
		}
		if c.known && *d.Online != c.online {
			t.Fatal("wrong online")
		}
	}
	if _, e := Decode("cc", []byte(`{"serial":"x","label":"C","state":"maybe"}`)); e == nil {
		t.Fatal("unknown enum accepted")
	}
	if _, e := Decode("ao", []byte(`{"id":"x"}`)); e == nil {
		t.Fatal("missing name accepted")
	}
}
```

Mỗi nhánh test thay đổi một điều kiện ở ranh giới đang học. `t.Fatal` làm test thất bại ngay nếu invariant bị vi phạm; không chỉ in log rồi vẫn báo pass. Phần giải thích cơ chế phía trên cho biết vì sao output đó đúng. Hãy đổi một input sau khi chạy thành công để chứng minh bạn hiểu điều kiện đang bảo vệ.

## 5. Why & Trade-offs

Reject dữ liệu lạ làm lỗi xuất hiện rõ nhưng có thể giảm availability nếu provider bổ sung enum mới. Muốn chấp nhận unknown cần domain model có trạng thái unknown tường minh và contract thống nhất; không nên âm thầm map sang false.

### Integration map vào gateway cuối

`HTTPProvider.decode` trong `provider.go` normalize hai schema. `domain.go` giữ Online *bool. Fixtures trong `cmd/fixtures/main.go` cố ý để CloudCheck thiếu state nhằm kiểm tra unknown.

[Buổi trước](../007/BAI-HOC.md) · [Buổi sau](../009/BAI-HOC.md)

<a id="exercises"></a>

## 6. Phạm vi triển khai và tiêu chí nghiệm thu

### Sản phẩm cần hoàn thành

Một module Go riêng gồm `go.mod`, `solution.go` và `solution_test.go`. Không chép source của buổi trước vào module này. Các type lặp tên là chủ ý để từng lab có thể đọc và kiểm tra độc lập.

### Nội dung sẽ được hướng dẫn

Viết Decode cho ao/cc. Test AO false, CC up, CC missing state, CC enum lạ và missing name. Không dùng map[string]any ở phần nghiệp vụ.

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

Tạo wire struct riêng trong từng nhánh schema. Map required fields, rồi xử lý presence và enum. Validation cuối giữ lỗi trước khi dữ liệu đi vào cache.

Đây là toàn bộ code của lab, không có file ẩn hoặc import từ source Maestro. Chép ba khối dưới vào một thư mục thực hành trống. Tên package của lab là `solution`; snapshot cuối dùng package `gateway` và được lắp riêng.

#### `go.mod`

```text
module example.com/learn/maestro-lab/008

go 1.25.0
```

#### `solution.go`

```go
package solution

import (
	"encoding/json"
	"errors"
)

type Device struct {
	ID, Name string
	Online   *bool
}

func Decode(schema string, raw []byte) (Device, error) {
	var d Device
	switch schema {
	case "ao":
		var w struct {
			ID     string `json:"id"`
			Name   string `json:"name"`
			Online *bool  `json:"online"`
		}
		if e := json.Unmarshal(raw, &w); e != nil {
			return d, e
		}
		d = Device{w.ID, w.Name, w.Online}
	case "cc":
		var w struct {
			Serial string  `json:"serial"`
			Label  string  `json:"label"`
			State  *string `json:"state"`
		}
		if e := json.Unmarshal(raw, &w); e != nil {
			return d, e
		}
		d = Device{ID: w.Serial, Name: w.Label}
		if w.State != nil {
			v := false
			switch *w.State {
			case "up":
				v = true
			case "down":
			default:
				return Device{}, errors.New("unknown cc state")
			}
			d.Online = &v
		}
	default:
		return Device{}, errors.New("unsupported schema")
	}
	if d.ID == "" || d.Name == "" {
		return Device{}, errors.New("missing field")
	}
	return d, nil
}
```

#### `solution_test.go`

```go
package solution

import "testing"

func TestNormalization(t *testing.T) {
	cases := []struct {
		schema, raw   string
		known, online bool
	}{{"ao", `{"id":"x","name":"A","online":false}`, true, false}, {"cc", `{"serial":"x","label":"C","state":"up"}`, true, true}, {"cc", `{"serial":"x","label":"C"}`, false, false}}
	for _, c := range cases {
		d, e := Decode(c.schema, []byte(c.raw))
		if e != nil || d.ID != "x" {
			t.Fatal(d, e)
		}
		if (d.Online != nil) != c.known {
			t.Fatal("presence lost")
		}
		if c.known && *d.Online != c.online {
			t.Fatal("wrong online")
		}
	}
	if _, e := Decode("cc", []byte(`{"serial":"x","label":"C","state":"maybe"}`)); e == nil {
		t.Fatal("unknown enum accepted")
	}
	if _, e := Decode("ao", []byte(`{"id":"x"}`)); e == nil {
		t.Fatal("missing name accepted")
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

`HTTPProvider.decode` trong `provider.go` normalize hai schema. `domain.go` giữ Online *bool. Fixtures trong `cmd/fixtures/main.go` cố ý để CloudCheck thiếu state nhằm kiểm tra unknown.

Đọc [hướng dẫn lắp ghép](../../CHUAN-BI.md) trước khi chuyển lab thành thay đổi thật. Đừng nối các `solution.go` vào cùng package: chúng là các mô hình độc lập để làm lộ cơ chế, còn snapshot cuối đã hợp nhất các trách nhiệm một cách nhất quán.

<!-- END SOLUTIONS -->

</details>
