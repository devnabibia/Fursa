# Fursa

A job platform for Kenya. Employers post vacancies, job seekers apply, and the platform matches them.

- **Job seekers** build a profile (area, skills, availability), search vacancies ranked by fit, apply with a short note and track their applications.
- **Employers** post vacancies, review applicants ranked by fit, shortlist, hire or reject, and invite suggested job seekers who have not applied.
- Seeker phone numbers stay hidden until an employer shortlists them. Shortlisting and hiring send the seeker the employer's number by SMS.
- Matching score: same area +3, each shared skill +2, available now +1.

## Run
    cd web && npm install && npm run build
    cd ../server && ADMIN_PHONES=0700000000 go run .   # http://localhost:8080

Dev with hot reload: `go run .` in server/ and `npm run dev` in web/. Needs Go 1.22+. Data is stored in server/data.json.

## Security, privacy and accounts
- **Passwords** use PBKDF2. Older accounts are upgraded automatically the next time their owner signs in.
- **Lockout:** 5 wrong passwords for one phone number in 15 minutes blocks logins for that number for 15 minutes (and 30 per connection).
- **Consent:** sign-up requires accepting the Privacy Policy and Terms (`#privacy`, `#terms`). Consent time and policy version are stored.
  The text is a template written for what the app actually does. Set `legalName` in `web/src/site.ts`, have a Kenyan lawyer review it,
  and check whether you must register with the Office of the Data Protection Commissioner. This is not legal advice.
