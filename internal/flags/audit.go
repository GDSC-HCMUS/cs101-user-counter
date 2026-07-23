package flags

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// ---------------------------------------------------------------------------
// AUDIT LOG / CHANGE HISTORY
//
// A "shipping safely" platform never lets a config change happen silently.
// Every edit is recorded -- who, when, and what changed -- and any past state
// can be restored with one click. This is the operational safety net behind a
// feature flag: you can always see and undo.
// ---------------------------------------------------------------------------

// FlagChange is one entry in a flag's audit log.
type FlagChange struct {
	ID        int64      `json:"id"`
	Actor     string     `json:"actor"`
	Summary   string     `json:"summary"`
	ChangedAt time.Time  `json:"changedAt"`
	Snapshot  FlagConfig `json:"snapshot"` // the config AFTER this change (enables restore)
}

// logChange appends an audit entry describing a change to a flag.
func (s *Store) logChange(key, actor, summary string, after Flag) error {
	snap := FlagConfig{
		Enabled:           after.Enabled,
		RolloutPercentage: after.RolloutPercentage,
		Allowlist:         after.Allowlist,
		Blocklist:         after.Blocklist,
	}
	blob, _ := json.Marshal(snap)
	_, err := s.db.Exec(
		`INSERT INTO flag_changes (flag_key, actor, summary, snapshot, changed_at)
		 VALUES (?, ?, ?, ?, ?)`,
		key, actor, summary, string(blob), time.Now().UTC().Format(time.RFC3339),
	)
	return err
}

// History returns a flag's change log, newest first.
func (s *Store) History(key string) ([]FlagChange, error) {
	rows, err := s.db.Query(
		`SELECT id, actor, summary, snapshot, changed_at
		   FROM flag_changes WHERE flag_key = ? ORDER BY id DESC LIMIT 50`, key)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []FlagChange{}
	for rows.Next() {
		var (
			c        FlagChange
			snap, ts string
		)
		if err := rows.Scan(&c.ID, &c.Actor, &c.Summary, &snap, &ts); err != nil {
			return nil, err
		}
		_ = json.Unmarshal([]byte(snap), &c.Snapshot)
		c.ChangedAt, _ = time.Parse(time.RFC3339, ts)
		out = append(out, c)
	}
	return out, rows.Err()
}

// Restore re-applies the configuration snapshot from a previous change. Because
// it goes through Update, the restore is itself recorded in the audit log.
func (s *Store) Restore(key string, changeID int64, actor string) (Flag, error) {
	var snap string
	err := s.db.QueryRow(
		`SELECT snapshot FROM flag_changes WHERE id = ? AND flag_key = ?`, changeID, key).Scan(&snap)
	if errors.Is(err, sql.ErrNoRows) {
		return Flag{}, ErrNotFound
	}
	if err != nil {
		return Flag{}, err
	}
	var cfg FlagConfig
	if err := json.Unmarshal([]byte(snap), &cfg); err != nil {
		return Flag{}, err
	}
	// A restore is an explicit "put it back to exactly this version" action, so it
	// is exempt from the ramp-down guardrail even if the snapshot has a lower %.
	return s.Update(key, cfg, fmt.Sprintf("%s · restored change #%d", actor, changeID), true)
}

// --- pure helpers (used by targeting + diffing) ---

// parseList turns a comma-separated string into a clean slice of user ids.
func parseList(csv string) []string {
	out := []string{}
	for _, p := range strings.Split(csv, ",") {
		if v := strings.TrimSpace(p); v != "" {
			out = append(out, v)
		}
	}
	return out
}

// joinList is the inverse of parseList, trimming blanks.
func joinList(list []string) string {
	clean := make([]string, 0, len(list))
	for _, p := range list {
		if v := strings.TrimSpace(p); v != "" {
			clean = append(clean, v)
		}
	}
	return strings.Join(clean, ",")
}

// diffFlags produces a short human-readable summary of what changed.
func diffFlags(old, cur Flag) string {
	var parts []string
	if old.Enabled != cur.Enabled {
		parts = append(parts, fmt.Sprintf("enabled %v→%v", old.Enabled, cur.Enabled))
	}
	if old.RolloutPercentage != cur.RolloutPercentage {
		parts = append(parts, fmt.Sprintf("rollout %d%%→%d%%", old.RolloutPercentage, cur.RolloutPercentage))
	}
	if joinList(old.Allowlist) != joinList(cur.Allowlist) {
		parts = append(parts, fmt.Sprintf("allowlist [%s]→[%s]", joinList(old.Allowlist), joinList(cur.Allowlist)))
	}
	if joinList(old.Blocklist) != joinList(cur.Blocklist) {
		parts = append(parts, fmt.Sprintf("blocklist [%s]→[%s]", joinList(old.Blocklist), joinList(cur.Blocklist)))
	}
	return strings.Join(parts, ", ")
}
