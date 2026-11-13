# Session 036 — Lời giải: HTTP server, middleware và streaming

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Hàm cần giữ nguyên tên, tham số và kiểu trả về sau:

```go
func NewHandler() http.Handler
```

Tạo router với các route mà test yêu cầu rồi bọc middleware gắn X-Course. Với POST, kiểm tra Content-Type đúng application/json theo quy tắc bài này, giới hạn body ở 1024 byte và dùng decoder từ chối trường lạ. Sau lần Decode đầu, đọc thêm để xác nhận không còn tài liệu JSON thứ hai; kiểm tra tên hợp lệ rồi mới ghi 201 cùng JSON tenant/name.

Để router trả đúng 404 và 405, giữ route cùng method đã nêu thay vì nhận mọi request vào một nhánh chung. Với GET /events, ghi hai bản ghi JSON mỗi bản trên một dòng rồi flush để đẩy dữ liệu ra sớm. Sau khi đã bắt đầu stream, không còn đổi status HTTP giữa chừng được.

```sh
GOWORK=off GOTOOLCHAIN=local go test -tags exercise ./exercises/b17
```

## Đáp án bài tập 2

Lần ghi body đầu tiên ngầm gửi 200 nếu chưa có WriteHeader. Vì response đã bắt đầu, gọi WriteHeader(400) sau đó không sửa được mã client nhận. Hãy kiểm tra dữ liệu và chọn mã phản hồi trước khi ghi body.

Với streaming, lỗi có thể xảy ra sau khi một phần dữ liệu đã gửi. Khi đó cần quy ước báo lỗi trong stream hoặc kết thúc stream, thay vì giả vờ đổi HTTP status. Recorder kiểm tra được mã và cờ Flushed; muốn biết client có nhận dữ liệu từng đợt hoặc xử lý disconnect ra sao thì cần thử với server thực.

## Đáp án dự đoán output

Kết quả của đoạn trong bài tập là `405 b17`.

Router trả 405 vì phương thức không được route hỗ trợ. Middleware vẫn chạy quanh router và gắn X-Course bằng b17, nên header vẫn xuất hiện trên phản hồi lỗi.

## Đáp án tìm và sửa lỗi

Chuyển việc kiểm tra và gọi WriteHeader lên trước Encode hoặc Write đầu tiên. Sau khi body đã ghi, cố gọi mã lỗi khác không sửa được response. Dùng httptest.ResponseRecorder để xác nhận dữ liệu không hợp lệ nhận mã lỗi ngay từ đầu và không có body thành công bị ghi trước đó.

Bạn có thể đối chiếu [bài học](../036/BAI-HOC.md) và [code đầy đủ và tests](LOI-GIAI.md) để chọn trường hợp kiểm tra tương ứng.


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session036

go 1.25.0
```

### `main.go`

```go
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
)

func NewHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /tenants/{tenant}/echo", func(w http.ResponseWriter, r *http.Request) {
		tenant := r.PathValue("tenant")
		if strings.TrimSpace(tenant) == "" {
			http.Error(w, "tenant required", 400)
			return
		}
		if r.Header.Get("Content-Type") != "application/json" {
			http.Error(w, "JSON required", 415)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 1024)
		var input struct {
			Name string `json:"name"`
		}
		dec := json.NewDecoder(r.Body)
		dec.DisallowUnknownFields()
		if err := dec.Decode(&input); err != nil {
			http.Error(w, "invalid JSON", 400)
			return
		}
		if err := dec.Decode(new(any)); err != io.EOF {
			http.Error(w, "one JSON value required", 400)
			return
		}
		if strings.TrimSpace(input.Name) == "" {
			http.Error(w, "name required", 400)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]string{"tenant": tenant, "name": input.Name})
	})
	mux.HandleFunc("GET /events", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/x-ndjson")
		rc := http.NewResponseController(w)
		for _, v := range []int{1, 2} {
			if r.Context().Err() != nil {
				return
			}
			if err := json.NewEncoder(w).Encode(map[string]int{"sequence": v}); err != nil {
				return
			}
			if err := rc.Flush(); err != nil {
				return
			}
		}
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Header().Set("X-Course", "b17"); mux.ServeHTTP(w, r) })
}

func main() {
	r := httptest.NewRequest("POST", "/tenants/demo/echo", strings.NewReader(`{"name":"Go"}`))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	NewHandler().ServeHTTP(w, r)
	fmt.Println(w.Code, strings.TrimSpace(w.Body.String()))
}
```


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `main_test.go`

```go
package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHandler(t *testing.T) {
	h := NewHandler()
	for _, tc := range []struct {
		method, path, body, ct string
		code                   int
	}{
		{"POST", "/tenants/a/echo", `{"name":"Go"}`, "application/json", 201},
		{"POST", "/tenants/a/echo", `{"name":""}`, "application/json", 400},
		{"POST", "/tenants/a/echo", `{"name":"Go","oops":1}`, "application/json", 400},
		{"POST", "/tenants/a/echo", `{"name":"Go"} {}`, "application/json", 400},
		{"POST", "/tenants/a/echo", `{`, "application/json", 400},
		{"POST", "/tenants/a/echo", `{"name":"` + strings.Repeat("x", 1100) + `"}`, "application/json", 400},
		{"POST", "/tenants/a/echo", `{}`, "text/plain", 415},
		{"GET", "/tenants/a/echo", "", "", 405},
		{"GET", "/missing", "", "", 404},
	} {
		r := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
		r.Header.Set("Content-Type", tc.ct)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.code || w.Header().Get("X-Course") != "b17" {
			t.Fatalf("%+v got %d", tc, w.Code)
		}
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/events", nil))
	if !w.Flushed || strings.Count(w.Body.String(), "\n") != 2 {
		t.Fatal(w.Body.String())
	}
}
```


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
