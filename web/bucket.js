// bucket.js — the SAME deterministic bucketing the Go backend uses, ported to
// JavaScript. Because both sides agree, the dashboard can compute a user's
// variant instantly (no server round-trip) while you drag the rollout slider.
//
// This mirrors Go's hash/fnv FNV-1a 32-bit hash exactly (for ASCII ids).

function fnv1a32(str) {
  let hash = 0x811c9dc5; // FNV offset basis (2166136261)
  for (let i = 0; i < str.length; i++) {
    hash ^= str.charCodeAt(i);
    // hash *= 16777619, kept to 32 unsigned bits via Math.imul + >>> 0
    hash = Math.imul(hash, 0x01000193) >>> 0;
  }
  return hash >>> 0;
}

// bucketFor returns a stable bucket in [0, 100) for a (flag, user) pair.
function bucketFor(flagKey, userId) {
  return fnv1a32(flagKey + ":" + userId) % 100;
}

// variantFor mirrors flags.Evaluate: disabled => "old"; otherwise "new" when
// the user's bucket is below the rollout percentage.
function variantFor(flag, userId) {
  if (!flag.enabled) return "old";
  return bucketFor(flag.key, userId) < flag.rolloutPercentage ? "new" : "old";
}
