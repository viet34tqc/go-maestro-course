# Phạm vi hiện tại và bảng theo dõi behavior parity

[Mục lục](README.md) · [Lộ trình 40 sessions](LO-TRINH-40-SESSION.md)

## “Dựng lại Maestro hiện tại” được hiểu thế nào?

Bạn cần dựng được các thành phần hạ tầng, đồng thời giữ đúng contract và behavior của các API mà clients đang dùng. Một HTTP call thành công chưa chứng minh schema, authorization, tenant isolation, provider routing, errors, pagination và side effects đều tương đương.

Bộ học cung cấp các implementation mẫu, các milestone về kiến trúc và cách kiểm tra. Việc port từng operation phải đi qua catalog bên dưới. Trạng thái trong bảng là trạng thái đối chiếu của **bản ứng dụng học viên đang dựng**, không phải kết luận endpoint của repository hiện tại đã hay chưa implement.

## Mốc kiểm kê ngày 2026-11-13

Đã đọc các YAML trong `apiSpecs/src/paths`, theo cách các source fragments khai báo paths. Có **312 HTTP operations duy nhất**, tính theo cặp method + path; không thấy cặp trùng trong tập này. Có **306 RPC declarations** trong `modules/**/*.proto` và 12 Go modules trực tiếp dưới `modules/core/*` / `modules/infra/*`. Shared packages cũng là Go modules, không phải 12 services độc lập.

HTTP operations và RPC declarations không cần có số lượng bằng nhau: có HTTP-only identity endpoints, RPC nội bộ và health/registration contracts. Các con số là inventory của source ở thời điểm kiểm kê, không phải số endpoints đã port hoặc đã chạy parity test.

Fingerprint SHA-256 của danh sách đường dẫn và nội dung các YAML được kiểm kê: `b2a938c568da710f0b187a962381bb5691ca19baee2d6b5eee2b0b342ff8b43b`. Đây không phải commit hash; nếu repository đổi, cần cập nhật catalog.

| Nhóm URL | HTTP operations | Chặng học hỗ trợ |
|---|---:|---|
| `access` | 81 | 033–040: business/acceptance |
| `admin` | 71 | 033–040: business/acceptance |
| `batchfw` | 11 | 033–040: business/acceptance |
| `broadband` | 132 | 033–040: business/acceptance |
| `health` | 1 | 013, 037, 039: lifecycle/health |
| `report` | 3 | 033–040: business/acceptance |
| `tech-toolbox` | 7 | 033–040: business/acceptance |
| `user` | 6 | 025–032: identity/data |

## Khi nào đánh dấu một operation đã đối chiếu?

1. Ghi input contract: method, path/query/body, required fields, defaults, presence, locale và version.
2. Xác định identity, tenant, permission và resource scope; có negative tests cho thiếu quyền và tenant khác.
3. Ghi routing và provider semantics: chọn first/all, capability thiếu, partial results, retry và timeouts.
4. So response shape, HTTP/gRPC errors và các chi tiết legacy được clients sử dụng. Với writes, kiểm tra idempotency và side effects; với realtime, kiểm tra lifecycle và subscription scope.
5. Chạy deterministic tests cùng contract/integration tests phù hợp. Lưu fixtures đã loại secrets và kết quả so sánh; có trường hợp biên và failure paths.
6. Với deployment thật, chạy smoke qua public ingress và ghi artifact/config versions. “Unit test đạt” và “qua Envoy/auth thật đạt” là hai cột bằng chứng khác nhau.

Có thể dùng trạng thái **Chưa đối chiếu → Đã chốt contract → Lab đạt → Tích hợp đạt → Parity đạt**. Chỉ đổi trạng thái khi có bằng chứng tương ứng. Không đổi đồng loạt cả nhóm sau khi một endpoint mẫu chạy được.

## Catalog HTTP

Cột “trạng thái ban đầu” cố ý để Chưa đối chiếu cho từng dòng. Khi tự port, bạn có thể thay bằng trạng thái hiện tại và thêm link tới fixtures/test report của riêng mình. File source là vị trí tương đối trong repository để tra contract, không phải dependency để chạy các lab.

