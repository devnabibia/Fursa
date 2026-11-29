package main

import (
	"log"
	"mime"
	"net/http"
	"net/smtp"
	"net/url"
	"os"
	"strings"
	"time"
)

var httpc = &http.Client{Timeout: 10 * time.Second}

// msisdn turns 07xx, +2547xx or 2547xx into 2547xx.
func msisdn(p string) string {
	p = strings.TrimPrefix(strings.ReplaceAll(p, " ", ""), "+")
	if strings.HasPrefix(p, "0") {
		p = "254" + p[1:]
	}
	return p
}

// notify sends an SMS through Africa's Talking, or logs it when AT_KEY is unset.
func notify(phone, msg string) {
	if phone == "" {
		return
	}
	if os.Getenv("AT_KEY") == "" {
		log.Printf("SMS to %s: %s", phone, msg)
		return
	}
	go func() {
		form := url.Values{"username": {os.Getenv("AT_USER")}, "to": {"+" + msisdn(phone)}, "message": {msg}}
		req, _ := http.NewRequest("POST", "https://api.africastalking.com/version1/messaging", strings.NewReader(form.Encode()))
		req.Header.Set("apiKey", os.Getenv("AT_KEY"))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Accept", "application/json")
		if resp, err := httpc.Do(req); err == nil {
			resp.Body.Close()
		}
	}()
}

func oneLine(s string) string { return strings.NewReplacer("\r", " ", "\n", " ").Replace(s) }

// emailAlert emails the site owner through SMTP (Gmail by default, needs an app password),
// or logs the message when SMTP_USER / SMTP_PASS are not set.
func emailAlert(subject, body, replyTo string) {
	to := os.Getenv("ALERT_EMAIL")
	if to == "" {
		to = "nangendodennis@gmail.com"
	}
	user, pass := os.Getenv("SMTP_USER"), strings.ReplaceAll(os.Getenv("SMTP_PASS"), " ", "") // Gmail shows app passwords with spaces
	if user == "" || pass == "" {
		log.Printf("EMAIL to %s: %s\n%s", to, subject, body)
		return
	}
	host := os.Getenv("SMTP_HOST")
	if host == "" {
		host = "smtp.gmail.com"
	}
	go func() {
		hdr := "From: Fursa <" + user + ">\r\nTo: " + to + "\r\nSubject: " + mime.QEncoding.Encode("utf-8", subject) + "\r\n"
		if replyTo != "" {
			hdr += "Reply-To: " + replyTo + "\r\n"
		}
		msg := hdr + "MIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n" + body
		if err := smtp.SendMail(host+":587", smtp.PlainAuth("", user, pass, host), user, []string{to}, []byte(msg)); err != nil {
			log.Println("email alert failed:", err)
		}
	}()
}
