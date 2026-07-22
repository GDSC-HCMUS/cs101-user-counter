package counter

import (
	"crypto/rand"
	"database/sql"
	"encoding/base32"
	"errors"
	"strings"
	"time"
)

// ErrNotFound is returned when a counter id does not exist.
var ErrNotFound = errors.New("counter not found")

// ErrExists is returned when creating a counter whose id is already taken.
var ErrExists = errors.New("counter already exists")

// Counter is a single named tally.
type Counter struct {
	ID        string    `json:"id"`
	Value     int64     `json:"value"`
	CreatedAt time.Time `json:"createdAt"`
}

// NewID generates a short, URL-friendly random id like "u_a1b2c3d4".
func NewID() string {
	b := make([]byte, 5)
	_, _ = rand.Read(b)
	enc := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(b)
	return "u_" + strings.ToLower(enc)
}

// Store persists counters in SQLite. Notice how thin these methods are: they
// are almost pure database I/O. That is exactly why we cover counters with
// INTEGRATION tests (real HTTP + real DB) rather than unit tests -- there is
// very little pure "logic" here to isolate.
type Store struct {
	db *sql.DB
}

// NewStore wraps an open database handle.
func NewStore(db *sql.DB) *Store { return &Store{db: db} }

// Create inserts a new counter starting at 0.
func (s *Store) Create(id string) (Counter, error) {
	now := time.Now().UTC()
	_, err := s.db.Exec(
		`INSERT INTO counters (id, value, created_at) VALUES (?, 0, ?)`,
		id, now.Format(time.RFC3339),
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") || strings.Contains(err.Error(), "PRIMARY") {
			return Counter{}, ErrExists
		}
		return Counter{}, err
	}
	return Counter{ID: id, Value: 0, CreatedAt: now}, nil
}

// Get returns one counter, or ErrNotFound.
func (s *Store) Get(id string) (Counter, error) {
	var (
		c       Counter
		created string
	)
	err := s.db.QueryRow(
		`SELECT id, value, created_at FROM counters WHERE id = ?`, id,
	).Scan(&c.ID, &c.Value, &created)
	if errors.Is(err, sql.ErrNoRows) {
		return Counter{}, ErrNotFound
	}
	if err != nil {
		return Counter{}, err
	}
	c.CreatedAt, _ = time.Parse(time.RFC3339, created)
	return c, nil
}

// Increment adds 1 to a counter and returns the new value.
func (s *Store) Increment(id string) (Counter, error) {
	res, err := s.db.Exec(`UPDATE counters SET value = value + 1 WHERE id = ?`, id)
	if err != nil {
		return Counter{}, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return Counter{}, ErrNotFound
	}
	return s.Get(id)
}

// Delete removes a counter, or returns ErrNotFound.
func (s *Store) Delete(id string) error {
	res, err := s.db.Exec(`DELETE FROM counters WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// List returns all counters, oldest first.
func (s *Store) List() ([]Counter, error) {
	rows, err := s.db.Query(
		`SELECT id, value, created_at FROM counters ORDER BY created_at ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []Counter{}
	for rows.Next() {
		var (
			c       Counter
			created string
		)
		if err := rows.Scan(&c.ID, &c.Value, &created); err != nil {
			return nil, err
		}
		c.CreatedAt, _ = time.Parse(time.RFC3339, created)
		out = append(out, c)
	}
	return out, rows.Err()
}
