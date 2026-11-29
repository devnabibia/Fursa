package main

import (
	"encoding/json"
	"log"
	"os"
)

// Set by store_pg.go, which is only compiled with: -tags postgres
var (
	pgLoad func(url string) []byte
	pgSave func(b []byte)
)

// openStore loads data from Postgres when DATABASE_URL is set, otherwise from data.json.
func openStore() {
	var b []byte
	if url := os.Getenv("DATABASE_URL"); url != "" {
		if pgLoad == nil {
			log.Fatal("DATABASE_URL is set but this build has no Postgres support. Run: go get github.com/lib/pq && go run -tags postgres .")
		}
		b = pgLoad(url)
	} else {
		b, _ = os.ReadFile(dataPath("data.json"))
	}
	if len(b) > 0 {
		_ = json.Unmarshal(b, db)
	}
}

// persist saves the whole store as one JSON document (Postgres jsonb row, or data.json).
func persist(s *Store) {
	b, _ := json.Marshal(s)
	if pgSave != nil && os.Getenv("DATABASE_URL") != "" {
		pgSave(b)
		return
	}
	_ = os.WriteFile(dataPath("data.json"), b, 0o600)
}
