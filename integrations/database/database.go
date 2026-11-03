// Package database is a real PostgreSQL lab. Use only a disposable course DSN.
package database

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"gopkg.in/yaml.v3"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"io"
	"io/fs"
	"net/url"
	"strings"
	"time"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

func Open(ctx context.Context, dsn string) (*sql.DB, error) {
	if strings.TrimSpace(dsn) == "" {
		return nil, errors.New("COURSE_DATABASE_DSN required")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(2)
	db.SetConnMaxLifetime(5 * time.Minute)
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("database ping: %w", err)
	}
	return db, nil
}
func Provider(db *sql.DB) (*goose.Provider, error) {
	sub, err := fs.Sub(migrationFiles, "migrations")
	if err != nil {
		return nil, err
	}
	return goose.NewProvider(goose.DialectPostgres, db, sub)
}
func Migrate(ctx context.Context, db *sql.DB) error {
	p, err := Provider(db)
	if err != nil {
		return err
	}
	_, err = p.Up(ctx)
	return err
}

type Device struct {
	TenantID string `gorm:"column:tenant_id;primaryKey"`
	ID       int64  `gorm:"column:id;primaryKey"`
	Name     string `gorm:"column:name"`
}

func (Device) TableName() string { return "course_devices" }

type DeviceNote struct {
	ID   int64
	Name string
	Note sql.NullString
}

func List(ctx context.Context, db *sql.DB, tenant string, after int64, limit int) ([]Device, error) {
	if strings.TrimSpace(tenant) == "" || after < 0 || limit < 1 || limit > 100 {
		return nil, errors.New("invalid query")
	}
	rows, err := db.QueryContext(ctx, `SELECT tenant_id,id,name FROM course_devices WHERE tenant_id=$1 AND id>$2 ORDER BY id LIMIT $3`, tenant, after, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Device, 0)
	for rows.Next() {
		var d Device
		if err := rows.Scan(&d.TenantID, &d.ID, &d.Name); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}
func Joined(ctx context.Context, db *sql.DB, tenant string) ([]DeviceNote, error) {
	if strings.TrimSpace(tenant) == "" {
		return nil, errors.New("tenant required")
	}
	rows, err := db.QueryContext(ctx, `SELECT d.id,d.name,n.note FROM course_devices d LEFT JOIN course_device_notes n ON n.tenant_id=d.tenant_id AND n.device_id=d.id WHERE d.tenant_id=$1 ORDER BY d.id`, tenant)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]DeviceNote, 0)
	for rows.Next() {
		var row DeviceNote
		if err := rows.Scan(&row.ID, &row.Name, &row.Note); err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

type Repository struct{ db *gorm.DB }

func NewRepository(db *sql.DB) (*Repository, error) {
	g, err := gorm.Open(postgres.New(postgres.Config{Conn: db}), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		return nil, err
	}
	return &Repository{g}, nil
}
func (r *Repository) Get(ctx context.Context, tenant string, id int64) (*Device, error) {
	if strings.TrimSpace(tenant) == "" || id < 1 {
		return nil, errors.New("invalid lookup")
	}
	var d Device
	err := r.db.WithContext(ctx).Where("tenant_id = ? AND id = ?", tenant, id).Take(&d).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get device: %w", err)
	}
	return &d, nil
}

var ErrConflict = errors.New("write conflict")

type Write struct {
	Tenant, Key, Payload string
	Expected             int64
}
type Result struct {
	Version int64
	Payload string
}

// Apply commits state, replay result, and outbox intent in ONE SQL transaction.
// Tenant-scoped transaction advisory lock serializes even the first write.
// Hash collisions serialize unrelated tenants; predicates still isolate their data.
func Apply(ctx context.Context, db *sql.DB, w Write) (Result, error) {
	if strings.TrimSpace(w.Tenant) == "" || strings.TrimSpace(w.Key) == "" || w.Expected < 0 {
		return Result{}, errors.New("invalid write")
	}
	fingerprint := sha256.Sum256([]byte(fmt.Sprintf("%d:%s", w.Expected, w.Payload)))
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return Result{}, err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, w.Tenant); err != nil {
		return Result{}, err
	}
	var oldFingerprint []byte
	var result Result
	err = tx.QueryRowContext(ctx, `SELECT fingerprint,result_version,result_payload FROM course_idempotency WHERE tenant_id=$1 AND operation_key=$2`, w.Tenant, w.Key).Scan(&oldFingerprint, &result.Version, &result.Payload)
	if err == nil {
		if !bytes.Equal(oldFingerprint, fingerprint[:]) {
			return Result{}, ErrConflict
		}
		if err = tx.Commit(); err != nil {
			return Result{}, err
		}
		return result, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return Result{}, err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO course_state(tenant_id) VALUES($1) ON CONFLICT DO NOTHING`, w.Tenant); err != nil {
		return Result{}, err
	}
	err = tx.QueryRowContext(ctx, `UPDATE course_state SET version=version+1,payload=$3 WHERE tenant_id=$1 AND version=$2 RETURNING version,payload`, w.Tenant, w.Expected, w.Payload).Scan(&result.Version, &result.Payload)
	if errors.Is(err, sql.ErrNoRows) {
		return Result{}, ErrConflict
	}
	if err != nil {
		return Result{}, err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO course_idempotency(tenant_id,operation_key,fingerprint,result_version,result_payload) VALUES($1,$2,$3,$4,$5)`, w.Tenant, w.Key, fingerprint[:], result.Version, result.Payload); err != nil {
		return Result{}, err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO course_outbox(tenant_id,version,payload) VALUES($1,$2,$3)`, w.Tenant, result.Version, result.Payload); err != nil {
		return Result{}, err
	}
	if err = tx.Commit(); err != nil {
		return Result{}, err
	}
	return result, nil
}

// ParseYAML accepts actual block YAML with strict fields/documents and env overrides.
// It mirrors B24 without importing package main from the learning module.
type Config struct {
	Environment string
	BaseURL     string
	Timeout     time.Duration
}

func ParseYAML(data []byte, env map[string]string) (Config, error) {
	raw := struct {
		Environment string `yaml:"environment"`
		BaseURL     string `yaml:"base_url"`
		Timeout     string `yaml:"timeout"`
	}{"dev", "http://localhost:8080", "2s"}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&raw); err != nil {
		return Config{}, err
	}
	if err := dec.Decode(new(any)); err != io.EOF {
		return Config{}, errors.New("one YAML document required")
	}
	if v, ok := env["APP_ENV"]; ok {
		raw.Environment = v
	}
	if v, ok := env["APP_BASE_URL"]; ok {
		raw.BaseURL = v
	}
	if v, ok := env["APP_TIMEOUT"]; ok {
		raw.Timeout = v
	}
	if raw.Environment != "dev" && raw.Environment != "test" && raw.Environment != "prod" {
		return Config{}, errors.New("invalid environment")
	}
	u, err := url.Parse(raw.BaseURL)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil {
		return Config{}, errors.New("invalid URL")
	}
	if raw.Environment == "prod" && u.Scheme != "https" {
		return Config{}, errors.New("production requires HTTPS")
	}
	timeout, err := time.ParseDuration(raw.Timeout)
	if err != nil || timeout <= 0 {
		return Config{}, errors.New("timeout must be positive")
	}
	return Config{raw.Environment, raw.BaseURL, timeout}, nil
}
