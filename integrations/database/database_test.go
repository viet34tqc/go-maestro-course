package database

import (
	"context"
	"errors"
	"os"
	"sync"
	"testing"
	"time"
)

func TestYAML(t *testing.T) {
	c, err := ParseYAML([]byte("environment: test\nbase_url: https://example.test\ntimeout: 3s\n"), map[string]string{"APP_TIMEOUT": "5s"})
	if err != nil || c.Environment != "test" || c.Timeout != 5*time.Second {
		t.Fatal(c, err)
	}
	for _, raw := range []string{"unknown: true", "timeout: 0s", "environment: prod", "timeout: 2s\n---\ntimeout: 3s"} {
		if _, err := ParseYAML([]byte(raw), nil); err == nil {
			t.Fatal(raw)
		}
	}
}
func TestPostgreSQL(t *testing.T) {
	dsn := os.Getenv("COURSE_DATABASE_DSN")
	if dsn == "" {
		t.Skip("set COURSE_DATABASE_DSN to a disposable PostgreSQL database; no real DB checks ran")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	db, err := Open(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err = Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	if err = Migrate(ctx, db); err != nil {
		t.Fatal("repeat up", err)
	}
	tenant := "course_test_" + time.Now().Format("150405.000000000")
	other := tenant + "_other"
	// Cleanup is registered AFTER defer Close: t.Cleanup runs after function defers,
	// so it must open its own connection pool rather than use the already closed db.
	t.Cleanup(func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		cleanDB, err := Open(cleanup, dsn)
		if err != nil {
			t.Error(err)
			return
		}
		defer cleanDB.Close()
		for _, table := range []string{"course_outbox", "course_idempotency", "course_state", "course_device_notes", "course_devices", "course_tenants"} {
			if _, err := cleanDB.ExecContext(cleanup, "DELETE FROM "+table+" WHERE tenant_id=$1 OR tenant_id=$2", tenant, other); err != nil {
				t.Errorf("cleanup %s: %v", table, err)
			}
		}
	})
	for _, id := range []string{tenant, other} {
		if _, err = db.ExecContext(ctx, `INSERT INTO course_tenants VALUES($1,$1)`, id); err != nil {
			t.Fatal(err)
		}
	}
	for _, d := range []Device{{tenant, 1, "router"}, {tenant, 2, "switch"}, {tenant, 3, "ap"}, {other, 1, "private"}} {
		if _, err = db.ExecContext(ctx, `INSERT INTO course_devices(tenant_id,id,name) VALUES($1,$2,$3)`, d.TenantID, d.ID, d.Name); err != nil {
			t.Fatal(err)
		}
	}
	if _, err = db.ExecContext(ctx, `INSERT INTO course_device_notes VALUES($1,1,'verified')`, tenant); err != nil {
		t.Fatal(err)
	}
	if _, err = db.ExecContext(ctx, `INSERT INTO course_device_notes VALUES($1,1,'private-note')`, other); err != nil {
		t.Fatal(err)
	}
	page, err := List(ctx, db, tenant, 1, 1)
	if err != nil || len(page) != 1 || page[0].ID != 2 || page[0].TenantID != tenant {
		t.Fatal(page, err)
	}
	empty, err := List(ctx, db, "missing", 0, 10)
	if err != nil || len(empty) != 0 {
		t.Fatal(empty, err)
	}
	joined, err := Joined(ctx, db, tenant)
	if err != nil || len(joined) != 3 || !joined[0].Note.Valid || joined[0].Note.String != "verified" || joined[1].Note.Valid {
		t.Fatal(joined, err)
	}
	otherJoined, err := Joined(ctx, db, other)
	if err != nil || len(otherJoined) != 1 || otherJoined[0].Note.String != "private-note" {
		t.Fatal(otherJoined, err)
	}
	repo, err := NewRepository(db)
	if err != nil {
		t.Fatal(err)
	}
	d, err := repo.Get(ctx, tenant, 1)
	if err != nil || d == nil || d.Name != "router" {
		t.Fatal(d, err)
	}
	d, err = repo.Get(ctx, other, 1)
	if err != nil || d == nil || d.Name != "private" || d.TenantID != other {
		t.Fatal("tenant isolation", d, err)
	}
	d, err = repo.Get(ctx, "missing-tenant", 1)
	if err != nil || d != nil {
		t.Fatal("foreign record must be absent", d, err)
	}
	d, err = repo.Get(ctx, tenant, 999)
	if err != nil || d != nil {
		t.Fatal("missing row", d, err)
	}
	canceled, stop := context.WithCancel(ctx)
	stop()
	if _, err = List(canceled, db, tenant, 0, 10); !errors.Is(err, context.Canceled) {
		t.Fatal("cancel", err)
	}
	if _, err = repo.Get(canceled, tenant, 1); !errors.Is(err, context.Canceled) {
		t.Fatal("gorm canceled is not missing", err)
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO course_devices(tenant_id,id,name) VALUES($1,99,'rollback')`, tenant); err != nil {
		t.Fatal(err)
	}
	if err = tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	d, err = repo.Get(ctx, tenant, 99)
	if err != nil || d != nil {
		t.Fatal("rollback", d, err)
	}
	w := Write{tenant, "key", "enabled", 0}
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r, err := Apply(ctx, db, w)
			if err != nil || r.Version != 1 {
				t.Errorf("concurrent replay %+v %v", r, err)
			}
		}()
	}
	wg.Wait()
	if _, err = Apply(ctx, db, Write{tenant, "key", "changed", 0}); !errors.Is(err, ErrConflict) {
		t.Fatal("fingerprint", err)
	}
	if _, err = Apply(ctx, db, Write{tenant, "stale", "x", 0}); !errors.Is(err, ErrConflict) {
		t.Fatal("version", err)
	}
	var count int
	if err = db.QueryRowContext(ctx, `SELECT count(*) FROM course_outbox WHERE tenant_id=$1`, tenant).Scan(&count); err != nil || count != 1 {
		t.Fatal(count, err)
	}
	r, err := Apply(ctx, db, Write{tenant, "next", "disabled", 1})
	if err != nil || r.Version != 2 {
		t.Fatal(r, err)
	}
	r, err = Apply(ctx, db, w)
	if err != nil || r.Version != 1 || r.Payload != "enabled" {
		t.Fatal("original result", r, err)
	}
	// Outbox failure happens AFTER UPDATE: verify rollback of state and idempotency record.
	if _, err = db.ExecContext(ctx, `INSERT INTO course_outbox(tenant_id,version,payload) VALUES($1,3,'preexisting')`, tenant); err != nil {
		t.Fatal(err)
	}
	if _, err = Apply(ctx, db, Write{tenant, "fail", "should-rollback", 2}); err == nil {
		t.Fatal("expected outbox constraint error")
	}
	var version int64
	if err = db.QueryRowContext(ctx, `SELECT version FROM course_state WHERE tenant_id=$1`, tenant).Scan(&version); err != nil || version != 2 {
		t.Fatal("partial state write", version, err)
	}
	if err = db.QueryRowContext(ctx, `SELECT count(*) FROM course_idempotency WHERE tenant_id=$1 AND operation_key='fail'`, tenant).Scan(&count); err != nil || count != 0 {
		t.Fatal("partial dedupe write", count, err)
	}
}
