# Buổi 10 — Typed configuration và composition root

> **Đặt bài này vào hệ thống:** [business/actors](../../hieu-he-thong/01-business.md) · [system context](../../hieu-he-thong/02-system-context.md) · [read flow](../../hieu-he-thong/03-read-flow.md) · [ownership và dữ liệu](../../hieu-he-thong/04-domain-data.md). Các bài này nối actor, kết quả nghiệp vụ và flow thực tế trước khi đi sâu kỹ thuật.

[Epic: E02 — Provider và độ tin cậy](../../epics/02-provider-va-do-tin-cay.md) · [Đề bài dự án](../../DE-BAI-DU-AN.md) · [Session trước](../009/BAI-HOC.md) · [Session tiếp](../011/BAI-HOC.md)

## 0. Từ requirement đến bước triển khai này

**Yêu cầu đang giải quyết:** Cùng ứng dụng phải chạy ở các môi trường khác nhau và báo cấu hình sai sớm.

**Người hướng dẫn phân tích:** Host, timeout và provider mapping là cấu hình triển khai; use case không nên tự đọc env rải rác.

**Quyết định và trade-off:** Đọc env ở mọi package ít plumbing nhưng che dependency; typed config/composition root thêm wiring, đổi lại validate một lần và nhìn rõ ownership.

**Plan của bước này:** Parse env/config → validate bắt buộc và giá trị → tạo dependencies theo thứ tự → inject vào service/handler → đăng ký cleanup.

**Nghiệm thu và điều cần quan sát:** Config sai dừng trước nhận traffic; test dùng config rõ ràng thay vì phụ thuộc env máy người học.

