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

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional