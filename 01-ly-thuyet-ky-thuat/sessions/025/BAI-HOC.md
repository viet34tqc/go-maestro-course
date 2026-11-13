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

Làm [bài tập của session](BAI-HOC.md#exercises) trước khi mở [lời giải và code đầy đủ](BAI-HOC.md#solutions). Code đầy đủ có cả các khai báo, imports và tests; bạn không cần tìm source trong repository nào khác.

## Đọc thêm — optional

[Go official: time@go1.25.0#Time.AddDate](https://pkg.go.dev/time@go1.25.0#Time.AddDate); [Go official: time@go1.25.0#UnixMilli](https://pkg.go.dev/time@go1.25.0#UnixMilli); [Go official: time@go1.25.0#Time.Equal](https://pkg.go.dev/time@go1.25.0#Time.Equal).

<a id="exercises"></a>

## 6. Exercises

Bạn có thể làm trên giấy hoặc tự viết code. Các câu hỏi giải thích cần nói rõ input, bước xử lý và kết quả; chưa cần chạy chương trình để bắt đầu.

1. **Viết mã:** Bạn hãy viết DayWindow để gọi clock được truyền vào đúng một lần, chuyển thời điểm ấy sang loc rồi chọn ngày địa phương. Hàm trả khoảng từ nửa đêm đầu ngày đến nửa đêm ngày kế, dùng AddDate và không gồm điểm cuối. Nếu clock hoặc location nil, hàm cần báo lỗi thay vì chọn ngầm một giá trị khác.

   Epoch chỉ được nhận đơn vị "s" hoặc "ms" và phải trả thời điểm ở UTC. Với mili giây, phần độ chính xác ấy cần được giữ cả khi epoch âm. Các test DST dùng tzdata nhúng để không phụ thuộc hệ điều hành của máy chạy; lời giải vẫn cần đúng với ngày 23 giờ và 25 giờ.
2. **Giải thích:** Sau khi thử viết mã, hãy trả lời các câu hỏi sau và chỉ rõ điều gì trong cách hoạt động của Go dẫn đến kết quả đó. Vì sao Add(24*time.Hour) khác AddDate(0,0,1)? Nên dùng == hay Equal để so thời điểm nhận từ hai nguồn?
3. **Đoán kết quả:** Trước khi chạy, bạn hãy ghi từng dòng mà đoạn mã sẽ in ra và giải thích vì sao. Đoạn này sử dụng các import và kiểu dữ liệu của bài, nên cần đặt trong ngữ cảnh đã có những khai báo ấy.

```go
t := time.Unix(0,0).UTC()
z := time.FixedZone("plus7",7*3600)
u := t.In(z)
fmt.Println(t.Equal(u), t == u, u.Hour())
```

4. **Tìm lỗi:** Đoạn dưới được viết sai có chủ ý. Bạn hãy nêu một đầu vào làm lỗi xuất hiện, giải thích câu lệnh nào gây lỗi, rồi đề xuất cách sửa vẫn giữ đúng yêu cầu của bài.

```go
start := time.Date(2025,3,9,0,0,0,0,loc)
end := start.Add(24*time.Hour)
// loc = America/New_York
fmt.Println(end.Hour())
```



### Khung code để tự làm

Các khối dưới đây là starter còn thiếu phần xử lý. `panic("exercise not implemented")` đánh dấu chỗ bạn cần thay bằng code của mình, không phải behavior mong muốn của chương trình.

#### `exercise.go`

```go
// Package a26 contains the student exercise.
package a26

import (
	"time"
)

func DayWindow(now func() time.Time, loc *time.Location) (time.Time, time.Time, error) {
	panic("exercise not implemented")
}
func Epoch(value int64, unit string) (time.Time, error) {
	panic("exercise not implemented")
}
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

DayWindow kiểm tra now và loc khác nil rồi gọi now một lần. Hàm chuyển kết quả sang loc trước khi lấy năm, tháng, ngày để không vô tình chọn ngày UTC thay cho ngày địa phương. Từ các phần ngày ấy, time.Date dựng nửa đêm đầu ngày và AddDate(0,0,1) tạo nửa đêm ngày kế tiếp theo lịch của location.

Epoch trong mã đầy đủ chọn time.Unix cho đơn vị s và time.UnixMilli cho đơn vị ms, sau đó trả kết quả ở UTC. Dùng UnixMilli trực tiếp giữ đúng phần mili giây cả với giá trị âm, tránh tự chia và xử lý phần dư không chính xác. Đơn vị khác hai giá trị được công bố sẽ trả lỗi, không được đoán ngầm.

Đoạn dưới tập trung vào function cần viết. Toàn bộ types, imports và tests có ở phần Code lời giải đầy đủ ngay trong file này.

```go
func DayWindow(now func() time.Time, loc *time.Location) (time.Time, time.Time, error) {
	if now == nil || loc == nil {
		return time.Time{}, time.Time{}, fmt.Errorf("nil clock or location")
	}
	current := now().In(loc)
	y, m, d := current.Date()
	start := time.Date(y, m, d, 0, 0, 0, 0, loc)
	return start, start.AddDate(0, 0, 1), nil
}
```

### Đáp án bài tập 2

Add cộng một khoảng thời gian trôi qua cố định, còn AddDate tính theo lịch trong location. Vào ngày đổi DST, đi 24 giờ có thể tới 1 giờ sáng hoặc 23 giờ, trong khi đầu ngày kế phải được chọn theo lịch. Vì vậy phép tính ngày cho báo cáo và phép tính TTL 24 giờ cần hai ý nghĩa khác nhau.

Nếu muốn so thời điểm từ hai nguồn, Equal thường đúng mục đích hơn == vì hai giá trị có thể mang location hoặc dữ liệu đồng hồ khác nhau. Nếu dùng time.Time làm key map, bạn phải chọn cách chuẩn hóa biểu diễn theo yêu cầu trước. Truyền clock vào giúp test chọn thời điểm cố định mà không cần sleep, nhưng không tự giải quyết máy chủ bị lệch giờ.


### Đáp án bài tập 3 (đoán kết quả)

Chương trình in `true false 7`. U được tạo từ t bằng In để nhìn cùng thời điểm qua múi giờ +7, nên t.Equal(u) cho true. Phép đổi location không làm thời điểm Unix 0 tiến thêm bảy giờ.

Tuy vậy, == còn so thông tin biểu diễn của hai giá trị, nên UTC và location plus7 khiến phép so ấy cho false. Khi hỏi Hour của u, chương trình đang hỏi giờ địa phương trong location plus7 và nhận 7. Ba giá trị vì vậy trả lời ba câu hỏi khác nhau về cùng dữ liệu thời gian.

### Đáp án bài tập 4 (tìm lỗi)

Đoạn sai in 1 vì ngày 9/3/2025 ở New York chỉ dài 23 giờ khi chuyển sang giờ mùa hè. Từ nửa đêm đầu ngày, cộng đủ 24 giờ sẽ đi qua nửa đêm kế tiếp thêm một giờ. Add vẫn làm đúng phép cộng khoảng thời gian, nhưng không đúng yêu cầu chọn đầu ngày kế.

Hãy dùng start.AddDate(0,0,1) để tính theo lịch của location. Khi cần dựng start, lấy Date sau khi đã chuyển thời điểm sang loc rồi dùng time.Date, thay vì Truncate(24*time.Hour). Các ngày UTC thường dài 24 giờ nên một test chỉ dùng UTC sẽ không phân biệt được hai cách tính này.

Một cách sửa cụ thể là:

```go
loc, err := time.LoadLocation("America/New_York")
if err != nil { panic(err) } // test setup failure, not user input handling
start := time.Date(2025,3,9,0,0,0,0,loc)
end := start.AddDate(0,0,1)
fmt.Println(end.Hour(), end.Sub(start)) // 0 23h0m0s
```

Bạn có thể chạy các test trong phần tests của [bài học](../025/BAI-HOC.md) để đối chiếu kết quả.


### Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

#### `go.mod`

```text
module example.com/study/session025

go 1.25.0
```

#### `reference.go`

```go
// Package a26 demonstrates Time, duration, epoch, timezone và injected clock.
package a26

import (
	"fmt"
	"time"
)

func DayWindow(now func() time.Time, loc *time.Location) (time.Time, time.Time, error) {
	if now == nil || loc == nil {
		return time.Time{}, time.Time{}, fmt.Errorf("nil clock or location")
	}
	current := now().In(loc)
	y, m, d := current.Date()
	start := time.Date(y, m, d, 0, 0, 0, 0, loc)
	return start, start.AddDate(0, 0, 1), nil
}
func Epoch(value int64, unit string) (time.Time, error) {
	switch unit {
	case "s":
		return time.Unix(value, 0).UTC(), nil
	case "ms":
		return time.UnixMilli(value).UTC(), nil
	default:
		return time.Time{}, fmt.Errorf("unknown epoch unit %q", unit)
	}
}
```


### Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

#### `reference_test.go`

```go
package a26

import (
	"fmt"
	"testing"
	"time"
	_ "time/tzdata"
)

func TestTime(t *testing.T) {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		date  string
		hours time.Duration
	}{{"2025-03-09T12:00:00Z", 23}, {"2025-11-02T12:00:00Z", 25}, {"2025-02-10T12:00:00Z", 24}} {
		fixed, err := time.Parse(time.RFC3339, tc.date)
		if err != nil {
			t.Fatal(err)
		}
		calls := 0
		a, b, err := DayWindow(func() time.Time { calls++; return fixed }, loc)
		if err != nil || calls != 1 || a.Hour() != 0 || b.Hour() != 0 || b.Sub(a) != tc.hours*time.Hour || a.Location() != loc {
			t.Fatal(tc, a, b, err, calls)
		}
		if fixed.Before(a) || !fixed.Before(b) {
			t.Fatal("outside day")
		}
	}
	expected := time.Unix(1700000000, 123000000).UTC()
	got, err := Epoch(1700000000123, "ms")
	if err != nil || !got.Equal(expected) || got.Location() != time.UTC {
		t.Fatal(got, err)
	}
	got, err = Epoch(-1, "ms")
	if err != nil || got.UnixMilli() != -1 {
		t.Fatal(got, err)
	}
	got, err = Epoch(1700000000, "s")
	if err != nil || got.Unix() != 1700000000 {
		t.Fatal(got, err)
	}
	if _, err := Epoch(1, "minutes"); err == nil {
		t.Fatal("unit accepted")
	}
	if _, _, err := DayWindow(nil, time.UTC); err == nil {
		t.Fatal("nil clock")
	}
	if _, _, err := DayWindow(time.Now, nil); err == nil {
		t.Fatal("nil loc")
	}
	fixed := time.Date(2025, 1, 1, 1, 0, 0, 0, time.UTC)
	west := time.FixedZone("west", -5*3600)
	a, _, err := DayWindow(func() time.Time { return fixed }, west)
	if err != nil || a.Day() != 31 || a.Month() != time.December || a.Year() != 2024 {
		t.Fatal(a, err)
	}
}

func Example() {
	fixed := time.Date(2025, 1, 2, 15, 0, 0, 0, time.UTC)
	a, b, _ := DayWindow(func() time.Time { return fixed }, time.UTC)
	fmt.Println(a.Format(time.RFC3339), b.Sub(a))
	t, _ := Epoch(1700000000123, "ms")
	fmt.Println(t.Unix(), t.Nanosecond())
	// Output:
	// 2025-01-02T00:00:00Z 24h0m0s
	// 1700000000 123000000
}
```


### Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.

<!-- END SOLUTIONS -->

</details>
