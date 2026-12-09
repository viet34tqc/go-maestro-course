# Buổi 06 — Trusted identity: tách AuthN khỏi AuthZ và tenant routing

> **Mốc auth 09/12/2026:** develop đã merge `0e676212` (MR !630). Envoy vẫn giữ; user service ext_authz thay Authorino/k3s. Đọc [thay đổi, lý do và trade-offs](../../THAY-DOI-AUTH-AUTHORINO-K3S.md). Code lab dưới đây giữ nguyên để học cơ chế; không phải bản sao cấu hình production mới.

> **Đặt bài này vào hệ thống:** [business/actors](../../hieu-he-thong/01-business.md) · [system context](../../hieu-he-thong/02-system-context.md) · [read flow](../../hieu-he-thong/03-read-flow.md) · [ownership và dữ liệu](../../hieu-he-thong/04-domain-data.md). Các bài này nối actor, kết quả nghiệp vụ và flow thực tế trước khi đi sâu kỹ thuật.

[Epic: E01 — Tra cứu đúng thiết bị](../../epics/01-tra-cuu-thiet-bi.md) · [Đề bài dự án](../../DE-BAI-DU-AN.md) · [Session trước](../005/BAI-HOC.md) · [Session tiếp](../007/BAI-HOC.md)

## 0. Từ requirement đến bước triển khai này

**Yêu cầu đang giải quyết:** Caller không được tự nhận mình thuộc tenant khác để đọc dữ liệu.

**Người hướng dẫn phân tích:** Chọn nguồn và kiểm tra quyền là hai trách nhiệm. Header mang tenant chỉ đáng tin sau boundary xác minh.

**Quyết định và trade-off:** Tin header client tiện demo nhưng không xác thực được ai. Ta mô phỏng verifier để dạy boundary, nhận chi phí chưa có login thật đến E04.

**Plan của bước này:** Mô tả principal → tách verifier/permission/routing → truyền identity qua context → chỉ route sau xác minh → đọc negative cases.

**Nghiệm thu và điều cần quan sát:** Credential/identity không hợp lệ không tới provider; fixture không được gọi là authentication production.

