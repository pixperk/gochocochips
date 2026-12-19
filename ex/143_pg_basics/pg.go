// Postgres from Go with pgx (github.com/jackc/pgx/v5), the driver most Go
// teams pick today. pgxpool manages a pool of connections: create ONE pool
// at startup and share it, it is safe for concurrent use.
//
//	pool.Exec(ctx, sql, args...)               no rows back
//	pool.QueryRow(ctx, sql, args...).Scan(&a)  exactly one row (pgx.ErrNoRows if none)
//	rows, _ := pool.Query(ctx, sql, args...)   many rows
//	pgx.CollectRows(rows, pgx.RowToStructByName[T])   rows -> []T by column names
//
// SQL INJECTION: never build SQL with fmt.Sprintf and user input. Use
// placeholders $1, $2 ... and pass values separately. The database then
// treats them as DATA, never as SQL, whatever characters they contain.
//
// This is a test-graded exercise: fill the blanks, then choco runs pg_test.go
// against the Postgres from `docker compose up -d postgres`.
package pg

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("not found")

type User struct {
	ID    int64  `db:"id"`
	Email string `db:"email"`
	Name  string `db:"name"`
}

type Store struct {
	pool  *pgxpool.Pool
	table string // each test gets its own table
}

func (s *Store) CreateTable(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s (
		id    BIGSERIAL PRIMARY KEY,
		email TEXT UNIQUE NOT NULL,
		name  TEXT NOT NULL)`, pgx.Identifier{s.table}.Sanitize()))
	return err
}

// Insert adds a user and returns its generated id.
func (s *Store) Insert(ctx context.Context, email, name string) (int64, error) {
	var id int64
	q := fmt.Sprintf(`INSERT INTO %s (email, name) VALUES («$1, $2¦'%s', '%s'») RETURNING id`, pgx.Identifier{s.table}.Sanitize())
	err := s.pool.QueryRow(ctx, q, «email, name¦???»).Scan(&id)
	return id, err
}

// ByEmail finds one user.
func (s *Store) ByEmail(ctx context.Context, email string) (User, error) {
	var u User
	q := fmt.Sprintf(`SELECT id, email, name FROM %s WHERE email = $1`, pgx.Identifier{s.table}.Sanitize())
	err := s.pool.QueryRow(ctx, q, email).Scan(&u.ID, &u.Email, &u.Name)
	if errors.Is(err, «pgx.ErrNoRows¦???») {
		return User{}, ErrNotFound
	}
	return u, err
}

// All lists users ordered by id.
func (s *Store) All(ctx context.Context) ([]User, error) {
	rows, err := s.pool.Query(ctx, fmt.Sprintf(`SELECT id, email, name FROM %s ORDER BY id`, pgx.Identifier{s.table}.Sanitize()))
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.«RowToStructByName[User]¦???»)
}
