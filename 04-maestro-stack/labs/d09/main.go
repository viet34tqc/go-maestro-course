package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"fmt"
)

func Seal(key, plaintext, aad []byte) ([]byte, error) {
	b, e := aes.NewCipher(key)
	if e != nil {
		return nil, e
	}
	a, e := cipher.NewGCM(b)
	if e != nil {
		return nil, e
	}
	nonce := make([]byte, a.NonceSize())
	if _, e = rand.Read(nonce); e != nil {
		return nil, e
	}
	return a.Seal(nonce, nonce, plaintext, aad), nil
}
func Open(key, blob, aad []byte) ([]byte, error) {
	b, err := aes.NewCipher(key)
	if err != nil {
		return nil, errors.New("invalid key")
	}
	a, err := cipher.NewGCM(b)
	if err != nil {
		return nil, errors.New("cipher unavailable")
	}
	if len(blob) < a.NonceSize()+a.Overhead() {
		return nil, errors.New("invalid ciphertext")
	}
	plain, err := a.Open(nil, blob[:a.NonceSize()], blob[a.NonceSize():], aad)
	if err != nil {
		return nil, errors.New("authentication failed")
	}
	return plain, nil
}
func main() {
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		panic(err)
	}
	blob, err := Seal(key, []byte("demo"), []byte("tenant:a"))
	if err != nil {
		panic(err)
	}
	plain, err := Open(key, blob, []byte("tenant:a"))
	fmt.Println(string(plain), err)
}
