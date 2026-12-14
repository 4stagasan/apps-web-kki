package main

import (
	"context"
	"database/sql"
	"time"
)

// Jumlah maksimal sesi aktif per akun.
const MaxActiveSessions = 2

type User struct {
	ID        int64     `json:"id"`
	Email     string    `json:"email"`
	Username  string    `json:"username"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
}

type UserRow struct {
	User
	ActiveSessions int `json:"active_sessions"`
}

// AuthUser adalah user yang sudah lolos pengecekan sesi.
type AuthUser struct {
	User
	SessionID int64
}

type Store struct {
	db *sql.DB
}

func (s *Store) CreateUser(ctx context.Context, email, username, hash string) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO users (email, username, password_hash) VALUES ($1, $2, $3)`,
		email, username, hash)
	return err
}

// FindUserByIdentifier mencari user berdasarkan email atau username.
func (s *Store) FindUserByIdentifier(ctx context.Context, identifier string) (User, string, error) {
	var u User
	var hash string
	err := s.db.QueryRowContext(ctx,
		`SELECT id, email, username, role, created_at, password_hash
		 FROM users WHERE lower(email) = lower($1) OR lower(username) = lower($1)
		 LIMIT 1`, identifier).
		Scan(&u.ID, &u.Email, &u.Username, &u.Role, &u.CreatedAt, &hash)
	return u, hash, err
}

func (s *Store) GetUser(ctx context.Context, id int64) (User, error) {
	var u User
	err := s.db.QueryRowContext(ctx,
		`SELECT id, email, username, role, created_at FROM users WHERE id = $1`, id).
		Scan(&u.ID, &u.Email, &u.Username, &u.Role, &u.CreatedAt)
	return u, err
}

// CreateSession membuat sesi baru dan menjaga agar user hanya punya
// MaxActiveSessions sesi aktif. Sesi terlama dihapus.
//
// Baris user dikunci (FOR UPDATE) supaya dua login bersamaan untuk akun
// yang sama diproses bergantian dan batas 2 sesi tidak bisa terlewati.
func (s *Store) CreateSession(ctx context.Context, userID int64, tokenHash, userAgent, ip string, ttl time.Duration) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var lockedID int64
	if err := tx.QueryRowContext(ctx, `SELECT id FROM users WHERE id = $1 FOR UPDATE`, userID).Scan(&lockedID); err != nil {
		return err
	}

	_, err = tx.ExecContext(ctx,
		`INSERT INTO sessions (user_id, token_hash, user_agent, ip, expires_at)
		 VALUES ($1, $2, $3, $4, $5)`,
		userID, tokenHash, userAgent, ip, time.Now().Add(ttl))
	if err != nil {
		return err
	}

	// Sisakan hanya N sesi terbaru yang belum kedaluwarsa, sisanya hapus.
	_, err = tx.ExecContext(ctx,
		`DELETE FROM sessions
		 WHERE user_id = $1
		   AND (expires_at <= now()
		        OR id NOT IN (
		            SELECT id FROM sessions
		            WHERE user_id = $1 AND expires_at > now()
		            ORDER BY created_at DESC, id DESC
		            LIMIT $2))`,
		userID, MaxActiveSessions)
	if err != nil {
		return err
	}
	return tx.Commit()
}

// FindSession mengembalikan user pemilik token jika sesinya masih berlaku.
func (s *Store) FindSession(ctx context.Context, tokenHash string) (AuthUser, error) {
	var a AuthUser
	err := s.db.QueryRowContext(ctx,
		`SELECT s.id, u.id, u.email, u.username, u.role, u.created_at
		 FROM sessions s JOIN users u ON u.id = s.user_id
		 WHERE s.token_hash = $1 AND s.expires_at > now()`, tokenHash).
		Scan(&a.SessionID, &a.ID, &a.Email, &a.Username, &a.Role, &a.CreatedAt)
	return a, err
}

func (s *Store) DeleteSession(ctx context.Context, sessionID int64) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE id = $1`, sessionID)
	return err
}

// DeleteUserSessions menghapus semua sesi milik satu user (force logout).
func (s *Store) DeleteUserSessions(ctx context.Context, userID int64) (int64, error) {
	res, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE user_id = $1`, userID)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

func (s *Store) CountActiveSessions(ctx context.Context, userID int64) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx,
		`SELECT count(*) FROM sessions WHERE user_id = $1 AND expires_at > now()`, userID).Scan(&n)
	return n, err
}

func (s *Store) ListUsers(ctx context.Context) ([]UserRow, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT u.id, u.email, u.username, u.role, u.created_at,
		        (SELECT count(*) FROM sessions s WHERE s.user_id = u.id AND s.expires_at > now())
		 FROM users u ORDER BY u.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := []UserRow{}
	for rows.Next() {
		var r UserRow
		if err := rows.Scan(&r.ID, &r.Email, &r.Username, &r.Role, &r.CreatedAt, &r.ActiveSessions); err != nil {
			return nil, err
		}
		users = append(users, r)
	}
	return users, rows.Err()
}
