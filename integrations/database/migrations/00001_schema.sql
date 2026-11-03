-- +goose Up
CREATE TABLE course_tenants (tenant_id text PRIMARY KEY, display_name text NOT NULL);
CREATE TABLE course_devices (
 tenant_id text NOT NULL REFERENCES course_tenants(tenant_id), id bigint NOT NULL,
 name text NOT NULL, PRIMARY KEY (tenant_id, id)
);
-- The primary-key B-tree supports tenant equality + id range/order.
CREATE TABLE course_device_notes (
 tenant_id text NOT NULL, device_id bigint NOT NULL, note text NOT NULL,
 PRIMARY KEY (tenant_id, device_id),
 FOREIGN KEY (tenant_id, device_id) REFERENCES course_devices(tenant_id, id)
);
CREATE TABLE course_state (
 tenant_id text PRIMARY KEY REFERENCES course_tenants(tenant_id),
 version bigint NOT NULL DEFAULT 0 CHECK (version >= 0), payload text NOT NULL DEFAULT ''
);
CREATE TABLE course_idempotency (
 tenant_id text NOT NULL REFERENCES course_tenants(tenant_id), operation_key text NOT NULL,
 fingerprint bytea NOT NULL, result_version bigint NOT NULL, result_payload text NOT NULL,
 PRIMARY KEY (tenant_id, operation_key)
);
CREATE TABLE course_outbox (
 event_id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 tenant_id text NOT NULL REFERENCES course_tenants(tenant_id), version bigint NOT NULL,
 payload text NOT NULL, created_at timestamptz NOT NULL DEFAULT now(), sent_at timestamptz,
 UNIQUE (tenant_id, version)
);
CREATE INDEX course_outbox_pending ON course_outbox(event_id) WHERE sent_at IS NULL;
-- +goose Down
DROP TABLE course_outbox;
DROP TABLE course_idempotency;
DROP TABLE course_state;
DROP TABLE course_device_notes;
DROP TABLE course_devices;
DROP TABLE course_tenants;
