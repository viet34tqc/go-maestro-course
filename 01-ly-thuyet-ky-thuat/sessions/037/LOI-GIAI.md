# Session 037 — Lời giải: Upstream HTTP client engineering

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Hàm cần giữ nguyên tên, tham số và kiểu trả về sau:

```go
func Fetch(ctx context.Context, client *http.Client, base, tenant, token string) (Device, error)
```

Trước khi gửi request, kiểm tra client khác nil, Timeout dương và base URL dùng http hoặc https, có host và không chứa username/password. Giữ base path khi thêm /device, dùng query.Set cho tenant và gắn Authorization theo dạng Bearer. Tạo request bằng context để tín hiệu hủy của bên gọi tiếp tục tới HTTP client.

Sau client.Do, kiểm tra err trước khi dùng resp; có lỗi thì bọc bằng %w để errors.Is còn nhận ra nguyên nhân. Chỉ khi Do thành công mới defer resp.Body.Close, và giữ bước đóng này cả ở nhánh status lỗi. Status khác 200 trả StatusError. Với status 200, đọc nhiều nhất 4097 byte để biết có vượt mức 4096 không, rồi decode đúng một Device có ID hợp lệ, từ chối trường lạ và dữ liệu JSON phía sau.

```sh
GOWORK=off GOTOOLCHAIN=local go test -tags exercise ./exercises/b18
```

## Đáp án bài tập 2

Khi Do trả lỗi, resp có thể nil. Nếu defer resp.Body.Close trước khi xét err, hàm sẽ panic thay vì trả lỗi mạng ban đầu. Sau khi Do thành công, caller sở hữu body và phải đóng nó trên mọi đường trả về, kể cả khi status không phải 200.

Nên dùng lại Client và Transport để tận dụng connection pool. Đọc hết body khi phù hợp giúp tái sử dụng kết nối, nhưng không nên drain vô hạn một body xấu. Timeout chỉ nói client ngừng chờ; nó không chứng minh server chưa ghi dữ liệu, nên thử lại thao tác ghi cần cơ chế chống trùng riêng.

## Đáp án dự đoán output

Kết quả của đoạn trong bài tập là `true`.

Client không đặt timeout bị từ chối trước khi tạo lời gọi mạng. Vì vậy err khác nil và chương trình in true mà không cần truy cập example.test.

## Đáp án tìm và sửa lỗi

Đặt kiểm tra err ngay sau client.Do, rồi mới defer resp.Body.Close khi đã có response hợp lệ. Dùng transport giả trả lỗi để xác nhận hàm không panic, và body giả ghi nhận Close để kiểm tra nhánh status lỗi vẫn đóng tài nguyên. Giữ lỗi transport bằng %w khi trả lên.

Bạn có thể đối chiếu [bài học](../037/BAI-HOC.md) và [code đầy đủ và tests](LOI-GIAI.md) để chọn trường hợp kiểm tra tương ứng.


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session037

go 1.25.0
```

### `main.go`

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


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `main_test.go`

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


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
