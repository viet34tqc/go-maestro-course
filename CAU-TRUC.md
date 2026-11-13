# Cấu trúc tài liệu

```text
software-engineering-course/
  README.md
  CAU-TRUC.md
  01-ly-thuyet-ky-thuat/           # 92 sessions lý thuyết
    README.md
    DOI-CHIEU.md
    KIEM-TRA.md
    sessions/001/ ... 092/
  02-hoc-dung-lai-maestro-gateway/ # 40 sessions thực hành
    README.md
    CHUAN-BI.md
    LO-TRINH-40-SESSION.md
    CACH-GHEP-CAC-MILESTONE.md
    UNG-DUNG-HOAN-CHINH.md         # HTTP foundation 001–016
    MILESTONE-TRANSPORT.md         # Assembly transport và foundation bridge
    MILESTONE-SYSTEM.md            # Assembly business/ops và acceptance
    PHAM-VI-VA-PARITY.md           # Inventory API cần đối chiếu
    BO-DOI-CHIEU-HTTP.md            # Code comparator và tests trong Markdown
    KIEM-TRA.md                    # Kiểm tra chặng foundation
    KIEM-TRA-MO-RONG.md            # Kiểm tra phần mở rộng và giới hạn
    sessions/001/ ... 040/
      BAI-HOC.md             # Lý thuyết + Exercises + Solutions
    sessions/032/MILESTONE-IDENTITY-DATA.md
```

Mỗi session chỉ có một BAI-HOC.md, gộp bài học, bài tập và lời giải. Bài học gồm Learning objectives, Fundamental concepts, Mental model, Worked examples và Why & Trade-offs, sau đó là Exercises và Solutions. Solutions được đặt trong mục thu gọn.

Các tên .go, .proto, .json hoặc .yaml trong bài là tên file để bạn tự tạo khi thực hành. Bộ tài liệu bàn giao chỉ có Markdown; code và cấu hình đều nằm trong code blocks.
