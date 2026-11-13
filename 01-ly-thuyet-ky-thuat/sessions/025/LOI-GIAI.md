# Session 025 — Lời giải: Time, timezone, DST và calendar arithmetic

[Bài học](BAI-HOC.md) · [Bài tập](BAI-TAP.md)

## Cách suy nghĩ và đáp án


## Đáp án bài tập 1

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

## Đáp án bài tập 2

Add cộng một khoảng thời gian trôi qua cố định, còn AddDate tính theo lịch trong location. Vào ngày đổi DST, đi 24 giờ có thể tới 1 giờ sáng hoặc 23 giờ, trong khi đầu ngày kế phải được chọn theo lịch. Vì vậy phép tính ngày cho báo cáo và phép tính TTL 24 giờ cần hai ý nghĩa khác nhau.

Nếu muốn so thời điểm từ hai nguồn, Equal thường đúng mục đích hơn == vì hai giá trị có thể mang location hoặc dữ liệu đồng hồ khác nhau. Nếu dùng time.Time làm key map, bạn phải chọn cách chuẩn hóa biểu diễn theo yêu cầu trước. Truyền clock vào giúp test chọn thời điểm cố định mà không cần sleep, nhưng không tự giải quyết máy chủ bị lệch giờ.


## Đáp án bài tập 3 (đoán kết quả)

Chương trình in `true false 7`. U được tạo từ t bằng In để nhìn cùng thời điểm qua múi giờ +7, nên t.Equal(u) cho true. Phép đổi location không làm thời điểm Unix 0 tiến thêm bảy giờ.

Tuy vậy, == còn so thông tin biểu diễn của hai giá trị, nên UTC và location plus7 khiến phép so ấy cho false. Khi hỏi Hour của u, chương trình đang hỏi giờ địa phương trong location plus7 và nhận 7. Ba giá trị vì vậy trả lời ba câu hỏi khác nhau về cùng dữ liệu thời gian.

## Đáp án bài tập 4 (tìm lỗi)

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


## Code lời giải đầy đủ

Đây là toàn bộ source của lời giải, gồm các types và helper mà đoạn trích ở trên sử dụng. Mỗi tiêu đề ghi tên file để bạn có thể tự dựng lại ví dụ nếu muốn. Với session có nhiều file, giữ đúng cây thư mục ghi trong tiêu đề.

### `go.mod`

```text
module example.com/study/session025

go 1.25.0
```

### `reference.go`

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


## Tests và các trường hợp cần kiểm tra

Đọc tên test, input và điều kiện kiểm tra để đối chiếu với yêu cầu. Tests này chỉ kiểm chứng mô hình cục bộ trong bài; chúng không thay integration test với database, identity provider hoặc cluster thật.

### `reference_test.go`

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


## Nếu muốn chạy thử

Tự tạo một thư mục trống, lưu các khối code phía trên theo đúng tên file rồi chạy `go test ./...` tại đó. Dùng Go 1.25 trở lên. Khi làm bài, thay phần implementation bằng bài làm của bạn, giữ lại tests; không copy thêm starter vào cạnh lời giải. Bạn không phải thực hiện bước này để đọc hiểu session.
