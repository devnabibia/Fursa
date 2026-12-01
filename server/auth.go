package main

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"log"
	"os"
	"strconv"
	"strings"
	"time"
)

var secret = func() []byte {
	for _, name := range []string{"FURSA_SECRET", "KAZI_SECRET"} { // KAZI_SECRET is the old name, still accepted
		if s := os.Getenv(name); s != "" {
			return []byte(s)
		}
	}
	log.Println("WARNING: FURSA_SECRET is not set, so everyone is signed out whenever the server restarts. Set it to a long random text.")
	b := make([]byte, 32)
	rand.Read(b)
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

// pbkdf2 is PBKDF2-HMAC-SHA256 for a single 32-byte block.
func pbkdf2(pw, salt []byte, iter int) []byte {
	prf := hmac.New(sha256.New, pw)
	prf.Write(salt)
	prf.Write([]byte{0, 0, 0, 1})
	u := prf.Sum(nil)
	t := append([]byte{}, u...)
	for i := 1; i < iter; i++ {
		prf.Reset()
		prf.Write(u)
		u = prf.Sum(nil)
		for j := range t {
			t[j] ^= u[j]
		}
	}
	return t
}

// newHash is the current password hash. Older accounts used hashPw (iterated SHA-256) and are upgraded at their next login.
func newHash(salt, pw string) string {
	return "pbkdf2$" + hex.EncodeToString(pbkdf2([]byte(pw), []byte(salt), 120000))
}

// checkPassword reports whether pw is right, and whether the stored hash is the old kind and should be upgraded.
func checkPassword(u *User, pw string) (ok, legacy bool) {
	if strings.HasPrefix(u.Hash, "pbkdf2$") {
		return hmac.Equal([]byte(u.Hash), []byte(newHash(u.Salt, pw))), false
	}
	ok = hmac.Equal([]byte(hashPw(u.Salt, pw)), []byte(u.Hash))
	return ok, ok
}
