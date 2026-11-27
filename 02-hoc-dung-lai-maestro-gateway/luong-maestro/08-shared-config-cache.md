# 08 — Đọc cache, tải DB và đồng bộ sau khi sửa config

[Quay lại bản đồ](../LUONG-BEN-TRONG-MAESTRO.md)

Đối chiếu mã nguồn local ngày **23/11/2026**, checkout `420b7654`. Các đoạn “Code thật” được trích nguyên văn; phần import hoặc helper có thể nằm ngoài đoạn trích. Ví dụ đầu vào dùng để lần theo code, không phải kết quả gọi môi trường thật.

## 1. Ví dụ: nhiều request cùng đọc config của tenant A

Giả sử UI cần biết các widget nào được hiển thị cho tenant A. Runtime handler gọi `widget.Service.RuntimeConfig`. Nếu có dữ liệu trong cache thì trả ngay; nếu chưa có hoặc cache lỗi thì cần đọc database.

Nếu 20 request gần nhau cùng bị cache miss, không nhất thiết cần 20 lần tải DB đang chạy. `singleflight` cho các request cùng key chờ chung một lần tải trong cùng instance Service. Nó chỉ gộp công việc đang chạy, không phải nơi lưu kết quả lâu dài.

| Nơi | Giữ gì? | Ví dụ |
| --- | --- | --- |
| Database | Cấu hình đã lưu bền | Config tenant A sau khi admin Save. |
| Cache | Bản dữ liệu dùng để đọc nhanh | Config A mà runtime request có thể lấy ngay. |
| Singleflight | Một lần tải cùng key đang thực hiện | 20 caller đang đợi chung load A trong process này. |

## 2. HTTP handler nào gọi service và response ra sao?

Code thật — [HTTP runtime handler: widgetConfig](/home/viet/apps/maestro-api-gateway/modules/infra/user/internal/httpapi/handler.go:647):

```go
func (h *Handler) widgetConfig(w http.ResponseWriter, r *http.Request) {
	tenantID := strings.TrimSpace(r.Header.Get("x-tenant-id"))
	if tenantID == "" {
		writeRPCError(w, http.StatusBadRequest, rpcInvalidArgument, "x-tenant-id header is required")
		return
	}
	conf, err := h.widgetConfigs.RuntimeConfig(r.Context(), tenantID)
	if err != nil {
		writeRPCError(w, http.StatusInternalServerError, rpcInternal, "load widget configs failed")
		return
	}
	body, err := json.Marshal(map[string]map[string]any{tenantID: conf})
	if err != nil {
		writeRPCError(w, http.StatusInternalServerError, rpcInternal, "marshal widget configs failed")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
}
```

Handler đọc tenant header, gọi `RuntimeConfig`, marshal kết quả thành `{"<tenant>": {...config}}` rồi ghi HTTP 200/JSON. Thiếu tenant hoặc service/marshal lỗi thì trả nhánh lỗi tương ứng, không trả config rỗng như thể thành công.

Đây là flow HTTP của user service. Nó không phải một bước ngầm trong mọi request raw-data Tech Toolbox.

## 3. Cache hit, miss và lỗi khác nhau ở đâu?

Code thật — [Service.RuntimeConfig](/home/viet/apps/maestro-api-gateway/modules/infra/pkg/widget/cache.go:68):

```go
func (s *Service) RuntimeConfig(ctx context.Context, tenantID string) (map[string]any, error) {
	if s.cache == nil {
		return s.TenantConfig(ctx, tenantID)
	}

	entry, ok, err := s.cache.Get(ctx, tenantID)
	switch {
	case err != nil:
		cacheReads.WithLabelValues("error").Inc()
		s.log.WarnContext(ctx, "widget config cache read failed; reading the database", "tenant", tenantID, "error", err)
	case ok:
		cacheReads.WithLabelValues("hit").Inc()
		return entry.Config, nil
	default:
		cacheReads.WithLabelValues("miss").Inc()
	}

	result, err, _ := s.flight.Do(tenantID, func() (any, error) {
		// The load is shared by every waiting caller, so it must not die with the first caller's context.
		loadCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), flightTimeout)
		defer cancel()

		current, loadErr := s.repo.GetTenantConfig(loadCtx, tenantID)
		if loadErr != nil {
			return nil, loadErr
		}
		loaded := CachedConfig{Config: baseConfig(current, tenantID), Version: updatedAt(current)}
		s.store(loadCtx, tenantID, loaded)
		return loaded.Config, nil
	})
	if err != nil {
		return nil, err
	}
	return result.(map[string]any), nil //nolint:forcetypeassert // Do returns what the closure above returned
}
```

