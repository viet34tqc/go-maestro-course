# Session 047 — Lời giải: Configuration defaults, validation và reload

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Hàm cần giữ nguyên tên, tham số và kiểu trả về sau:

```go
func ParseConfig(data []byte, env map[string]string) (Config, error)
```

Tạo cấu trúc raw với giá trị mặc định dev, http://localhost:8080 và 2s rồi decode dữ liệu JSON vào đó. Bật DisallowUnknownFields để lỗi gõ sai tên trường được phát hiện. Decode thêm một lần và yêu cầu EOF, nhờ vậy không bỏ qua tài liệu thứ hai phía sau.

Sau file mới áp dụng các key APP_ENV, APP_BASE_URL và APP_TIMEOUT từ env. Kiểm tra môi trường thuộc danh sách cho phép, URL có scheme/host hợp lệ và không chứa username/password; prod phải dùng HTTPS. Parse timeout rồi yêu cầu giá trị dương. Chỉ sau khi mọi kiểm tra đạt mới trả Config và công bố snapshot; reload lỗi phải giữ nguyên bản đang dùng.

```sh
GOWORK=off GOTOOLCHAIN=local go test -tags exercise ./exercises/b24
```

## Đáp án bài tập 2

Khi sửa từng field của struct dùng chung, request có thể thấy Timeout mới cùng BaseURL cũ, ngoài nguy cơ data race. Tạo Config mới, kiểm tra nó rồi thay con trỏ một lần giúp request chọn được một bản hoàn chỉnh. Request cũng cần Load một lần, vì nhiều lần Load giữa công việc có thể lấy nhiều thế hệ cấu hình.

Atomic.Pointer không bảo vệ nội dung của map sau con trỏ. Nếu Config chứa map, cần sao chép sâu hoặc bảo đảm không ai sửa bản đã publish. Test reload lỗi nên so sánh snapshot sau lỗi với bản hợp lệ trước đó để xác nhận cấu hình tốt không bị thay bằng giá trị rỗng.

## Đáp án dự đoán output

Kết quả của đoạn trong bài tập là `0s true`.

APP_TIMEOUT ghi đè 3s trong file bằng 0s, rồi bước kiểm tra từ chối thời gian không dương. Hàm trả Config rỗng và lỗi, nên Timeout là 0s và phép kiểm tra lỗi in true.

## Đáp án tìm và sửa lỗi

Không sửa current.Timeout rồi current.BaseURL trên struct đang dùng chung. Tạo một Config mới, kiểm tra toàn bộ rồi publish một lần; nếu có map hoặc slice, bảo đảm dữ liệu bên trong không bị sửa sau đó. Test reload lỗi cần thấy snapshot cũ giữ nguyên, còn reader dùng một lần Load cho cả công việc.

Bạn có thể đối chiếu [bài học](../047/BAI-HOC.md) và [code đầy đủ và tests](LOI-GIAI.md) để chọn trường hợp kiểm tra tương ứng.


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session047

go 1.25.0
```

### `main.go`

```go
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"strings"
	"sync/atomic"
	"time"
)

type Config struct {
	Environment string
	BaseURL     string
	Timeout     time.Duration
}
type Snapshot struct{ current atomic.Pointer[Config] }

func (s *Snapshot) Store(c Config) { copy := c; s.current.Store(&copy) }
func (s *Snapshot) Load() (Config, bool) {
	p := s.current.Load()
	if p == nil {
		return Config{}, false
	}
	return *p, true
}

func ParseConfig(data []byte, env map[string]string) (Config, error) {
	// JSON is a YAML 1.2 subset; this stdlib model does not parse general YAML.
	raw := struct {
		Environment string `json:"environment"`
		BaseURL     string `json:"base_url"`
		Timeout     string `json:"timeout"`
	}{"dev", "http://localhost:8080", "2s"}
	dec := json.NewDecoder(strings.NewReader(string(data)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&raw); err != nil {
		return Config{}, err
	}
	if err := dec.Decode(new(any)); err != io.EOF {
		return Config{}, errors.New("one document required")
	}
	for key, value := range env {
		switch key {
		case "APP_ENV":
			raw.Environment = value
		case "APP_BASE_URL":
			raw.BaseURL = value
		case "APP_TIMEOUT":
			raw.Timeout = value
		}
	}
	if raw.Environment != "dev" && raw.Environment != "test" && raw.Environment != "prod" {
		return Config{}, errors.New("invalid environment")
	}
	u, err := url.Parse(raw.BaseURL)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil {
		return Config{}, errors.New("invalid URL")
	}
	if raw.Environment == "prod" && u.Scheme != "https" {
		return Config{}, errors.New("production requires HTTPS")
	}
	timeout, err := time.ParseDuration(raw.Timeout)
	if err != nil || timeout <= 0 {
		return Config{}, errors.New("timeout must be positive")
	}
	return Config{raw.Environment, raw.BaseURL, timeout}, nil
}

func main() {
	cfg, err := ParseConfig([]byte(`{"timeout":"3s"}`), map[string]string{"APP_ENV": "test"})
	var snapshots Snapshot
	if err == nil {
		snapshots.Store(cfg)
	}
	current, _ := snapshots.Load()
	fmt.Println(current.Environment, current.Timeout, err)
}
```


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `main_test.go`

```go
package main

import (
	"testing"
	"time"
)

func TestParseConfig(t *testing.T) {
	cfg, err := ParseConfig([]byte(`{}`), nil)
	if err != nil || cfg.Timeout != 2*time.Second || cfg.Environment != "dev" {
		t.Fatal(cfg, err)
	}
	cfg, err = ParseConfig([]byte(`{"timeout":"3s"}`), map[string]string{"APP_ENV": "prod", "APP_BASE_URL": "https://example.test", "APP_TIMEOUT": "5s"})
	if err != nil || cfg.Timeout != 5*time.Second || cfg.Environment != "prod" {
		t.Fatal(cfg, err)
	}
	for _, raw := range []string{`{"timeout":"0s"}`, `{"timeout":"-1s"}`, `{"environment":"oops"}`, `{"environment":"prod"}`, `{"unknown":1}`, `{} {}`, `{"base_url":"ftp://host"}`} {
		if _, err := ParseConfig([]byte(raw), nil); err == nil {
			t.Fatal(raw)
		}
	}
	var store Snapshot
	if _, ok := store.Load(); ok {
		t.Fatal("uninitialized")
	}
	store.Store(cfg)
	copy, _ := store.Load()
	copy.BaseURL = "changed"
	same, _ := store.Load()
	if same.BaseURL != cfg.BaseURL {
		t.Fatal("alias")
	}
	// Invalid candidate never replaces the last valid snapshot.
	before, _ := store.Load()
	candidate, err := ParseConfig([]byte(`{"timeout":"bad"}`), nil)
	if err == nil {
		store.Store(candidate)
	}
	after, _ := store.Load()
	if before != after {
		t.Fatal("lost config")
	}
}
```


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
