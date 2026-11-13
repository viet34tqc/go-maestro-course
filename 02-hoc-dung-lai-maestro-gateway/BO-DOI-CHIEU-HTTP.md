# Bộ đối chiếu HTTP responses để port từng operation

[Mục lục](README.md) · [Catalog 312 operations](PHAM-VI-VA-PARITY.md) · [Milestone hệ thống](MILESTONE-SYSTEM.md)

## Dùng để giải quyết việc gì?

Khi chuyển một endpoint từ implementation cũ sang mới, cùng trả HTTP 200 vẫn có thể khác behavior. Ví dụ, online:null và online:false mang hai ý nghĩa khác nhau; trả thêm hoặc bỏ một field cũng có thể ảnh hưởng client. Bộ so sánh nhỏ này giúp bạn biến một response fixture thành test có thể lặp lại.

Code chỉ có function GET dành cho hai endpoints trong môi trường fixture do bạn kiểm soát. Với write/action endpoints, dùng workflow test có dữ liệu cô lập và kiểm tra side effects ở sessions 035, 040; không áp dụng cách gọi hai lần rồi chỉ so JSON.

## Cách nghĩ về kết quả

Compare kiểm tra HTTP status, media type, Cache-Control, Vary và response body. Với JSON, thứ tự keys trong object được bỏ qua nhưng thứ tự array, missing/null và kiểu dữ liệu được giữ. JSON không hợp lệ về UTF-8 bị từ chối trước khi decode. UseNumber giúp tránh việc hai integers lớn bị làm tròn về cùng float64. Bản này cố ý coi 1 và 1.0 khác nhau; nếu contract cho phép tương đương, hãy bổ sung normalization có test thay vì âm thầm đổi mọi số.

Comparator chưa kiểm tra duplicate object keys theo schema. Các headers khác, cookie attributes, timing, authorization rules và side effects cũng cần tests riêng. Một lần Compare thành công chỉ là bằng chứng cho fixture ấy. Muốn kết luận parity, cần nhiều cases và kiểm tra cả tenant, errors, defaults và provider selection theo catalog.

Đừng xóa chung mọi timestamps hoặc IDs để test xanh. Trước hết xác định field ấy có phải một phần của contract không; nếu cần, inject clock/ID generator để hai implementations nhận cùng đầu vào xác định.

## Code đầy đủ

Tự tạo ba file sau trong một thư mục trống nếu muốn chạy. Toàn bộ source được nhúng trong Markdown, không cần copy source từ repository. Module chỉ dùng standard library và chọn Go 1.25 trở lên.

### `go.mod`

```text
module example.com/learn/gateway-parity

go 1.25.0
```

### `parity.go`

```go
package parity

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"net/http"
	"reflect"
	"strings"
	"unicode/utf8"
)

type Response struct {
	Status                          int
	ContentType, CacheControl, Vary string
	Body                            []byte
}

// CaptureGET targets controlled fixture endpoints; the caller supplies timeout.
func CaptureGET(ctx context.Context, client *http.Client, endpoint, bearer string) (Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return Response{}, err
	}
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	res, err := client.Do(req)
	if err != nil {
		return Response{}, err
	}
	defer res.Body.Close()
	const limit = 1 << 20
	body, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if err != nil {
		return Response{}, err
	}
	if len(body) > limit {
		return Response{}, fmt.Errorf("fixture response exceeds 1 MiB")
	}
	return Response{res.StatusCode, res.Header.Get("Content-Type"), res.Header.Get("Cache-Control"), res.Header.Get("Vary"), body}, nil
}

func jsonValue(raw []byte) (any, error) {
	if !utf8.Valid(raw) {
		return nil, fmt.Errorf("JSON is not valid UTF-8")
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	var value any
	if err := d.Decode(&value); err != nil {
		return nil, err
	}
	var extra any
	if err := d.Decode(&extra); err != io.EOF {
		return nil, fmt.Errorf("trailing data after JSON value")
	}
	return value, nil
}
func mediaType(raw string) (string, error) {
	if raw == "" {
		return "", nil
	}
	v, _, err := mime.ParseMediaType(raw)
	return v, err
}

// Compare keeps array order, missing/null differences and JSON number spelling.
func Compare(a, b Response) error {
	if a.Status != b.Status {
		return fmt.Errorf("HTTP status differs: %d vs %d", a.Status, b.Status)
	}
	left, err := mediaType(a.ContentType)
	if err != nil {
		return fmt.Errorf("before media type: %w", err)
	}
	right, err := mediaType(b.ContentType)
	if err != nil {
		return fmt.Errorf("after media type: %w", err)
	}
	if left != right {
		return fmt.Errorf("media type differs")
	}
	if a.CacheControl != b.CacheControl || a.Vary != b.Vary {
		return fmt.Errorf("cache headers differ")
	}
	if left == "application/json" || strings.HasSuffix(left, "+json") {
		av, err := jsonValue(a.Body)
		if err != nil {
			return fmt.Errorf("before JSON: %w", err)
		}
		bv, err := jsonValue(b.Body)
		if err != nil {
			return fmt.Errorf("after JSON: %w", err)
		}
		if !reflect.DeepEqual(av, bv) {
			return fmt.Errorf("JSON response differs")
		}
		return nil
	}
	if !bytes.Equal(a.Body, b.Body) {
		return fmt.Errorf("response bytes differ")
	}
	return nil
}
```

