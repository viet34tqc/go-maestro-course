# Secret lifecycle recipe

Ciphertext envelope: format version + key ID + nonce + ciphertext/tag. Authenticate tenant/record ID as AAD. Key ID is not secret; key bytes come from a secret manager, not source control. Key rotation reads old IDs and writes new ID until migration completes. Fail closed without returning partial plaintext.

```go
http.SetCookie(w, &http.Cookie{
    Name: "__Host-session", Value: opaqueRandomSessionID,
    Path: "/", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode,
})
```

This cookie snippet assumes HTTPS, suitable callback topology, CSRF controls and server-side session expiry. The opaque identifier must be generated with cryptographic entropy; it is not a JWT. __Host- prefix requires Secure, Path=/ and no Domain. Logout clears server state and expires the cookie with identical scope.

Log allowlist: request ID, method, outcome, duration, public error code. Never log authorization code, verifier, session cookie, refresh/access token, API key or raw upstream response. Test with fake sentinel secret, then assert logs/errors never contain it.
