package main

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

// policyVersion is stored with each account's consent. Change it when the Privacy Policy or Terms change.
const policyVersion = "2026-11-30"

var limits = map[string][]time.Time{} // rate-limit hits by key (guarded by mu)

func prune(key string, window time.Duration) []time.Time {
	recent := []time.Time{}
	for _, t := range limits[key] {
		if time.Since(t) < window {
			recent = append(recent, t)
		}
	}
	limits[key] = recent
	return recent
}
func blocked(key string, max int, window time.Duration) bool { return len(prune(key, window)) >= max }
func hit(key string)                                         { limits[key] = append(limits[key], time.Now()) }

// smsEnabled is true when an SMS provider is configured. SMS_DEV_LOG=1 prints codes to the server log for local testing only.
func smsEnabled() bool { return os.Getenv("AT_KEY") != "" || os.Getenv("SMS_DEV_LOG") == "1" }

func sha(s string) string { h := sha256.Sum256([]byte(s)); return hex.EncodeToString(h[:]) }

func sixDigits() string {
	n, _ := strconv.ParseUint(randHex(4), 16, 32)
	return fmt.Sprintf("%06d", n%1000000)
}

func isOpen(v *Vacancy) bool { return v.Open && (v.ClosesAt == nil || time.Now().Before(*v.ClosesAt)) }

func sendVerifyCode(u *User) {
	code := sixDigits()
	u.VerifyHash, u.VerifyExp, u.VerifyTries = sha(u.ID+":verify:"+code), time.Now().Add(15*time.Minute), 0
	notify(u.Phone, "Fursa: your verification code is "+code+". It expires in 15 minutes. Never share it.")
}

func tempPassword() string {
	const alphabet = "abcdefghjkmnpqrstuvwxyzABCDEFGHJKMNPQRSTUVWXYZ23456789"
	b := make([]byte, 12)
	rand.Read(b)
	for i := range b {
		b[i] = alphabet[int(b[i])%len(alphabet)]
	}
	return string(b)
}