### `parity_test.go`

```go
package parity

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func response(body string) Response {
	return Response{Status: 200, ContentType: "application/json", CacheControl: "no-store", Body: []byte(body)}
}
func TestComparison(t *testing.T) {
	if err := Compare(response(`{"id":"x","online":false}`), response(`{"online":false,"id":"x"}`)); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, a, b string }{
		{"presence", `{}`, `{"online":null}`}, {"unknown", `{"online":null}`, `{"online":false}`},
		{"array_order", `[1,2]`, `[2,1]`}, {"large_integer", `{"n":9007199254740992}`, `{"n":9007199254740993}`},
		{"number_spelling", `{"n":1}`, `{"n":1.0}`}, {"trailing_json", `{"id":"x"}`, `{"id":"x"}{}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if Compare(response(tc.a), response(tc.b)) == nil {
				t.Fatal("difference lost")
			}
		})
	}
	a, b := response(`{}`), response(`{}`)
	b.Status = 401
	if Compare(a, b) == nil {
		t.Fatal("status lost")
	}
	b = a
	b.CacheControl = "public"
	if Compare(a, b) == nil {
		t.Fatal("cache policy lost")
	}
}
func TestCaptureHTTP(t *testing.T) {
	handler := func(body string) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") != "Bearer fixture-a" {
				http.Error(w, "unauthorized", 401)
				return
			}
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.Header().Set("Cache-Control", "no-store")
			_, _ = w.Write([]byte(body))
		})
	}
	before := httptest.NewServer(handler(`{"id":"x","online":false}`))
	defer before.Close()
	after := httptest.NewServer(handler(`{"online":false,"id":"x"}`))
	defer after.Close()
	client := &http.Client{Timeout: time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	a, err := CaptureGET(context.Background(), client, before.URL, "fixture-a")
	if err != nil {
		t.Fatal(err)
	}
	b, err := CaptureGET(context.Background(), client, after.URL, "fixture-a")
	if err != nil {
		t.Fatal(err)
	}
	if err := Compare(a, b); err != nil {
		t.Fatal(err)
	}
	denied, err := CaptureGET(context.Background(), client, after.URL, "")
	if err != nil {
		t.Fatal(err)
	}
	if Compare(a, denied) == nil {
		t.Fatal("authorization difference lost")
	}
}

func TestInvalidUTF8IsRejected(t *testing.T) {
	bad := response(string([]byte{34, 255, 34}))
	if Compare(bad, bad) == nil {
		t.Fatal("invalid UTF-8 silently normalized")
	}
}
```

## Thực hành thêm

1. Thêm case status giống nhau nhưng Content-Type khác: JSON và plain text. Test phải phát hiện khác biệt.
2. Thêm case array có cùng phần tử nhưng thứ tự khác. Chỉ cho phép sort nếu endpoint contract xác nhận thứ tự không có ý nghĩa.
3. Chọn một GET operation trong catalog. Viết ít nhất bốn cases: thành công, không tìm thấy, sai tenant và provider lỗi. Dữ liệu fixture phải được loại credentials và thông tin người dùng thật.
4. Với operation có pagination, thêm default limit, cursor boundary, empty page và invalid cursor. Ghi riêng kết quả của từng case trước khi đổi trạng thái trong bảng parity.

## Chạy và bằng chứng

Chạy `go test -race -count=1 ./...` sau khi lưu ba file. Bộ code này đã chạy đạt trên Go 1.26.5 với hai httptest servers localhost. Không có production API hoặc upstream thật được gọi trong kiểm tra.

Các test minh họa chính là lời giải cho những invariant cơ bản: object key order, presence, array order, large integers, trailing JSON, status, cache policy và identity khác nhau. Các bài tập thêm bên trên cần bạn bổ sung tests cho contract cụ thể của operation đang port.
