package main

import (
	"encoding/json"
	"log"
	"os"
)

// Set by store_pg.go, which is compiled only with: -tags postgres
var (
	pgLoad    func(url string) []byte
	pgSave    func(b []byte) error
	pgFilePut func(name string, data []byte) error
	pgFileGet func(name string) ([]byte, error)
	pgFileDel func(name string)
)

// lastSaveErr is shown by /api/health so a failing database is noticed instead of silently losing data.
var lastSaveErr string

func usingPostgres() bool { return pgSave != nil && os.Getenv("DATABASE_URL") != "" }

func storageName() string {
	if usingPostgres() {
		return "postgres"
	}
	return "file"
}

// openStore loads data from Postgres when DATABASE_URL is set, otherwise from data.json.
func openStore() {
	var b []byte
	if url := os.Getenv("DATABASE_URL"); url != "" {
		if pgLoad == nil {
			log.Fatal("DATABASE_URL is set but this build has no Postgres support. Build with: go get github.com/lib/pq && go build -tags postgres")
		}
		b = pgLoad(url)
		log.Println("storage: Postgres")
	} else {
		b, _ = os.ReadFile(dataPath("data.json"))
		log.Println("storage: local file", dataPath("data.json"), "(erased on restart on most free hosts; set DATABASE_URL to keep data)")
	}
	if len(b) > 0 {
		_ = json.Unmarshal(b, db)
	}
}

// persist saves the whole store as one JSON document (Postgres jsonb row, or data.json).
func persist(s *Store) {
	b, _ := json.Marshal(s)
	var err error
	if usingPostgres() {
		err = pgSave(b)
	} else {
		tmp := dataPath("data.json.tmp") // write then rename, so a crash cannot leave a half-written file
		if err = os.WriteFile(tmp, b, 0o600); err == nil {
			err = os.Rename(tmp, dataPath("data.json"))
		}
	}
	if err != nil {
		lastSaveErr = err.Error()
		log.Println("SAVE FAILED:", err)
		return
	}
	lastSaveErr = ""
}

// CV files live in Postgres when it is configured (so they survive redeploys), otherwise on disk.
func putFile(name string, data []byte) error {
	if usingPostgres() {
		return pgFilePut(name, data)
	}
	return os.WriteFile(dataPath("uploads", name), data, 0o600)
}

func getFile(name string) ([]byte, error) {
	if usingPostgres() {
		return pgFileGet(name)
	}
	return os.ReadFile(dataPath("uploads", name))
}

func delFile(name string) {
	if usingPostgres() {
		pgFileDel(name)
		return
	}
	os.Remove(dataPath("uploads", name))
}
