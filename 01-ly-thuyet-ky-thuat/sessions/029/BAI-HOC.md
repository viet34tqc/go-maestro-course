# Session 029 — Typed configuration và startup validation

**Nhóm:** Backend thường dùng. Bạn nên đọc trước [Session 028](../028/BAI-HOC.md). Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Qua bài này, bạn sẽ viết được `Load` và giải thích vì sao các bước xử lý được đặt theo thứ tự đó. Bạn cũng sẽ dùng ví dụ và test để phân biệt kết quả đúng với những lỗi thường gặp khi áp dụng kỹ thuật này.

## 2. Fundamental concepts

Biến môi trường cung cấp dữ liệu dưới dạng chuỗi, trong khi chương trình cần những giá trị như số cổng và thời gian chờ. Parse là bước đổi chuỗi sang kiểu Go; validation là bước xem giá trị vừa đọc có phù hợp với yêu cầu hay không. Hai bước này cần tách rõ, vì số 0 đọc được thành int nhưng vẫn không phải cổng hợp lệ của bài.

Ví dụ đầu kiểm tra cả lỗi đổi kiểu lẫn khoảng cho phép. Hãy so sánh 8080 với 0 để thấy vì sao chỉ gọi strconv.Atoi là chưa đủ.

## 3. Mental model

Configuration đi qua ba bước: đọc dữ liệu, đổi sang type cần dùng, rồi kiểm tra ý nghĩa. Biến môi trường có tồn tại không chưa đủ; giá trị ấy còn phải phù hợp với cách service sẽ chạy.

## 4. Worked examples

```go
package main

import (
	"fmt"
	"strconv"
)

func validPort(raw string) bool {
	port, err := strconv.Atoi(raw)
	return err == nil && port >= 1 && port <= 65535
}
func main() {
	fmt.Println(validPort("8080"))
	fmt.Println(validPort("0"))
}

// Output:
// true
// false
```

strconv.Atoi nhận raw và trả về port cùng err. Biểu thức trong validPort chỉ cho kết quả true khi không có lỗi và port nằm trong khoảng 1 đến 65535. Vì thế 8080 được chấp nhận, còn 0 bị từ chối dù Atoi vẫn đọc được nó.

Cách ghép điều kiện này phù hợp khi chỉ cần biết hợp lệ hay không. Trong Load của bài tập, bạn còn cần trả lỗi để bên gọi biết cấu hình không dùng được, thay vì âm thầm thay một giá trị sai bằng mặc định.

Ví dụ thứ hai: Nếu PORT không có trong map, Load giữ 8080; nếu PORT có nhưng giá trị rỗng, hàm trả lỗi để người vận hành biết cấu hình chưa hoàn chỉnh. Tương tự, time.ParseDuration đọc được 2s nhưng không đọc 2 thành hai giây, vì chuỗi sau thiếu đơn vị.

## 5. Why & Trade-offs

Kiểm tra cấu hình lúc khởi động giúp lỗi được phát hiện trước khi service nhận request. Đừng dùng mặc định để che một giá trị đã được khai báo sai, vì người vận hành sẽ khó nhận ra cấu hình không có tác dụng. Khi log cấu hình, chọn rõ các trường an toàn thay vì in nguyên object có thể chứa password hoặc token.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

