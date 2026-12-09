# Buổi 16 — Lắp gateway hoàn chỉnh, review kiến trúc và bước tiếp theo

> **Mốc auth 09/12/2026:** develop đã merge `0e676212` (MR !630). Envoy vẫn giữ; user service ext_authz thay Authorino/k3s. Đọc [thay đổi, lý do và trade-offs](../../THAY-DOI-AUTH-AUTHORINO-K3S.md). Code lab dưới đây giữ nguyên để học cơ chế; không phải bản sao cấu hình production mới.

> **Đặt bài này vào hệ thống:** [business/actors](../../hieu-he-thong/01-business.md) · [system context](../../hieu-he-thong/02-system-context.md) · [read flow](../../hieu-he-thong/03-read-flow.md) · [ownership và dữ liệu](../../hieu-he-thong/04-domain-data.md). Các bài này nối actor, kết quả nghiệp vụ và flow thực tế trước khi đi sâu kỹ thuật.

[Epic: E02 — Provider và độ tin cậy](../../epics/02-provider-va-do-tin-cay.md) · [Đề bài dự án](../../DE-BAI-DU-AN.md) · [Session trước](../015/BAI-HOC.md) · [Session tiếp](../017/BAI-HOC.md)

## 0. Từ requirement đến bước triển khai này

**Yêu cầu đang giải quyết:** Các cơ chế foundation phải ghép thành một luồng HTTP có thể quan sát.

**Người hướng dẫn phân tích:** Lab độc lập có thể lặp type/package; ghép ứng dụng cần một composition nhất quán thay vì nối mọi solution.go.

**Quyết định và trade-off:** Copy tất cả lab dễ conflict và lệch owner; snapshot tổng hợp giữ wiring rõ, đổi lại cần đọc integration map để nối trách nhiệm đã học.

**Plan của bước này:** Lấy source snapshot → tạo registry/client/cache/service → nối HTTP → chạy fixtures/cases → quan sát drain → ghi giới hạn.

**Nghiệm thu và điều cần quan sát:** HTTP đúng/lỗi tới hai fixture theo scope; chưa có identity thật, gRPC hay Envoy production ở mốc này.

