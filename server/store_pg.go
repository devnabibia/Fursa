//go:build postgres

package main

import (
	"database/sql"
	"log"
	neturl "net/url"
	"time"

	_ "github.com/lib/pq"
)

var pg *sql.DB

func init() {
	pgLoad = func(url string) []byte {
		// Neon and some other hosts add channel_binding=require, which the lib/pq driver does not understand.
		if u, perr := neturl.Parse(url); perr == nil && u.Query().Has("channel_binding") {
			q := u.Query()
			q.Del("channel_binding")
			u.RawQuery = q.Encode()
			url = u.String()
		}
		var err error
		if pg, err = sql.Open("postgres", url); err == nil {
			pg.SetMaxOpenConns(5)
			pg.SetConnMaxIdleTime(2 * time.Minute) // free hosted databases suspend when idle; drop stale connections first
			pg.SetConnMaxLifetime(10 * time.Minute)
			err = pg.Ping()
		}
		if err != nil {
			log.Fatal("DATABASE_URL is set but the database could not be reached: ", err)
		}
		for _, q := range []string{
			`CREATE TABLE IF NOT EXISTS kv (key text PRIMARY KEY, value jsonb NOT NULL, updated_at timestamptz NOT NULL DEFAULT now())`,
			`CREATE TABLE IF NOT EXISTS files (name text PRIMARY KEY, data bytea NOT NULL, created_at timestamptz NOT NULL DEFAULT now())`,
		} {
			if _, err := pg.Exec(q); err != nil {
				log.Fatal("postgres: ", err)
			}
		}
		var b []byte
		if err := pg.QueryRow(`SELECT value FROM kv WHERE key = 'store'`).Scan(&b); err != nil && err != sql.ErrNoRows {
			log.Fatal("postgres: ", err)
		}
		return b
	}
	pgSave = func(b []byte) error {
		_, err := pg.Exec(`INSERT INTO kv (key, value) VALUES ('store', $1) ON CONFLICT (key) DO UPDATE SET value = $1, updated_at = now()`, string(b))
		return err
	}
	pgFilePut = func(name string, data []byte) error {
		_, err := pg.Exec(`INSERT INTO files (name, data) VALUES ($1, $2) ON CONFLICT (name) DO UPDATE SET data = $2`, name, data)
		return err
	}
	pgFileGet = func(name string) ([]byte, error) {
		var b []byte
		err := pg.QueryRow(`SELECT data FROM files WHERE name = $1`, name).Scan(&b)
		return b, err
	}
	pgFileDel = func(name string) { pg.Exec(`DELETE FROM files WHERE name = $1`, name) }
}
