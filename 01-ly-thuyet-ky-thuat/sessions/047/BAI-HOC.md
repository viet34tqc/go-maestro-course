# Session 047 — Configuration defaults, validation và reload

**Nhóm:** Backend thường dùng. Bạn nên đọc trước [Session 029](../029/BAI-HOC.md); [Session 033](../033/BAI-HOC.md). Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Qua bài này, bạn sẽ viết được `ParseConfig` và giải thích vì sao các bước xử lý được đặt theo thứ tự đó. Bạn cũng sẽ dùng ví dụ và test để phân biệt kết quả đúng với những lỗi thường gặp khi áp dụng kỹ thuật này.

## 2. Fundamental concepts

Khi service đọc lại cấu hình trong lúc đang nhận request, từng request cần một bộ giá trị nhất quán. Nếu sửa Timeout trước rồi mới sửa BaseURL trên cùng struct, request có thể đọc được nửa cũ nửa mới. Snapshot là một bản cấu hình hoàn chỉnh mà request chỉ đọc trong suốt công việc của nó.

Cách làm là tạo bản mới riêng, kiểm tra đầy đủ rồi thay con trỏ một lần. Ví dụ đầu dùng atomic.Pointer để thấy người đang giữ bản cũ vẫn có thể đọc nguyên bản đó sau khi bản mới đã được công bố.

## 3. Mental model

Reload cấu hình giống thay một snapshot đang phục vụ. Chuẩn bị và validate bản mới trước; chỉ publish khi toàn bộ bản đó hợp lệ để request không nhìn thấy trạng thái đang sửa dở.

## 4. Worked examples

```go
package main

import (
	"fmt"
	"sync/atomic"
)

type Config struct {
	URL     string
	Timeout int
}

func main() {
	var current atomic.Pointer[Config]
	current.Store(&Config{URL: "https://a.test", Timeout: 2})
	old := current.Load()
	current.Store(&Config{URL: "https://b.test", Timeout: 3})
	fmt.Println(old.URL, old.Timeout)
	fmt.Println(current.Load().URL, current.Load().Timeout)
}

// Output:
// https://a.test 2
// https://b.test 3
```

Lần Store đầu đặt con trỏ tới cấu hình a.test với timeout 2. Biến old giữ địa chỉ của bản này, rồi lần Store sau chuyển current tới bản b.test với timeout 3. Vì chương trình không sửa nội dung bản cũ, old vẫn cho cặp a.test/2 trong khi Load mới cho b.test/3.

Atomic.Pointer bảo vệ thao tác thay địa chỉ, không tự biến object phía sau thành bất biến. Nếu Config có map hoặc slice và nơi khác sửa nội dung dùng chung, dữ liệu vẫn có thể đổi hoặc bị race. Request nên Load một lần rồi dùng bản đó, còn nơi publish phải giữ quy tắc không sửa hoặc sao chép sâu khi cần.

Ví dụ thứ hai: File đặt timeout 3s nhưng APP_TIMEOUT có giá trị 0s thì giá trị sau cùng là 0s và phải bị từ chối. Không được âm thầm quay về 3s, vì như vậy người vận hành sẽ tưởng override đã có tác dụng. Lab dùng encoding/json để đọc tập con JSON của YAML 1.2, không đọc được mọi cú pháp YAML như timeout: 3s.

## 5. Why & Trade-offs

