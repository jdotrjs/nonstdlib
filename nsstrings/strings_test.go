package nsstrings

import (
	"regexp"
	"strings"
	"testing"

	"gotest.tools/v3/assert"
)

var uniqTestRE = regexp.MustCompile(`[^a-zA-Z0-9_]`)

// The uniquifier is compact and deterministic: a short base36 tail, the same for
// the same input, so it can sit in a filename without dominating it.
func TestLimitedStrREUnique(t *testing.T) {
	safe, unique := LimitedStrRE("/Users/x/Projects/foo", uniqTestRE, "_", true)
	assert.Equal(t, safe, "_Users_x_Projects_foo")

	// The tail after the final '.' is the base36 hash — short and lowercase.
	underscore := strings.LastIndexByte(unique, '_')
	assert.Assert(t, underscore >= 0, "unique %q should carry a '_hash' tail", unique)
	hash := unique[underscore+1:]
	assert.Assert(t, len(hash) >= 1 && len(hash) <= 8, "hash %q should be ~6-8 chars", hash)
	assert.Assert(t, regexp.MustCompile(`^[0-9a-z]+$`).MatchString(hash), "hash %q should be base36", hash)

	// Deterministic: same input, same tail.
	_, again := LimitedStrRE("/Users/x/Projects/foo", uniqTestRE, "_", true)
	assert.Equal(t, unique, again)
}

// Two inputs that sanitize to the same safe string still get distinct unique
// forms — the whole point of appending the hash.
func TestLimitedStrREUniqueDisambiguates(t *testing.T) {
	// "a/b" and "a_b" both sanitize to "a_b".
	s1, u1 := LimitedStrRE("a/b", uniqTestRE, "_", true)
	s2, u2 := LimitedStrRE("a_b", uniqTestRE, "_", true)
	assert.Equal(t, s1, s2)
	assert.Assert(t, u1 != u2, "distinct inputs must get distinct unique forms")
}

// Without ensureUnique there is no tail.
func TestLimitedStrRENoUnique(t *testing.T) {
	_, unique := LimitedStrRE("a/b", uniqTestRE, "_", false)
	assert.Equal(t, unique, "")
}