Đọc các nhánh theo thứ tự:

1. Không cấu hình cache: gọi thẳng `TenantConfig`; không qua singleflight ở nhánh này.
2. Có cache, `Get` thành công và `ok=true`: trả `entry.Config`.
3. Cache lỗi: tăng metric, ghi log rồi tiếp tục đọc DB.
4. Cache miss: tăng metric miss rồi tiếp tục đọc DB.
5. `flight.Do(tenantID, ...)` gộp các lần tải cùng tenant đang trùng thời gian trong instance Service.
6. Lần tải chung đọc `repo.GetTenantConfig`, tính config mặc định/kết hợp phù hợp, thử store cache rồi trả kết quả.
7. Các caller chờ cùng lần tải nhận cùng kết quả hoặc lỗi tải đó.

## 4. Tại sao load chung không dùng nguyên cancellation của caller đầu?

Trong closure của flight, code dùng `context.WithoutCancel(ctx)` rồi đặt timeout 10 giây. Ví dụ caller đầu đóng kết nối lúc các caller khác vẫn đang chờ: việc đọc chung không bị hủy chỉ vì caller đầu rời đi.

Đổi lại, việc đọc có thể tiếp tục dù caller đầu không còn cần kết quả. Timeout giới hạn thời gian của công việc chung. `flight.Do` ở đây cũng không có nhánh riêng cho từng waiter để thoát chờ ngay lúc context của waiter đó bị hủy.

Map kết quả được chia sẻ và yêu cầu caller chỉ đọc. Ví dụ sửa trực tiếp `config["watchlist"]` sau khi nhận có thể ảnh hưởng nơi khác đang dùng cùng map. Copy biến map không sao chép nội dung; muốn sửa riêng cần tạo bản sao phù hợp.

## 5. Admin sửa config: DB hay cache được ghi trước?

Code thật — [Service.UpdateTenantConfig](/home/viet/apps/maestro-api-gateway/modules/infra/pkg/widget/service.go:76):

```go
func (s *Service) UpdateTenantConfig(ctx context.Context, tenantID string, patch map[string]any) (map[string]any, error) {
	saved, err := s.repo.UpdateTenantConfig(ctx, tenantID, func(current *TenantConfig) (map[string]any, error) {
		merged := baseConfig(current, tenantID)
		for k, v := range patch {
			merged[k] = v
		}
		return merged, nil
	})
	if err != nil {
		return nil, err
	}
	s.syncCache(ctx, tenantID)
	return saved.Config, nil
}
```

Code thật — [Service.syncCache](/home/viet/apps/maestro-api-gateway/modules/infra/pkg/widget/cache.go:121):

```go
func (s *Service) syncCache(ctx context.Context, tenantID string) {
	if s.cache == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), cacheWriteTimeout)
	defer cancel()

	if err := s.cache.Invalidate(ctx, tenantID); err != nil {
		cacheWrites.WithLabelValues("invalidate", "error").Inc()
		s.log.ErrorContext(ctx, "widget config cache invalidation failed", "tenant", tenantID, "error", err)
	} else {
		cacheWrites.WithLabelValues("invalidate", "ok").Inc()
	}

	current, err := s.repo.GetTenantConfig(ctx, tenantID)
	if err != nil {
		cacheWrites.WithLabelValues("store", "error").Inc()
		s.log.ErrorContext(ctx, "reload widget config for the cache failed", "tenant", tenantID, "error", err)
		return
	}
	s.store(ctx, tenantID, CachedConfig{Config: baseConfig(current, tenantID), Version: updatedAt(current)})
}
```