Bạn có thể đọc hướng dẫn và code ngay tại [mục 7](#solutions), cùng tests ở phần ví dụ. Mục 6 là phạm vi triển khai để theo dõi, không yêu cầu tự giải trước. Các quyết định mẫu ở đây phục vụ bản học; contract và chính sách production cần đối chiếu riêng.


> Session này thuộc chặng HTTP foundation 001–016. “Ứng dụng cuối” trong chặng này là snapshot HTTP; các tầng gRPC/xDS, identity/data và vận hành được học tiếp ở 017–040. Xem [lộ trình mở rộng](../../LO-TRINH-40-SESSION.md).

[Mục lục](../../README.md) · [Phạm vi triển khai](BAI-HOC.md#exercises) · [Hướng dẫn và code](BAI-HOC.md#solutions)

Thời lượng gợi ý: 75–110 phút. Đây là một focused implementation lab độc lập; module của buổi này không import file của buổi khác. Sau khi làm, dùng integration map để tìm cơ chế tương ứng trong gateway cuối.

## 1. Learning objectives

Bạn xây IdentityResolver giả phục vụ lab, từ chối bearer không hợp lệ và kiểm tra quyền đọc tách biệt. Bạn chứng minh X-Tenant-ID không quyết định identity.

## 2. Fundamental concepts

Authentication, thường gọi AuthN, trả lời người gọi là ai và claim nào đã được xác minh. Authorization, hay AuthZ, trả lời identity đó có được làm thao tác đang yêu cầu trên phạm vi này hay không. Một bearer string chỉ là dữ liệu đầu vào; production cần kiểm chữ ký, issuer, audience, expiry và policy theo tích hợp xác thực thật.

DemoResolver trong lab tra một map token công khai sang Identity. Nó không phải JWT verifier và không cần secret. Việc copy map đầu vào giữ cấu hình ổn định. Authorize dùng resolver trước, kiểm CanRead sau rồi mới gọi next với tenant đáng tin. Header X-Tenant-ID được cố ý bỏ qua, ngay cả khi client gửi giá trị khác token.

401 dùng khi chưa có identity hợp lệ, 403 khi đã có identity nhưng thiếu quyền trong policy lab. Không trả chi tiết nội bộ token sai thế nào vào response. HTTP no-store áp dụng cả lỗi vì một response 404/403 có thể vẫn chứa thông tin riêng theo identity.

Trong triển khai có proxy xác thực, tin một header nội bộ còn phụ thuộc cấu hình chặn đường truy cập trực tiếp, loại bỏ header do client gửi và xác minh nguồn proxy. Chỉ đổi tên header thành X-Trusted-Tenant không tạo trust boundary. Khóa học không đưa credential thật hoặc hướng dẫn lấy secret từ môi trường production.

## 3. Mental model

AuthN là kiểm thẻ, AuthZ là kiểm quyền đi vào phòng cụ thể. Tenant ID trên giấy người dùng tự viết không có giá trị như một thẻ đã xác minh.

## 4. Worked examples

Đoạn dưới là file `solution_test.go` đầy đủ, chạy cùng implementation của buổi này trong [lời giải](BAI-HOC.md#solutions). Đọc input và điều kiện lỗi cùng implementation để thấy từng yêu cầu được kiểm chứng thế nào. Đây cũng là bộ acceptance test cho bài tập; không cần tài khoản provider hoặc repository source.

```go
package solution

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTrustedIdentity(t *testing.T) {
	resolve := DemoResolver(map[string]Identity{"demo-a": {Tenant: "a", CanRead: true}, "read-denied": {Tenant: "a"}})
	h := Authorize(resolve, func(w http.ResponseWriter, r *http.Request, id Identity) { _, _ = w.Write([]byte(id.Tenant)) })
	cases := []struct {
		token  string
		status int
	}{{"", 401}, {"fake", 401}, {"read-denied", 403}, {"demo-a", 200}}
	for _, c := range cases {
		r := httptest.NewRequest("GET", "/", nil)
		r.Header.Set("X-Tenant-ID", "b")
		if c.token != "" {
			r.Header.Set("Authorization", "Bearer "+c.token)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != c.status {
			t.Fatalf("%s: %d", c.token, w.Code)
		}
		if w.Code == 200 && w.Body.String() != "a" {
			t.Fatal("spoofed tenant")
		}
	}
}
```

Mỗi nhánh test thay đổi một điều kiện ở ranh giới đang học. `t.Fatal` làm test thất bại ngay nếu invariant bị vi phạm; không chỉ in log rồi vẫn báo pass. Phần giải thích cơ chế phía trên cho biết vì sao output đó đúng. Hãy đổi một input sau khi chạy thành công để chứng minh bạn hiểu điều kiện đang bảo vệ.

## 5. Why & Trade-offs

Map demo giúp test trust dễ hiểu, nhưng không được triển khai như xác thực thật. CanRead trong lab minh họa policy riêng; snapshot cuối tối giản dùng IdentityResolver trả tenant fixture và registry, chưa có fine-grained authorization. Keycloak/Authorino ở buổi cuối là hướng tích hợp, không phải đã được cài sẵn.

### Integration map vào gateway cuối

`http.go` định nghĩa IdentityResolver là trust boundary. `cmd/gateway/main.go` chỉ chứa demo-a/demo-b công khai cho fixtures. Muốn AuthZ chi tiết, mở rộng boundary và tests thay vì coi tenant registry là policy engine.

[Buổi trước](../005/BAI-HOC.md) · [Buổi sau](../007/BAI-HOC.md)

<a id="exercises"></a>

## 6. Phạm vi triển khai và tiêu chí nghiệm thu

### Sản phẩm cần hoàn thành

Một module Go riêng gồm `go.mod`, `solution.go` và `solution_test.go`. Không chép source của buổi trước vào module này. Các type lặp tên là chủ ý để từng lab có thể đọc và kiểm tra độc lập.

### Nội dung sẽ được hướng dẫn

Viết Identity, DemoResolver và Authorize. Test không token→401, token lạ→401, thiếu quyền→403, token hợp lệ→tenant a dù header tự khai là b.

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

Tạo resolver trước, rồi middleware nhận dependency resolver thay vì hardcode token trong handler nghiệp vụ. Chỉ truyền identity sang next sau cả hai bước kiểm tra.

Đây là toàn bộ code của lab, không có file ẩn hoặc import từ source Maestro. Chép ba khối dưới vào một thư mục thực hành trống. Tên package của lab là `solution`; snapshot cuối dùng package `gateway` và được lắp riêng.

#### `go.mod`

```text
module example.com/learn/maestro-lab/006

go 1.25.0
```

#### `solution.go`

```go
package solution

import (
	"errors"
	"net/http"
	"strings"
)

type Identity struct {
	Tenant  string
	CanRead bool
}
type IdentityResolver func(*http.Request) (Identity, error)

func DemoResolver(tokens map[string]Identity) IdentityResolver {
	copy := make(map[string]Identity, len(tokens))
	for k, v := range tokens {
		copy[k] = v
	}
	return func(r *http.Request) (Identity, error) {
		raw := r.Header.Get("Authorization")
		if !strings.HasPrefix(raw, "Bearer ") {
			return Identity{}, errors.New("missing bearer")
		}
		id, ok := copy[strings.TrimPrefix(raw, "Bearer ")]
		if !ok || id.Tenant == "" {
			return Identity{}, errors.New("invalid bearer")
		}
		return id, nil
	}
}
func Authorize(resolve IdentityResolver, next func(http.ResponseWriter, *http.Request, Identity)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if resolve == nil {
			http.Error(w, "unauthorized", 401)
			return
		}
		id, e := resolve(r)
		if e != nil || id.Tenant == "" {
			http.Error(w, "unauthorized", 401)
			return
		}
		if !id.CanRead {
			http.Error(w, "forbidden", 403)
			return
		}
		next(w, r, id)
	})
}
```

#### `solution_test.go`

```go
package solution

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTrustedIdentity(t *testing.T) {
	resolve := DemoResolver(map[string]Identity{"demo-a": {Tenant: "a", CanRead: true}, "read-denied": {Tenant: "a"}})
	h := Authorize(resolve, func(w http.ResponseWriter, r *http.Request, id Identity) { _, _ = w.Write([]byte(id.Tenant)) })
	cases := []struct {
		token  string
		status int
	}{{"", 401}, {"fake", 401}, {"read-denied", 403}, {"demo-a", 200}}
	for _, c := range cases {
		r := httptest.NewRequest("GET", "/", nil)
		r.Header.Set("X-Tenant-ID", "b")
		if c.token != "" {
			r.Header.Set("Authorization", "Bearer "+c.token)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != c.status {
			t.Fatalf("%s: %d", c.token, w.Code)
		}
		if w.Code == 200 && w.Body.String() != "a" {
			t.Fatal("spoofed tenant")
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

`http.go` định nghĩa IdentityResolver là trust boundary. `cmd/gateway/main.go` chỉ chứa demo-a/demo-b công khai cho fixtures. Muốn AuthZ chi tiết, mở rộng boundary và tests thay vì coi tenant registry là policy engine.

Đọc [hướng dẫn lắp ghép](../../CHUAN-BI.md) trước khi chuyển lab thành thay đổi thật. Đừng nối các `solution.go` vào cùng package: chúng là các mô hình độc lập để làm lộ cơ chế, còn snapshot cuối đã hợp nhất các trách nhiệm một cách nhất quán.

<!-- END SOLUTIONS -->

</details>
