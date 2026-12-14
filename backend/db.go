package main

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"log"
	"sort"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"golang.org/x/crypto/bcrypt"
)

//go:embed migrations/*.sql
var migrationFS embed.FS

// openDB mencoba konek beberapa kali karena container db bisa saja
// belum siap menerima koneksi saat backend start.
func openDB(url string) (*sql.DB, error) {
	db, err := sql.Open("pgx", url)
	if err != nil {
		return nil, err
	}
	var lastErr error
	for i := 1; i <= 30; i++ {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		lastErr = db.PingContext(ctx)
		cancel()
		if lastErr == nil {
			return db, nil
		}
		log.Printf("menunggu database (%d/30): %v", i, lastErr)
		time.Sleep(2 * time.Second)
	}
	return nil, fmt.Errorf("database tidak bisa dihubungi: %w", lastErr)
}

// migrate menjalankan file .sql di folder migrations secara berurutan.
// File yang sudah pernah dijalankan dicatat di tabel schema_migrations.
func migrate(db *sql.DB) error {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS schema_migrations (
		version TEXT PRIMARY KEY,
		applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
	)`)
	if err != nil {
		return err
	}

	entries, err := migrationFS.ReadDir("migrations")
	if err != nil {
		return err
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		names = append(names, e.Name())
	}
	sort.Strings(names)

	for _, name := range names {
		var exists bool
		if err := db.QueryRow(`SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE version = $1)`, name).Scan(&exists); err != nil {
			return err
		}
		if exists {
			continue
		}

		content, err := migrationFS.ReadFile("migrations/" + name)
		if err != nil {
			return err
		}
		tx, err := db.Begin()
		if err != nil {
			return err
		}
		if _, err := tx.Exec(string(content)); err != nil {
			tx.Rollback()
			return fmt.Errorf("migrasi %s gagal: %w", name, err)
		}
		if _, err := tx.Exec(`INSERT INTO schema_migrations (version) VALUES ($1)`, name); err != nil {
			tx.Rollback()
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
		log.Printf("migrasi %s selesai", name)
	}
	return nil
}

// seedAdmin membuat akun admin pertama dari environment variable.
// Kalau sudah ada (email/username sama) tidak ditimpa.
func seedAdmin(db *sql.DB, cfg Config) error {
	if cfg.AdminPassword == "" {
		log.Println("ADMIN_PASSWORD kosong, admin tidak dibuat")
		return nil
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(cfg.AdminPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	res, err := db.Exec(
		`INSERT INTO users (email, username, password_hash, role)
		 VALUES ($1, $2, $3, 'admin') ON CONFLICT DO NOTHING`,
		cfg.AdminEmail, cfg.AdminUsername, string(hash),
	)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n > 0 {
		log.Printf("akun admin dibuat: %s", cfg.AdminEmail)
	}
	return nil
}