```text
UpdateTenantConfig(ctx, tenant-A, patch)
  → repo.UpdateTenantConfig: merge và lưu DB
  → nếu DB lỗi: trả lỗi, chưa chạy syncCache
  → nếu DB thành công: syncCache
      → invalidate cache A
      → đọc lại config A vừa commit trong DB
      → Store cache với Version của bản đọc được
  → trả saved.Config cho caller
```

Đọc lại DB sau invalidate có lý do cụ thể: giả sử admin 1 lưu bản V1, rồi admin 2 lưu V2 trước lúc admin 1 đồng bộ cache. Nếu admin 1 ghi thẳng bản V1 đang giữ, cache có thể cũ đi. Code đọc lại DB và contract cache yêu cầu không để version cũ ghi đè bản mới hơn đang có.

Đường ghi DB cụ thể là `widget.Service.UpdateTenantConfig` → `pgrepo.Repository.UpdateTenantConfig` → package PostgreSQL `widget.UpdateTenantConfig`. Hàm PostgreSQL chạy transaction, lấy advisory lock theo tenant rồi đọc config hiện tại, áp callback merge và lưu. Lock/transaction này bảo vệ bước sửa DB; nó không bao gồm request cache ở `syncCache`.

Nguồn: [adapter repository](/home/viet/apps/maestro-api-gateway/modules/infra/pkg/widget/pgrepo/repository.go:35) và [transaction cập nhật widget config](/home/viet/apps/maestro-api-gateway/modules/infra/pkg/database/postgres/widget/repository.go:128).

`syncCache` tách khỏi cancellation request nhưng có timeout 4 giây. Nó chạy sau khi DB đã commit, nên lỗi cache chỉ được log/count, không tự rollback DB. Invalidate lỗi vẫn thử đọc lại DB và store; reload lỗi thì dừng phần refill. Khoảng thời gian có thể đọc dữ liệu cache cũ còn phụ thuộc cache/TTL và lần đồng bộ sau.

## 6. Phạm vi của singleflight và version

Singleflight thuộc `Service` trong process này, không phải khóa chung giữa mọi replica. Hai replica cùng miss vẫn có thể cùng đọc DB. Version giúp cache implementation tránh ghi đè bản mới bằng bản cũ, không tạo một transaction chung bao trọn DB và cache.

Cách làm này giúp tiếp tục phục vụ khi cache lỗi và giảm trùng DB load trong một process. Đổi lại, cache hỏng trên nhiều replica vẫn có thể đẩy tải về DB; việc đọc nhanh và việc giữ dữ liệu luôn mới không có cùng một bảo đảm.

## Tự lần theo — có lời giải

**Câu 1. 20 request cùng tenant miss có chắc tạo 20 DB calls không?**

Không. Các call cùng key đang chồng thời gian trong cùng Service có thể chờ chung `flight.Do`. Nhưng call đến sau khi flight đã kết thúc, hoặc đến replica khác, có thể tạo lần load khác. Không hứa đúng một DB call cho mọi thời điểm/toàn hệ thống.

**Câu 2. Không cấu hình cache thì có đi qua flight không?**

Không. Nhánh `s.cache == nil` trả `s.TenantConfig(ctx, tenantID)` ngay. Singleflight chỉ nằm trong nhánh read-through cache đang xem.

**Câu 3. DB Save thành công nhưng invalidate lỗi có rollback DB không?**

Không. `syncCache` chạy sau commit và không trả error về `UpdateTenantConfig`. Nó ghi log/metric, vẫn thử reload/store. Caller không bị thông báo DB Save thất bại chỉ vì cache sync lỗi.

**Câu 4. Caller đầu hủy có làm mọi waiter mất kết quả không?**

Không chỉ vì cancellation của caller đầu. Shared load dùng `WithoutCancel` và timeout riêng. Nó vẫn có thể thất bại do DB hoặc timeout của chính nó; đó là nguyên nhân khác.

**Câu 5. Có thể sửa map nhận từ `RuntimeConfig` ngay tại handler không?**

Không nên: contract yêu cầu coi map dùng chung là read-only. Nếu cần thay đổi riêng cho response thì phải sao chép dữ liệu phù hợp; gán map sang biến mới chỉ sao chép tham chiếu tới dữ liệu.
