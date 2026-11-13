# Session 037 — Upstream HTTP client engineering

**Nhóm:** Backend thường dùng. Bạn nên đọc trước [Session 036](../036/BAI-HOC.md). Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Qua bài này, bạn sẽ viết được `Fetch` và giải thích vì sao các bước xử lý được đặt theo thứ tự đó. Bạn cũng sẽ dùng ví dụ và test để phân biệt kết quả đúng với những lỗi thường gặp khi áp dụng kỹ thuật này.

## 2. Fundamental concepts

Khi gọi dịch vụ bên ngoài, client cần kiểm soát thời gian chờ, cách tạo URL và lượng dữ liệu được phép đọc. Một query được nối bằng tay có thể bị hiểu sai khi tenant chứa ký tự &, / hoặc dấu cách. net/url giúp mã hóa từng giá trị theo đúng vai trò của nó.

Ví dụ đầu đặt tenant vào query bằng query.Set. Hãy so sánh URL được in với giá trị đọc lại để thấy ký tự đặc biệt được giữ nguyên ý nghĩa.

## 3. Mental model

HTTP client là một resource dùng lâu dài, không chỉ là một lệnh gọi URL. Hãy theo dõi connection, response body, timeout và dung lượng đọc để hiểu chi phí thật của mỗi upstream call.

## 4. Worked examples

```go
package main

import (
	"fmt"
	"net/url"
)

func main() {
	u, _ := url.Parse("https://example.test/api/device")
	query := u.Query()
	query.Set("tenant", "a&b")
	u.RawQuery = query.Encode()
	fmt.Println(u.String())
	fmt.Println(u.Query().Get("tenant"))
}

// Output:
// https://example.test/api/device?tenant=a%26b
// a&b
```

url.Parse tách URL thành các phần để ta không phải xử lý cả chuỗi bằng tay. query.Set đặt tenant thành một giá trị duy nhất, rồi query.Encode đổi dấu & trong a&b thành %26. Vì thế URL in ra chứa a%26b, còn u.Query().Get đọc lại đúng a&b.

Nếu nối trực tiếp tenant=a&b, dấu & sẽ bị hiểu thành dấu tách tham số. Cùng nguyên tắc đó, lab ghép /device vào base path rồi tạo query bằng net/url. Việc ghép URL đúng cần được kiểm tra riêng với timeout, status và nội dung response.

Ví dụ thứ hai: Nếu client.Do trả lỗi mạng, resp có thể nil nên chưa thể gọi resp.Body.Close. Khi Do thành công, body trở thành tài nguyên caller phải đóng ở mọi nhánh, kể cả nhánh status lỗi. Việc đọc body cũng cần có giới hạn để server xấu không khiến client dùng bộ nhớ vô hạn.

## 5. Why & Trade-offs

