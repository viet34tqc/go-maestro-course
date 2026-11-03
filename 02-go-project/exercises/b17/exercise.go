package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
)

func NewHandler() http.Handler {
	panic("exercise not implemented")
}

func main() {
	r := httptest.NewRequest("POST", "/tenants/demo/echo", strings.NewReader(`{"name":"Go"}`))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	NewHandler().ServeHTTP(w, r)
	fmt.Println(w.Code, strings.TrimSpace(w.Body.String()))
}

// References keep the intentional starter compiling before implementation.
var (
	_ = json.Valid
	_ = fmt.Sprint
	_ = io.EOF
	_ = http.MethodGet
	_ = httptest.NewRecorder
	_ = strings.TrimSpace
)
