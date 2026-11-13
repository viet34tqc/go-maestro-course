# Session 036 — HTTP server, middleware và streaming

**Nhóm:** Backend thường dùng. Bạn nên đọc trước [Session 030](../030/BAI-HOC.md); [Session 031](../031/BAI-HOC.md). Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Qua bài này, bạn sẽ viết được `NewHandler` và giải thích vì sao các bước xử lý được đặt theo thứ tự đó. Bạn cũng sẽ dùng ví dụ và test để phân biệt kết quả đúng với những lỗi thường gặp khi áp dụng kỹ thuật này.

## 2. Fundamental concepts

HTTP handler vừa đọc dữ liệu request vừa quyết định status, header và body của response. Router chọn handler theo đường dẫn và phương thức; middleware bọc handler để làm việc chung như gắn header. Những bước này cần có thứ tự, vì khi bắt đầu ghi body thì phản hồi có thể đã được gửi đi.

Ví dụ đầu dùng httptest để gọi handler ngay trong bộ nhớ. Nó cho thấy cách chọn status 201 trước khi ghi nội dung, không cần mở cổng mạng.

## 3. Mental model

Một HTTP request đi qua chuỗi middleware rồi tới handler. Mỗi lớp nên có trách nhiệm rõ và biết response đã được ghi hay chưa; thứ tự middleware là một phần của behavior.

## 4. Worked examples

```go
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

func main() {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusCreated)
		fmt.Fprintln(w, "created")
	})
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest("POST", "/devices", nil))
	fmt.Println(recorder.Code)
	fmt.Print(recorder.Body.String())
}

// Output:
// 201
// created
```

Handler đặt Content-Type rồi gọi WriteHeader với StatusCreated, nên recorder ghi nhận mã 201. Sau đó Fprintln ghi created cùng dấu xuống dòng vào body. Main đọc lại cả status và body, tạo đúng hai dòng kết quả được ghi dưới chương trình.

Nếu đảo thứ tự và ghi body trước, net/http sẽ tự chọn 200 cho lần ghi đầu. Gọi WriteHeader sau đó không đổi được mã đã gửi. Vì vậy cần hoàn tất kiểm tra đầu vào và chọn status trước bước Encode hoặc Write đầu tiên.

Ví dụ thứ hai: Sau khi đã gửi bản ghi đầu trong NDJSON stream, handler không thể đổi HTTP status thành 500 giữa chừng. Nó cần một quy ước lỗi trong stream hoặc đóng stream. Flush giúp đẩy dữ liệu ra sớm nhưng không làm phản hồi đã gửi quay lại trạng thái chưa bắt đầu.

## 5. Why & Trade-offs

