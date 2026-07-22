package flags

import (
	"math/rand"
	"time"
)

// ---------------------------------------------------------------------------
// EXPERIMENT TRACKING (the platform side)
//
// An experimentation PLATFORM has two jobs here, and neither is statistics:
//
//   1. assign each user to a variant *consistently* (that's Evaluate), and
//   2. record what happened -- who was EXPOSED to which variant, and who
//      CONVERTED (took the goal action).
//
// The platform then hands that raw event data to the analytics/data-science
// team, who decide whether the difference is real. So this file counts and
// exports events; it deliberately does NOT compute p-values or pick a winner.
// ---------------------------------------------------------------------------

// VariantStat is the tracked totals for one variant.
type VariantStat struct {
	Variant   string  `json:"variant"`
	Exposed   int     `json:"exposed"`   // users shown this variant
	Converted int     `json:"converted"` // users who took the goal action
	Rate      float64 `json:"rate"`      // Converted / Exposed, in [0,1] (observed, not judged)
}

// ExperimentSummary is what the platform surfaces: raw counts, no verdict.
type ExperimentSummary struct {
	FlagKey     string      `json:"flagKey"`
	New         VariantStat `json:"new"`
	Old         VariantStat `json:"old"`
	TotalEvents int         `json:"totalEvents"`
}

// ExperimentEvent is one recorded exposure (with whether it converted).
type ExperimentEvent struct {
	Variant   string    `json:"variant"`
	Converted bool      `json:"converted"`
	TS        time.Time `json:"ts"`
}

// Simulate replaces any existing experiment data for flagKey with a fresh batch
// of n synthetic users, split 50/50 between the two variants, and records an
// exposure (plus, for some, a conversion) for each. This stands in for real
// production traffic flowing through the platform's SDK.
func (s *Store) Simulate(flagKey string, n int) error {
	// Two different underlying conversion rates so the exported data has a real
	// signal for analysts to find -- but WE don't judge it here.
	const rateOld, rateNew = 0.30, 0.44

	if _, err := s.db.Exec(`DELETE FROM experiment_events WHERE flag_key = ?`, flagKey); err != nil {
		return err
	}

	now := time.Now().UTC().Format(time.RFC3339)
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	stmt, err := tx.Prepare(
		`INSERT INTO experiment_events (flag_key, variant, converted, ts) VALUES (?, ?, ?, ?)`)
	if err != nil {
		tx.Rollback()
		return err
	}
	for i := 0; i < n; i++ {
		variant, p := VariantOld, rateOld
		if rand.Intn(2) == 0 {
			variant, p = VariantNew, rateNew
		}
		converted := 0
		if rand.Float64() < p {
			converted = 1
		}
		if _, err := stmt.Exec(flagKey, variant, converted, now); err != nil {
			tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}

// Summary reports per-variant exposure/conversion counts for a flag.
func (s *Store) Summary(flagKey string) (ExperimentSummary, error) {
	rows, err := s.db.Query(
		`SELECT variant, COUNT(*), COALESCE(SUM(converted), 0)
		   FROM experiment_events WHERE flag_key = ? GROUP BY variant`, flagKey)
	if err != nil {
		return ExperimentSummary{}, err
	}
	defer rows.Close()

	sum := ExperimentSummary{
		FlagKey: flagKey,
		New:     VariantStat{Variant: VariantNew},
		Old:     VariantStat{Variant: VariantOld},
	}
	for rows.Next() {
		var (
			variant            string
			exposed, converted int
		)
		if err := rows.Scan(&variant, &exposed, &converted); err != nil {
			return ExperimentSummary{}, err
		}
		stat := VariantStat{Variant: variant, Exposed: exposed, Converted: converted, Rate: rate(converted, exposed)}
		if variant == VariantNew {
			sum.New = stat
		} else {
			sum.Old = stat
		}
		sum.TotalEvents += exposed
	}
	return sum, rows.Err()
}

// Events returns the raw exposure records for export to the analytics team.
func (s *Store) Events(flagKey string) ([]ExperimentEvent, error) {
	rows, err := s.db.Query(
		`SELECT variant, converted, ts FROM experiment_events WHERE flag_key = ? ORDER BY id`, flagKey)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []ExperimentEvent{}
	for rows.Next() {
		var (
			e            ExperimentEvent
			convertedInt int
			ts           string
		)
		if err := rows.Scan(&e.Variant, &convertedInt, &ts); err != nil {
			return nil, err
		}
		e.Converted = convertedInt != 0
		e.TS, _ = time.Parse(time.RFC3339, ts)
		out = append(out, e)
	}
	return out, rows.Err()
}

func rate(converted, exposed int) float64 {
	if exposed == 0 {
		return 0
	}
	return float64(converted) / float64(exposed)
}