| # | Method | Path | operationId nếu có | Source contract | Trạng thái ban đầu |
|---:|---|---|---|---|---|
| 1 | GET | `/access/v2/analysis/line/xelt` | access_v1_analysis_line_xelt_get | `apiSpecs/src/paths/access/v2/analysis.yaml` | Chưa đối chiếu |
| 2 | GET | `/access/v2/analysis/line/dates` | access_v2_analysis_line_dates_get | `apiSpecs/src/paths/access/v2/analysis.yaml` | Chưa đối chiếu |
| 3 | GET | `/access/v2/analysis/line/snapshot` | access_v2_analysis_line_snapshot_get | `apiSpecs/src/paths/access/v2/analysis.yaml` | Chưa đối chiếu |
| 4 | GET | `/access/v2/analysis/line/snapshot/trend` | access_v2_analysis_line_snapshot_trend_get | `apiSpecs/src/paths/access/v2/analysis.yaml` | Chưa đối chiếu |
| 5 | POST | `/access/v2/analysis/neighborhood` | access_v2_analysis_neighborhood_post | `apiSpecs/src/paths/access/v2/analysis.yaml` | Chưa đối chiếu |
| 6 | GET | `/access/v2/central-offices/{coId}/network-elements` | access_v2_central_office_network_elements_get | `apiSpecs/src/paths/access/v2/central-office.yaml` | Chưa đối chiếu |
| 7 | GET | `/access/v2/central-office/description` | access_v2_central_office_description_get | `apiSpecs/src/paths/access/v2/central-office.yaml` | Chưa đối chiếu |
| 8 | GET | `/access/v2/central-office/copper-snapshot` | access_v2_central_office_copper_snapshot_get | `apiSpecs/src/paths/access/v2/central-office.yaml` | Chưa đối chiếu |
| 9 | GET | `/access/v2/central-office/fiber-snapshot` | access_v2_central_office_fiber_snapshot_get | `apiSpecs/src/paths/access/v2/central-office.yaml` | Chưa đối chiếu |
| 10 | GET | `/access/v2/chassis/ports-snapshot` | access_v2_chassis_ports_snapshot_get | `apiSpecs/src/paths/access/v2/chassis.yaml` | Chưa đối chiếu |
| 11 | GET | `/access/v2/chassis/subscribers-snapshot` | access_v2_chassis_subscribers_snapshot_get | `apiSpecs/src/paths/access/v2/chassis.yaml` | Chưa đối chiếu |
| 12 | GET | `/access/v2/chassis/provision-info` | access_v2_chassis_provision_info_get | `apiSpecs/src/paths/access/v2/chassis.yaml` | Chưa đối chiếu |
| 13 | GET | `/access/v2/graphical-center` | access_v2_graphical_center_get | `apiSpecs/src/paths/access/v2/graphical-center.yaml` | Chưa đối chiếu |
| 14 | POST | `/access/v2/graphical-center` | access_v2_graphical_center_post | `apiSpecs/src/paths/access/v2/graphical-center.yaml` | Chưa đối chiếu |
| 15 | PUT | `/access/v2/graphical-center/{id}` | access_v2_graphical_center_put | `apiSpecs/src/paths/access/v2/graphical-center.yaml` | Chưa đối chiếu |
| 16 | DELETE | `/access/v2/graphical-center/{id}` | access_v2_graphical_center_delete | `apiSpecs/src/paths/access/v2/graphical-center.yaml` | Chưa đối chiếu |
| 17 | GET | `/access/v2/insights` | access_v2_insights_get | `apiSpecs/src/paths/access/v2/insights.yaml` | Chưa đối chiếu |
| 18 | GET | `/access/v2/insights/trends` | access_v2_insights_trends_get | `apiSpecs/src/paths/access/v2/insights.yaml` | Chưa đối chiếu |
| 19 | GET | `/access/v2/line/actions/data-collection/dates` | access_v2_line_actions_data_collection_dates_get | `apiSpecs/src/paths/access/v2/line-actions.yaml` | Chưa đối chiếu |
| 20 | GET | `/access/v2/line/actions/allowed` | access_v2_line_actions_allowed_get | `apiSpecs/src/paths/access/v2/line-actions.yaml` | Chưa đối chiếu |
| 21 | PUT | `/access/v2/line/actions/profile/rollback` | access_v2_line_actions_profile_rollback_put | `apiSpecs/src/paths/access/v2/line-actions.yaml` | Chưa đối chiếu |
| 22 | POST | `/access/v2/line/action/config-groups` | access_v2_line_action_config_groups_post | `apiSpecs/src/paths/access/v2/line-actions.yaml` | Chưa đối chiếu |
| 23 | GET | `/access/v2/line/copper-evolution` | access_v2_line_copper_evolution_get | `apiSpecs/src/paths/access/v2/line-copper-evolution.yaml` | Chưa đối chiếu |
| 24 | GET | `/access/v2/line/actions/data-collection/status` | access_v2_line_actions_data_collection_status_get | `apiSpecs/src/paths/access/v2/line-data-collection.yaml` | Chưa đối chiếu |
| 25 | POST | `/access/v2/line/actions/data-collection` | access_v2_line_actions_data_collection_post | `apiSpecs/src/paths/access/v2/line-data-collection.yaml` | Chưa đối chiếu |
| 26 | GET | `/access/v2/line/equipment-evolution` | access_v2_line_equipment_evolution_get | `apiSpecs/src/paths/access/v2/line-equipment-evolution.yaml` | Chưa đối chiếu |
| 27 | GET | `/access/v2/line/equipment-statistics` | access_v2_line_equipment_statistics_get | `apiSpecs/src/paths/access/v2/line-equipment-statistics.yaml` | Chưa đối chiếu |
| 28 | GET | `/access/v2/line/health-check` | access_v2_line_health_check_get | `apiSpecs/src/paths/access/v2/line-health-check.yaml` | Chưa đối chiếu |
| 29 | GET | `/access/v2/line/profiles` | access_v1_line_profiles_get | `apiSpecs/src/paths/access/v2/line-profile.yaml` | Chưa đối chiếu |
| 30 | GET | `/access/v2/line/profile` | access_v1_line_profile_get | `apiSpecs/src/paths/access/v2/line-profile.yaml` | Chưa đối chiếu |
| 31 | GET | `/access/v2/line/provision-info` | access_v2_line_provision_info_get | `apiSpecs/src/paths/access/v2/line-provision-info.yaml` | Chưa đối chiếu |
| 32 | GET | `/access/v2/line/service-configuration-statistics` | access_v2_line_service_configuration_statistics_get | `apiSpecs/src/paths/access/v2/line-service-configuration-statistics.yaml` | Chưa đối chiếu |
| 33 | GET | `/access/v2/line/service-evolution` | access_v2_line_service_evolution_get | `apiSpecs/src/paths/access/v2/line-service-evolution.yaml` | Chưa đối chiếu |
| 34 | GET | `/access/v2/line/service-performance-statistics` | access_v2_line_service_performance_statistics_get | `apiSpecs/src/paths/access/v2/line-service-performance-statistics.yaml` | Chưa đối chiếu |
| 35 | GET | `/access/v2/line/service-performance` | access_v2_line_service_performance_get | `apiSpecs/src/paths/access/v2/line-service-performance.yaml` | Chưa đối chiếu |
| 36 | POST | `/access/v2/line/settings/product-profile` | access_v2_line_settings_product_profile_post | `apiSpecs/src/paths/access/v2/line-settings-product-profile.yaml` | Chưa đối chiếu |
| 37 | GET | `/access/v2/line/profile-optimization` | access_v2_line_profile_optimization_get | `apiSpecs/src/paths/access/v2/line.yaml` | Chưa đối chiếu |
| 38 | GET | `/access/v2/line/copper-statistics` | access_v2_line_copper_statistics_get | `apiSpecs/src/paths/access/v2/line.yaml` | Chưa đối chiếu |
| 39 | GET | `/access/v2/line/po-status` | access_v1_line_po_status_get | `apiSpecs/src/paths/access/v2/line.yaml` | Chưa đối chiếu |
| 40 | GET | `/access/v2/line/config-groups` | access_v2_line_config_groups_get | `apiSpecs/src/paths/access/v2/line.yaml` | Chưa đối chiếu |
| 41 | GET | `/access/v2/line/service-product` | access_v2_line_service_product_get | `apiSpecs/src/paths/access/v2/line.yaml` | Chưa đối chiếu |
| 42 | POST | `/access/v2/line/service-configuration` | access_v2_line_service_configuration_post | `apiSpecs/src/paths/access/v2/line.yaml` | Chưa đối chiếu |
| 43 | GET | `/access/v2/line/service-configuration` | access_v2_line_service_configuration_get | `apiSpecs/src/paths/access/v2/line.yaml` | Chưa đối chiếu |
| 44 | GET | `/access/v2/line/service-configuration/status` | access_v2_line_service_configuration_status_get | `apiSpecs/src/paths/access/v2/line.yaml` | Chưa đối chiếu |
| 45 | GET | `/access/v2/line/profile-history` | access_v1_line_profile_history_get | `apiSpecs/src/paths/access/v2/line.yaml` | Chưa đối chiếu |
| 46 | GET | `/access/v2/line/broadband-performance-snapshot` | access_v2_line_broadband_performance_snapshot_get | `apiSpecs/src/paths/access/v2/line.yaml` | Chưa đối chiếu |
| 47 | GET | `/access/v2/line/broadband-history-evolution` | access_v2_line_broadband_history_evolution_get | `apiSpecs/src/paths/access/v2/line.yaml` | Chưa đối chiếu |
| 48 | GET | `/access/v2/line/broadband-performance-statistics` | access_v2_line_broadband_performance_statistics_get | `apiSpecs/src/paths/access/v2/line.yaml` | Chưa đối chiếu |
| 49 | GET | `/access/v2/line/profiles/rollback-candidates` | access_v2_line_profiles_rollback_candidates_get | `apiSpecs/src/paths/access/v2/line.yaml` | Chưa đối chiếu |
| 50 | GET | `/access/v2/line/osp-snapshot` | access_v2_line_osp_snapshot_get | `apiSpecs/src/paths/access/v2/line.yaml` | Chưa đối chiếu |
| 51 | GET | `/access/v2/line/osp-snapshot-statistics` | access_v2_line_osp_snapshot_statistics_get | `apiSpecs/src/paths/access/v2/line.yaml` | Chưa đối chiếu |
| 52 | GET | `/access/v2/line/recommend-service-groups` | access_v2_line_recommend_service_groups_get | `apiSpecs/src/paths/access/v2/line.yaml` | Chưa đối chiếu |
| 53 | GET | `/access/v2/line/capability-service-recommendation` | access_v2_line_capability_service_recommendation_get | `apiSpecs/src/paths/access/v2/line.yaml` | Chưa đối chiếu |
| 54 | GET | `/access/v2/line/capability-tbox-service-recommendation` | access_v2_line_capability_tbox_service_recommendation_get | `apiSpecs/src/paths/access/v2/line.yaml` | Chưa đối chiếu |
| 55 | GET | `/access/v2/line/capability-tbox-service-recommendation-statistics` | access_v2_line_capability_tbox_service_recommendation_statistics_get | `apiSpecs/src/paths/access/v2/line.yaml` | Chưa đối chiếu |
| 56 | GET | `/access/v2/line/capability-service-recommendation-statistics` | access_v2_line_capability_service_recommendation_statistics_get | `apiSpecs/src/paths/access/v2/line.yaml` | Chưa đối chiếu |
| 57 | GET | `/access/v2/line/capability-mabr` | access_v2_line_capability_mabr_get | `apiSpecs/src/paths/access/v2/line.yaml` | Chưa đối chiếu |
| 58 | GET | `/access/v2/line/copper-snapshot` | access_v2_line_copper_snapshot_get | `apiSpecs/src/paths/access/v2/line.yaml` | Chưa đối chiếu |
| 59 | GET | `/access/v2/line/capability-mabr-statistics` | access_v2_line_capability_mabr_statistics_get | `apiSpecs/src/paths/access/v2/line.yaml` | Chưa đối chiếu |
| 60 | GET | `/access/v2/line/health-check/detail` | access_v2_line_health_check_detail_get | `apiSpecs/src/paths/access/v2/line.yaml` | Chưa đối chiếu |
| 61 | GET | `/access/v2/line/capability-history` | access_v2_line_capability_history_get | `apiSpecs/src/paths/access/v2/line.yaml` | Chưa đối chiếu |
| 62 | GET | `/access/v2/linecards/{id}` | access_v2_linecards_get | `apiSpecs/src/paths/access/v2/linecard.yaml` | Chưa đối chiếu |
| 63 | GET | `/access/v2/linecard` | access_v2_linecard_get | `apiSpecs/src/paths/access/v2/linecard.yaml` | Chưa đối chiếu |
| 64 | GET | `/access/v2/linecard/historical` | access_v2_linecard_historical_get | `apiSpecs/src/paths/access/v2/linecard.yaml` | Chưa đối chiếu |
| 65 | GET | `/access/v2/linecard/ports` | access_v2_linecard_ports_get | `apiSpecs/src/paths/access/v2/linecard.yaml` | Chưa đối chiếu |
| 66 | GET | `/access/v2/linecard/ports-snapshot` | access_v2_linecard_ports_snapshot_get | `apiSpecs/src/paths/access/v2/linecard.yaml` | Chưa đối chiếu |
| 67 | GET | `/access/v2/log` | access_v2_log_get | `apiSpecs/src/paths/access/v2/log.yaml` | Chưa đối chiếu |
| 68 | GET | `/access/v2/olts/{oltId}/ports/{portId}/actions/reset/availability` | access_v2_olt_port_reset_availability_get | `apiSpecs/src/paths/access/v2/olt-port-actions.yaml` | Chưa đối chiếu |
| 69 | POST | `/access/v2/olts/{oltId}/ports/{portId}/actions/reset` | access_v2_olt_port_reset_post | `apiSpecs/src/paths/access/v2/olt-port-actions.yaml` | Chưa đối chiếu |
| 70 | GET | `/access/v2/olts/{oltId}/ports/{portId}/actions/reset/status` | access_v2_olt_port_reset_status_get | `apiSpecs/src/paths/access/v2/olt-port-actions.yaml` | Chưa đối chiếu |
| 71 | GET | `/access/v2/olts/{oltId}/ports/{portId}/actions/block/availability` | access_v2_olt_port_block_availability_get | `apiSpecs/src/paths/access/v2/olt-port-actions.yaml` | Chưa đối chiếu |
| 72 | POST | `/access/v2/olts/{oltId}/ports/{portId}/actions/block` | access_v2_olt_port_block_post | `apiSpecs/src/paths/access/v2/olt-port-actions.yaml` | Chưa đối chiếu |
| 73 | GET | `/access/v2/olts/{oltId}/ports/{portId}/actions/block/status` | access_v2_olt_port_block_status_get | `apiSpecs/src/paths/access/v2/olt-port-actions.yaml` | Chưa đối chiếu |
| 74 | GET | `/access/v2/olts/{oltId}/ports/{portId}/actions/unblock/availability` | access_v2_olt_port_unblock_availability_get | `apiSpecs/src/paths/access/v2/olt-port-actions.yaml` | Chưa đối chiếu |
| 75 | POST | `/access/v2/olts/{oltId}/ports/{portId}/actions/unblock` | access_v2_olt_port_unblock_post | `apiSpecs/src/paths/access/v2/olt-port-actions.yaml` | Chưa đối chiếu |
| 76 | GET | `/access/v2/olts/{oltId}/ports/{portId}/actions/unblock/status` | access_v2_olt_port_unblock_status_get | `apiSpecs/src/paths/access/v2/olt-port-actions.yaml` | Chưa đối chiếu |
| 77 | GET | `/access/v2/kpi` | access_v2_kpi_get | `apiSpecs/src/paths/access/v2/overview.yaml` | Chưa đối chiếu |
| 78 | GET | `/access/v2/workbench-drawer` | access_v2_workbench_drawer_get | `apiSpecs/src/paths/access/v2/overview.yaml` | Chưa đối chiếu |
| 79 | GET | `/access/v2/ping` | access_ping_get | `apiSpecs/src/paths/access/v2/ping.yaml` | Chưa đối chiếu |
| 80 | GET | `/access/v2/search` | access_search | `apiSpecs/src/paths/access/v2/search.yaml` | Chưa đối chiếu |
| 81 | GET | `/access/v2/sidebar` | access_v2_sidebar_get | `apiSpecs/src/paths/access/v2/sidebar.yaml` | Chưa đối chiếu |
| 82 | GET | `/admin/v1/activity` | admin_activity_list | `apiSpecs/src/paths/admin/v1/activity.yaml` | Chưa đối chiếu |
| 83 | POST | `/admin/v1/activity` | admin_activity_record | `apiSpecs/src/paths/admin/v1/activity.yaml` | Chưa đối chiếu |
| 84 | GET | `/admin/v1/activity/export` | admin_activity_export | `apiSpecs/src/paths/admin/v1/activity.yaml` | Chưa đối chiếu |
| 85 | GET | `/admin/v1/activity/settings` | admin_activity_settings_get | `apiSpecs/src/paths/admin/v1/activity.yaml` | Chưa đối chiếu |
| 86 | PUT | `/admin/v1/activity/settings` | admin_activity_settings_update | `apiSpecs/src/paths/admin/v1/activity.yaml` | Chưa đối chiếu |
| 87 | GET | `/admin/v1/logs` | admin_logs_list | `apiSpecs/src/paths/admin/v1/logs.yaml` | Chưa đối chiếu |
| 88 | GET | `/admin/v1/logs/{id}` | admin_logs_get | `apiSpecs/src/paths/admin/v1/logs.yaml` | Chưa đối chiếu |
| 89 | GET | `/admin/v1/logs/export` | admin_logs_export | `apiSpecs/src/paths/admin/v1/logs.yaml` | Chưa đối chiếu |
| 90 | GET | `/admin/v1/logs/settings` | admin_logs_settings_get | `apiSpecs/src/paths/admin/v1/logs.yaml` | Chưa đối chiếu |
| 91 | PUT | `/admin/v1/logs/settings` | admin_logs_settings_update | `apiSpecs/src/paths/admin/v1/logs.yaml` | Chưa đối chiếu |
| 92 | POST | `/admin/v1/logs/ingest` | admin_logs_ingest | `apiSpecs/src/paths/admin/v1/logs.yaml` | Chưa đối chiếu |
| 93 | GET | `/admin/v1/rbac/api-keys` | admin_rbac_api_keys_list | `apiSpecs/src/paths/admin/v1/rbac-api-keys.yaml` | Chưa đối chiếu |
| 94 | POST | `/admin/v1/rbac/api-keys` | admin_rbac_api_keys_create | `apiSpecs/src/paths/admin/v1/rbac-api-keys.yaml` | Chưa đối chiếu |
| 95 | PUT | `/admin/v1/rbac/api-keys/{keyId}` | admin_rbac_api_keys_update | `apiSpecs/src/paths/admin/v1/rbac-api-keys.yaml` | Chưa đối chiếu |
| 96 | POST | `/admin/v1/rbac/api-keys/{keyId}/revoke` | admin_rbac_api_keys_revoke | `apiSpecs/src/paths/admin/v1/rbac-api-keys.yaml` | Chưa đối chiếu |
| 97 | POST | `/admin/v1/rbac/api-keys/{keyId}/reveal` | admin_rbac_api_keys_reveal | `apiSpecs/src/paths/admin/v1/rbac-api-keys.yaml` | Chưa đối chiếu |
| 98 | GET | `/admin/v1/rbac/audit-events` | admin_rbac_audit_events_get | `apiSpecs/src/paths/admin/v1/rbac-audit-events.yaml` | Chưa đối chiếu |
| 99 | GET | `/admin/v1/rbac/audit-events-export` | admin_rbac_audit_events_export_get | `apiSpecs/src/paths/admin/v1/rbac-audit-events.yaml` | Chưa đối chiếu |
| 100 | GET | `/admin/v1/rbac/audit-settings` | admin_rbac_audit_settings_get | `apiSpecs/src/paths/admin/v1/rbac-audit-events.yaml` | Chưa đối chiếu |
| 101 | PUT | `/admin/v1/rbac/audit-settings` | admin_rbac_audit_settings_put | `apiSpecs/src/paths/admin/v1/rbac-audit-events.yaml` | Chưa đối chiếu |
| 102 | GET | `/admin/v1/rbac/delegations` | admin_rbac_delegations_get | `apiSpecs/src/paths/admin/v1/rbac-delegations.yaml` | Chưa đối chiếu |
| 103 | GET | `/admin/v1/rbac/tenants/{id}/delegations` | admin_rbac_tenant_delegations_get | `apiSpecs/src/paths/admin/v1/rbac-delegations.yaml` | Chưa đối chiếu |
| 104 | PUT | `/admin/v1/rbac/tenants/{id}/delegations` | admin_rbac_tenant_delegations_set | `apiSpecs/src/paths/admin/v1/rbac-delegations.yaml` | Chưa đối chiếu |
| 105 | GET | `/admin/v1/rbac/endpoint-configs` | admin_rbac_endpoint_configs_get | `apiSpecs/src/paths/admin/v1/rbac-endpoint-configs.yaml` | Chưa đối chiếu |
| 106 | POST | `/admin/v1/rbac/endpoint-configs` | admin_rbac_endpoint_configs_create | `apiSpecs/src/paths/admin/v1/rbac-endpoint-configs.yaml` | Chưa đối chiếu |
| 107 | GET | `/admin/v1/rbac/endpoint-configs/{id}` | admin_rbac_endpoint_config_get | `apiSpecs/src/paths/admin/v1/rbac-endpoint-configs.yaml` | Chưa đối chiếu |
| 108 | PUT | `/admin/v1/rbac/endpoint-configs/{id}` | admin_rbac_endpoint_config_update | `apiSpecs/src/paths/admin/v1/rbac-endpoint-configs.yaml` | Chưa đối chiếu |
| 109 | DELETE | `/admin/v1/rbac/endpoint-configs/{id}` | admin_rbac_endpoint_config_delete | `apiSpecs/src/paths/admin/v1/rbac-endpoint-configs.yaml` | Chưa đối chiếu |
| 110 | POST | `/admin/v1/rbac/endpoint-configs/preview` | admin_rbac_endpoint_config_preview | `apiSpecs/src/paths/admin/v1/rbac-endpoint-configs.yaml` | Chưa đối chiếu |
| 111 | GET | `/admin/v1/rbac/permissions` | admin_rbac_permissions_get | `apiSpecs/src/paths/admin/v1/rbac-permissions.yaml` | Chưa đối chiếu |
| 112 | POST | `/admin/v1/rbac/permissions` | admin_rbac_permissions_create | `apiSpecs/src/paths/admin/v1/rbac-permissions.yaml` | Chưa đối chiếu |
| 113 | GET | `/admin/v1/rbac/permissions/{id}` | admin_rbac_permission_get | `apiSpecs/src/paths/admin/v1/rbac-permissions.yaml` | Chưa đối chiếu |
| 114 | PUT | `/admin/v1/rbac/permissions/{id}` | admin_rbac_permission_update | `apiSpecs/src/paths/admin/v1/rbac-permissions.yaml` | Chưa đối chiếu |
| 115 | DELETE | `/admin/v1/rbac/permissions/{id}` | admin_rbac_permission_delete | `apiSpecs/src/paths/admin/v1/rbac-permissions.yaml` | Chưa đối chiếu |
| 116 | POST | `/admin/v1/rbac/permissions/{id}/rename` | admin_rbac_permission_rename | `apiSpecs/src/paths/admin/v1/rbac-permissions.yaml` | Chưa đối chiếu |
| 117 | POST | `/admin/v1/rbac/permissions/{id}/replace-and-delete` | admin_rbac_permission_replace_and_delete | `apiSpecs/src/paths/admin/v1/rbac-permissions.yaml` | Chưa đối chiếu |
| 118 | GET | `/admin/v1/rbac/external-roles` | admin_rbac_external_roles_get | `apiSpecs/src/paths/admin/v1/rbac-role-bindings.yaml` | Chưa đối chiếu |
| 119 | POST | `/admin/v1/rbac/external-roles/sync` | admin_rbac_external_roles_sync | `apiSpecs/src/paths/admin/v1/rbac-role-bindings.yaml` | Chưa đối chiếu |
| 120 | POST | `/admin/v1/rbac/external-roles/import` | admin_rbac_external_roles_import | `apiSpecs/src/paths/admin/v1/rbac-role-bindings.yaml` | Chưa đối chiếu |
| 121 | POST | `/admin/v1/rbac/external-roles/remove` | admin_rbac_external_roles_remove | `apiSpecs/src/paths/admin/v1/rbac-role-bindings.yaml` | Chưa đối chiếu |
| 122 | POST | `/admin/v1/rbac/external-roles/confirm` | admin_rbac_external_roles_confirm | `apiSpecs/src/paths/admin/v1/rbac-role-bindings.yaml` | Chưa đối chiếu |
| 123 | GET | `/admin/v1/rbac/roles/{id}/bindings` | admin_rbac_role_bindings_get | `apiSpecs/src/paths/admin/v1/rbac-role-bindings.yaml` | Chưa đối chiếu |
| 124 | GET | `/admin/v1/rbac/roles` | admin_rbac_roles_get | `apiSpecs/src/paths/admin/v1/rbac-roles.yaml` | Chưa đối chiếu |
| 125 | GET | `/admin/v1/rbac/roles/{id}` | admin_rbac_role_get | `apiSpecs/src/paths/admin/v1/rbac-roles.yaml` | Chưa đối chiếu |
| 126 | PUT | `/admin/v1/rbac/roles/{id}` | admin_rbac_role_update | `apiSpecs/src/paths/admin/v1/rbac-roles.yaml` | Chưa đối chiếu |
| 127 | DELETE | `/admin/v1/rbac/roles/{id}` | admin_rbac_role_delete | `apiSpecs/src/paths/admin/v1/rbac-roles.yaml` | Chưa đối chiếu |
| 128 | PUT | `/admin/v1/rbac/roles/{id}/permissions` | admin_rbac_role_permissions_set | `apiSpecs/src/paths/admin/v1/rbac-roles.yaml` | Chưa đối chiếu |
| 129 | GET | `/admin/v1/rbac/rules-export` | admin_rbac_rules_export_get | `apiSpecs/src/paths/admin/v1/rbac-rules-export.yaml` | Chưa đối chiếu |
| 130 | POST | `/admin/v1/rbac/rules-import` | admin_rbac_rules_import_post | `apiSpecs/src/paths/admin/v1/rbac-rules-import.yaml` | Chưa đối chiếu |
| 131 | GET | `/admin/v1/rbac/tenants/sync-status` | admin_rbac_tenants_sync_status_get | `apiSpecs/src/paths/admin/v1/rbac-tenant-sync.yaml` | Chưa đối chiếu |
| 132 | POST | `/admin/v1/rbac/tenants/{id}/rebind-realm` | admin_rbac_tenant_rebind_realm | `apiSpecs/src/paths/admin/v1/rbac-tenant-sync.yaml` | Chưa đối chiếu |
| 133 | POST | `/admin/v1/rbac/tenants/{id}/revoke-sessions` | admin_rbac_tenant_revoke_sessions | `apiSpecs/src/paths/admin/v1/rbac-tenant-sync.yaml` | Chưa đối chiếu |
| 134 | POST | `/admin/v1/rbac/tenants/{id}/rebind-abort` | admin_rbac_tenant_rebind_abort | `apiSpecs/src/paths/admin/v1/rbac-tenant-sync.yaml` | Chưa đối chiếu |
| 135 | GET | `/admin/v1/rbac/tenants` | admin_rbac_tenants_get | `apiSpecs/src/paths/admin/v1/rbac-tenants.yaml` | Chưa đối chiếu |
| 136 | POST | `/admin/v1/rbac/tenants` | admin_rbac_tenants_create | `apiSpecs/src/paths/admin/v1/rbac-tenants.yaml` | Chưa đối chiếu |
| 137 | GET | `/admin/v1/rbac/tenants/{id}` | admin_rbac_tenant_get | `apiSpecs/src/paths/admin/v1/rbac-tenants.yaml` | Chưa đối chiếu |
| 138 | PUT | `/admin/v1/rbac/tenants/{id}` | admin_rbac_tenant_update | `apiSpecs/src/paths/admin/v1/rbac-tenants.yaml` | Chưa đối chiếu |
| 139 | DELETE | `/admin/v1/rbac/tenants/{id}` | admin_rbac_tenant_delete | `apiSpecs/src/paths/admin/v1/rbac-tenants.yaml` | Chưa đối chiếu |
| 140 | GET | `/admin/v1/rbac/tenants/{id}/roles` | admin_rbac_tenant_roles_get | `apiSpecs/src/paths/admin/v1/rbac-tenants.yaml` | Chưa đối chiếu |
| 141 | PUT | `/admin/v1/rbac/tenants/{id}/roles` | admin_rbac_tenant_roles_set | `apiSpecs/src/paths/admin/v1/rbac-tenants.yaml` | Chưa đối chiếu |
| 142 | GET | `/admin/v1/rbac/unruled-routes` | admin_rbac_unruled_routes_get | `apiSpecs/src/paths/admin/v1/rbac-unruled-routes.yaml` | Chưa đối chiếu |
| 143 | GET | `/admin/v1/widget/tenants` | admin_widget_tenants_get | `apiSpecs/src/paths/admin/v1/widget.yaml` | Chưa đối chiếu |
| 144 | GET | `/admin/v1/widget/tenants/{tenantId}/widgets` | admin_widget_tenant_widgets_get | `apiSpecs/src/paths/admin/v1/widget.yaml` | Chưa đối chiếu |
| 145 | PUT | `/admin/v1/widget/tenants/{tenantId}/widgets` | admin_widget_tenant_widgets_batch_put | `apiSpecs/src/paths/admin/v1/widget.yaml` | Chưa đối chiếu |
| 146 | DELETE | `/admin/v1/widget/tenants/{tenantId}/widgets` | admin_widget_tenant_widgets_delete | `apiSpecs/src/paths/admin/v1/widget.yaml` | Chưa đối chiếu |
| 147 | POST | `/admin/v1/widget/tenants/{tenantId}/widgets/{widgetKey}` | admin_widget_tenant_widget_post | `apiSpecs/src/paths/admin/v1/widget.yaml` | Chưa đối chiếu |
| 148 | PUT | `/admin/v1/widget/tenants/{tenantId}/widgets/{widgetKey}` | admin_widget_tenant_widget_put | `apiSpecs/src/paths/admin/v1/widget.yaml` | Chưa đối chiếu |
| 149 | DELETE | `/admin/v1/widget/tenants/{tenantId}/widgets/{widgetKey}` | admin_widget_tenant_widget_delete | `apiSpecs/src/paths/admin/v1/widget.yaml` | Chưa đối chiếu |
| 150 | POST | `/admin/v1/widget/tenants/{tenantId}/reset` | admin_widget_tenant_config_reset | `apiSpecs/src/paths/admin/v1/widget.yaml` | Chưa đối chiếu |
| 151 | GET | `/admin/v1/widget/configs/{tenantId}` | admin_widget_tenant_config_get | `apiSpecs/src/paths/admin/v1/widget.yaml` | Chưa đối chiếu |
| 152 | PUT | `/admin/v1/widget/configs/{tenantId}` | admin_widget_tenant_config_put | `apiSpecs/src/paths/admin/v1/widget.yaml` | Chưa đối chiếu |
| 153 | GET | `/batchfw/v1/batches` | batchfw_batches_get | `apiSpecs/src/paths/batchfw/v1/batches.yaml` | Chưa đối chiếu |
| 154 | POST | `/batchfw/v1/batches` | batchfw_batches_post | `apiSpecs/src/paths/batchfw/v1/batches.yaml` | Chưa đối chiếu |
| 155 | GET | `/batchfw/v1/batches/count` | batchfw_batches_count_get | `apiSpecs/src/paths/batchfw/v1/batches.yaml` | Chưa đối chiếu |
| 156 | GET | `/batchfw/v1/batches/{id}` | batchfw_batches_id_get | `apiSpecs/src/paths/batchfw/v1/batches.yaml` | Chưa đối chiếu |
| 157 | PUT | `/batchfw/v1/batches/{id}` | batchfw_batches_id_put | `apiSpecs/src/paths/batchfw/v1/batches.yaml` | Chưa đối chiếu |
| 158 | DELETE | `/batchfw/v1/batches/{id}` | batchfw_batches_id_delete | `apiSpecs/src/paths/batchfw/v1/batches.yaml` | Chưa đối chiếu |
| 159 | PUT | `/batchfw/v1/batches/{id}/abort` | batchfw_batches_id_abort_put | `apiSpecs/src/paths/batchfw/v1/batches.yaml` | Chưa đối chiếu |
| 160 | GET | `/batchfw/v1/device-model-ids` | batchfw_deviceModelIds_get | `apiSpecs/src/paths/batchfw/v1/device-model-ids.yaml` | Chưa đối chiếu |
| 161 | GET | `/batchfw/v1/device-statistics` | batchfw_deviceStatistics_get | `apiSpecs/src/paths/batchfw/v1/device-statistics.yaml` | Chưa đối chiếu |
| 162 | GET | `/batchfw/v1/devices` | batchfw_devices_get | `apiSpecs/src/paths/batchfw/v1/devices.yaml` | Chưa đối chiếu |
| 163 | GET | `/batchfw/v1/firmwares` | batchfw_firmwares_get | `apiSpecs/src/paths/batchfw/v1/firmwares.yaml` | Chưa đối chiếu |
| 164 | GET | `/broadband/v2/cpe/cellular-modem-details` | broadband_v2_cpe_cellular_modem_details_get | `apiSpecs/src/paths/broadband/v2/cellular-modem-details.yaml` | Chưa đối chiếu |
| 165 | GET | `/broadband/v2/chart` | broadband_v2_chart_get | `apiSpecs/src/paths/broadband/v2/chart.yaml` | Chưa đối chiếu |
| 166 | GET | `/broadband/v2/client/statistics-table-drawer` | broadband_v2_client_statistics_table_drawer_get | `apiSpecs/src/paths/broadband/v2/client-statistics-table-drawer.yaml` | Chưa đối chiếu |
| 167 | GET | `/broadband/v2/locations/{locationExternalId}/configurations` | broadband_locations_location_external_id_configurations_get | `apiSpecs/src/paths/broadband/v2/configurations.yaml` | Chưa đối chiếu |
| 168 | POST | `/broadband/v2/locations/{locationExternalId}/configurations` | broadband_locations_location_external_id_configurations_post | `apiSpecs/src/paths/broadband/v2/configurations.yaml` | Chưa đối chiếu |
| 169 | PATCH | `/broadband/v2/locations/{locationExternalId}/configurations` | broadband_locations_location_external_id_configurations_patch | `apiSpecs/src/paths/broadband/v2/configurations.yaml` | Chưa đối chiếu |
| 170 | DELETE | `/broadband/v2/locations/{locationExternalId}/configurations` | broadband_locations_location_external_id_configurations_delete | `apiSpecs/src/paths/broadband/v2/configurations.yaml` | Chưa đối chiếu |
| 171 | GET | `/broadband/v2/customers/{externalId}/configurations` | broadband_customers_external_id_configurations_get | `apiSpecs/src/paths/broadband/v2/configurations.yaml` | Chưa đối chiếu |
| 172 | GET | `/broadband/v2/cpe/cpe-info-details` | broadband_v2_cpe_cpe_info_details_get | `apiSpecs/src/paths/broadband/v2/cpe-info-details.yaml` | Chưa đối chiếu |
| 173 | GET | `/broadband/v2/cpe/cpe-info` | broadband_v2_cpe_cpe_info_get | `apiSpecs/src/paths/broadband/v2/cpe-info.yaml` | Chưa đối chiếu |
| 174 | GET | `/broadband/v2/cpe/overall` | broadband_v2_cpe_overall_get | `apiSpecs/src/paths/broadband/v2/cpe-overall.yaml` | Chưa đối chiếu |
| 175 | GET | `/broadband/v2/cpe/cpe-statistics-table-drawer` | broadband_v2_cpe_cpe_statistics_table_drawer_get | `apiSpecs/src/paths/broadband/v2/cpe-statistics-table-drawer.yaml` | Chưa đối chiếu |
| 176 | GET | `/broadband/v2/cpe/wan-config` | broadband_v2_cpe_wan_config_get | `apiSpecs/src/paths/broadband/v2/cpe-wan-config.yaml` | Chưa đối chiếu |
| 177 | GET | `/broadband/v2/cpe/action/cpe-wifi-config-band` | broadband_v2_cpe_action_cpe_wifi_config_band_get | `apiSpecs/src/paths/broadband/v2/cpe-wifi-config-band.yaml` | Chưa đối chiếu |
| 178 | PUT | `/broadband/v2/cpe/action/cpe-wifi-config-band` | broadband_v2_cpe_action_cpe_wifi_config_band_put | `apiSpecs/src/paths/broadband/v2/cpe-wifi-config-band.yaml` | Chưa đối chiếu |
| 179 | GET | `/broadband/v2/customer/customer-info` | broadband_v1_customer_customer_info_get | `apiSpecs/src/paths/broadband/v2/customer-info.yaml` | Chưa đối chiếu |
| 180 | GET | `/broadband/v2/customer/workbench` | broadband_v2_customer_workbench_get | `apiSpecs/src/paths/broadband/v2/customer-workbench.yaml` | Chưa đối chiếu |
| 181 | GET | `/broadband/v2/customers` | broadband_customers_get | `apiSpecs/src/paths/broadband/v2/customers.yaml` | Chưa đối chiếu |
| 182 | POST | `/broadband/v2/customers` | broadband_customers_create | `apiSpecs/src/paths/broadband/v2/customers.yaml` | Chưa đối chiếu |
| 183 | GET | `/broadband/v2/customers/{externalId}` | broadband_customer_external_id_get | `apiSpecs/src/paths/broadband/v2/customers.yaml` | Chưa đối chiếu |
| 184 | PUT | `/broadband/v2/customers/{externalId}` | broadband_customer_external_id_update | `apiSpecs/src/paths/broadband/v2/customers.yaml` | Chưa đối chiếu |
| 185 | DELETE | `/broadband/v2/customers/{externalId}` | broadband_customer_external_id_delete | `apiSpecs/src/paths/broadband/v2/customers.yaml` | Chưa đối chiếu |
| 186 | GET | `/broadband/v2/customers/{externalId}/locations` | broadband_customer_locations_get | `apiSpecs/src/paths/broadband/v2/customers.yaml` | Chưa đối chiếu |
| 187 | GET | `/broadband/v2/devices/{deviceId}` | broadband_devices_device_id_get | `apiSpecs/src/paths/broadband/v2/devices-core.yaml` | Chưa đối chiếu |
| 188 | GET | `/broadband/v2/devices` | broadband_devices_get | `apiSpecs/src/paths/broadband/v2/devices-core.yaml` | Chưa đối chiếu |
| 189 | POST | `/broadband/v2/devices/{deviceId}/actions/ping-pong` | broadband_devices_actions_ping_pong_post | `apiSpecs/src/paths/broadband/v2/devices-core.yaml` | Chưa đối chiếu |
| 190 | GET | `/broadband/v2/devices/action/firmwares` | broadband_devices_firmwares_get | `apiSpecs/src/paths/broadband/v2/devices-core.yaml` | Chưa đối chiếu |
| 191 | POST | `/broadband/v2/devices/{deviceId}/action/firmware/update` | broadband_devices_firmwares_update_post | `apiSpecs/src/paths/broadband/v2/devices-core.yaml` | Chưa đối chiếu |
| 192 | PUT | `/broadband/v2/devices/{deviceId}/action/esim/rescan-mobile-network` | broadband_devices_device_id_action_esim_rescan_mobile_network_put | `apiSpecs/src/paths/broadband/v2/devices-core.yaml` | Chưa đối chiếu |
| 193 | POST | `/broadband/v2/devices/{deviceId}/action/esim/lte-band-scan-mobile-network` | broadband_devices_device_id_action_esim_lte_band_scan_mobile_network_post | `apiSpecs/src/paths/broadband/v2/devices-core.yaml` | Chưa đối chiếu |
| 194 | GET | `/broadband/v2/devices/{deviceId}/action/esim/lte-band-scan-mobile-network` | broadband_devices_device_id_action_esim_lte_band_scan_mobile_network_get | `apiSpecs/src/paths/broadband/v2/devices-core.yaml` | Chưa đối chiếu |
| 195 | POST | `/broadband/v2/devices/{deviceId}/actions/factory-reset` | broadband_devices_factory_reset_post | `apiSpecs/src/paths/broadband/v2/devices-core.yaml` | Chưa đối chiếu |
| 196 | POST | `/broadband/v2/devices/{deviceId}/actions/reboot` | broadband_devices_reboot_post | `apiSpecs/src/paths/broadband/v2/devices-core.yaml` | Chưa đối chiếu |
| 197 | POST | `/broadband/v2/devices/action/band-steering` | broadband_device_band_steering_post | `apiSpecs/src/paths/broadband/v2/devices-core.yaml` | Chưa đối chiếu |
| 198 | GET | `/broadband/v2/devices/action/band-steering/status` | broadband_device_band_steering_status_get | `apiSpecs/src/paths/broadband/v2/devices-core.yaml` | Chưa đối chiếu |
| 199 | POST | `/broadband/v2/devices/{deviceId}/actions/ip-ping` | broadband_devices_ip_ping_post | `apiSpecs/src/paths/broadband/v2/devices-core.yaml` | Chưa đối chiếu |
| 200 | GET | `/broadband/v2/devices/{deviceId}/actions/jobs/{jobId}` | broadband_device_action_job_get | `apiSpecs/src/paths/broadband/v2/devices-core.yaml` | Chưa đối chiếu |
| 201 | POST | `/broadband/v2/devices/action/rescan-wifi-channel` | broadband_device_actions_rescan_wifi_channel_post | `apiSpecs/src/paths/broadband/v2/devices-core.yaml` | Chưa đối chiếu |
| 202 | GET | `/broadband/v2/devices/action/rescan-wifi-channel/result` | broadband_device_actions_rescan_wifi_channel_result_get | `apiSpecs/src/paths/broadband/v2/devices-core.yaml` | Chưa đối chiếu |
| 203 | GET | `/broadband/v2/customers/{customerExternalId}/devices` | broadband_customer_devices_get | `apiSpecs/src/paths/broadband/v2/devices.yaml` | Chưa đối chiếu |
| 204 | POST | `/broadband/v2/devices/return-details` | broadband_devices_add | `apiSpecs/src/paths/broadband/v2/devices.yaml` | Chưa đối chiếu |
| 205 | POST | `/broadband/v2/devices:remove` | broadband_devices_remove | `apiSpecs/src/paths/broadband/v2/devices.yaml` | Chưa đối chiếu |
| 206 | GET | `/broadband/v2/diagnostics/recommendations` | broadband_diagnostics_recommendations_get | `apiSpecs/src/paths/broadband/v2/diagnostic.yaml` | Chưa đối chiếu |
| 207 | GET | `/broadband/v2/diagnostics/qoe` | broadband_diagnostics_qoe_get | `apiSpecs/src/paths/broadband/v2/diagnostic.yaml` | Chưa đối chiếu |
| 208 | GET | `/broadband/v2/events` | broadband_events_get | `apiSpecs/src/paths/broadband/v2/event-log.yaml` | Chưa đối chiếu |
| 209 | GET | `/broadband/v2/logs/{deviceId}/download` | broadband_logs_device_id_download | `apiSpecs/src/paths/broadband/v2/event-log.yaml` | Chưa đối chiếu |
| 210 | GET | `/broadband/v2/logs/{deviceId}` | broadband_logs_device_id_get | `apiSpecs/src/paths/broadband/v2/event-log.yaml` | Chưa đối chiếu |
| 211 | DELETE | `/broadband/v2/logs/{deviceId}` | broadband_logs_device_id_delete | `apiSpecs/src/paths/broadband/v2/event-log.yaml` | Chưa đối chiếu |
| 212 | POST | `/broadband/v2/logs/{deviceId}` | broadband_logs_device_id_post | `apiSpecs/src/paths/broadband/v2/event-log.yaml` | Chưa đối chiếu |
| 213 | POST | `/broadband/v2/graphical-center` | broadband_v2_graphical_center_post | `apiSpecs/src/paths/broadband/v2/graphical-center.yaml` | Chưa đối chiếu |
| 214 | GET | `/broadband/v2/graphical-center` | broadband_v2_graphical_center_get | `apiSpecs/src/paths/broadband/v2/graphical-center.yaml` | Chưa đối chiếu |
| 215 | PUT | `/broadband/v2/graphical-center/{id}` | broadband_v2_graphical_center_put | `apiSpecs/src/paths/broadband/v2/graphical-center.yaml` | Chưa đối chiếu |
| 216 | DELETE | `/broadband/v2/graphical-center/{id}` | broadband_v2_graphical_center_delete | `apiSpecs/src/paths/broadband/v2/graphical-center.yaml` | Chưa đối chiếu |
| 217 | GET | `/broadband/v2/health` | broadband_v2_health_get | `apiSpecs/src/paths/broadband/v2/health.yaml` | Chưa đối chiếu |
| 218 | GET | `/broadband/v2/insights/overall` | broadband_v2_insights_overall_get | `apiSpecs/src/paths/broadband/v2/insights-overall.yaml` | Chưa đối chiếu |
| 219 | GET | `/broadband/v2/insights/trend-detail` | broadband_v2_insights_trend_detail_get | `apiSpecs/src/paths/broadband/v2/insights-trend-detail.yaml` | Chưa đối chiếu |
| 220 | GET | `/broadband/v2/insights` | broadband_v2_insights_get | `apiSpecs/src/paths/broadband/v2/insights.yaml` | Chưa đối chiếu |
| 221 | GET | `/broadband/v2/isp-info` | broadband_v2_isp_info_get | `apiSpecs/src/paths/broadband/v2/isp-info.yaml` | Chưa đối chiếu |
| 222 | GET | `/broadband/v2/devices/lan-ports` | broadband_lanPorts_get | `apiSpecs/src/paths/broadband/v2/lan-ports.yaml` | Chưa đối chiếu |
| 223 | GET | `/broadband/v2/cpe/lan-ports` | broadband_v2_cpe_lan_ports_get | `apiSpecs/src/paths/broadband/v2/lan-ports.yaml` | Chưa đối chiếu |
| 224 | GET | `/broadband/v2/line-info` | broadband_v2_line_info_get | `apiSpecs/src/paths/broadband/v2/line-info.yaml` | Chưa đối chiếu |
| 225 | GET | `/broadband/v2/locations` | broadband_locations_get | `apiSpecs/src/paths/broadband/v2/locations.yaml` | Chưa đối chiếu |
| 226 | POST | `/broadband/v2/locations` | broadband_locations_create | `apiSpecs/src/paths/broadband/v2/locations.yaml` | Chưa đối chiếu |
| 227 | PUT | `/broadband/v2/locations` | broadband_locations_update | `apiSpecs/src/paths/broadband/v2/locations.yaml` | Chưa đối chiếu |
| 228 | DELETE | `/broadband/v2/locations/{externalId}` | broadband_location_external_id_delete | `apiSpecs/src/paths/broadband/v2/locations.yaml` | Chưa đối chiếu |
| 229 | GET | `/broadband/v2/locations/of-devices` | broadband_locations_of_devices_get | `apiSpecs/src/paths/broadband/v2/locations.yaml` | Chưa đối chiếu |
| 230 | GET | `/broadband/v2/log` | broadband_v2_log_get | `apiSpecs/src/paths/broadband/v2/log.yaml` | Chưa đối chiếu |
| 231 | GET | `/broadband/v2/logs` | broadband_v2_logs_get | `apiSpecs/src/paths/broadband/v2/logs.yaml` | Chưa đối chiếu |
| 232 | POST | `/broadband/v2/cpe/action/run-manual-latency-test` | broadband_v2_cpe_action_run_manual_latency_test_post | `apiSpecs/src/paths/broadband/v2/manual-latency-test.yaml` | Chưa đối chiếu |
| 233 | GET | `/broadband/v2/metrics` | broadband_metrics_get | `apiSpecs/src/paths/broadband/v2/metrics.yaml` | Chưa đối chiếu |
| 234 | GET | `/broadband/v2/metrics/snapshot` | broadband_metric_snapshot_get | `apiSpecs/src/paths/broadband/v2/metrics.yaml` | Chưa đối chiếu |
| 235 | GET | `/broadband/v2/metrics/history` | broadband_metric_history_get | `apiSpecs/src/paths/broadband/v2/metrics.yaml` | Chưa đối chiếu |
| 236 | GET | `/broadband/v2/network-topology/history` | broadband_v2_network_topology_history_get | `apiSpecs/src/paths/broadband/v2/network-topology-history.yaml` | Chưa đối chiếu |
| 237 | POST | `/broadband/v2/cpe/action/ping-test` | broadband_v2_cpe_action_ping_test_post | `apiSpecs/src/paths/broadband/v2/ping-test.yaml` | Chưa đối chiếu |
| 238 | GET | `/broadband/v2/realtime/lan-ports` | broadband_v2_realtime_lan_ports_get | `apiSpecs/src/paths/broadband/v2/realtime-lan-ports.yaml` | Chưa đối chiếu |
| 239 | GET | `/broadband/v2/realtime/wan-config` | broadband_v2_realtime_wan_config_get | `apiSpecs/src/paths/broadband/v2/realtime-wan-config.yaml` | Chưa đối chiếu |
| 240 | POST | `/broadband/v2/cpe/action/reboot-device` | broadband_v2_cpe_action_reboot_device_post | `apiSpecs/src/paths/broadband/v2/reboot-device.yaml` | Chưa đối chiếu |
| 241 | POST | `/broadband/v2/line-info/reset-parental-control` | broadband_v2_line_info_reset_parental_control_post | `apiSpecs/src/paths/broadband/v2/reset-line-parental-control.yaml` | Chưa đối chiếu |
| 242 | POST | `/broadband/v2/client/reset-parental-control` | broadband_v2_client_reset_parental_control_post | `apiSpecs/src/paths/broadband/v2/reset-parental-control.yaml` | Chưa đối chiếu |
| 243 | POST | `/broadband/v2/cpe/action/restart-wifi-interface` | broadband_v2_cpe_action_restart_wifi_interface_post | `apiSpecs/src/paths/broadband/v2/restart-wifi-interface.yaml` | Chưa đối chiếu |
| 244 | POST | `/broadband/v2/search/favorites` | broadband_v2_save_search_favorite | `apiSpecs/src/paths/broadband/v2/search-favorites.yaml` | Chưa đối chiếu |
| 245 | GET | `/broadband/v2/search/favorites` | broadband_v2_list_search_favorites | `apiSpecs/src/paths/broadband/v2/search-favorites.yaml` | Chưa đối chiếu |
| 246 | DELETE | `/broadband/v2/search/favorites/{id}` | broadband_v2_delete_search_favorite | `apiSpecs/src/paths/broadband/v2/search-favorites.yaml` | Chưa đối chiếu |
| 247 | GET | `/broadband/v2/search` | broadband_search | `apiSpecs/src/paths/broadband/v2/search.yaml` | Chưa đối chiếu |
| 248 | GET | `/broadband/v2/search/devices` | broadband_search_devices | `apiSpecs/src/paths/broadband/v2/search.yaml` | Chưa đối chiếu |
| 249 | GET | `/broadband/v2/service/statistics` | broadband_v2_service_statistics_get | `apiSpecs/src/paths/broadband/v2/service-statistics.yaml` | Chưa đối chiếu |
| 250 | GET | `/broadband/v2/service/summary` | broadband_v2_service_summary_get | `apiSpecs/src/paths/broadband/v2/service-summary.yaml` | Chưa đối chiếu |
| 251 | GET | `/broadband/v2/speedtests/broadband-test/{deviceId}/config` | broadband_speedtests_broadband_test_config_get | `apiSpecs/src/paths/broadband/v2/speedtests.yaml` | Chưa đối chiếu |
| 252 | PUT | `/broadband/v2/speedtests/broadband-test/{deviceId}/config` | broadband_speedtests_broadband_test_config_put | `apiSpecs/src/paths/broadband/v2/speedtests.yaml` | Chưa đối chiếu |
| 253 | GET | `/broadband/v2/speedtests/broadband-test/default-config/{modelId}` | broadband_speedtests_broadband_test_default_config_get | `apiSpecs/src/paths/broadband/v2/speedtests.yaml` | Chưa đối chiếu |
| 254 | POST | `/broadband/v2/speedtests/broadband-test/{deviceId}/state` | broadband_speedtests_broadband_test_state_post | `apiSpecs/src/paths/broadband/v2/speedtests.yaml` | Chưa đối chiếu |
| 255 | GET | `/broadband/v2/speedtests/broadband-test/{deviceId}/status` | broadband_speedtests_broadband_test_status_get | `apiSpecs/src/paths/broadband/v2/speedtests.yaml` | Chưa đối chiếu |
| 256 | GET | `/broadband/v2/speedtests/broadband-test/{deviceId}/result` | broadband_speedtests_broadband_test_result_get | `apiSpecs/src/paths/broadband/v2/speedtests.yaml` | Chưa đối chiếu |
| 257 | GET | `/broadband/v2/speedtests/broadband-test/{deviceId}/historical-results` | broadband_speedtests_broadband_test_historical_results_get | `apiSpecs/src/paths/broadband/v2/speedtests.yaml` | Chưa đối chiếu |
| 258 | GET | `/broadband/v2/speedtests/broadband-test/{deviceId}/metrics` | broadband_speedtests_broadband_test_metrics_get | `apiSpecs/src/paths/broadband/v2/speedtests.yaml` | Chưa đối chiếu |
| 259 | GET | `/broadband/v2/speedtests/broadband-test/benchmarks` | broadband_speedtests_broadband_test_benchmarks_get | `apiSpecs/src/paths/broadband/v2/speedtests.yaml` | Chưa đối chiếu |
| 260 | PUT | `/broadband/v2/speedtests/broadband-test/benchmarks` | broadband_speedtests_broadband_test_benchmarks_put | `apiSpecs/src/paths/broadband/v2/speedtests.yaml` | Chưa đối chiếu |
| 261 | GET | `/broadband/v2/speedtests/qwik-test/{deviceId}/entries` | broadband_speedtests_qwik_test_entries_get | `apiSpecs/src/paths/broadband/v2/speedtests.yaml` | Chưa đối chiếu |
| 262 | GET | `/broadband/v2/speedtests/qwik-test/{deviceId}/interfaces/{interfaceName}/config` | broadband_speedtests_qwik_test_interface_config_get | `apiSpecs/src/paths/broadband/v2/speedtests.yaml` | Chưa đối chiếu |
| 263 | PUT | `/broadband/v2/speedtests/qwik-test/{deviceId}/interfaces/{interfaceName}/config` | broadband_speedtests_qwik_test_interface_config_put | `apiSpecs/src/paths/broadband/v2/speedtests.yaml` | Chưa đối chiếu |
| 264 | GET | `/broadband/v2/speedtests/qwik-test/default-config/{modelId}` | broadband_speedtests_qwik_test_default_config_get | `apiSpecs/src/paths/broadband/v2/speedtests.yaml` | Chưa đối chiếu |
| 265 | PUT | `/broadband/v2/speedtests/qwik-test/{deviceId}/discovery` | broadband_speedtests_qwik_test_discovery_put | `apiSpecs/src/paths/broadband/v2/speedtests.yaml` | Chưa đối chiếu |
| 266 | GET | `/broadband/v2/speedtests/qwik-test/{deviceId}/discovery/status` | broadband_speedtests_qwik_test_discovery_status_get | `apiSpecs/src/paths/broadband/v2/speedtests.yaml` | Chưa đối chiếu |
| 267 | GET | `/broadband/v2/speedtests/qwik-test/{deviceId}/peers` | broadband_speedtests_qwik_test_peers_get | `apiSpecs/src/paths/broadband/v2/speedtests.yaml` | Chưa đối chiếu |
| 268 | POST | `/broadband/v2/speedtests/qwik-test/{deviceId}/interfaces/{targetInterface}/tests` | broadband_speedtests_qwik_test_tests_post | `apiSpecs/src/paths/broadband/v2/speedtests.yaml` | Chưa đối chiếu |
| 269 | GET | `/broadband/v2/speedtests/qwik-test/{deviceId}/interfaces/{targetInterface}/status` | broadband_speedtests_qwik_test_status_get | `apiSpecs/src/paths/broadband/v2/speedtests.yaml` | Chưa đối chiếu |
| 270 | GET | `/broadband/v2/speedtests/qwik-test/{deviceId}/interfaces/{targetInterface}/result` | broadband_speedtests_qwik_test_result_get | `apiSpecs/src/paths/broadband/v2/speedtests.yaml` | Chưa đối chiếu |
| 271 | POST | `/broadband/v2/speedtests/qwik-test/{deviceId}/interface-remarks` | broadband_speedtests_qwik_test_interface_remarks_post | `apiSpecs/src/paths/broadband/v2/speedtests.yaml` | Chưa đối chiếu |
| 272 | GET | `/broadband/v2/speedtests/qwik-test/{deviceId}/speed-up-port-config` | broadband_speedtests_qwik_test_speed_up_port_config_get | `apiSpecs/src/paths/broadband/v2/speedtests.yaml` | Chưa đối chiếu |
| 273 | PUT | `/broadband/v2/speedtests/qwik-test/{deviceId}/speed-up-port-config` | broadband_speedtests_qwik_test_speed_up_port_config_put | `apiSpecs/src/paths/broadband/v2/speedtests.yaml` | Chưa đối chiếu |
| 274 | GET | `/broadband/v2/speedtests/qwik-test/{deviceId}/metrics` | broadband_speedtests_qwik_test_metrics_get | `apiSpecs/src/paths/broadband/v2/speedtests.yaml` | Chưa đối chiếu |
| 275 | POST | `/broadband/v2/speedtests/ookla/{deviceId}/tests` | broadband_speedtests_ookla_tests_post | `apiSpecs/src/paths/broadband/v2/speedtests.yaml` | Chưa đối chiếu |
| 276 | GET | `/broadband/v2/speedtests/ookla/{deviceId}/capability` | broadband_speedtests_ookla_capability_get | `apiSpecs/src/paths/broadband/v2/speedtests.yaml` | Chưa đối chiếu |
| 277 | GET | `/broadband/v2/speedtests/ookla/{deviceId}/state` | broadband_speedtests_ookla_state_get | `apiSpecs/src/paths/broadband/v2/speedtests.yaml` | Chưa đối chiếu |
| 278 | GET | `/broadband/v2/speedtests/ookla/{deviceId}/result` | broadband_speedtests_ookla_result_get | `apiSpecs/src/paths/broadband/v2/speedtests.yaml` | Chưa đối chiếu |
| 279 | GET | `/broadband/v2/speedtests/ookla/{deviceId}/servers` | broadband_speedtests_ookla_servers_get | `apiSpecs/src/paths/broadband/v2/speedtests.yaml` | Chưa đối chiếu |
| 280 | POST | `/broadband/v2/speedtests/ookla/{deviceId}/servers/refresh` | broadband_speedtests_ookla_servers_refresh_post | `apiSpecs/src/paths/broadband/v2/speedtests.yaml` | Chưa đối chiếu |
| 281 | GET | `/broadband/v2/stations` | broadband_stations_get | `apiSpecs/src/paths/broadband/v2/station.yaml` | Chưa đối chiếu |
| 282 | GET | `/broadband/v2/topology/sidebar-stations` | broadband_v2_topology_sidebar_stations_get | `apiSpecs/src/paths/broadband/v2/topology-sidebar-stations.yaml` | Chưa đối chiếu |
| 283 | GET | `/broadband/v2/topology/sidebar` | broadband_v2_topology_sidebar_get | `apiSpecs/src/paths/broadband/v2/topology-sidebar.yaml` | Chưa đối chiếu |
| 284 | GET | `/broadband/v2/topology` | broadband_topology | `apiSpecs/src/paths/broadband/v2/topology.yaml` | Chưa đối chiếu |
| 285 | GET | `/broadband/v2/trends` | broadband_v2_trends_get | `apiSpecs/src/paths/broadband/v2/trends.yaml` | Chưa đối chiếu |
| 286 | GET | `/broadband/v2/version` | broadband_v2_version_get | `apiSpecs/src/paths/broadband/v2/version.yaml` | Chưa đối chiếu |
| 287 | GET | `/broadband/v2/devices/{deviceId}/voip/call-histories` | broadband_devices_voip_call_histories_get | `apiSpecs/src/paths/broadband/v2/voip.yaml` | Chưa đối chiếu |
| 288 | GET | `/broadband/v2/devices/{deviceId}/wan-config` | broadband_devices_device_id_wan_config_get | `apiSpecs/src/paths/broadband/v2/wan-config.yaml` | Chưa đối chiếu |
| 289 | GET | `/broadband/v2/cpe/wan-statistics-drawer` | broadband_v2_cpe_wan_statistics_drawer_get | `apiSpecs/src/paths/broadband/v2/wan-statistics-drawer.yaml` | Chưa đối chiếu |
| 290 | GET | `/broadband/v2/devices/{deviceId}/wifi-configs/son` | broadband_devices_device_id_wifi_configs_son_get | `apiSpecs/src/paths/broadband/v2/wifi-access-points.yaml` | Chưa đối chiếu |
| 291 | PATCH | `/broadband/v2/devices/{deviceId}/wifi-configs/son` | broadband_devices_device_id_wifi_configs_son_patch | `apiSpecs/src/paths/broadband/v2/wifi-access-points.yaml` | Chưa đối chiếu |
| 292 | GET | `/broadband/v2/devices/{deviceId}/wifi-configs` | broadband_devices_device_id_wifi_configs_get | `apiSpecs/src/paths/broadband/v2/wifi-access-points.yaml` | Chưa đối chiếu |
| 293 | PUT | `/broadband/v2/devices/{deviceId}/wifi-configs` | broadband_devices_device_id_wifi_configs_put | `apiSpecs/src/paths/broadband/v2/wifi-access-points.yaml` | Chưa đối chiếu |
| 294 | GET | `/broadband/v2/devices/{deviceId}/wifi-bands` | broadband_devices_wifi_bands_get | `apiSpecs/src/paths/broadband/v2/wifi-band.yaml` | Chưa đối chiếu |
| 295 | GET | `/broadband/v2/cpe/wifi-statistics-drawer` | broadband_v2_cpe_wifi_statistics_drawer_get | `apiSpecs/src/paths/broadband/v2/wifi-statistics-drawer.yaml` | Chưa đối chiếu |
| 296 | GET | `/health` | getHealth | `apiSpecs/src/paths/health/health.yaml` | Chưa đối chiếu |
| 297 | POST | `/report/v2/device-statistics` | reporting_device_statistics_post | `apiSpecs/src/paths/reporting/v1/device-statistics.yaml` | Chưa đối chiếu |
| 298 | POST | `/report/v2/device-statistics/export` | reporting_device_statistics_export_csv_post | `apiSpecs/src/paths/reporting/v1/device-statistics.yaml` | Chưa đối chiếu |
| 299 | GET | `/report/v2/status` | reporting_getStatus | `apiSpecs/src/paths/reporting/v1/status.yaml` | Chưa đối chiếu |
| 300 | GET | `/tech-toolbox/v1/devices/{deviceId}/raw-data` | techtoolbox_getDeviceRawData | `apiSpecs/src/paths/techtoolbox/v1/raw-data.yaml` | Chưa đối chiếu |
| 301 | GET | `/tech-toolbox/v1/datasets/full` | techtoolbox_getDatasetConfig | `apiSpecs/src/paths/techtoolbox/v1/session.yaml` | Chưa đối chiếu |
| 302 | POST | `/tech-toolbox/v1/sessions/register` | techtoolbox_registerDataSession | `apiSpecs/src/paths/techtoolbox/v1/session.yaml` | Chưa đối chiếu |
| 303 | GET | `/tech-toolbox/v1/devices/{deviceId}/subscription-state` | techtoolbox_getDataSubscriptionState | `apiSpecs/src/paths/techtoolbox/v1/session.yaml` | Chưa đối chiếu |
| 304 | POST | `/tech-toolbox/v1/sessions/keep-alive` | techtoolbox_keepAliveDataSession | `apiSpecs/src/paths/techtoolbox/v1/session.yaml` | Chưa đối chiếu |
| 305 | POST | `/tech-toolbox/v1/sessions/deregister` | techtoolbox_deregisterDataSession | `apiSpecs/src/paths/techtoolbox/v1/session.yaml` | Chưa đối chiếu |
| 306 | GET | `/tech-toolbox/v1/status` | techtoolbox_getStatus | `apiSpecs/src/paths/techtoolbox/v1/status.yaml` | Chưa đối chiếu |
| 307 | GET | `/user/v2/auth/login/{tenant}` | user_auth_login_get | `apiSpecs/src/paths/user/v2/auth.yaml` | Chưa đối chiếu |
| 308 | GET | `/user/v2/auth/callback` | user_auth_callback_get | `apiSpecs/src/paths/user/v2/auth.yaml` | Chưa đối chiếu |
| 309 | GET | `/user/v2/auth/profile` | user_auth_profile_get | `apiSpecs/src/paths/user/v2/auth.yaml` | Chưa đối chiếu |
| 310 | POST | `/user/v2/auth/logout` | user_auth_logout_post | `apiSpecs/src/paths/user/v2/auth.yaml` | Chưa đối chiếu |
| 311 | POST | `/user/v2/auth/backchannel-logout/{tenant}` | user_auth_backchannel_logout_post | `apiSpecs/src/paths/user/v2/auth.yaml` | Chưa đối chiếu |
| 312 | GET | `/user/v2/widget/configs` | user_widget_configs_get | `apiSpecs/src/paths/user/v2/widget-configs.yaml` | Chưa đối chiếu |

