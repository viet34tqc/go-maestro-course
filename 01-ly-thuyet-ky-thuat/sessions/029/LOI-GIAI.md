# Session 029 — Lời giải: Typed configuration và startup validation

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Hàm cần giữ nguyên tên, tham số và kiểu trả về sau:

```go
func Load(env map[string]string)(Config,error)
```

Bắt đầu Load bằng Config có Port 8080 và Timeout 2 giây. Đọc từng key với dạng value, ok := env[key] để phân biệt key chưa khai báo với key đã có nhưng rỗng. Chỉ khi key không tồn tại mới giữ mặc định.

Với PORT đã khai báo, dùng strconv.Atoi rồi kiểm tra khoảng 1..65535. Với TIMEOUT, dùng time.ParseDuration rồi kiểm tra thời gian lớn hơn 0. Có lỗi ở bất kỳ bước nào thì trả Config rỗng cùng lỗi. Hàm chỉ đọc map đầu vào, nên map nil vẫn hoạt động như map rỗng và dữ liệu của bên gọi không bị sửa.

```sh
GOWORK=off GOTOOLCHAIN=local go test -tags exercise ./exercises/b03
```

## Đáp án bài tập 2

PORT rỗng không nên được xem như chưa khai báo. Người vận hành đã cung cấp key này, nên trả lỗi giúp họ nhận ra cấu hình bị thiếu thay vì tưởng nó đã có tác dụng.

Khi cấu hình có password hoặc token, chỉ log các trường đã xác định là an toàn, chẳng hạn Port và Timeout. Không in cả map hoặc cả struct một cách mặc định. Test nên có ba nhóm riêng: key thiếu dùng mặc định, key rỗng bị từ chối và giá trị ngoài giới hạn bị từ chối.

## Đáp án dự đoán output

Chương trình in các dòng sau:

```text
true
false
```

8080 nằm trong giới hạn cổng, còn 0 tuy đọc được thành số nhưng vẫn bị validPort từ chối.

## Đáp án tìm và sửa lỗi

Đoạn sai bỏ qua err của Atoi nên dữ liệu không phải số trở thành một Config có vẻ hợp lệ. Nó còn làm mất mặc định khi PORT không có. Hãy khởi tạo mặc định, phân biệt key thiếu với key rỗng rồi kiểm tra số cùng khoảng cho phép; test PORT rỗng, abc và 0 đều phải lỗi.

Bạn có thể đối chiếu [bài học](../029/BAI-HOC.md) và [code đầy đủ và tests](LOI-GIAI.md) để chọn trường hợp kiểm tra tương ứng.


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session029

go 1.25.0
```

### `main.go`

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


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `main_test.go`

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


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