Bạn có thể đọc hướng dẫn và code ngay tại [mục 7](#solutions), cùng tests ở phần ví dụ. Mục 6 là phạm vi triển khai để theo dõi, không yêu cầu tự giải trước. Các quyết định mẫu ở đây phục vụ bản học; contract và chính sách production cần đối chiếu riêng.


> Session này thuộc chặng HTTP foundation 001–016. “Ứng dụng cuối” trong chặng này là snapshot HTTP; các tầng gRPC/xDS, identity/data và vận hành được học tiếp ở 017–040. Xem [lộ trình mở rộng](../../LO-TRINH-40-SESSION.md).

[Mục lục](../../README.md) · [Phạm vi triển khai](BAI-HOC.md#exercises) · [Hướng dẫn và code](BAI-HOC.md#solutions)

Thời lượng gợi ý: 75–110 phút. Đây là một focused implementation lab độc lập; module của buổi này không import file của buổi khác. Sau khi làm, dùng integration map để tìm cơ chế tương ứng trong gateway cuối.

## 1. Learning objectives

Bạn lắp snapshot Go từ Markdown, chạy tests/fixtures/gateway, trace request và review các giới hạn. Bạn đề xuất mở rộng có thứ tự mà không gọi bản học là hệ production tương đương Maestro.

## 2. Fundamental concepts

Sau các lab độc lập, snapshot cuối là một ứng dụng thống nhất với module example.com/learn/maestro-gateway và package gateway. Không nối trực tiếp 16 file solution.go vì chúng cố ý lặp type để mỗi buổi tự chạy. Bạn lắp đúng file của snapshot, dùng integration map để nhận ra cơ chế đã học nằm ở đâu.

Một request hợp lệ đi qua identity resolver, ID validation, tenant registry, scoped cache hoặc shared fetch, HTTP adapter, normalize, rồi public JSON. Context caller điều khiển thời gian chờ, context service điều khiển shared work. Clone bảo vệ ownership dữ liệu; body close và service Close bảo vệ ownership tài nguyên.

Lab cuối ghép một mini handler để kiểm đường identity→routing→provider→JSON bằng recorder. Nó không giả vờ chứa toàn bộ cache/lifecycle của snapshot. Mục đích là một contract test nhỏ mà bạn tự giải thích được, sau đó review ứng dụng thật đã ghép từ snapshot đầy đủ.

Bước production tiếp theo nên bắt đầu từ yêu cầu: verified OIDC/Keycloak hoặc Authorino integration cho trust/policy; Redis nếu cần cache chia sẻ; orchestration/readiness nếu chạy replicas; metrics/tracing nếu cần quan sát budget. Mỗi bước thêm failure mode, ownership và tests tương ứng. Không đưa secret thật vào bài hoặc coi demo bearer là giải pháp xác thực.

## 3. Mental model

Các lab là những bài tập cơ riêng; snapshot là buổi phối hợp cả đội. Bạn không chồng nguyên mọi bài tập lên nhau, mà dùng kỹ năng đã học để hiểu và đánh giá một hệ thống nhất quán.

## 4. Worked examples

Đoạn dưới là file `solution_test.go` đầy đủ, chạy cùng implementation của buổi này trong [lời giải](BAI-HOC.md#solutions). Đọc input và điều kiện lỗi cùng implementation để thấy từng yêu cầu được kiểm chứng thế nào. Đây cũng là bộ acceptance test cho bài tập; không cần tài khoản provider hoặc repository source.

```go
package solution

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type provider string

func (p provider) Fetch(_ context.Context, id string) (Device, error) {
	return Device{ID: id, Name: string(p)}, nil
}
func TestComposition(t *testing.T) {
	resolve := func(r *http.Request) (string, error) {
		switch r.Header.Get("Authorization") {
		case "Bearer demo-a":
			return "a", nil
		case "Bearer demo-b":
			return "b", nil
		default:
			return "", errors.New("untrusted")
		}
	}
	h, e := Build(map[string]Provider{"a": provider("AO"), "b": provider("CloudCheck")}, resolve)
	if e != nil {
		t.Fatal(e)
	}
	for _, c := range []struct {
		token, name string
		status      int
	}{{"demo-a", "AO", 200}, {"demo-b", "CloudCheck", 200}, {"", "", 401}} {
		r := httptest.NewRequest("GET", "/devices/x", nil)
		r.Header.Set("X-Tenant-ID", "b")
		if c.token != "" {
			r.Header.Set("Authorization", "Bearer "+c.token)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != c.status {
			t.Fatal(w.Code)
		}
		if c.status == 200 && !strings.Contains(w.Body.String(), c.name) {
			t.Fatal(w.Body.String())
		}
	}
}
```

Mỗi nhánh test thay đổi một điều kiện ở ranh giới đang học. `t.Fatal` làm test thất bại ngay nếu invariant bị vi phạm; không chỉ in log rồi vẫn báo pass. Phần giải thích cơ chế phía trên cho biết vì sao output đó đúng. Hãy đổi một input sau khi chạy thành công để chứng minh bạn hiểu điều kiện đang bảo vệ.

## 5. Why & Trade-offs

Slice học có read-path, hai schema mock, cache/coalescing và shutdown. Nó chưa có toàn bộ Maestro module, Envoy control/data plane, auth production, durable state, inflight global limit hoặc vận hành HA. Những giới hạn này là điểm xuất phát để viết yêu cầu tiếp theo, không phải lỗi bị che giấu.

### Integration map vào gateway cuối

Toàn bộ snapshot nằm ở UNG-DUNG-HOAN-CHINH.md. `domain.go`, `service.go`, `provider.go`, `http.go` tạo package gateway; hai cmd là composition roots/process fixtures. KIEM-TRA.md ghi bằng chứng thực thi và giới hạn.

[Buổi trước](../015/BAI-HOC.md) · [Snapshot cuối](../../UNG-DUNG-HOAN-CHINH.md)

<a id="exercises"></a>

## 6. Phạm vi triển khai và tiêu chí nghiệm thu

### Sản phẩm cần hoàn thành

Một module Go riêng gồm `go.mod`, `solution.go` và `solution_test.go`. Không chép source của buổi trước vào module này. Các type lặp tên là chủ ý để từng lab có thể đọc và kiểm tra độc lập.

### Nội dung sẽ được hướng dẫn

Viết Build và test hai tenant cùng ID với bearer khác nhau, header spoof không đổi tenant. Sau đó lắp toàn bộ snapshot cuối, chạy go test -race và hai Go fixtures. Viết review ngắn về identity, key, context, cleanup và phần còn thiếu.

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

Hoàn thành mini composition contract trước. Sau đó dùng snapshot làm nguồn lắp duy nhất, không dán file solution của lab vào module gateway. Kiểm tra từng dependency ở main và chạy các tình huống lỗi/shutdown đã ghi.

Đây là toàn bộ code của lab, không có file ẩn hoặc import từ source Maestro. Chép ba khối dưới vào một thư mục thực hành trống. Tên package của lab là `solution`; snapshot cuối dùng package `gateway` và được lắp riêng.

#### `go.mod`

```text
module example.com/learn/maestro-lab/016

go 1.25.0
```

#### `solution.go`

```go
package solution

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
)

type Device struct {
	ID   string `json:"id"`
	Name string `json:"displayName"`
}
type Provider interface {
	Fetch(context.Context, string) (Device, error)
}
type Resolver func(*http.Request) (string, error)

func Build(registry map[string]Provider, resolve Resolver) (http.Handler, error) {
	if len(registry) == 0 || resolve == nil {
		return nil, errors.New("missing dependency")
	}
	providers := make(map[string]Provider, len(registry))
	for tenant, p := range registry {
		if tenant == "" || p == nil {
			return nil, errors.New("invalid tenant")
		}
		providers[tenant] = p
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /devices/{id}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		tenant, e := resolve(r)
		if e != nil || tenant == "" {
			http.Error(w, "unauthorized", 401)
			return
		}
		p, ok := providers[tenant]
		if !ok {
			http.NotFound(w, r)
			return
		}
		id := r.PathValue("id")
		if len(id) > 128 || strings.TrimSpace(id) == "" {
			http.Error(w, "invalid id", 400)
			return
		}
		d, e := p.Fetch(r.Context(), id)
		if e != nil || d.ID != id || d.Name == "" {
			http.Error(w, "bad gateway", 502)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(d)
	})
	return mux, nil
}
```

#### `solution_test.go`

```go
package solution

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type provider string

func (p provider) Fetch(_ context.Context, id string) (Device, error) {
	return Device{ID: id, Name: string(p)}, nil
}
func TestComposition(t *testing.T) {
	resolve := func(r *http.Request) (string, error) {
		switch r.Header.Get("Authorization") {
		case "Bearer demo-a":
			return "a", nil
		case "Bearer demo-b":
			return "b", nil
		default:
			return "", errors.New("untrusted")
		}
	}
	h, e := Build(map[string]Provider{"a": provider("AO"), "b": provider("CloudCheck")}, resolve)
	if e != nil {
		t.Fatal(e)
	}
	for _, c := range []struct {
		token, name string
		status      int
	}{{"demo-a", "AO", 200}, {"demo-b", "CloudCheck", 200}, {"", "", 401}} {
		r := httptest.NewRequest("GET", "/devices/x", nil)
		r.Header.Set("X-Tenant-ID", "b")
		if c.token != "" {
			r.Header.Set("Authorization", "Bearer "+c.token)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != c.status {
			t.Fatal(w.Code)
		}
		if c.status == 200 && !strings.Contains(w.Body.String(), c.name) {
			t.Fatal(w.Body.String())
		}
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

Toàn bộ snapshot nằm ở UNG-DUNG-HOAN-CHINH.md. `domain.go`, `service.go`, `provider.go`, `http.go` tạo package gateway; hai cmd là composition roots/process fixtures. KIEM-TRA.md ghi bằng chứng thực thi và giới hạn.

Đọc [hướng dẫn lắp ghép](../../CHUAN-BI.md) trước khi chuyển lab thành thay đổi thật. Đừng nối các `solution.go` vào cùng package: chúng là các mô hình độc lập để làm lộ cơ chế, còn snapshot cuối đã hợp nhất các trách nhiệm một cách nhất quán.

<!-- END SOLUTIONS -->

</details>
