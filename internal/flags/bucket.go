package flags

import "hash/fnv"

// Bucket maps any string to a STABLE bucket in the range [0, 100).
//
// "Stable" means the same input always produces the same bucket. This is the
// single most important property behind a percentage rollout: because a user's
// bucket never changes, raising the rollout percentage can only ever turn the
// feature ON for MORE users -- it can never turn it off for someone who already
// had it. That is what people mean by a "sticky" rollout.
//
// We use FNV-1a (a fast, well-distributed, non-cryptographic hash). The exact
// same algorithm is re-implemented in the dashboard's JavaScript, so the client
// and the server always agree on which bucket a user is in.
func Bucket(key string) int {
	h := fnv.New32a()
	h.Write([]byte(key))
	return int(h.Sum32() % 100)
}

// BucketFor combines the flag key with the user id before hashing. Mixing in
// the flag key means the same user lands in a DIFFERENT bucket for each flag,
// so two independent rollouts don't accidentally enable/disable the same people
// together.
func BucketFor(flagKey, userID string) int {
	return Bucket(flagKey + ":" + userID)
}