Bản snapshot đã publish phải được coi là chỉ đọc. Với Config chỉ có string và duration, copy theo giá trị là đủ; nếu thêm map hoặc slice thì cần xét sao chép sâu để tránh chia sẻ vùng nhớ bị sửa. Khi cấu hình điều khiển client hoặc pool, reload còn phải quản lý vòng đời tài nguyên cũ, không chỉ thay địa chỉ cấu hình.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu chính thức 1](https://pkg.go.dev/sync/atomic)
- [Tài liệu chính thức 2](https://yaml.org/spec/1.2.2/)
- [Tài liệu chính thức 3](https://pkg.go.dev/gopkg.in/yaml.v3)

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

#### Bài tập 1 — Viết mã

Viết function theo tên, parameters và return types đã cho:

```go
func ParseConfig(data []byte, env map[string]string) (Config, error)
```

Hãy giữ các hành vi sau khi triển khai:

- Bộ đọc chỉ nhận JSON, tức một tập con cú pháp YAML; mặc định là dev, http://localhost:8080 và 2s. Biến môi trường được áp dụng sau file nên có quyền ghi đè.
- Từ chối trường lạ và tài liệu thứ hai. Môi trường phải hợp lệ, URL dùng được và timeout dương; riêng prod bắt buộc HTTPS.
- Chỉ công bố Config đã kiểm tra bằng bản sao qua atomic.Pointer. Nếu reload lỗi, snapshot hợp lệ trước đó phải giữ nguyên. YAML đầy đủ được xử lý ở phần tích hợp riêng.


#### Bài tập 2 — Giải thích

Reload sửa Timeout trên struct dùng chung rồi mới sửa BaseURL: request có thể thấy tổ hợp nào? Vì sao atomic.Pointer chưa đủ nếu Config chứa map?

Hãy giải thích bằng một tình huống cụ thể: dữ liệu hoặc công việc nào bị ảnh hưởng, rồi bạn sẽ kiểm tra điều gì để phát hiện vấn đề. So sánh với [đáp án](../047/BAI-HOC.md#solutions) sau khi tự trả lời.

#### Dự đoán output

Trước khi chạy đoạn dưới trong package của ví dụ, hãy viết ra từng dòng mà bạn nghĩ chương trình sẽ in. Giải thích kết quả dựa vào giá trị và thứ tự gọi hàm, thay vì đoán theo tốc độ chạy.

```go
cfg, err := ParseConfig([]byte(`{"timeout":"3s"}`), map[string]string{"APP_TIMEOUT": "0s"})
fmt.Println(cfg.Timeout, err != nil)
```

#### Tìm và sửa lỗi

Đoạn sau cố ý có lỗi và chỉ là phần trích để bạn phân tích. Hãy tìm tình huống làm nó trả sai kết quả hoặc dùng tài nguyên sai, rồi đề xuất sửa ở đâu. Cuối cùng, nêu một test đủ cụ thể để lỗi đó không quay lại.

```go
current.Timeout = parsed.Timeout
current.BaseURL = parsed.BaseURL
// Other goroutines read current concurrently to build upstream requests.
```

### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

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
	panic("exercise not implemented")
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

// References keep the intentional starter compiling before implementation.
var (
	_ = json.Valid
	_ = errors.New
	_ = fmt.Sprint
	_ = io.EOF
	_ = url.Parse
	_ = strings.TrimSpace
	_ = atomic.Int64{}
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
func ParseConfig(data []byte, env map[string]string) (Config, error)
```

Tạo cấu trúc raw với giá trị mặc định dev, http://localhost:8080 và 2s rồi decode dữ liệu JSON vào đó. Bật DisallowUnknownFields để lỗi gõ sai tên trường được phát hiện. Decode thêm một lần và yêu cầu EOF, nhờ vậy không bỏ qua tài liệu thứ hai phía sau.

Sau file mới áp dụng các key APP_ENV, APP_BASE_URL và APP_TIMEOUT từ env. Kiểm tra môi trường thuộc danh sách cho phép, URL có scheme/host hợp lệ và không chứa username/password; prod phải dùng HTTPS. Parse timeout rồi yêu cầu giá trị dương. Chỉ sau khi mọi kiểm tra đạt mới trả Config và công bố snapshot; reload lỗi phải giữ nguyên bản đang dùng.

```sh
GOWORK=off GOTOOLCHAIN=local go test -tags exercise ./exercises/b24
```

### Đáp án bài tập 2

Khi sửa từng field của struct dùng chung, request có thể thấy Timeout mới cùng BaseURL cũ, ngoài nguy cơ data race. Tạo Config mới, kiểm tra nó rồi thay con trỏ một lần giúp request chọn được một bản hoàn chỉnh. Request cũng cần Load một lần, vì nhiều lần Load giữa công việc có thể lấy nhiều thế hệ cấu hình.

Atomic.Pointer không bảo vệ nội dung của map sau con trỏ. Nếu Config chứa map, cần sao chép sâu hoặc bảo đảm không ai sửa bản đã publish. Test reload lỗi nên so sánh snapshot sau lỗi với bản hợp lệ trước đó để xác nhận cấu hình tốt không bị thay bằng giá trị rỗng.

### Đáp án dự đoán output

Kết quả của đoạn trong bài tập là `0s true`.

APP_TIMEOUT ghi đè 3s trong file bằng 0s, rồi bước kiểm tra từ chối thời gian không dương. Hàm trả Config rỗng và lỗi, nên Timeout là 0s và phép kiểm tra lỗi in true.

### Đáp án tìm và sửa lỗi

Không sửa current.Timeout rồi current.BaseURL trên struct đang dùng chung. Tạo một Config mới, kiểm tra toàn bộ rồi publish một lần; nếu có map hoặc slice, bảo đảm dữ liệu bên trong không bị sửa sau đó. Test reload lỗi cần thấy snapshot cũ giữ nguyên, còn reader dùng một lần Load cho cả công việc.

Bạn có thể đối chiếu [bài học](../047/BAI-HOC.md) và [code đầy đủ và tests](BAI-HOC.md#solutions) để chọn trường hợp kiểm tra tương ứng.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session047

go 1.25.0
```

#### `main.go`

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


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `main_test.go`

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


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