Hãy kiểm tra dữ liệu và quyết định status trước lần ghi body đầu tiên. Với stream, cần quy ước trước cách báo lỗi sau khi đã gửi một phần dữ liệu, vì lúc đó không đổi được mã HTTP. Giới hạn body và decoder chặt giúp phát hiện dữ liệu sai sớm, trước khi handler thực hiện công việc tiếp theo.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu chính thức 1](https://pkg.go.dev/net/http)
- [Tài liệu chính thức 2](https://pkg.go.dev/net/http/httptest)

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

#### Bài tập 1 — Viết mã

Viết function theo tên, parameters và return types đã cho:

```go
func NewHandler() http.Handler
```

Hãy giữ các hành vi sau khi triển khai:

- POST tới route đã định phải trả 201 và JSON có tenant/name. Từ chối tên rỗng, trường lạ, JSON thứ hai phía sau và body lớn hơn 1024 byte.
- Theo quy tắc đơn giản của bài, Content-Type phải đúng application/json; khác thì trả 415. Sai phương thức trả 405, sai đường dẫn trả 404.
- GET /events phải gửi hai bản ghi NDJSON, mỗi bản một dòng, và flush dữ liệu. Middleware vẫn phải gắn header X-Course cho phản hồi.


#### Bài tập 2 — Giải thích

Nếu đã ghi body rồi mới gọi WriteHeader(400), client nhận mã nào? Khi đang gửi stream, có thể đổi mã HTTP giữa chừng không?

Hãy giải thích bằng một tình huống cụ thể: dữ liệu hoặc công việc nào bị ảnh hưởng, rồi bạn sẽ kiểm tra điều gì để phát hiện vấn đề. So sánh với [đáp án](../036/BAI-HOC.md#solutions) sau khi tự trả lời.

#### Dự đoán output

Trước khi chạy đoạn dưới trong package của ví dụ, hãy viết ra từng dòng mà bạn nghĩ chương trình sẽ in. Giải thích kết quả dựa vào giá trị và thứ tự gọi hàm, thay vì đoán theo tốc độ chạy.

```go
r := httptest.NewRequest("GET", "/tenants/a/echo", nil)
w := httptest.NewRecorder()
NewHandler().ServeHTTP(w, r)
fmt.Println(w.Code, w.Header().Get("X-Course"))
```

#### Tìm và sửa lỗi

Đoạn sau cố ý có lỗi và chỉ là phần trích để bạn phân tích. Hãy tìm tình huống làm nó trả sai kết quả hoặc dùng tài nguyên sai, rồi đề xuất sửa ở đâu. Cuối cùng, nêu một test đủ cụ thể để lỗi đó không quay lại.

```go
_ = json.NewEncoder(w).Encode(map[string]string{"result": "created"})
w.Header().Set("Content-Type", "application/json")
w.WriteHeader(http.StatusCreated)
```

### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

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
	panic("exercise not implemented")
}

func main() {
	r := httptest.NewRequest("POST", "/tenants/demo/echo", strings.NewReader(`{"name":"Go"}`))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	NewHandler().ServeHTTP(w, r)
	fmt.Println(w.Code, strings.TrimSpace(w.Body.String()))
}

// References keep the intentional starter compiling before implementation.
var (
	_ = json.Valid
	_ = fmt.Sprint
	_ = io.EOF
	_ = http.MethodGet
	_ = httptest.NewRecorder
	_ = strings.TrimSpace
)
```


### Cách tự kiểm tra

So yêu cầu với từng nhánh trong bài làm: input thông thường, input không hợp lệ và điều kiện biên. Sau đó mở phần tests ở [lời giải](BAI-HOC.md#solutions) để xem còn trường hợp nào bạn bỏ sót. Nếu chạy thử, đặt bài làm và tests trong cùng module; không đặt cả starter và reference cạnh nhau vì chúng có thể khai báo trùng tên.

<a id="solutions"></a>

## 7. Solutions

Hãy thử làm bài tập trước, rồi mở phần dưới để đối chiếu cách làm, code và tests.

<details>
<summary>Xem lời giải và code đầy đủ</summary>

<!-- BEGIN SOLUTIONS -->

### Cách suy nghĩ và đáp án


### Đáp án bài tập 1

Hàm cần giữ nguyên tên, tham số và kiểu trả về sau:

```go
func NewHandler() http.Handler
```

Tạo router với các route mà test yêu cầu rồi bọc middleware gắn X-Course. Với POST, kiểm tra Content-Type đúng application/json theo quy tắc bài này, giới hạn body ở 1024 byte và dùng decoder từ chối trường lạ. Sau lần Decode đầu, đọc thêm để xác nhận không còn tài liệu JSON thứ hai; kiểm tra tên hợp lệ rồi mới ghi 201 cùng JSON tenant/name.

Để router trả đúng 404 và 405, giữ route cùng method đã nêu thay vì nhận mọi request vào một nhánh chung. Với GET /events, ghi hai bản ghi JSON mỗi bản trên một dòng rồi flush để đẩy dữ liệu ra sớm. Sau khi đã bắt đầu stream, không còn đổi status HTTP giữa chừng được.

```sh
GOWORK=off GOTOOLCHAIN=local go test -tags exercise ./exercises/b17
```

### Đáp án bài tập 2

Lần ghi body đầu tiên ngầm gửi 200 nếu chưa có WriteHeader. Vì response đã bắt đầu, gọi WriteHeader(400) sau đó không sửa được mã client nhận. Hãy kiểm tra dữ liệu và chọn mã phản hồi trước khi ghi body.

Với streaming, lỗi có thể xảy ra sau khi một phần dữ liệu đã gửi. Khi đó cần quy ước báo lỗi trong stream hoặc kết thúc stream, thay vì giả vờ đổi HTTP status. Recorder kiểm tra được mã và cờ Flushed; muốn biết client có nhận dữ liệu từng đợt hoặc xử lý disconnect ra sao thì cần thử với server thực.

### Đáp án dự đoán output

Kết quả của đoạn trong bài tập là `405 b17`.

Router trả 405 vì phương thức không được route hỗ trợ. Middleware vẫn chạy quanh router và gắn X-Course bằng b17, nên header vẫn xuất hiện trên phản hồi lỗi.

### Đáp án tìm và sửa lỗi

Chuyển việc kiểm tra và gọi WriteHeader lên trước Encode hoặc Write đầu tiên. Sau khi body đã ghi, cố gọi mã lỗi khác không sửa được response. Dùng httptest.ResponseRecorder để xác nhận dữ liệu không hợp lệ nhận mã lỗi ngay từ đầu và không có body thành công bị ghi trước đó.

Bạn có thể đối chiếu [bài học](../036/BAI-HOC.md) và [code đầy đủ và tests](BAI-HOC.md#solutions) để chọn trường hợp kiểm tra tương ứng.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session036

go 1.25.0
```

#### `main.go`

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


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `main_test.go`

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


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