- [Tài liệu Go về chủ đề này](https://pkg.go.dev/time#ParseDuration)
- [Các lệnh go](https://pkg.go.dev/cmd/go)

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

#### Bài tập 1 — Viết mã

Viết function theo tên, parameters và return types đã cho:

```go
func Load(env map[string]string) (Config, error)
```

Hãy giữ các hành vi sau khi triển khai:

- Khi map env là nil hoặc thiếu các key cấu hình, dùng Port 8080 và Timeout 2s. Không được sửa map của bên gọi trong quá trình đọc.
- Nếu PORT đã tồn tại, chuỗi phải đọc được thành số trong khoảng 1..65535. Chuỗi rỗng không được xem như key chưa khai báo.
- Nếu TIMEOUT đã tồn tại, chuỗi phải đọc được bằng time.ParseDuration và cho thời gian dương. Giá trị rỗng, sai đơn vị hoặc không dương đều phải trả lỗi.


#### Bài tập 2 — Giải thích

PORT đã khai báo nhưng rỗng có nên dùng mặc định không? Nếu cấu hình có password, ghi log thế nào cho an toàn?

Hãy giải thích bằng một tình huống cụ thể: dữ liệu hoặc công việc nào bị ảnh hưởng, rồi bạn sẽ kiểm tra điều gì để phát hiện vấn đề. So sánh với [đáp án](../029/BAI-HOC.md#solutions) sau khi tự trả lời.

#### Dự đoán output

Hãy quay lại chương trình độc lập trong mục Worked examples của bài học và tự viết ra các dòng kết quả trước khi chạy. Với mỗi dòng, chỉ rõ giá trị nào đã đi qua phép xử lý nào; sau đó mới chạy chương trình để đối chiếu.

#### Tìm và sửa lỗi

Đoạn sau cố ý có lỗi và chỉ là phần trích để bạn phân tích. Hãy tìm tình huống làm nó trả sai kết quả hoặc dùng tài nguyên sai, rồi đề xuất sửa ở đâu. Cuối cùng, nêu một test đủ cụ thể để lỗi đó không quay lại.

```go
port, _ := strconv.Atoi(env["PORT"])
return Config{Port: port}, nil
```

### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

```go
// Starter: implement the target function; supporting code is provided.
package main

import (
	"fmt"
	"time"
)

type Config struct {
	Port    int
	Timeout time.Duration
}

func Load(env map[string]string) (Config, error) { panic("exercise not implemented") }
func main()                                      { cfg, err := Load(map[string]string{"PORT": "9005"}); fmt.Println(cfg, err) }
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
func Load(env map[string]string)(Config,error)
```

Bắt đầu Load bằng Config có Port 8080 và Timeout 2 giây. Đọc từng key với dạng value, ok := env[key] để phân biệt key chưa khai báo với key đã có nhưng rỗng. Chỉ khi key không tồn tại mới giữ mặc định.

Với PORT đã khai báo, dùng strconv.Atoi rồi kiểm tra khoảng 1..65535. Với TIMEOUT, dùng time.ParseDuration rồi kiểm tra thời gian lớn hơn 0. Có lỗi ở bất kỳ bước nào thì trả Config rỗng cùng lỗi. Hàm chỉ đọc map đầu vào, nên map nil vẫn hoạt động như map rỗng và dữ liệu của bên gọi không bị sửa.

```sh
GOWORK=off GOTOOLCHAIN=local go test -tags exercise ./exercises/b03
```

### Đáp án bài tập 2

PORT rỗng không nên được xem như chưa khai báo. Người vận hành đã cung cấp key này, nên trả lỗi giúp họ nhận ra cấu hình bị thiếu thay vì tưởng nó đã có tác dụng.

Khi cấu hình có password hoặc token, chỉ log các trường đã xác định là an toàn, chẳng hạn Port và Timeout. Không in cả map hoặc cả struct một cách mặc định. Test nên có ba nhóm riêng: key thiếu dùng mặc định, key rỗng bị từ chối và giá trị ngoài giới hạn bị từ chối.

### Đáp án dự đoán output

Chương trình in các dòng sau:

```text
true
false
```

8080 nằm trong giới hạn cổng, còn 0 tuy đọc được thành số nhưng vẫn bị validPort từ chối.

### Đáp án tìm và sửa lỗi

Đoạn sai bỏ qua err của Atoi nên dữ liệu không phải số trở thành một Config có vẻ hợp lệ. Nó còn làm mất mặc định khi PORT không có. Hãy khởi tạo mặc định, phân biệt key thiếu với key rỗng rồi kiểm tra số cùng khoảng cho phép; test PORT rỗng, abc và 0 đều phải lỗi.

Bạn có thể đối chiếu [bài học](../029/BAI-HOC.md) và [code đầy đủ và tests](BAI-HOC.md#solutions) để chọn trường hợp kiểm tra tương ứng.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session029

go 1.25.0
```

#### `main.go`

```go
package main

import (
	"errors"
	"fmt"
	"strconv"
	"time"
)

type Config struct {
	Port    int
	Timeout time.Duration
}

func Load(env map[string]string) (Config, error) {
	cfg := Config{Port: 8080, Timeout: 2 * time.Second}
	if s, ok := env["PORT"]; ok {
		p, err := strconv.Atoi(s)
		if err != nil || p < 1 || p > 65535 {
			return Config{}, errors.New("PORT must be 1..65535")
		}
		cfg.Port = p
	}
	if s, ok := env["TIMEOUT"]; ok {
		d, err := time.ParseDuration(s)
		if err != nil || d <= 0 {
			return Config{}, errors.New("TIMEOUT must be positive duration")
		}
		cfg.Timeout = d
	}
	return cfg, nil
}
func main() { cfg, err := Load(map[string]string{"PORT": "9005"}); fmt.Println(cfg, err) }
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

func TestLoad(t *testing.T) {
	cfg, err := Load(nil)
	if err != nil || cfg.Port != 8080 || cfg.Timeout != 2*time.Second {
		t.Fatalf("defaults %+v %v", cfg, err)
	}
	cfg, err = Load(map[string]string{"PORT": "9005", "TIMEOUT": "350ms"})
	if err != nil || cfg.Port != 9005 || cfg.Timeout != 350*time.Millisecond {
		t.Fatalf("override %+v %v", cfg, err)
	}
	for _, env := range []map[string]string{{"PORT": ""}, {"PORT": "0"}, {"PORT": "65536"}, {"PORT": "abc"}, {"TIMEOUT": "0s"}, {"TIMEOUT": "-1s"}, {"TIMEOUT": "soon"}} {
		if _, err := Load(env); err == nil {
			t.Fatalf("accepted %v", env)
		}
	}
}
```


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
