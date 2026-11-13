# Session 074 — HTTP–gRPC transcoding và API contracts

**Nhóm:** Architecture và nâng cao. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Bạn sẽ đọc được đường đi từ HTTP path/query qua transcoder tới method gRPC. Hàm Bind giúp luyện kiểm tra dữ liệu đầu vào, còn bài giải thích yêu cầu phân biệt lỗi binding với descriptor hoặc route của Envoy.

## 2. Fundamental concepts

Frontend có thể gọi GET `/v1/devices/cpe-1?limit=20` trong khi backend chỉ cung cấp method gRPC. Envoy gRPC JSON transcoding là bước đổi HTTP path, query và JSON thành message cùng lời gọi gRPC theo descriptor và HTTP annotations. OpenAPI mô tả REST cho người dùng, nhưng bản YAML đúng chưa tự khiến Envoy hiểu một proto mới. Descriptor, danh sách service trong filter và route proxy phải cùng khớp với phiên bản backend.

Lab tách riêng bước binding, tức lấy dữ liệu từ path và query để điền Request. Path phải có đúng một device segment; nếu ID a%2Fb decode thành a/b thì nó không còn là một segment nên bị từ chối. Limit thiếu được dùng giá trị 10, còn query lặp, query lạ hoặc số ngoài 1 đến 100 đều báo lỗi. Những quy tắc này tránh việc proxy, handler và client hiểu một URL theo nhiều cách khác nhau.

Chương trình sau tách riêng cơ chế vừa giải thích để bạn theo dõi được dữ liệu trước và sau khi xử lý. Đây là chương trình Go độc lập, chỉ dùng standard library:

## 3. Mental model

Transcoding ánh xạ HTTP contract sang một gRPC method. Hãy theo dõi path parameters, query, body và errors ở cả hai phía; cùng gọi tới một handler chưa chắc tạo cùng public API behavior.

## 4. Worked examples

```go
package main

import (
	"fmt"
	"net/url"
	"strings"
)

func main() {
	for _, raw := range []string{"cpe-1", "a%2Fb"} {
		id, err := url.PathUnescape(raw)
		valid := err == nil && id != "" && !strings.Contains(id, "/")
		fmt.Println(id, valid)
	}
}

// Output:
// cpe-1 true
// a/b false
```

Chương trình nhận cpe-1 nhưng từ chối a/b sau khi giải mã %2F, nên không để slash được encode lách kiểm tra segment. Với Envoy thật, sau transcoder router thường nhìn RPC path dạng /package.Service/Method, trừ khi cấu hình như match_incoming_request_route chọn cách khác. Vì vậy gRPC trực tiếp chạy được mà HTTP 404 có thể là lỗi route sau filter hoặc descriptor cũ, chưa chắc lỗi handler. Cần gửi request qua Envoy để kiểm tra đường HTTP thực sự.

## 5. Why & Trade-offs

Transcoding hữu ích khi muốn phục vụ client HTTP/JSON trên service gRPC mà không viết lại toàn bộ handler HTTP. Đổi lại, schema và proxy trở thành một phần của đường API cần được version cùng nhau. Mỗi lần đổi package, annotation hoặc descriptor, nhóm phát triển nên kiểm tra qua Envoy để biết client HTTP còn đi tới đúng method hay không.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết code:** hoàn thành `func Bind(rawPath, rawQuery string) (Request,error)` trong khung code bên dưới. Giữ nguyên tên hàm, tham số, kiểu trả về và tests. Bind cần đọc đúng device segment, nhận limit hợp lệ và dùng mặc định 10 khi query không gửi limit. Path sai, slash đã encode, query lặp hoặc lạ và limit ngoài 1 đến 100 đều phải bị từ chối.
2. **Giải thích:** Sau khi đổi protobuf service package, gRPC trực tiếp vẫn gọi được nhưng HTTP trả 404. Bạn kiểm tra những gì? Cho một ví dụ cụ thể và cách kiểm tra.
3. **Đoán kết quả:** trước khi hoàn thiện và chạy chương trình ở khung code bài tập, dự đoán output của `main` trong source. Giải thích nhánh code tạo từng giá trị, không dựa vào tốc độ goroutine.
4. **Tìm lỗi:** Transcoder đã bật, nhưng route chỉ khớp `/v1/devices/`. gRPC trực tiếp chạy được còn HTTP 404. Sau filter, router nhìn thấy đường dẫn nào? Cấu hình route cần được kiểm tra thế nào? Chỉ rõ nơi cần sửa và một test ngăn lỗi quay lại.

### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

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

func Bind(rawPath, rawQuery string) (Request, error) { panic("exercise not implemented") }
func main()                                          { r, _ := Bind("/v1/devices/cpe-1", "limit=20"); fmt.Println(r.Device, r.Limit) }

var (
	_ = fmt.Sprint
	_ = url.Parse
	_ = strconv.Atoi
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

Hàm cần viết: `func Bind(rawPath, rawQuery string) (Request,error)`.

Bạn có thể đối chiếu với [code đầy đủ và tests](BAI-HOC.md#solutions); các kiểu và hàm phụ nằm cùng file để bạn xem chúng phối hợp ra sao. Đoạn hàm dưới cần đặt trong package của ví dụ, vì vậy không chạy độc lập như chương trình nhỏ ở phần lý thuyết:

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


### Đáp án bài tập 2

**Câu hỏi:** gRPC gọi được nhưng HTTP 404 sau đổi service package: kiểm tra gì?

Trước hết kiểm tra descriptor trong image đã được build lại theo package mới chưa và service mới có nằm trong danh sách transcoder dùng không. Tiếp theo xem full method name cùng route mà router nhìn thấy sau filter, vì đổi package cũng đổi RPC path. OpenAPI đúng hoặc gRPC trực tiếp thành công chưa chứng minh hai phần này khớp nhau.

Hãy gửi HTTP qua Envoy và xem cấu hình route thực tế để biết lỗi xảy ra trước hay sau transcoding. Một regression test đi qua proxy với descriptor mới sẽ bắt được 404 do route hoặc service list cũ. Test Bind một mình chỉ chứng minh tách path/query, không thấy cấu hình Envoy.

### Đáp án bài tập 3 — Đoán kết quả

```text
cpe-1 20
```

Path đúng mẫu và device là cpe-1. Query có một giá trị limit=20 hợp lệ, nên không dùng mặc định 10.

### Đáp án bài tập 4 — Tìm lỗi

Sau transcoding, router có thể thấy /package.Service/Method thay path /v1 ban đầu. Kiểm tra cấu hình match_incoming_request_route và đặt route theo cách đã chọn. Regression test phải gọi HTTP qua Envoy với descriptor mới; test Bind một mình không phát hiện lỗi route proxy.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session074

go 1.25.0
```

#### `main.go`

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


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `main_test.go`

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


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
