# Session 077 — OAuth2/OIDC, Keycloak và server sessions

**Nhóm:** Architecture và nâng cao. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Bạn sẽ hiểu những bước OIDC login cần gắn với lần đăng nhập và browser ban đầu. Hàm Consume tập trung vào state dùng một lần, còn phần giải thích giúp bạn phân biệt việc này với xác minh ID token, nonce và PKCE.

## 2. Fundamental concepts

Khi người dùng bấm đăng nhập, ứng dụng đưa browser tới Keycloak rồi nhận callback mang authorization code. OIDC bổ sung cách xác minh danh tính trên flow đăng nhập này, chứ không phải chỉ decode một JWT rồi tin nội dung. Backend thường lưu tạm thông tin lần login, sau đó dùng nó khi callback trở về. Nếu callback không được gắn với lần login và browser đã bắt đầu nó, ứng dụng có thể nhận nhầm phản hồi hoặc cho dùng lại một lần login cũ.

Flow này giữ ba giá trị khác nhau vì mỗi giá trị bảo vệ một bước. Khi đọc code callback, bạn nên kiểm tra chúng ở đúng nơi sử dụng, thay vì coi cả ba đều là một loại token đăng nhập.

- State nối callback với lần login và browser đã bắt đầu nó. Backend phải kiểm tra state cùng thông tin ràng buộc với browser trước khi nhận phản hồi, để không lấy callback của một lần đăng nhập khác làm kết quả hiện tại.
- Nonce được gửi khi bắt đầu flow và kiểm tra trong ID token đã được xác minh. Nó giúp gắn ID token với lần login đang xử lý, nhưng không thay việc kiểm tra chữ ký, issuer, audience hoặc thời hạn token.
- PKCE dùng code verifier tại lúc backend đổi authorization code lấy token. Bên chỉ lấy trộm được code mà không có verifier phù hợp sẽ không đổi code theo flow được bảo vệ này.

Lab tập trung vào consume state, nghĩa là lấy rồi xóa entry một lần trong thao tác được bảo vệ. Giả sử hai replica cùng GET trước khi DEL, cả hai có thể đọc được state nên cùng tiếp tục callback; Redis vì vậy cần thao tác nguyên tử như GETDEL cùng kiểm tra thời hạn. Việc entry chỉ được lấy một lần vẫn chưa thay phần thư viện OIDC xác minh token và các ràng buộc login còn lại.

Chương trình sau tách riêng cơ chế vừa giải thích để bạn theo dõi được dữ liệu trước và sau khi xử lý. Đây là chương trình Go độc lập, chỉ dùng standard library:

## 3. Mental model

OIDC login nối browser, ứng dụng và identity provider qua nhiều bước. State, nonce và PKCE bảo vệ những liên kết khác nhau trong flow, nên có một giá trị đúng không thay được kiểm tra các giá trị còn lại.

## 4. Worked examples

```go
package main

import (
	"fmt"
)

func main() {
	pending := map[string]bool{"state-1": true}
	consume := func(state string) bool {
		found := pending[state]
		delete(pending, state)
		return found
	}
	fmt.Println(consume("state-1"), consume("state-1"))
}

// Output:
// true false
```

Chương trình trả true lần đầu rồi false vì state đã bị xóa, thể hiện ý tưởng một lần dùng trong trường hợp tuần tự. Lab thêm mutex để nhiều goroutine trong cùng process không cùng thắng, nhưng Redis giữa nhiều replica cần atomicity của chính Redis. Sau login, browser chỉ nên giữ mã session khó đoán, token giữ ở backend với vòng đời rõ ràng. Khi logout, xóa cookie chưa đủ nếu session server vẫn còn dùng được, và việc kết thúc SSO tại IdP cũng là bước riêng theo yêu cầu sản phẩm.

## 5. Why & Trade-offs

Keycloak phù hợp khi sản phẩm cần nơi đăng nhập tập trung và ứng dụng muốn dùng chuẩn OIDC. Session server-side giúp giữ token khỏi JavaScript, nhưng backend trở thành nơi chịu trách nhiệm cho store, refresh và logout. Khi có nhiều replica, pending login phải dùng một lần trên toàn hệ thống và flow với IdP phải được kiểm tra riêng với test mutex trong bộ nhớ.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional