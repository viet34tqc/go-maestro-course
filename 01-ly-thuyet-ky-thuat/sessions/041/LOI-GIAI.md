# Session 041 — Lời giải: Modules, workspaces và code generation

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Hàm cần giữ nguyên tên, tham số và kiểu trả về sau:

```go
func BuildPlan(goWork, localReplace string) (Plan, error)
```

BuildPlan kiểm tra goWork trước: chỉ nhận chuỗi rỗng hoặc off, còn đường dẫn cụ thể thì trả lỗi. Tiếp đó từ chối localReplace khác rỗng, vì bài muốn kế hoạch không dựa vào đường dẫn module cục bộ. Các kiểm tra này chỉ xét đầu vào được truyền tới hàm, không phân tích nội dung go.mod.

Khi hợp lệ, trả Plan với Work bằng off và Commands gồm đúng go mod verify, go vet ./... rồi go test ./.... Hàm không chạy lệnh, không sửa file và không tự tải dependency. Việc tách tạo kế hoạch khỏi thực thi giúp test kiểm tra được thứ tự cùng nội dung lệnh mà không khởi chạy shell.

```sh
GOWORK=off GOTOOLCHAIN=local go test -tags exercise ./exercises/b19
```

## Đáp án bài tập 2

go.work có thể cung cấp ../shared dưới dạng module cục bộ, nên import thành công trên máy bạn dù go.mod chưa đủ cho build độc lập. Khi CI đặt GOWORK=off, module cục bộ ấy không còn tham gia và lỗi import mới xuất hiện. Cần phát hành dependency hoặc cung cấp nó đúng cách trong build context, không dựa vào thư mục cá nhân.

go.mod tham gia chọn phiên bản dependency; go.sum lưu checksum để xác minh nội dung đã tải. Nó không phải lockfile cố định toàn bộ đồ thị đã chọn. Hãy kiểm tra module từ đúng thư mục gốc với workspace tắt để tìm nguyên nhân khác biệt.

## Đáp án dự đoán output

Kết quả của đoạn trong bài tập là `true 0 true`.

Đường dẫn workspace không được policy này chấp nhận. Hàm trả Plan rỗng, nên Work rỗng, Commands có độ dài 0 và err khác nil.

## Đáp án tìm và sửa lỗi

Hai lệnh đang chạy trong hai chế độ workspace khác nhau, nên chúng có thể dùng dependency khác nhau dù cùng checkout. Kiểm tra lại go.mod của module khi GOWORK=off và cung cấp dependency đúng phiên bản hoặc đúng build context. Không sửa bằng cách commit một đường dẫn tuyệt đối chỉ tồn tại trên máy cá nhân.

Bạn có thể đối chiếu [bài học](../041/BAI-HOC.md) và [code đầy đủ và tests](LOI-GIAI.md) để chọn trường hợp kiểm tra tương ứng.


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session041

go 1.25.0
```

### `main.go`

```go
package main

import (
	"errors"
	"fmt"
	"strings"
)

type Plan struct {
	Work     string
	Commands []string
}

func BuildPlan(goWork, localReplace string) (Plan, error) {
	if goWork != "" && goWork != "off" {
		return Plan{}, errors.New("isolated verification requires GOWORK=off")
	}
	if strings.ContainsAny(localReplace, "\n\r") {
		return Plan{}, errors.New("invalid replace")
	}
	if localReplace != "" {
		return Plan{}, errors.New("local replace is not reproducible in isolated CI")
	}
	return Plan{Work: "off", Commands: []string{"go mod verify", "go vet ./...", "go test ./..."}}, nil
}

func main() { p, err := BuildPlan("off", ""); fmt.Println(p.Work, len(p.Commands), err) }
```


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `main_test.go`

```go
package main

import (
	"reflect"
	"testing"
)

func TestBuildPlan(t *testing.T) {
	for _, work := range []string{"", "off"} {
		p, err := BuildPlan(work, "")
		if err != nil || p.Work != "off" || !reflect.DeepEqual(p.Commands, []string{"go mod verify", "go vet ./...", "go test ./..."}) {
			t.Fatal(p, err)
		}
	}
	for _, tc := range [][2]string{{"/tmp/go.work", ""}, {"auto", ""}, {"off", "../pkg"}, {"off", "a\nb"}} {
		if _, err := BuildPlan(tc[0], tc[1]); err == nil {
			t.Fatal(tc)
		}
	}
}
```


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
