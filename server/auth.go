package main

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"strconv"
	"strings"
	"time"
)

var secret = func() []byte {
	if s := os.Getenv("KAZI_SECRET"); s != "" {
		return []byte(s)
	}
	b := make([]byte, 32)
	rand.Read(b) // tokens reset on restart unless KAZI_SECRET is set
	return b
}()

func hashPw(salt, pw string) string {
	h := sha256.Sum256([]byte(salt + pw))
	for i := 0; i < 100000; i++ {
		h = sha256.Sum256(append(h[:], salt...))
	}
	return hex.EncodeToString(h[:])
}

func randHex(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func mac(p string) string {
	m := hmac.New(sha256.New, secret)
	m.Write([]byte(p))
	return hex.EncodeToString(m.Sum(nil))
}

func sign(uid string) string {
	p := uid + "." + strconv.FormatInt(time.Now().Add(72*time.Hour).Unix(), 10)
	return p + "." + mac(p)
}

// verify returns the user id inside a valid, unexpired token, or "".
func verify(tok string) string {
	parts := strings.Split(tok, ".")
	if len(parts) != 3 || !hmac.Equal([]byte(mac(parts[0]+"."+parts[1])), []byte(parts[2])) {
		return ""
	}
	if exp, _ := strconv.ParseInt(parts[1], 10, 64); time.Now().Unix() > exp {
		return ""
	}
	return parts[0]
}