Bạn có thể đọc hướng dẫn và code ngay tại [mục 7](#solutions), cùng tests ở phần ví dụ. Mục 6 là phạm vi triển khai để theo dõi, không yêu cầu tự giải trước. Các quyết định mẫu ở đây phục vụ bản học; contract và chính sách production cần đối chiếu riêng.


> Session này thuộc chặng HTTP foundation 001–016. “Ứng dụng cuối” trong chặng này là snapshot HTTP; các tầng gRPC/xDS, identity/data và vận hành được học tiếp ở 017–040. Xem [lộ trình mở rộng](../../LO-TRINH-40-SESSION.md).

[Mục lục](../../README.md) · [Phạm vi triển khai](BAI-HOC.md#exercises) · [Hướng dẫn và code](BAI-HOC.md#solutions)

Thời lượng gợi ý: 75–110 phút. Đây là một focused implementation lab độc lập; module của buổi này không import file của buổi khác. Sau khi làm, dùng integration map để tìm cơ chế tương ứng trong gateway cuối.

## 1. Learning objectives

Bạn parse và validate config trước khi server nhận traffic, inject getenv để test không sửa môi trường máy. Bạn vẽ được thứ tự tạo transport→providers→service→handler→server.

## 2. Fundamental concepts

Configuration nằm ở ranh giới ngoài của ứng dụng. Chuỗi TTL, capacity hoặc provider URL chưa được kiểm tra không nên lan vào nhiều module. Lab ParseConfig chuyển chúng thành time.Duration/int, kiểm tra giới hạn dương và từ chối URL có credential/query/fragment để contract base URL rõ ràng.

Function get được inject thay vì gọi os.Getenv trong mọi function. Tests dùng map nhỏ, nên không đọc hoặc sửa file .env và không phụ thuộc account của máy người học. Ở composition root thật, get có thể là os.Getenv; chỉ một nơi chịu trách nhiệm nối cấu hình với dependency.

Composition root là chỗ lắp các implementation cụ thể. Nó tạo một transport dùng chung, hai HTTPProvider với schema khác nhau, map tenant và Service, rồi Handler và http.Server. Core nhận dependency qua constructor nên không tự đọc env hoặc bind port. Validation lỗi phải xảy ra trước ListenAndServe để ứng dụng không nhận traffic trong trạng thái nửa sẵn sàng.

Config struct không tự làm hệ thống an toàn: URL cần xuất phát từ cấu hình được quản lý đáng tin; không cho client chọn arbitrary URL. Secret thật cần được cung cấp qua cơ chế của môi trường triển khai, không ghi vào khóa học.

## 3. Mental model

Composition root giống sơ đồ lắp điện: biết ổ nào cấp nguồn cho thiết bị nào trước khi bật công tắc. ParseConfig là bước kiểm đúng điện áp và đầu nối, không đợi thiết bị chạy rồi mới phát hiện.

## 4. Worked examples

Đoạn dưới là file `solution_test.go` đầy đủ, chạy cùng implementation của buổi này trong [lời giải](BAI-HOC.md#solutions). Đọc input và điều kiện lỗi cùng implementation để thấy từng yêu cầu được kiểm chứng thế nào. Đây cũng là bộ acceptance test cho bài tập; không cần tài khoản provider hoặc repository source.

```go
package solution

import (
	"testing"
	"time"
)

func TestConfig(t *testing.T) {
	env := map[string]string{"AO_URL": "http://127.0.0.1:18081", "CC_URL": "http://127.0.0.1:18082", "CACHE_TTL": "2s", "FETCH_TIMEOUT": "250ms", "CACHE_CAPACITY": "3"}
	get := func(k string) string { return env[k] }
	c, e := ParseConfig(get)
	if e != nil || c.TTL != 2*time.Second || c.MaxEntries != 3 {
		t.Fatal(c, e)
	}
	env["AO_URL"] = "http://user:secret@host"
	if _, e = ParseConfig(get); e == nil {
		t.Fatal("credentials accepted")
	}
	env["AO_URL"] = "http://fixture"
	env["CACHE_CAPACITY"] = "0"
	if _, e = ParseConfig(get); e == nil {
		t.Fatal("zero capacity")
	}
}
```

Mỗi nhánh test thay đổi một điều kiện ở ranh giới đang học. `t.Fatal` làm test thất bại ngay nếu invariant bị vi phạm; không chỉ in log rồi vẫn báo pass. Phần giải thích cơ chế phía trên cho biết vì sao output đó đúng. Hãy đổi một input sau khi chạy thành công để chứng minh bạn hiểu điều kiện đang bảo vệ.

## 5. Why & Trade-offs

Config typed tăng code startup nhưng làm lỗi sớm và test được. Lab parse thêm CACHE_TTL/FETCH_TIMEOUT/CACHE_CAPACITY để học; snapshot cuối giữ các giá trị đó bằng Config trong Go và chỉ đọc AO_URL/CC_URL/GATEWAY_PORT. Không nhầm các biến lab với biến đã được snapshot hỗ trợ.

### Integration map vào gateway cuối

`domain.go` chứa Config của service. `cmd/gateway/main.go` là composition root dùng AO_URL/CC_URL/GATEWAY_PORT. Typed parser đầy đủ của lab là hướng mở rộng có chủ ý, không phải code đã có sẵn trong snapshot.

[Buổi trước](../009/BAI-HOC.md) · [Buổi sau](../011/BAI-HOC.md)

<a id="exercises"></a>

## 6. Phạm vi triển khai và tiêu chí nghiệm thu

### Sản phẩm cần hoàn thành

Một module Go riêng gồm `go.mod`, `solution.go` và `solution_test.go`. Không chép source của buổi trước vào module này. Các type lặp tên là chủ ý để từng lab có thể đọc và kiểm tra độc lập.

### Nội dung sẽ được hướng dẫn

Viết Config và ParseConfig với get function. Kiểm URL, durations dương, capacity dương. Test bằng map; URL có userinfo và capacity=0 phải bị từ chối.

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

Định nghĩa kiểu kết quả trước. Parse từng field và return lỗi ở startup. Sau test, vẽ thứ tự constructor trong main thay vì để adapter gọi os.Getenv bên trong.

Đây là toàn bộ code của lab, không có file ẩn hoặc import từ source Maestro. Chép ba khối dưới vào một thư mục thực hành trống. Tên package của lab là `solution`; snapshot cuối dùng package `gateway` và được lắp riêng.

#### `go.mod`

```text
module example.com/learn/maestro-lab/010

go 1.25.0
```

#### `solution.go`

```go
package solution

import (
	"fmt"
	"net/url"
	"strconv"
	"time"
)

type Config struct {
	AOURL, CCURL      string
	TTL, FetchTimeout time.Duration
	MaxEntries        int
}

func ParseConfig(get func(string) string) (Config, error) {
	c := Config{AOURL: get("AO_URL"), CCURL: get("CC_URL")}
	var e error
	for _, raw := range []string{c.AOURL, c.CCURL} {
		u, err := url.Parse(raw)
		if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
			return c, fmt.Errorf("invalid provider URL")
		}
	}
	c.TTL, e = time.ParseDuration(get("CACHE_TTL"))
	if e != nil || c.TTL <= 0 {
		return c, fmt.Errorf("invalid TTL")
	}
	c.FetchTimeout, e = time.ParseDuration(get("FETCH_TIMEOUT"))
	if e != nil || c.FetchTimeout <= 0 {
		return c, fmt.Errorf("invalid timeout")
	}
	c.MaxEntries, e = strconv.Atoi(get("CACHE_CAPACITY"))
	if e != nil || c.MaxEntries < 1 {
		return c, fmt.Errorf("invalid capacity")
	}
	return c, nil
}
```

#### `solution_test.go`

```go
package solution

import (
	"testing"
	"time"
)

func TestConfig(t *testing.T) {
	env := map[string]string{"AO_URL": "http://127.0.0.1:18081", "CC_URL": "http://127.0.0.1:18082", "CACHE_TTL": "2s", "FETCH_TIMEOUT": "250ms", "CACHE_CAPACITY": "3"}
	get := func(k string) string { return env[k] }
	c, e := ParseConfig(get)
	if e != nil || c.TTL != 2*time.Second || c.MaxEntries != 3 {
		t.Fatal(c, e)
	}
	env["AO_URL"] = "http://user:secret@host"
	if _, e = ParseConfig(get); e == nil {
		t.Fatal("credentials accepted")
	}
	env["AO_URL"] = "http://fixture"
	env["CACHE_CAPACITY"] = "0"
	if _, e = ParseConfig(get); e == nil {
		t.Fatal("zero capacity")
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

`domain.go` chứa Config của service. `cmd/gateway/main.go` là composition root dùng AO_URL/CC_URL/GATEWAY_PORT. Typed parser đầy đủ của lab là hướng mở rộng có chủ ý, không phải code đã có sẵn trong snapshot.

Đọc [hướng dẫn lắp ghép](../../CHUAN-BI.md) trước khi chuyển lab thành thay đổi thật. Đừng nối các `solution.go` vào cùng package: chúng là các mô hình độc lập để làm lộ cơ chế, còn snapshot cuối đã hợp nhất các trách nhiệm một cách nhất quán.

<!-- END SOLUTIONS -->

</details>
