# Buổi 06 — Trusted identity: tách AuthN khỏi AuthZ và tenant routing

> Session này thuộc chặng HTTP foundation 001–016. “Ứng dụng cuối” trong chặng này là snapshot HTTP; các tầng gRPC/xDS, identity/data và vận hành được học tiếp ở 017–040. Xem [lộ trình mở rộng](../../LO-TRINH-40-SESSION.md).

[Mục lục](../../README.md) · [Bài tập](BAI-HOC.md#exercises) · [Lời giải](BAI-HOC.md#solutions)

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

Đoạn dưới là file `solution_test.go` đầy đủ, chạy cùng implementation của buổi này trong [lời giải](BAI-HOC.md#solutions). Trước khi xem implementation, hãy đọc input và điều kiện lỗi để dự đoán hành vi. Đây cũng là bộ acceptance test cho bài tập; không cần tài khoản provider hoặc repository source.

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

## 6. Exercises

### Sản phẩm cần hoàn thành

Một module Go riêng gồm `go.mod`, `solution.go` và `solution_test.go`. Không chép source của buổi trước vào module này. Các type lặp tên là chủ ý để từng lab có thể đọc và kiểm tra độc lập.

### Yêu cầu thực hành

Viết Identity, DemoResolver và Authorize. Test không token→401, token lạ→401, thiếu quyền→403, token hợp lệ→tenant a dù header tự khai là b.

Dùng nguyên bộ acceptance test trong worked example của [bài học](BAI-HOC.md). Viết implementation trước khi mở lời giải; không thay assertion chỉ để có kết quả xanh.

### Gợi ý theo mức

1. Liệt kê input, output và invariant: trường hợp nào phải thành công, trường hợp nào phải lỗi, dữ liệu hoặc tài nguyên nào không được dùng chung.
2. Tìm đúng ranh giới đang học. Hãy giữ HTTP, identity, cache và context ở đúng nơi thay vì cho một function làm tất cả.
3. Đọc phần “Từng bước giải” đầu đáp án rồi tự viết tiếp. Nếu vẫn vướng, so một function tại một thời điểm thay vì chép cả file ngay.

### Tiêu chí nghiệm thu

Code dùng standard library, `go test -count=1 -race -timeout 30s ./...` thành công trong module lab và bạn giải thích được từng case test. Nếu môi trường không cho mở socket ở buổi 14, ghi đúng giới hạn môi trường; không tuyên bố đã chạy HTTP integration.

Viết thêm ba câu: ranh giới nào được kiểm tra, lỗi nào chưa được kiểm tra, cơ chế này ở file nào trong snapshot cuối. Integration map trong bài học giúp đối chiếu nhưng không có nghĩa lab là một patch trực tiếp của snapshot.

<a id="solutions"></a>

## 7. Solutions

Hãy thử làm bài tập trước, rồi mở phần dưới để đối chiếu cách làm, code và tests.

<details>
<summary>Xem lời giải và code đầy đủ</summary>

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