func registerAccount(mux *http.ServeMux) {
	const ANY = "employer,seeker,admin"

	// ---- phone verification ----
	mux.HandleFunc("POST /api/phone/verify", route(ANY, func(w http.ResponseWriter, r *http.Request, u *User) bool {
		var in struct{ Code string }
		json.NewDecoder(r.Body).Decode(&in)
		if !u.Unverified {
			reply(w, 200, session(u))
			return false
		}
		if u.VerifyHash == "" || time.Now().After(u.VerifyExp) || u.VerifyTries >= 5 {
			fail(w, 400, "that code has expired or was entered wrongly too many times; request a new one")
			return false
		}
		if sha(u.ID+":verify:"+strings.TrimSpace(in.Code)) != u.VerifyHash {
			u.VerifyTries++
			fail(w, 400, "that code is not right")
			return true
		}
		u.Unverified, u.VerifyHash = false, ""
		reply(w, 200, session(u))
		return true
	}))

	mux.HandleFunc("POST /api/phone/resend", route(ANY, func(w http.ResponseWriter, r *http.Request, u *User) bool {
		if !u.Unverified {
			reply(w, 200, map[string]bool{"ok": true})
			return false
		}
		if blocked("verify:"+u.ID, 3, time.Hour) {
			fail(w, 429, "you have asked for several codes already; please wait a little and try again")
			return false
		}
		hit("verify:" + u.ID)
		sendVerifyCode(u)
		reply(w, 200, map[string]bool{"ok": true})
		return true
	}))

	// ---- password reset by SMS code ----
	mux.HandleFunc("POST /api/password/forgot", route("", func(w http.ResponseWriter, r *http.Request, _ *User) bool {
		var in struct{ Phone string }
		json.NewDecoder(r.Body).Decode(&in)
		if !smsEnabled() {
			reply(w, 200, map[string]any{"ok": false, "message": "Password reset by SMS is not switched on yet. Please contact us and an admin will help you."})
			return false
		}
		byPhone, byIP := "forgot:"+msisdn(in.Phone), "forgotip:"+clientIP(r)
		if blocked(byPhone, 3, time.Hour) || blocked(byIP, 20, time.Hour) {
			fail(w, 429, "too many reset requests, please try again later")
			return false
		}
		hit(byPhone)
		hit(byIP)
		reply2 := map[string]any{"ok": true, "message": "If that number has an account, we have sent a 6-digit code by SMS."} // same answer either way
		if u := db.userByPhone(in.Phone); u != nil && !u.Suspended {
			code := sixDigits()
			u.ResetHash, u.ResetExp, u.ResetTries = sha(u.ID+":reset:"+code), time.Now().Add(15*time.Minute), 0
			notify(u.Phone, "Fursa: your password reset code is "+code+". It expires in 15 minutes. If you did not ask for it, ignore this message.")
			reply(w, 200, reply2)
			return true
		}
		reply(w, 200, reply2)
		return false
	}))

	mux.HandleFunc("POST /api/password/reset", route("", func(w http.ResponseWriter, r *http.Request, _ *User) bool {
		var in struct{ Phone, Code, Password string }
		json.NewDecoder(r.Body).Decode(&in)
		key := "resettry:" + msisdn(in.Phone)
		if blocked(key, 10, 15*time.Minute) {
			fail(w, 429, "too many attempts, please try again later")
			return false
		}
		if len(in.Password) < 8 {
			fail(w, 400, "choose a password of at least 8 characters")
			return false
		}
		u := db.userByPhone(in.Phone)
		if u == nil || u.ResetHash == "" || time.Now().After(u.ResetExp) || u.ResetTries >= 5 {
			hit(key)
			fail(w, 400, "that code is wrong or has expired; request a new one")
			return false
		}
		if sha(u.ID+":reset:"+strings.TrimSpace(in.Code)) != u.ResetHash {
			u.ResetTries++
			hit(key)
			fail(w, 400, "that code is wrong or has expired; request a new one")
			return true
		}
		u.Salt = randHex(8)
		u.Hash, u.ResetHash, u.Unverified = newHash(u.Salt, in.Password), "", false // receiving the SMS also proves the phone number
		reply(w, 200, map[string]bool{"ok": true})
		return true
	}))

	mux.HandleFunc("POST /api/password/change", route(ANY, func(w http.ResponseWriter, r *http.Request, u *User) bool {
		var in struct{ Current, Password string }
		json.NewDecoder(r.Body).Decode(&in)
		if blocked("pwchange:"+u.ID, 5, 15*time.Minute) {
			fail(w, 429, "too many attempts, please try again later")
			return false
		}
		if ok, _ := checkPassword(u, in.Current); !ok {
			hit("pwchange:" + u.ID)
			fail(w, 403, "your current password is not right")
			return false
		}
		if len(in.Password) < 8 {
			fail(w, 400, "choose a password of at least 8 characters")
			return false
		}
		u.Salt = randHex(8)
		u.Hash = newHash(u.Salt, in.Password)
		reply(w, 200, map[string]bool{"ok": true})
		return true
	}))

	// ---- your data: download and delete ----
	mux.HandleFunc("GET /api/account/export", route("employer,seeker", func(w http.ResponseWriter, r *http.Request, u *User) bool {
		out := map[string]any{"exportedAt": time.Now(), "account": map[string]any{"name": u.Name, "phone": u.Phone, "role": u.Role, "consentAt": u.ConsentAt, "consentVersion": u.ConsentVer}}
		if k := db.seekerOf(u.ID); k != nil {
			k2 := *k
			k2.CVFile = ""
			apps := []map[string]any{}
			for _, a := range db.Applications {
				if a.SeekerID == k.ID {
					title := ""
					if v := db.vacancy(a.VacancyID); v != nil {
						title = v.Title + " at " + v.Employer
					}
					apps = append(apps, map[string]any{"vacancy": title, "status": a.Status, "note": a.Note, "interview": a.Interview, "appliedAt": a.CreatedAt})
				}
			}
			out["profile"], out["applications"] = k2, apps
		}
		mine := []*Vacancy{}
		for _, v := range db.Vacancies {
			if v.EmployerID == u.ID {
				mine = append(mine, v)
			}
		}
		if u.Role == "employer" {
			out["vacancies"] = mine
		}
		b, _ := json.MarshalIndent(out, "", "  ")
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Content-Disposition", `attachment; filename="fursa-my-data.json"`)
		w.Write(b)
		return false
	}))

	mux.HandleFunc("POST /api/account/delete", route("employer,seeker", func(w http.ResponseWriter, r *http.Request, u *User) bool {
		var in struct{ Password string }
		json.NewDecoder(r.Body).Decode(&in)
		if ok, _ := checkPassword(u, in.Password); !ok {
			fail(w, 403, "your password is not right")
			return false
		}
		gone, mySeeker := map[string]bool{}, ""
		if k := db.seekerOf(u.ID); k != nil {
			mySeeker = k.ID
			if k.CVFile != "" {
				delFile(k.CVFile)
			}
			ks := []*Seeker{}
			for _, x := range db.Seekers {
				if x.ID != k.ID {
					ks = append(ks, x)
				}
			}
			db.Seekers = ks
		}
		vs := []*Vacancy{}
		for _, v := range db.Vacancies {
			if v.EmployerID == u.ID {
				gone[v.ID] = true
				continue
			}
			inv := []string{}
			for _, id := range v.Invited {
				if id != mySeeker {
					inv = append(inv, id)
				}
			}
			v.Invited = inv
			vs = append(vs, v)
		}
		as := []*Application{}
		for _, a := range db.Applications {
			if !gone[a.VacancyID] && a.SeekerID != mySeeker {
				as = append(as, a)
			}
		}
		rs := []*Report{}
		for _, rp := range db.Reports {
			if !gone[rp.VacancyID] && rp.ReporterID != u.ID {
				rs = append(rs, rp)
			}
		}
		us := []*User{}
		for _, x := range db.Users {
			if x.ID != u.ID {
				us = append(us, x)
			}
		}
		db.Vacancies, db.Applications, db.Reports, db.Users = vs, as, rs, us
		reply(w, 200, map[string]bool{"ok": true})
		return true
	}))

	// ---- vacancies: extend the closing date ----
	mux.HandleFunc("POST /api/vacancies/{id}/extend", route("employer", func(w http.ResponseWriter, r *http.Request, u *User) bool {
		var in struct{ Days int }
		json.NewDecoder(r.Body).Decode(&in)
		v := db.vacancy(r.PathValue("id"))
		if v == nil || v.EmployerID != u.ID || in.Days < 1 || in.Days > 90 {
			return bad(w)
		}
		if v.Hired >= v.Openings {
			fail(w, 409, "all openings are filled")
			return false
		}
		base := time.Now()
		if v.ClosesAt != nil && v.ClosesAt.After(base) {
			base = *v.ClosesAt
		}
		t := base.AddDate(0, 0, in.Days)
		v.ClosesAt, v.Open = &t, true
		reply(w, 200, map[string]any{"ok": true, "closesAt": t})
		return true
	}))

	// ---- admin: temporary password and backup ----
	mux.HandleFunc("POST /api/admin/users/{id}/temp-password", route("admin", func(w http.ResponseWriter, r *http.Request, u *User) bool {
		t := db.user(r.PathValue("id"))
		if t == nil || t.Role == "admin" {
			return bad(w)
		}
		p := tempPassword()
		t.Salt = randHex(8)
		t.Hash, t.ResetHash = newHash(t.Salt, p), ""
		reply(w, 200, map[string]string{"password": p}) // shown once to the admin, who passes it on and asks the user to change it
		return true
	}))

	mux.HandleFunc("GET /api/admin/backup", route("admin", func(w http.ResponseWriter, r *http.Request, u *User) bool {
		b, _ := json.MarshalIndent(db, "", "  ")
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Content-Disposition", `attachment; filename="fursa-backup-`+time.Now().In(eat).Format("2006-01-02")+`.json"`)
		w.Write(b)
		return false
	}))
}
