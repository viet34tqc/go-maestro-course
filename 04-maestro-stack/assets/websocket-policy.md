# Real Gorilla WebSocket boundary

```go
upgrader := websocket.Upgrader{
    CheckOrigin: func(r *http.Request) bool { return r.Header.Get("Origin") == "https://ui.course.test" },
}
// Authenticate cookie session and authorize topic BEFORE Upgrade.
conn, err := upgrader.Upgrade(w, r, nil)
if err != nil { return }
defer conn.Close()
conn.SetReadLimit(64 << 10)
// A read pump owns ReadMessage and SetReadDeadline/PongHandler.
// A single write pump owns WriteMessage and ping scheduling.
```

Required production additions: session expiry/revocation, tenant topic policy, TLS,
write deadlines, pong-driven read deadline, bounded outgoing queue and explicit
close ownership. Optional integration tests use this actual library with local
HTTP upgrade and rejected origin; they are not a multi-replica broadcast test.