Client và Transport nên được dùng lại để tận dụng kết nối đã mở. Caller vẫn phải đóng body của từng response; đọc tới EOF khi phù hợp giúp tái sử dụng kết nối nhưng không nên drain vô hạn một body không đáng tin. Timeout giới hạn việc chờ ở client, không chứng minh server chưa thực hiện thao tác ghi.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu chính thức 1](https://pkg.go.dev/net/http#Client)
- [Tài liệu chính thức 2](https://pkg.go.dev/net/url)

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

#### Bài tập 1 — Viết mã

Viết function theo tên, parameters và return types đã cho:

```go
func Fetch(ctx context.Context, client *http.Client, base, tenant, token string) (Device, error)
```

Hãy giữ các hành vi sau khi triển khai:

- Client không được nil và phải có Timeout dương. Base URL cần scheme http/https, host hợp lệ và không chứa username/password.
- Thêm /device vào base path, mã hóa tenant trong query bằng net/url và gửi Bearer auth. Không ghép thẳng tenant vào chuỗi URL.
- Khi status khác 200, trả StatusError; đóng body ở mọi response đã nhận thành công. Lỗi gọi HTTP phải được giữ để errors.Is nhận ra nguyên nhân.
- Với status 200, body không vượt 4096 byte và chỉ chứa một JSON Device có ID không rỗng. Trường lạ hoặc tài liệu JSON thứ hai đều phải bị từ chối.


#### Bài tập 2 — Giải thích

Vì sao không defer resp.Body.Close() ngay sau client.Do trước khi kiểm tra lỗi? Timeout có chứng minh server chưa ghi dữ liệu không?

Hãy giải thích bằng một tình huống cụ thể: dữ liệu hoặc công việc nào bị ảnh hưởng, rồi bạn sẽ kiểm tra điều gì để phát hiện vấn đề. So sánh với [đáp án](../037/BAI-HOC.md#solutions) sau khi tự trả lời.

#### Dự đoán output

Trước khi chạy đoạn dưới trong package của ví dụ, hãy viết ra từng dòng mà bạn nghĩ chương trình sẽ in. Giải thích kết quả dựa vào giá trị và thứ tự gọi hàm, thay vì đoán theo tốc độ chạy.

```go
_, err := Fetch(context.Background(), &http.Client{}, "http://example.test", "a", "token")
fmt.Println(err != nil)
```

#### Tìm và sửa lỗi

Đoạn sau cố ý có lỗi và chỉ là phần trích để bạn phân tích. Hãy tìm tình huống làm nó trả sai kết quả hoặc dùng tài nguyên sai, rồi đề xuất sửa ở đâu. Cuối cùng, nêu một test đủ cụ thể để lỗi đó không quay lại.

```go
resp, err := client.Do(req)
defer resp.Body.Close()
if err != nil {
	return Device{}, err
}
```

### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

```go
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"time"
)

type Device struct {
	ID string `json:"id"`
}
type StatusError struct{ Code int }

func (e *StatusError) Error() string { return fmt.Sprintf("upstream status %d", e.Code) }

func Fetch(ctx context.Context, client *http.Client, base, tenant, token string) (Device, error) {
	panic("exercise not implemented")
}

func main() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, `{"id":"d1"}`) }))
	defer srv.Close()
	d, err := Fetch(context.Background(), &http.Client{Timeout: time.Second}, srv.URL, "a/b", "secret")
	fmt.Println(d.ID, err)
}

// References keep the intentional starter compiling before implementation.
var (
	_ = context.Background
	_ = json.Valid
	_ = errors.New
	_ = fmt.Sprint
	_ = io.EOF
	_ = http.MethodGet
	_ = httptest.NewRecorder
	_ = url.Parse
	_ = strings.TrimSpace
	_ = time.Second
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
func Fetch(ctx context.Context, client *http.Client, base, tenant, token string) (Device, error)
```

Trước khi gửi request, kiểm tra client khác nil, Timeout dương và base URL dùng http hoặc https, có host và không chứa username/password. Giữ base path khi thêm /device, dùng query.Set cho tenant và gắn Authorization theo dạng Bearer. Tạo request bằng context để tín hiệu hủy của bên gọi tiếp tục tới HTTP client.

Sau client.Do, kiểm tra err trước khi dùng resp; có lỗi thì bọc bằng %w để errors.Is còn nhận ra nguyên nhân. Chỉ khi Do thành công mới defer resp.Body.Close, và giữ bước đóng này cả ở nhánh status lỗi. Status khác 200 trả StatusError. Với status 200, đọc nhiều nhất 4097 byte để biết có vượt mức 4096 không, rồi decode đúng một Device có ID hợp lệ, từ chối trường lạ và dữ liệu JSON phía sau.

```sh
GOWORK=off GOTOOLCHAIN=local go test -tags exercise ./exercises/b18
```

### Đáp án bài tập 2

Khi Do trả lỗi, resp có thể nil. Nếu defer resp.Body.Close trước khi xét err, hàm sẽ panic thay vì trả lỗi mạng ban đầu. Sau khi Do thành công, caller sở hữu body và phải đóng nó trên mọi đường trả về, kể cả khi status không phải 200.

Nên dùng lại Client và Transport để tận dụng connection pool. Đọc hết body khi phù hợp giúp tái sử dụng kết nối, nhưng không nên drain vô hạn một body xấu. Timeout chỉ nói client ngừng chờ; nó không chứng minh server chưa ghi dữ liệu, nên thử lại thao tác ghi cần cơ chế chống trùng riêng.

### Đáp án dự đoán output

Kết quả của đoạn trong bài tập là `true`.

Client không đặt timeout bị từ chối trước khi tạo lời gọi mạng. Vì vậy err khác nil và chương trình in true mà không cần truy cập example.test.

### Đáp án tìm và sửa lỗi

Đặt kiểm tra err ngay sau client.Do, rồi mới defer resp.Body.Close khi đã có response hợp lệ. Dùng transport giả trả lỗi để xác nhận hàm không panic, và body giả ghi nhận Close để kiểm tra nhánh status lỗi vẫn đóng tài nguyên. Giữ lỗi transport bằng %w khi trả lên.

Bạn có thể đối chiếu [bài học](../037/BAI-HOC.md) và [code đầy đủ và tests](BAI-HOC.md#solutions) để chọn trường hợp kiểm tra tương ứng.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session037

go 1.25.0
```

#### `main.go`

```go
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"time"
)

type Device struct {
	ID string `json:"id"`
}
type StatusError struct{ Code int }

func (e *StatusError) Error() string { return fmt.Sprintf("upstream status %d", e.Code) }

func Fetch(ctx context.Context, client *http.Client, base, tenant, token string) (Device, error) {
	if client == nil || client.Timeout <= 0 {
		return Device{}, errors.New("bounded client required")
	}
	if tenant == "" || token == "" {
		return Device{}, errors.New("tenant and token required")
	}
	u, err := url.Parse(base)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil {
		return Device{}, errors.New("invalid base URL")
	}
	u.Path = strings.TrimRight(u.Path, "/") + "/device"
	u.RawPath = ""
	u.Fragment = ""
	q := u.Query()
	q.Set("tenant", tenant)
	u.RawQuery = q.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return Device{}, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := client.Do(req)
	if err != nil {
		return Device{}, fmt.Errorf("fetch: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Device{}, &StatusError{Code: resp.StatusCode}
	}
	const limit = 4096
	raw, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return Device{}, err
	}
	if len(raw) > limit {
		return Device{}, errors.New("response too large")
	}
	var device Device
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&device); err != nil {
		return Device{}, fmt.Errorf("decode: %w", err)
	}
	if err := dec.Decode(new(any)); err != io.EOF {
		return Device{}, errors.New("trailing JSON")
	}
	if device.ID == "" {
		return Device{}, errors.New("missing device ID")
	}
	return device, nil
}

func main() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, `{"id":"d1"}`) }))
	defer srv.Close()
	d, err := Fetch(context.Background(), &http.Client{Timeout: time.Second}, srv.URL, "a/b", "secret")
	fmt.Println(d.ID, err)
}
```


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `main_test.go`

```go
package main

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestFetch(t *testing.T) {
	body := `{"id":"d1"}`
	code := 200
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/device" || r.URL.Query().Get("tenant") != "a/b &x" || r.Header.Get("Authorization") != "Bearer secret" {
			t.Error("request", r.URL)
		}
		w.WriteHeader(code)
		_, _ = io.WriteString(w, body)
	}))
	defer srv.Close()
	client := &http.Client{Timeout: time.Second}
	d, err := Fetch(context.Background(), client, srv.URL, "a/b &x", "secret")
	if d.ID != "d1" || err != nil {
		t.Fatal(d, err)
	}
	for _, raw := range []string{`{}`, `{"id":"x"} {}`, strings.Repeat("x", 4097), `{"id":"x","extra":1}`} {
		body = raw
		_, err = Fetch(context.Background(), client, srv.URL, "a/b &x", "secret")
		if err == nil {
			t.Fatal(raw)
		}
	}
	code = 503
	_, err = Fetch(context.Background(), client, srv.URL, "a/b &x", "secret")
	var status *StatusError
	if !errors.As(err, &status) || status.Code != 503 {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = Fetch(ctx, client, srv.URL, "a/b &x", "secret")
	if !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if _, err = Fetch(context.Background(), client, "ftp://host", "a", "b"); err == nil {
		t.Fatal("scheme")
	}
	if _, err = Fetch(context.Background(), &http.Client{}, srv.URL, "a", "b"); err == nil {
		t.Fatal("timeout")
	}
}
```


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
