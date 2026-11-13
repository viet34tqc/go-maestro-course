# Session 074 — Lời giải: HTTP–gRPC transcoding và API contracts

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

Hàm cần viết: `func Bind(rawPath, rawQuery string) (Request,error)`.

Bạn có thể đối chiếu với [code đầy đủ và tests](LOI-GIAI.md); các kiểu và hàm phụ nằm cùng file để bạn xem chúng phối hợp ra sao. Đoạn hàm dưới cần đặt trong package của ví dụ, vì vậy không chạy độc lập như chương trình nhỏ ở phần lý thuyết:

```go
func Bind(rawPath, rawQuery string) (Request, error) {
	const prefix = "/v1/devices/"
	if len(rawPath) <= len(prefix) || rawPath[:len(prefix)] != prefix {
		return Request{}, fmt.Errorf("path")
	}
	id, err := url.PathUnescape(rawPath[len(prefix):])
	if err != nil || id == "" {
		return Request{}, fmt.Errorf("device")
	}
	for _, r := range id {
		if r == '/' {
			return Request{}, fmt.Errorf("segment")
		}
	}
	q, err := url.ParseQuery(rawQuery)
	if err != nil {
		return Request{}, err
	}
	for k, v := range q {
		if k != "limit" || len(v) != 1 {
			return Request{}, fmt.Errorf("query")
		}
	}
	n := 10
	if q.Has("limit") {
		n, err = strconv.Atoi(q.Get("limit"))
		if err != nil || n < 1 || n > 100 {
			return Request{}, fmt.Errorf("limit")
		}
	}
	return Request{id, n}, nil
}
```

Bind kiểm tra prefix rồi giải mã phần ID để thấy cả slash nằm trong dạng encode. Nếu ID rỗng hoặc chứa slash sau decode, hàm từ chối vì request không còn đúng một segment thiết bị. Query chỉ được có một limit, và giá trị đó phải parse được trong 1 đến 100; thiếu limit thì nhận mặc định 10. Khi tất cả điều kiện qua, hàm mới tạo Request để bước xử lý sau không phải đoán lại URL.


## Đáp án bài tập 2

**Câu hỏi:** gRPC gọi được nhưng HTTP 404 sau đổi service package: kiểm tra gì?

Trước hết kiểm tra descriptor trong image đã được build lại theo package mới chưa và service mới có nằm trong danh sách transcoder dùng không. Tiếp theo xem full method name cùng route mà router nhìn thấy sau filter, vì đổi package cũng đổi RPC path. OpenAPI đúng hoặc gRPC trực tiếp thành công chưa chứng minh hai phần này khớp nhau.

Hãy gửi HTTP qua Envoy và xem cấu hình route thực tế để biết lỗi xảy ra trước hay sau transcoding. Một regression test đi qua proxy với descriptor mới sẽ bắt được 404 do route hoặc service list cũ. Test Bind một mình chỉ chứng minh tách path/query, không thấy cấu hình Envoy.

## Đáp án bài tập 3 — Đoán kết quả

```text
cpe-1 20
```

Path đúng mẫu và device là cpe-1. Query có một giá trị limit=20 hợp lệ, nên không dùng mặc định 10.

## Đáp án bài tập 4 — Tìm lỗi

Sau transcoding, router có thể thấy /package.Service/Method thay path /v1 ban đầu. Kiểm tra cấu hình match_incoming_request_route và đặt route theo cách đã chọn. Regression test phải gọi HTTP qua Envoy với descriptor mới; test Bind một mình không phát hiện lỗi route proxy.


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session074

go 1.25.0
```

### `main.go`

```go
package main

import (
	"fmt"
	"net/url"
	"strconv"
)

type Request struct {
	Device string
	Limit  int
}

func Bind(rawPath, rawQuery string) (Request, error) {
	const prefix = "/v1/devices/"
	if len(rawPath) <= len(prefix) || rawPath[:len(prefix)] != prefix {
		return Request{}, fmt.Errorf("path")
	}
	id, err := url.PathUnescape(rawPath[len(prefix):])
	if err != nil || id == "" {
		return Request{}, fmt.Errorf("device")
	}
	for _, r := range id {
		if r == '/' {
			return Request{}, fmt.Errorf("segment")
		}
	}
	q, err := url.ParseQuery(rawQuery)
	if err != nil {
		return Request{}, err
	}
	for k, v := range q {
		if k != "limit" || len(v) != 1 {
			return Request{}, fmt.Errorf("query")
		}
	}
	n := 10
	if q.Has("limit") {
		n, err = strconv.Atoi(q.Get("limit"))
		if err != nil || n < 1 || n > 100 {
			return Request{}, fmt.Errorf("limit")
		}
	}
	return Request{id, n}, nil
}
func main() { r, _ := Bind("/v1/devices/cpe-1", "limit=20"); fmt.Println(r.Device, r.Limit) }
```


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `main_test.go`

```go
package main

import (
	"testing"
)

func TestBind(t *testing.T) {
	if def, err := Bind("/v1/devices/x", ""); err != nil || def.Limit != 10 {
		t.Fatal(def, err)
	}
	r, e := Bind("/v1/devices/cpe-1", "limit=20")
	if e != nil || r.Limit != 20 || r.Device != "cpe-1" {
		t.Fatal(r, e)
	}
	for _, x := range [][2]string{{"/v1/devices/a%2Fb", ""}, {"/v1/devices/a", "limit=0"}, {"/v1/devices/a", "limit=1&limit=2"}, {"/v1/devices/a", "tenant=spoof"}, {"/bad", ""}} {
		if _, e := Bind(x[0], x[1]); e == nil {
			t.Fatal(x)
		}
	}
}
```


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
