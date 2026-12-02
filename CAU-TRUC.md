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
  02-hoc-dung-lai-maestro-gateway/ # 8 epic có hướng dẫn, 40 sessions
    README.md
    DE-BAI-DU-AN.md               # Nhu cầu, phạm vi và lý do dựng hệ thống
    epics/                        # Requirement, phân tích, chia việc, trade-off, plan
      README.md
      01-tra-cuu-thiet-bi.md ... 08-van-hanh-va-nghiem-thu.md
    CHUAN-BI.md
    KIEN-TRUC-HE-THONG-MAESTRO.md # Kiến trúc và vai trò từng thành phần
    tai-lieu-maestro/             # 5 hướng dẫn nguồn Maestro đã dịch
      README.md                  # Mục lục, nguồn và các chỉnh lý bản dịch
      TENANT-VA-PROVIDER.md
      GOI-API-VA-GOP-DU-LIEU.md
      TAO-ENDPOINT-MOI.md
      CAU-HINH-BROADCAST.md
      RBAC-V2-NGUYEN-TAC.md
    LUONG-BEN-TRONG-MAESTRO.md     # Bản đồ flow sản phẩm
    luong-maestro/                 # 10 walkthrough + ghi chú kiểm tra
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
      BAI-HOC.md             # Requirement → quyết định → hướng dẫn/code
    sessions/032/MILESTONE-IDENTITY-DATA.md
```

Phần 02 bắt đầu từ DE-BAI-DU-AN.md rồi theo từng epic. Mỗi epic dạy phân tích requirement, chia story/task, so phương án và lên plan tới các session. Mỗi session có mục 0 nối requirement với quyết định, giữ phần kỹ thuật và code ở mục 1–7; đọc hướng dẫn/code ngay, thực hành tùy chọn. Phần 01 giữ cấu trúc lý thuyết, Exercises và Solutions hiện có.

Các tên .go, .proto, .json hoặc .yaml trong bài là tên file để bạn tự tạo khi thực hành. Bộ tài liệu bàn giao chỉ có Markdown; code và cấu hình đều nằm trong code blocks.


## Nhóm hiểu hệ thống trước khi học implementation

Trong `02-hoc-dung-lai-maestro-gateway/hieu-he-thong/` có README và 6 bài: business, system context, read flow, Domain/data, write/realtime flow và runtime/operations. Mỗi bài gộp lý thuyết, ví dụ, bài tập và đáp án trong một file. Nhóm này bổ sung cách đọc hệ thống; giữ nguyên số thứ tự và source của 40 sessions kỹ thuật.
