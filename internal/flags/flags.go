package flags

import "time"

// Variant names the experience a user is served for a flag.
const (
	VariantNew = "new" // the feature is ON  (e.g. the fancy new button color)
	VariantOld = "old" // the feature is OFF (the original experience)
)

// Flag is the stored configuration for one feature flag.
type Flag struct {
	Key               string    `json:"key"`
	Description       string    `json:"description"`
	Enabled           bool      `json:"enabled"`           // master on/off (kill switch)
	RolloutPercentage int       `json:"rolloutPercentage"` // 0..100
	UpdatedAt         time.Time `json:"updatedAt"`
}

// Evaluation is the decision for one (flag, user) pair.
type Evaluation struct {
	FlagKey string `json:"flagKey"`
	UserID  string `json:"userId"`
	Variant string `json:"variant"` // "new" or "old"
	On      bool   `json:"on"`      // is the feature active for this user?
	Bucket  int    `json:"bucket"`  // 0..99 -- fixed for this user
	Reason  string `json:"reason"`  // human-readable explanation
}

// Evaluate decides which variant a user should receive for a flag.
//
// This is a PURE function: given the same flag config and user id it always
// returns the same result. It touches no database, no clock, and no randomness.
// That is exactly why it is the ideal target for UNIT TESTS -- see flags_test.go.
func Evaluate(f Flag, userID string) Evaluation {
	bucket := BucketFor(f.Key, userID)

	// Kill switch: when the flag is turned off, EVERYONE goes back to the old
	// experience immediately, no matter what bucket they are in.
	if !f.Enabled {
		return Evaluation{
			FlagKey: f.Key,
			UserID:  userID,
			Variant: VariantOld,
			On:      false,
			Bucket:  bucket,
			Reason:  "flag disabled (kill switch)",
		}
	}

	// The user gets the feature when their fixed bucket falls below the current
	// rollout percentage. Ramp the percentage up and more buckets qualify;
	// nobody who already qualified ever falls back out.
	on := bucket < f.RolloutPercentage
	variant := VariantOld
	reason := "bucket >= rollout% (not yet rolled out to this user)"
	if on {
		variant = VariantNew
		reason = "bucket < rollout% (rolled out to this user)"
	}

	return Evaluation{
		FlagKey: f.Key,
		UserID:  userID,
		Variant: variant,
		On:      on,
		Bucket:  bucket,
		Reason:  reason,
	}
}
