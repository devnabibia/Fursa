package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Seeker struct {
	ID          string   `json:"id"`
	UserID      string   `json:"userId"`
	Name        string   `json:"name"`
	Phone       string   `json:"phone"`
	Email       string   `json:"email"`
	Area        string   `json:"area"`
	Headline    string   `json:"headline"`
	Education   string   `json:"education"`
	Years       int      `json:"years"`
	Experience  string   `json:"experience"`
	About       string   `json:"about"`
	Portfolio   string   `json:"portfolio"`
	ExpectedPay int      `json:"expectedPay"`
	Available   bool     `json:"available"`
	Skills      []string `json:"skills"`
	Tech        []string `json:"tech"`      // languages, frameworks and tools, e.g. Svelte, Next.js
	Languages   []string `json:"languages"` // spoken languages
	CVName      string   `json:"cvName"`
	CVFile      string   `json:"cvFile"`
}

type Interview struct {
	At       time.Time `json:"at"`
	Mode     string    `json:"mode"` // in-person | phone | video
	Location string    `json:"location"`
	Notes    string    `json:"notes"`
	Response string    `json:"response"` // "" | accepted | declined
}

var eat = time.FixedZone("EAT", 3*3600)

type Vacancy struct {
	ID          string     `json:"id"`
	EmployerID  string     `json:"employerId"`
	Employer    string     `json:"employer"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Area        string     `json:"area"`
	Skills      []string   `json:"skills"`
	Type        string     `json:"type"` // casual | contract | permanent
	Pay         int        `json:"pay"`
	PayPeriod   string     `json:"payPeriod"` // day | month
	Openings    int        `json:"openings"`
	Hired       int        `json:"hired"`
	Open        bool       `json:"open"`
	ClosesAt    *time.Time `json:"closesAt"`
	Invited     []string   `json:"invited"`
	CreatedAt   time.Time  `json:"createdAt"`
}

type Application struct {
	ID        string     `json:"id"`
	VacancyID string     `json:"vacancyId"`
	SeekerID  string     `json:"seekerId"`
	Note      string     `json:"note"`
	Status    string     `json:"status"` // new | shortlisted | interview | hired | rejected
	Interview *Interview `json:"interview"`
	CreatedAt time.Time  `json:"createdAt"`
}

type User struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Phone string `json:"phone"`
	Role  string `json:"role"` // employer | seeker | admin
	Salt  string `json:"salt"`
	Hash  string `json:"hash"`

	Suspended bool `json:"suspended"`

	Unverified  bool      `json:"unverified"` // phone number not yet confirmed by SMS code
	VerifyHash  string    `json:"verifyHash"`
	VerifyExp   time.Time `json:"verifyExp"`
	VerifyTries int       `json:"verifyTries"`
	ResetHash   string    `json:"resetHash"`
	ResetExp    time.Time `json:"resetExp"`
	ResetTries  int       `json:"resetTries"`
	ConsentAt   time.Time `json:"consentAt"`
	ConsentVer  string    `json:"consentVer"`
}

type Report struct {
	ID         string    `json:"id"`
	VacancyID  string    `json:"vacancyId"`
	ReporterID string    `json:"reporterId"`
	Reason     string    `json:"reason"`
	Resolved   bool      `json:"resolved"`
	CreatedAt  time.Time `json:"createdAt"`
}

type Message struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Contact   string    `json:"contact"`
	Message   string    `json:"message"`
	CreatedAt time.Time `json:"createdAt"`
}

type Store struct {
	Users        []*User        `json:"users"`
	Seekers      []*Seeker      `json:"seekers"`
	Vacancies    []*Vacancy     `json:"vacancies"`
	Applications []*Application `json:"applications"`
	Reports      []*Report      `json:"reports"`
	Messages     []*Message     `json:"messages"`
	Next         int            `json:"next"`
}

// DATA_DIR points at a persistent disk on hosts that wipe the container on every deploy. Empty means the current folder.
var dataDir = os.Getenv("DATA_DIR")

func dataPath(parts ...string) string { return filepath.Join(append([]string{dataDir}, parts...)...) }

var (
	mu sync.Mutex
	db = &Store{Next: 1}
)

func (s *Store) id() string { s.Next++; return strconv.Itoa(s.Next) }
func (s *Store) save()      { persist(s) }
func (s *Store) user(id string) *User {
	for _, u := range s.Users {
		if u.ID == id {
			return u
		}
	}
	return nil
}
func (s *Store) userByPhone(p string) *User {
	for _, u := range s.Users {
		if msisdn(u.Phone) == msisdn(p) {
			return u
		}
	}
	return nil
}
func (s *Store) seeker(id string) *Seeker {
	for _, k := range s.Seekers {
		if k.ID == id {
			return k
		}
	}
	return nil
}
func (s *Store) seekerOf(userID string) *Seeker {
	for _, k := range s.Seekers {
		if k.UserID == userID {
			return k
		}
	}
	return nil
}
func (s *Store) vacancy(id string) *Vacancy {
	for _, v := range s.Vacancies {
		if v.ID == id {
			return v
		}
	}
	return nil
}
func (s *Store) application(vid, sid string) *Application {
	for _, a := range s.Applications {
		if a.VacancyID == vid && a.SeekerID == sid {
			return a
		}
	}
	return nil
}

func reply(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}
func fail(w http.ResponseWriter, code int, msg string) {
	reply(w, code, map[string]string{"error": msg})
}
func bad(w http.ResponseWriter) bool { fail(w, 400, "missing or invalid field"); return false }

type handler func(w http.ResponseWriter, r *http.Request, u *User) bool

// route locks the store, checks the caller's role ("" = public) and saves when h returns true.
func route(roles string, h handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		var u *User
		if roles != "" {
			u = db.user(verify(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")))
			if u == nil {
				fail(w, 401, "sign in to continue")
				return
			}
			if u.Suspended {
				fail(w, 403, "this account is suspended")
				return
			}
			if !strings.Contains(roles, u.Role) {
				fail(w, 403, "your account type cannot do this")
				return
			}
			if p := r.URL.Path; u.Unverified && r.Method != http.MethodGet && !strings.HasPrefix(p, "/api/phone/") && !strings.HasPrefix(p, "/api/account/") && p != "/api/password/change" {
				fail(w, 403, "please verify your phone number first: enter the 6-digit code we sent you by SMS")
				return
			}
		}
		if h(w, r, u) {
			db.save()
		}
	}
}

func session(u *User) map[string]any {
	out := map[string]any{"user": map[string]any{"id": u.ID, "name": u.Name, "phone": u.Phone, "role": u.Role, "unverified": u.Unverified}, "token": sign(u.ID)}
	if k := db.seekerOf(u.ID); k != nil {
		out["seeker"] = k
	}
	return out
}

func clean(list []string) []string {
	out := []string{}
	for _, s := range list {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	return out
}

// score rates how well a seeker fits a vacancy: area +3, each shared skill +2, available now +1.
func score(k *Seeker, v *Vacancy) int {
	s := 0
	if strings.EqualFold(k.Area, v.Area) {
		s += 3
	}
	for _, a := range append(append([]string{}, k.Skills...), k.Tech...) {
		for _, b := range v.Skills {
			if strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b)) {
				s += 2
			}
		}
	}
	if k.Available {
		s++
	}
	return s
}

func safeName(n string) string {
	n = strings.Map(func(r rune) rune {
		if r < 128 && (r == '.' || r == '-' || r == '_' || r == ' ' || (r >= '0' && r <= '9') || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')) {
			return r
		}
		return -1
	}, filepath.Base(n))
	if len(n) > 80 {
		n = n[len(n)-80:]
	}
	return n
}

func sendCV(w http.ResponseWriter, r *http.Request, k *Seeker) bool {
	if k == nil || k.CVFile == "" {
		fail(w, 404, "no CV uploaded")
		return false
	}
	data, err := getFile(k.CVFile)
	if err != nil {
		fail(w, 404, "this CV file is no longer available; the job seeker should upload it again")
		return false
	}
	ct := map[string]string{".pdf": "application/pdf", ".doc": "application/msword", ".docx": "application/vnd.openxmlformats-officedocument.wordprocessingml.document"}[strings.ToLower(filepath.Ext(k.CVFile))]
	if ct == "" {
		ct = "application/octet-stream"
	}
	w.Header().Set("Content-Type", ct)
	w.Header().Set("Content-Disposition", `attachment; filename="`+k.CVName+`"`)
	w.Write(data)
	return false
}

func unlocked(status string) bool {
	return status == "shortlisted" || status == "interview" || status == "hired"
}

var (
	contactHits = map[string][]time.Time{} // IP -> recent contact form posts (guarded by mu)
	contactAll  []time.Time                // every contact post in the last hour, a global cap against floods (guarded by mu)
)

// clientIP returns the caller's address. Behind a hosting proxy (Render, Railway, Fly, Nginx) RemoteAddr is the proxy,
// so the last X-Forwarded-For entry, which the nearest proxy adds, is the real client.
func clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		if ip := strings.TrimSpace(parts[len(parts)-1]); ip != "" {
			return ip
		}
	}
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return ip
}

// looksReachable accepts an email address or a phone number with at least 9 digits.
func looksReachable(c string) bool {
	if at := strings.Index(c, "@"); at > 0 && strings.Contains(c[at:], ".") && !strings.ContainsAny(c, " <>\r\n") {
		return true
	}
	n := 0
	for _, r := range c {
		if r >= '0' && r <= '9' {
			n++
		}
	}
	return n >= 9
}

func main() {
	openStore()
	_ = os.MkdirAll(dataPath("uploads"), 0o700)
	admins := strings.Split(os.Getenv("ADMIN_PHONES"), ",") // these phones become admins when they register
	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/register", route("", func(w http.ResponseWriter, r *http.Request, _ *User) bool {
		var in struct {
			Name, Phone, Password, Role, Area string
			Skills                            []string
			Consent                           bool
		}
		if json.NewDecoder(r.Body).Decode(&in) != nil || strings.TrimSpace(in.Name) == "" || len(msisdn(in.Phone)) < 10 || (in.Role != "employer" && in.Role != "seeker") {
			fail(w, 400, "name, a valid phone number and an account type are required")
			return false
		}
		if len(in.Password) < 8 {
			fail(w, 400, "choose a password of at least 8 characters")
			return false
		}
		if !in.Consent {
			fail(w, 400, "please accept the Privacy Policy and Terms to create an account")
			return false
		}
		if blocked("register:"+clientIP(r), 10, time.Hour) {
			fail(w, 429, "too many accounts created from this connection, try again later")
			return false
		}
		hit("register:" + clientIP(r))
		if db.userByPhone(in.Phone) != nil {
			fail(w, 409, "that phone number already has an account")
			return false
		}
		u := &User{ID: db.id(), Name: strings.TrimSpace(in.Name), Phone: strings.TrimSpace(in.Phone), Role: in.Role, Salt: randHex(8), ConsentAt: time.Now(), ConsentVer: policyVersion}
		u.Hash = newHash(u.Salt, in.Password)
		for _, a := range admins {
			if a != "" && msisdn(a) == msisdn(in.Phone) {
				u.Role = "admin"
			}
		}
		if u.Role != "admin" && smsEnabled() {
			u.Unverified = true
			sendVerifyCode(u)
		}
		db.Users = append(db.Users, u)
		if u.Role == "seeker" {
			db.Seekers = append(db.Seekers, &Seeker{ID: db.id(), UserID: u.ID, Name: u.Name, Phone: u.Phone, Area: in.Area, Skills: clean(in.Skills), Available: true})
		}
		reply(w, 201, session(u))
		return true
	}))

	mux.HandleFunc("POST /api/login", route("", func(w http.ResponseWriter, r *http.Request, _ *User) bool {
		var in struct{ Phone, Password string }
		json.NewDecoder(r.Body).Decode(&in)
		byPhone, byIP := "login:"+msisdn(in.Phone), "loginip:"+clientIP(r)
		if blocked(byPhone, 5, 15*time.Minute) || blocked(byIP, 30, 15*time.Minute) {
			fail(w, 429, "too many failed attempts, please try again in 15 minutes")
			return false
		}
		u, ok, upgrade := db.userByPhone(in.Phone), false, false
		if u != nil {
			ok, upgrade = checkPassword(u, in.Password)
		} else {
			newHash("timing", in.Password) // same work whether or not the account exists
		}
		if !ok {
			hit(byPhone)
			hit(byIP)
			fail(w, 401, "phone or password is wrong")
			return false
		}
		if u.Suspended {
			fail(w, 403, "this account is suspended")
			return false
		}
		if upgrade { // move old SHA-256 hashes to PBKDF2 now that we know the password
			u.Salt = randHex(8)
			u.Hash = newHash(u.Salt, in.Password)
		}
		reply(w, 200, session(u))
		return upgrade
	}))

	mux.HandleFunc("GET /api/me", route("employer,seeker,admin", func(w http.ResponseWriter, r *http.Request, u *User) bool {
		reply(w, 200, session(u))
		return false
	}))

	mux.HandleFunc("POST /api/profile", route("seeker", func(w http.ResponseWriter, r *http.Request, u *User) bool {
		var in struct {
			Headline, Email, Area, Education, Experience, About, Portfolio string
			Years, ExpectedPay                                             int
			Available                                                      bool
			Skills, Tech, Languages                                        []string
		}
		k := db.seekerOf(u.ID)
		if k == nil || json.NewDecoder(r.Body).Decode(&in) != nil || in.Years < 0 || in.Years > 60 || in.ExpectedPay < 0 || len(in.About) > 2000 || len(in.Experience) > 4000 {
			return bad(w)
		}
		k.Headline, k.Area, k.Education = strings.TrimSpace(in.Headline), strings.TrimSpace(in.Area), in.Education
		k.Experience, k.About, k.Years, k.ExpectedPay, k.Available = in.Experience, in.About, in.Years, in.ExpectedPay, in.Available
		k.Skills, k.Tech, k.Languages = clean(in.Skills), clean(in.Tech), clean(in.Languages)
		k.Email, k.Portfolio = "", ""
		if e := strings.TrimSpace(in.Email); strings.Contains(e, "@") && len(e) < 120 {
			k.Email = e
		}
		if pf := strings.TrimSpace(in.Portfolio); (strings.HasPrefix(pf, "https://") || strings.HasPrefix(pf, "http://")) && len(pf) < 200 {
			k.Portfolio = pf
		}
		reply(w, 200, k)
		return true
	}))

	type vacancyView struct {
		Vacancy
		Score      int  `json:"score"`
		Applied    bool `json:"applied"`
		Applicants int  `json:"applicants"`
		Expired    bool `json:"expired"`
	}

	// Seekers get open vacancies ranked by fit; employers get their own vacancies.
	mux.HandleFunc("GET /api/vacancies", route("employer,seeker", func(w http.ResponseWriter, r *http.Request, u *User) bool {
		q, area := strings.ToLower(r.URL.Query().Get("q")), strings.ToLower(r.URL.Query().Get("area"))
		me := db.seekerOf(u.ID)
		out := []vacancyView{}
		for _, v := range db.Vacancies {
			if (u.Role == "employer" && v.EmployerID != u.ID) || (u.Role == "seeker" && !isOpen(v)) {
				continue
			}
			hay := strings.ToLower(v.Title + " " + v.Description + " " + strings.Join(v.Skills, " "))
			if (q != "" && !strings.Contains(hay, q)) || (area != "" && !strings.Contains(strings.ToLower(v.Area), area)) {
				continue
			}
			vw := vacancyView{Vacancy: *v}
			vw.Open, vw.Expired = isOpen(v), v.Open && !isOpen(v)
			for _, a := range db.Applications {
				if a.VacancyID == v.ID {
					vw.Applicants++
					if me != nil && a.SeekerID == me.ID {
						vw.Applied = true
					}
				}
			}
			if me != nil {
				vw.Score = score(me, v)
			}
			out = append(out, vw)
		}
		if u.Role == "seeker" {
			sort.SliceStable(out, func(i, j int) bool { return out[i].Score > out[j].Score })
		}
		reply(w, 200, out)
		return false
	}))

	mux.HandleFunc("POST /api/vacancies", route("employer", func(w http.ResponseWriter, r *http.Request, u *User) bool {
		var v Vacancy
		body, _ := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
		var extra struct{ ClosesOn string }
		if json.Unmarshal(body, &v) != nil || json.Unmarshal(body, &extra) != nil || strings.TrimSpace(v.Title) == "" || v.Openings < 1 || v.Pay < 0 {
			return bad(w)
		}
		closes := time.Now().AddDate(0, 0, 30) // default: open for 30 days
		if extra.ClosesOn != "" {
			d, err := time.ParseInLocation("2006-01-02", extra.ClosesOn, eat)
			if err != nil {
				return bad(w)
			}
			closes = d.Add(24*time.Hour - time.Second) // the whole closing day counts
		}
		if closes.Before(time.Now()) || closes.After(time.Now().AddDate(1, 0, 1)) {
			fail(w, 400, "choose a closing date between today and one year from now")
			return false
		}
		v.ClosesAt = &closes
		if v.Type != "casual" && v.Type != "contract" && v.Type != "permanent" {
			v.Type = "contract"
		}
		if v.PayPeriod != "day" {
			v.PayPeriod = "month"
		}
		v.ID, v.EmployerID, v.Employer, v.Open, v.Hired, v.CreatedAt = db.id(), u.ID, u.Name, true, 0, time.Now()
		v.Skills, v.Invited = clean(v.Skills), []string{}
		db.Vacancies = append([]*Vacancy{&v}, db.Vacancies...)
		reply(w, 201, v)
		return true
	}))

	mux.HandleFunc("POST /api/vacancies/{id}/close", route("employer", func(w http.ResponseWriter, r *http.Request, u *User) bool {
		v := db.vacancy(r.PathValue("id"))
		if v == nil || v.EmployerID != u.ID {
			return bad(w)
		}
		v.Open = false
		reply(w, 200, v)
		return true
	}))

	mux.HandleFunc("POST /api/vacancies/{id}/apply", route("seeker", func(w http.ResponseWriter, r *http.Request, u *User) bool {
		v, k := db.vacancy(r.PathValue("id")), db.seekerOf(u.ID)
		var in struct{ Note string }
		json.NewDecoder(r.Body).Decode(&in)
		if v == nil || k == nil || !isOpen(v) {
			fail(w, 409, "this vacancy is closed")
			return false
		}
		if db.application(v.ID, k.ID) != nil {
			fail(w, 409, "you already applied")
			return false
		}
		if k.Area == "" || len(k.Skills)+len(k.Tech) == 0 {
			fail(w, 400, "complete your profile (area and at least one skill) before applying")
			return false
		}
		db.Applications = append(db.Applications, &Application{ID: db.id(), VacancyID: v.ID, SeekerID: k.ID, Note: in.Note, Status: "new", CreatedAt: time.Now()})
		if eu := db.user(v.EmployerID); eu != nil {
			notify(eu.Phone, fmt.Sprintf("Fursa: %s applied for %s. Sign in to review.", k.Name, v.Title))
		}
		reply(w, 201, map[string]bool{"ok": true})
		return true
	}))

	mux.HandleFunc("GET /api/applications", route("seeker", func(w http.ResponseWriter, r *http.Request, u *User) bool {
		k := db.seekerOf(u.ID)
		out := []map[string]any{}
		for _, a := range db.Applications {
			if v := db.vacancy(a.VacancyID); k != nil && a.SeekerID == k.ID && v != nil {
				out = append(out, map[string]any{"id": a.ID, "status": a.Status, "createdAt": a.CreatedAt, "vacancy": v, "interview": a.Interview})
			}
		}
		reply(w, 200, out)
		return false
	}))

	mux.HandleFunc("GET /api/vacancies/{id}/applicants", route("employer", func(w http.ResponseWriter, r *http.Request, u *User) bool {
		v := db.vacancy(r.PathValue("id"))
		if v == nil || v.EmployerID != u.ID {
			return bad(w)
		}
		type row struct {
			ID        string     `json:"id"`
			Status    string     `json:"status"`
			Note      string     `json:"note"`
			Score     int        `json:"score"`
			Unlocked  bool       `json:"unlocked"`
			Interview *Interview `json:"interview"`
			Seeker    Seeker     `json:"seeker"`
		}
		out := []row{}
		for _, a := range db.Applications {
			if k := db.seeker(a.SeekerID); a.VacancyID == v.ID && k != nil {
				cp := *k
				cp.CVFile = ""
				open := unlocked(a.Status)
				if !open {
					cp.Phone, cp.Email = "", "" // contact details unlock when you shortlist
				}
				out = append(out, row{a.ID, a.Status, a.Note, score(k, v), open, a.Interview, cp})
			}
		}
		sort.SliceStable(out, func(i, j int) bool { return out[i].Score > out[j].Score })
		reply(w, 200, out)
		return false
	}))

	mux.HandleFunc("POST /api/applications/{id}/status", route("employer", func(w http.ResponseWriter, r *http.Request, u *User) bool {
		var in struct{ Status string }
		json.NewDecoder(r.Body).Decode(&in)
		var a *Application
		for _, x := range db.Applications {
			if x.ID == r.PathValue("id") {
				a = x
			}
		}
		if a == nil || (in.Status != "shortlisted" && in.Status != "hired" && in.Status != "rejected") {
			return bad(w)
		}
		v, k := db.vacancy(a.VacancyID), db.seeker(a.SeekerID)
		if v == nil || v.EmployerID != u.ID || k == nil {
			return bad(w)
		}
		if in.Status == "hired" && a.Status != "hired" {
			if v.Hired >= v.Openings {
				fail(w, 409, "all openings are filled")
				return false
			}
			v.Hired++
			if v.Hired >= v.Openings {
				v.Open = false
			}
		}
		a.Status = in.Status
		switch in.Status {
		case "shortlisted":
			notify(k.Phone, fmt.Sprintf("Fursa: %s shortlisted you for %s. They will contact you on %s.", v.Employer, v.Title, u.Phone))
		case "hired":
			notify(k.Phone, fmt.Sprintf("Fursa: congratulations, %s has offered you the %s job. Contact them on %s.", v.Employer, v.Title, u.Phone))
		}
		reply(w, 200, a)
		return true
	}))

	// Seekers who fit the vacancy but have not applied yet.
	mux.HandleFunc("GET /api/vacancies/{id}/suggestions", route("employer", func(w http.ResponseWriter, r *http.Request, u *User) bool {
		v := db.vacancy(r.PathValue("id"))
		if v == nil || v.EmployerID != u.ID {
			return bad(w)
		}
		type row struct {
			ID      string   `json:"id"`
			Name    string   `json:"name"`
			Area    string   `json:"area"`
			Skills  []string `json:"skills"`
			About   string   `json:"about"`
			Score   int      `json:"score"`
			Invited bool     `json:"invited"`
		}
		out := []row{}
		for _, k := range db.Seekers {
			if s := score(k, v); k.Available && s > 1 && db.application(v.ID, k.ID) == nil {
				inv := false
				for _, id := range v.Invited {
					inv = inv || id == k.ID
				}
				out = append(out, row{k.ID, k.Name, k.Area, k.Skills, k.About, s, inv})
			}
		}
		sort.SliceStable(out, func(i, j int) bool { return out[i].Score > out[j].Score })
		if len(out) > 10 {
			out = out[:10]
		}
		reply(w, 200, out)
		return false
	}))

	mux.HandleFunc("POST /api/vacancies/{id}/invite", route("employer", func(w http.ResponseWriter, r *http.Request, u *User) bool {
		v := db.vacancy(r.PathValue("id"))
		var in struct{ SeekerID string }
		json.NewDecoder(r.Body).Decode(&in)
		k := db.seeker(in.SeekerID)
		if v == nil || v.EmployerID != u.ID || k == nil || !isOpen(v) {
			return bad(w)
		}
		for _, id := range v.Invited {
			if id == k.ID {
				fail(w, 409, "already invited")
				return false
			}
		}
		v.Invited = append(v.Invited, k.ID)
		notify(k.Phone, fmt.Sprintf("Fursa: %s invites you to apply for %s in %s. Sign in to apply.", v.Employer, v.Title, v.Area))
		reply(w, 200, v)
		return true
	}))

	mux.HandleFunc("GET /api/stats", route("employer,seeker,admin", func(w http.ResponseWriter, r *http.Request, u *User) bool {
		s := map[string]int{"seekers": len(db.Seekers), "applications": len(db.Applications)}
		for _, v := range db.Vacancies {
			if isOpen(v) {
				s["openVacancies"]++
			}
			s["hires"] += v.Hired
		}
		reply(w, 200, s)
		return false
	}))

	// Public contact form. A hidden "website" field catches bots; each IP gets 5 messages per hour.
	mux.HandleFunc("POST /api/contact", route("", func(w http.ResponseWriter, r *http.Request, _ *User) bool {
		var in struct{ Name, Contact, Message, Website string }
		if json.NewDecoder(r.Body).Decode(&in) != nil {
			return bad(w)
		}
		if in.Website != "" {
			reply(w, 201, map[string]bool{"ok": true}) // pretend success to bots
			return false
		}
		in.Name, in.Contact, in.Message = strings.TrimSpace(in.Name), strings.TrimSpace(in.Contact), strings.TrimSpace(in.Message)
		if in.Name == "" || len(in.Name) > 100 {
			fail(w, 400, "please enter your name")
			return false
		}
		if !looksReachable(in.Contact) || len(in.Contact) > 100 {
			fail(w, 400, "please enter a valid email address or phone number so we can reply")
			return false
		}
		if len(in.Message) < 10 || len(in.Message) > 2000 {
			fail(w, 400, "your message should be between 10 and 2000 characters")
			return false
		}
		ip, recent := clientIP(r), []time.Time{}
		for _, t := range contactHits[ip] {
			if time.Since(t) < time.Hour {
				recent = append(recent, t)
			}
		}
		all := []time.Time{}
		for _, t := range contactAll {
			if time.Since(t) < time.Hour {
				all = append(all, t)
			}
		}
		if len(recent) >= 5 || len(all) >= 100 {
			contactAll = all
			fail(w, 429, "too many messages right now, please try again in a little while or email us directly")
			return false
		}
		contactAll = append(all, time.Now())
		contactHits[ip] = append(recent, time.Now())
		if len(contactHits) > 5000 { // forget old addresses so the map cannot grow forever
			for k, v := range contactHits {
				if len(v) == 0 || time.Since(v[len(v)-1]) > time.Hour {
					delete(contactHits, k)
				}
			}
		}
		db.Messages = append([]*Message{{ID: db.id(), Name: in.Name, Contact: in.Contact, Message: in.Message, CreatedAt: time.Now()}}, db.Messages...)
		replyTo := ""
		if strings.Contains(in.Contact, "@") && !strings.ContainsAny(in.Contact, " <>\r\n") {
			replyTo = in.Contact
		}
		emailAlert("New Fursa message from "+oneLine(in.Name), fmt.Sprintf("From: %s\nContact: %s\n\n%s\n", in.Name, in.Contact, in.Message), replyTo)
		if ph := os.Getenv("ALERT_PHONE"); ph != "" {
			notify(ph, "Fursa: new contact message from "+oneLine(in.Name)+". Open the admin page to read it.")
		}
		reply(w, 201, map[string]bool{"ok": true})
		return true
	}))

	mux.HandleFunc("POST /api/admin/messages/{id}/delete", route("admin", func(w http.ResponseWriter, r *http.Request, u *User) bool {
		for i, m := range db.Messages {
			if m.ID == r.PathValue("id") {
				db.Messages = append(db.Messages[:i], db.Messages[i+1:]...)
				reply(w, 200, map[string]bool{"ok": true})
				return true
			}
		}
		return bad(w)
	}))

	// CV upload (PDF, DOC or DOCX, up to 5 MB). The file is checked by extension and by its first bytes.
	mux.HandleFunc("POST /api/cv", route("seeker", func(w http.ResponseWriter, r *http.Request, u *User) bool {
		k := db.seekerOf(u.ID)
		r.Body = http.MaxBytesReader(w, r.Body, 5<<20+4096)
		if k == nil || r.ParseMultipartForm(5<<20) != nil {
			fail(w, 400, "upload a PDF or Word file up to 5 MB")
			return false
		}
		f, hdr, err := r.FormFile("cv")
		if err != nil {
			fail(w, 400, "choose a file to upload")
			return false
		}
		defer f.Close()
		head := make([]byte, 8)
		n, _ := f.Read(head)
		f.Seek(0, io.SeekStart)
		head, ext := head[:n], strings.ToLower(filepath.Ext(hdr.Filename))
		okType := (ext == ".pdf" && bytes.HasPrefix(head, []byte("%PDF"))) || (ext == ".docx" && bytes.HasPrefix(head, []byte("PK"))) || (ext == ".doc" && bytes.HasPrefix(head, []byte{0xD0, 0xCF, 0x11, 0xE0}))
		if !okType {
			fail(w, 400, "only PDF, DOC or DOCX files are accepted")
			return false
		}
		name := k.ID + "-" + randHex(4) + ext
		data, err := io.ReadAll(f)
		if err != nil || putFile(name, data) != nil {
			fail(w, 500, "could not save the file")
			return false
		}
		if k.CVFile != "" {
			delFile(k.CVFile)
		}
		k.CVFile, k.CVName = name, safeName(hdr.Filename)
		reply(w, 200, k)
		return true
	}))

	mux.HandleFunc("GET /api/cv", route("seeker", func(w http.ResponseWriter, r *http.Request, u *User) bool {
		return sendCV(w, r, db.seekerOf(u.ID))
	}))

	// Employers can download a CV only after shortlisting, so it cannot leak contact details early.
	mux.HandleFunc("GET /api/applications/{id}/cv", route("employer", func(w http.ResponseWriter, r *http.Request, u *User) bool {
		var a *Application
		for _, x := range db.Applications {
			if x.ID == r.PathValue("id") {
				a = x
			}
		}
		if a == nil {
			return bad(w)
		}
		if v := db.vacancy(a.VacancyID); v == nil || v.EmployerID != u.ID {
			return bad(w)
		}
		if !unlocked(a.Status) {
			fail(w, 403, "shortlist this applicant to unlock their CV")
			return false
		}
		return sendCV(w, r, db.seeker(a.SeekerID))
	}))

	mux.HandleFunc("POST /api/applications/{id}/interview", route("employer", func(w http.ResponseWriter, r *http.Request, u *User) bool {
		var in struct{ At, Mode, Location, Notes string }
		var a *Application
		for _, x := range db.Applications {
			if x.ID == r.PathValue("id") {
				a = x
			}
		}
		if a == nil || json.NewDecoder(r.Body).Decode(&in) != nil {
			return bad(w)
		}
		v, k := db.vacancy(a.VacancyID), db.seeker(a.SeekerID)
		if v == nil || v.EmployerID != u.ID || k == nil {
			return bad(w)
		}
		if a.Status == "hired" || a.Status == "rejected" {
			fail(w, 409, "this application is already closed")
			return false
		}
		t, err := time.ParseInLocation("2006-01-02T15:04", in.At, eat)
		in.Location = strings.TrimSpace(in.Location)
		if err != nil || t.Before(time.Now()) || in.Location == "" || len(in.Location) > 200 || len(in.Notes) > 500 {
			fail(w, 400, "choose a future date and time and say where the interview will be")
			return false
		}
		if in.Mode != "phone" && in.Mode != "video" {
			in.Mode = "in-person"
		}
		a.Interview, a.Status = &Interview{At: t, Mode: in.Mode, Location: in.Location, Notes: in.Notes}, "interview"
		notify(k.Phone, fmt.Sprintf("Fursa: %s invites you to a %s interview for %s on %s. Where: %s. Contact: %s. Reply in the app to accept or decline.", v.Employer, in.Mode, v.Title, t.Format("Mon 2 Jan, 15:04"), in.Location, u.Phone))
		reply(w, 200, a)
		return true
	}))

	mux.HandleFunc("POST /api/applications/{id}/interview/respond", route("seeker", func(w http.ResponseWriter, r *http.Request, u *User) bool {
		var in struct{ Accept bool }
		json.NewDecoder(r.Body).Decode(&in)
		k := db.seekerOf(u.ID)
		for _, a := range db.Applications {
			if a.ID != r.PathValue("id") || k == nil || a.SeekerID != k.ID || a.Interview == nil {
				continue
			}
			a.Interview.Response = "declined"
			if in.Accept {
				a.Interview.Response = "accepted"
			}
			if v := db.vacancy(a.VacancyID); v != nil {
				if eu := db.user(v.EmployerID); eu != nil {
					notify(eu.Phone, fmt.Sprintf("Fursa: %s %s your interview invitation for %s.", k.Name, a.Interview.Response, v.Title))
				}
			}
			reply(w, 200, a)
			return true
		}
		return bad(w)
	}))

	mux.HandleFunc("POST /api/vacancies/{id}/report", route("seeker", func(w http.ResponseWriter, r *http.Request, u *User) bool {
		v := db.vacancy(r.PathValue("id"))
		var in struct{ Reason string }
		json.NewDecoder(r.Body).Decode(&in)
		if v == nil {
			return bad(w)
		}
		for _, x := range db.Reports {
			if x.VacancyID == v.ID && x.ReporterID == u.ID && !x.Resolved {
				fail(w, 409, "you already reported this vacancy")
				return false
			}
		}
		db.Reports = append(db.Reports, &Report{ID: db.id(), VacancyID: v.ID, ReporterID: u.ID, Reason: strings.TrimSpace(in.Reason), CreatedAt: time.Now()})
		reply(w, 201, map[string]bool{"ok": true})
		return true
	}))

	mux.HandleFunc("GET /api/admin/overview", route("admin", func(w http.ResponseWriter, r *http.Request, u *User) bool {
		users, reports := []map[string]any{}, []map[string]any{}
		for _, x := range db.Users {
			users = append(users, map[string]any{"id": x.ID, "name": x.Name, "phone": x.Phone, "role": x.Role, "suspended": x.Suspended, "unverified": x.Unverified})
		}
		for _, rp := range db.Reports {
			if v := db.vacancy(rp.VacancyID); v != nil && !rp.Resolved {
				reports = append(reports, map[string]any{"id": rp.ID, "reason": rp.Reason, "vacancy": v})
			}
		}
		reply(w, 200, map[string]any{"users": users, "vacancies": db.Vacancies, "reports": reports, "messages": db.Messages})
		return false
	}))

	mux.HandleFunc("POST /api/admin/vacancies/{id}/remove", route("admin", func(w http.ResponseWriter, r *http.Request, u *User) bool {
		id := r.PathValue("id")
		if db.vacancy(id) == nil {
			return bad(w)
		}
		vs, as := []*Vacancy{}, []*Application{}
		for _, v := range db.Vacancies {
			if v.ID != id {
				vs = append(vs, v)
			}
		}
		for _, a := range db.Applications {
			if a.VacancyID != id {
				as = append(as, a)
			}
		}
		for _, rp := range db.Reports {
			if rp.VacancyID == id {
				rp.Resolved = true
			}
		}
		db.Vacancies, db.Applications = vs, as
		reply(w, 200, map[string]bool{"ok": true})
		return true
	}))

	mux.HandleFunc("POST /api/admin/reports/{id}/dismiss", route("admin", func(w http.ResponseWriter, r *http.Request, u *User) bool {
		for _, rp := range db.Reports {
			if rp.ID == r.PathValue("id") {
				rp.Resolved = true
				reply(w, 200, map[string]bool{"ok": true})
				return true
			}
		}
		return bad(w)
	}))

	// Suspending an employer also closes their open vacancies.
	mux.HandleFunc("POST /api/admin/users/{id}/suspend", route("admin", func(w http.ResponseWriter, r *http.Request, u *User) bool {
		var in struct{ Suspended bool }
		json.NewDecoder(r.Body).Decode(&in)
		t := db.user(r.PathValue("id"))
		if t == nil || t.Role == "admin" {
			return bad(w)
		}
		t.Suspended = in.Suspended
		if in.Suspended {
			for _, v := range db.Vacancies {
				if v.EmployerID == t.ID {
					v.Open = false
				}
			}
		}
		reply(w, 200, map[string]bool{"ok": true})
		return true
	}))

	registerAccount(mux)

	// Unknown API paths answer in JSON, so the website can tell "wrong API address" from a real failure.
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		fail(w, 404, "unknown API route: "+r.Method+" "+r.URL.Path)
	})
	mux.HandleFunc("GET /api/health", route("", func(w http.ResponseWriter, r *http.Request, _ *User) bool {
		reply(w, 200, map[string]any{"ok": lastSaveErr == "", "app": "fursa", "storage": storageName(), "saveError": lastSaveErr, "sms": smsEnabled()})
		return false
	}))
	if _, err := os.Stat("../web/dist/index.html"); err == nil {
		mux.Handle("/", http.FileServer(http.Dir("../web/dist")))
	} else {
		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			fmt.Fprintln(w, "Fursa API is running. The website is hosted separately; this address serves /api/ only.")
		})
	}
	addr := ":8080"
	if p := os.Getenv("PORT"); p != "" {
		addr = ":" + p
	}
	log.Println("Fursa listening on", addr)
	// FRONTEND_URL may list several website addresses separated by commas. Empty means any website may call the API.
	allowed := []string{}
	for _, o := range strings.Split(os.Getenv("FRONTEND_URL"), ",") {
		if o = strings.TrimRight(strings.TrimSpace(o), "/"); o != "" {
			allowed = append(allowed, o)
		}
	}
	cors := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" && (len(allowed) == 0 || has(allowed, origin)) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			w.Header().Set("Access-Control-Max-Age", "86400")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		mux.ServeHTTP(w, r)
	})
	log.Fatal(http.ListenAndServe(addr, cors))
}

func has(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}