- **Your data:** every user can download their data and delete their account from the dashboard (profile, CV, applications, vacancies).
- **Phone verification and password reset by SMS** switch on automatically when `AT_USER` and `AT_KEY` (Africa's Talking) are set.
  New accounts must then verify with a 6-digit code before they can apply, post or contact anyone. Without SMS, both are off and
  admins can give a user a temporary password (Administration > Accounts > Temp password). `SMS_DEV_LOG=1` prints codes to the
  server log for local testing only; never use it in production.
- **Vacancies** have a closing date (default 30 days, up to a year). Expired vacancies disappear for job seekers; employers can extend
  or reopen them for 14 days from their dashboard.
- **Backups:** Administration > Accounts > Download backup saves all data as a JSON file (it includes password hashes, so keep it private).
  With Postgres you can also run `pg_dump "$DATABASE_URL" > backup.sql`. CV files are inside Postgres when `DATABASE_URL` is set.
- **GitHub Actions:** `Checks` runs formatting, `go vet` and the website build on every push. `Keep server awake` pings your API every
  10 minutes so a free Render server stays awake (GitHub may delay or pause scheduled runs).

## Keeping your data (important on free hosting)
Without `DATABASE_URL` the server saves to a file on its own disk. Free hosts such as Render erase that disk whenever the
server sleeps, restarts or redeploys, so accounts, messages and CVs vanish. Use a free Postgres database instead:
1. Create a project at neon.tech (or supabase.com) and copy the connection string (it starts with `postgresql://`).
2. In Render, open your service > Environment > add `DATABASE_URL` with that string > Save. The service redeploys.
3. Open `https://YOUR-SITE/#status`. It should say "Data is stored in Postgres". It also reports save errors.
With Postgres, accounts, contact messages and uploaded CVs are all stored in the database. Data created before this step
is lost, so register again once. Postgres is compiled into the Docker image automatically.

## Quick fix: "We could not reach the Fursa server"
The website is on Vercel, which only serves static files, so there is no API. Deploy the Go server on Render using
`render.yaml` (Render > New > Blueprint), copy its address (for example `https://fursa.onrender.com`), put it in
`web/public/config.js` as `window.FURSA_API_URL = "https://fursa.onrender.com";`, commit and push. Vercel redeploys.
Open `https://YOUR-SITE/#status` on the website to see whether the connection works. Or simply use the Render address as
your website, since that service serves the site too.

## Deploying (so the website and the API are connected)
The website talks to the Go API at `/api`. If the website is hosted somewhere that has no Go server, every request returns
404 and the site shows "could not reach the Fursa server". Pick one of these two setups.

**A. One service (recommended).** The Go server hosts the website and the API from the same address, so nothing else needs
configuring. Use the included `Dockerfile` on Render, Railway or Fly.io:
1. Create a web service from this repository using the Dockerfile.
2. Attach a persistent disk mounted at `/data` (accounts, CVs and messages are saved there), or set `DATABASE_URL` for accounts.
3. Set `FURSA_SECRET` (any long random text), `ADMIN_PHONES`, and for contact emails `SMTP_USER` and `SMTP_PASS`.
4. Open `https://YOUR-SITE/api/health`. It should show `{"app":"fursa","ok":true}`.

**B. Website and API on different hosts** (for example Vercel or Netlify for the website, Render for the API):
1. Deploy the Go server (setup A, or `go run .`) and check `https://YOUR-API/api/health`.
2. Edit `web/public/config.js`: `window.FURSA_API_URL = "https://YOUR-API";` and redeploy the website. You can also set `VITE_API_URL` at build time.
3. On the API host set `FRONTEND_URL=https://YOUR-WEBSITE` (comma separate several) so the browser is allowed to call it.

Local development: `go run .` in server/ and `npm run dev` in web/ (the dev server proxies /api to port 8080).

## Applications, CVs and interviews
- Job seekers complete a full profile (headline, education, experience, skills, languages and tools such as Svelte or Next.js,
  expected pay, links) and upload a CV (PDF, DOC or DOCX, up to 5 MB). Files are saved in server/uploads/, so keep that
  folder on a persistent disk and back it up. A seeker must have an area and at least one skill to apply.
- Phone, email and CV stay hidden until the employer shortlists or invites to interview, which keeps contact details private.
- Employers schedule an interview (date, in person / phone / video, place or link, notes). The seeker is texted, sees the
  invitation in My applications and a banner, and can accept or decline; the employer is texted the answer.

## Pages
Home (with sign-in), About us and Contact us are public. Contact messages are stored and shown to admins; the form has a
hidden spam trap and a limit of 5 messages per IP per hour. Edit your real email, phone and address in `web/src/site.ts`.

## Admin
Phones listed in ADMIN_PHONES (comma separated) become admins when they register. Admins see reported vacancies, can
remove a vacancy (and its applications) or dismiss the report, and can suspend or restore any account. Suspending an
employer closes their open vacancies. Job seekers report a vacancy from its card.

## Storage
By default data is saved to server/data.json, and `go run .` needs no extra downloads.
For Postgres, build with the `postgres` tag after fetching the driver once:

    go get github.com/lib/pq
    DATABASE_URL="postgres://user:pass@localhost:5432/fursa?sslmode=disable" go run -tags postgres .

The table is created on startup. The whole dataset is saved as one jsonb document on each change, which suits a pilot;
move to per-table schemas when you need reporting or many concurrent users.

## Contact alerts
Every contact message is saved (admins read it in the admin page) and emailed to ALERT_EMAIL (default nangendodennis@gmail.com) and optionally texted to ALERT_PHONE.
For Gmail, turn on 2-Step Verification, create an App Password (Google Account > Security > App passwords), then set
SMTP_USER=your Gmail address and SMTP_PASS=the app password. Without them the alert is printed to the server log.
Replying to an alert goes straight to the sender when they gave an email address.

## Configuration (optional)
- SMTP_USER, SMTP_PASS, SMTP_HOST (default smtp.gmail.com), ALERT_EMAIL, ALERT_PHONE: contact message alerts.
- DATABASE_URL: Postgres connection string.
- ADMIN_PHONES: phones that become admins on sign-up.
- FURSA_SECRET: signing key for login tokens. Required: without it everyone is signed out whenever the server restarts. (KAZI_SECRET, the old name, still works.)
- AT_USER, AT_KEY: Africa's Talking SMS (alerts, verification codes, password reset).
- AT_USER, AT_KEY: Africa's Talking SMS. Without them messages are printed to the server log.
- PORT: default 8080.
- DATA_DIR: folder for data.json and CV uploads (use your persistent disk, for example /data).
- FRONTEND_URL: allowed website address(es) when the website is hosted separately.
