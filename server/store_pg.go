//go:build postgres

package main

import (
	"database/sql"
	"log"

	_ "github.com/lib/pq"
)

var pg *sql.DB

func init() {
	pgLoad = func(url string) []byte {
		var err error
		if pg, err = sql.Open("postgres", url); err == nil {
			_, err = pg.Exec(`CREATE TABLE IF NOT EXISTS kv (key text PRIMARY KEY, value jsonb NOT NULL, updated_at timestamptz NOT NULL DEFAULT now())`)
		}
		if err != nil {
			log.Fatal("postgres: ", err)
		}
		var b []byte
		if err := pg.QueryRow(`SELECT value FROM kv WHERE key = 'store'`).Scan(&b); err != nil && err != sql.ErrNoRows {
			log.Fatal("postgres: ", err)
		}
		return b
	}
	pgSave = func(b []byte) {
		if _, err := pg.Exec(`INSERT INTO kv (key, value) VALUES ('store', $1) ON CONFLICT (key) DO UPDATE SET value = $1, updated_at = now()`, string(b)); err != nil {
			log.Println("save failed:", err)
		}
	}
}