## Bản đồ Go modules và RPC

| Module folder | RPC declarations trong module | Vai trò khi học |
|---|---:|---|
| `modules/core/access` | 81 | Core nghiệp vụ access |
| `modules/core/batchfw` | 11 | Workflow batch firmware |
| `modules/core/broadband` | 131 | Core/BFF broadband và provider adapters |
| `modules/core/pkg` | 1 | Shared packages; không tự coi là một service |
| `modules/core/reporting` | 3 | Tổng hợp reporting |
| `modules/core/techtoolbox` | 7 | Tech Toolbox core |
| `modules/infra/admin` | 70 | Admin API và quyền quản trị |
| `modules/infra/broadcast` | 1 | Phân phối realtime nội bộ |
| `modules/infra/control` | 0 | Registry, control plane và authorization integration |
| `modules/infra/pkg` | 1 | Shared packages; không tự coi là một service |
| `modules/infra/user` | 0 | Identity, session và user-facing HTTP |
| `modules/infra/websocket` | 0 | Realtime connection boundary |

`modules/infra/auth` chứa cấu hình liên quan authentication/authorization trong repo, không có go.mod trực tiếp ở tập module trên. Không suy ra mọi folder dưới infra là một Go binary cần viết lại.

## Những gì catalog chưa tự chứng minh

Catalog không chạy production API, không xác nhận upstream accounts, không chứng minh parity và không phải inventory đầy đủ mọi internal route hoặc message subscription. Khi rebuild, kết hợp OpenAPI, proto, handler wiring, adapters, migrations và tests để xác định đúng behavior. Các session 033–040 hướng dẫn cách biến dữ liệu kiểm kê này thành kế hoạch port và acceptance evidence.
