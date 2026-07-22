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

// variantFor mirrors flags.Evaluate, targeting rules included, in the same
// order the Go backend uses: kill switch -> blocklist -> allowlist -> % rollout.
function variantFor(flag, userId) {
  if (!flag.enabled) return "old";
  if ((flag.blocklist || []).includes(userId)) return "old";
  if ((flag.allowlist || []).includes(userId)) return "new";
  return bucketFor(flag.key, userId) < flag.rolloutPercentage ? "new" : "old";
}

// targetingFor returns how a user is being decided, for UI labelling.
function targetingFor(flag, userId) {
  if ((flag.blocklist || []).includes(userId)) return "blocked";
  if ((flag.allowlist || []).includes(userId)) return "allowed";
  return "rollout";
}
