# Session 025 — Time, timezone, DST và calendar arithmetic

**Nhóm:** Nền tảng. Bạn có thể học toàn bộ session này bằng cách đọc Markdown; chỉ cần tự tạo file khi muốn chạy thử code.

## 1. Learning objectives

Sau bài học này, bạn sẽ biết cách tính khoảng ngày theo múi giờ. Bạn cũng sẽ biết cách phân biệt ngày lịch với 24 giờ và giây với mili giây.

## 2. Fundamental concepts

time.Time biểu diễn một thời điểm và thông tin múi giờ dùng để diễn đạt thời điểm ấy theo lịch địa phương. Khi gọi In(loc), bạn đổi cách nhìn giờ/ngày chứ không đổi thời điểm thực tế. Vì vậy trước khi chọn ngày của khách hàng, cần chuyển thời điểm sang múi giờ của khách hàng rồi mới lấy Date; ngày địa phương có thể khác ngày UTC.

Time.Duration là một khoảng thời gian cố định tính bằng nano giây, phù hợp cho timeout hoặc TTL. Một ngày lịch lại phụ thuộc quy tắc múi giờ và có thể chỉ dài 23 giờ hoặc dài 25 giờ khi có đổi giờ mùa hè, gọi là DST. Add(24*time.Hour) đi đúng 24 giờ, còn AddDate(0,0,1) tiến một ngày theo lịch của location.

Equal thường phù hợp khi muốn biết hai time.Time có cùng thời điểm hay không. Phép == còn so cả thông tin biểu diễn, như location và dữ liệu đồng hồ đơn điệu dùng để đo thời gian trôi qua, nên có thể cho false dù Equal cho true. Khi lưu hoặc trao đổi thời gian qua JSON, bạn cũng không nên dựa vào dữ liệu đồng hồ đơn điệu vốn không đi theo cách biểu diễn trên mạng.

Chương trình sau chọn ngày New York bắt đầu đổi sang giờ mùa hè để so nửa đêm của hai ngày liên tiếp. Nó còn diễn đạt cùng mốc Unix 0 bằng UTC và múi giờ +7 để phân biệt thời điểm với giờ hiển thị. Chương trình nhúng time/tzdata để dữ liệu múi giờ không phụ thuộc máy đã cài sẵn hay chưa.

## 3. Mental model

Một instant là thời điểm trên trục thời gian; timezone là cách hiển thị thời điểm đó theo địa phương. Một ngày theo lịch không luôn dài đúng 24 giờ, nên hãy phân biệt cộng duration với chuyển sang ngày lịch tiếp theo.

## 4. Worked examples

```go
package main

import (
	"fmt"
	"time"
	_ "time/tzdata"
)

func main() {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		panic(err)
	}
	start := time.Date(2025, 3, 9, 0, 0, 0, 0, loc)
	end := start.AddDate(0, 0, 1)
	fmt.Println(end.Hour(), end.Sub(start))
	t := time.Unix(0, 0).UTC()
	u := t.In(time.FixedZone("plus7", 7*3600))
	fmt.Println(t.Equal(u), t == u, u.Hour())
}

// Output:
// 0 23h0m0s
// true false 7
```

Khoảng từ nửa đêm ngày 9/3 đến nửa đêm ngày kế ở New York dài 23 giờ, nên end.Hour là 0 nhưng end.Sub(start) là 23h. Ở phần sau, t và u cùng thời điểm nên Equal trả true, còn == trả false vì location khác nhau. Giờ địa phương của u là 7 vì nó đang được nhìn theo độ lệch +7 giờ.

Đoạn bổ sung dùng UnixMilli với -1, nghĩa là một mili giây trước mốc 1/1/1970 UTC. Gọi lại UnixMilli trả đúng -1, nên phần mili giây âm không bị mất do tự chia số nguyên sai cách. Bạn đặt đoạn này trong main với import time và fmt.

```go
t := time.UnixMilli(-1).UTC()
fmt.Println(t.UnixMilli()) // -1: giữ đúng mili giây âm
```

## 5. Why & Trade-offs

DayWindow gọi clock đúng một lần để cả khoảng ngày được tính từ cùng thời điểm, kể cả khi việc xử lý đi qua nửa đêm. Nó tạo khoảng [start,end), nghĩa là có chứa start nhưng không chứa end, để hai ngày liền nhau không đếm trùng sự kiện đúng ranh giới. Nil clock hoặc nil location là lỗi vì không đủ dữ liệu để chọn ngày.

Epoch là số đo tính từ mốc 1/1/1970 UTC và phải ghi rõ dùng giây s hay mili giây ms; không đoán đơn vị bằng số chữ số. FixedZone chỉ tạo độ lệch cố định, còn LoadLocation dùng lịch sử và quy tắc DST. Những lịch sử đặc biệt có ngày bị bỏ hoặc nửa đêm không tồn tại cần quy tắc riêng ngoài những ngày mà lab đang hỗ trợ.

## Học tiếp và thực hành

Làm [bài tập của session](BAI-TAP.md) trước khi mở [lời giải và code đầy đủ](LOI-GIAI.md). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

[Go official: time@go1.25.0#Time.AddDate](https://pkg.go.dev/time@go1.25.0#Time.AddDate); [Go official: time@go1.25.0#UnixMilli](https://pkg.go.dev/time@go1.25.0#UnixMilli); [Go official: time@go1.25.0#Time.Equal](https://pkg.go.dev/time@go1.25.0#Time.Equal).
