package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"time"
)

type Device struct {
	ID string `json:"id"`
}
type StatusError struct{ Code int }

func (e *StatusError) Error() string { return fmt.Sprintf("upstream status %d", e.Code) }

func Fetch(ctx context.Context, client *http.Client, base, tenant, token string) (Device, error) {
	panic("exercise not implemented")
}

func main() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, `{"id":"d1"}`) }))
	defer srv.Close()
	d, err := Fetch(context.Background(), &http.Client{Timeout: time.Second}, srv.URL, "a/b", "secret")
	fmt.Println(d.ID, err)
}

// References keep the intentional starter compiling before implementation.
var (
	_ = context.Background
	_ = json.Valid
	_ = errors.New
	_ = fmt.Sprint
	_ = io.EOF
	_ = http.MethodGet
	_ = httptest.NewRecorder
	_ = url.Parse
	_ = strings.TrimSpace
	_ = time.Second
)
