package nsstrings

import (
	"bytes"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"crypto/rand"
	mrand "math/rand"

	"github.com/cespare/xxhash/v2"
	"github.com/mitchellh/go-wordwrap"
)

// LimitedStrRE takes a string or []byte and replaces anything that matches
// the regex replaceRE with some replacement. If unique is set will append
// `<replacement><hash(inT)>` to prevent collisions.
func LimitedStrRE[T string | []byte](
	inT T,
	replaceRE *regexp.Regexp,
	replacementT T,
	ensureUnique bool,
) (T, T) {
	in := []byte(inT)
	replacement := []byte(replacementT)
	newString := replaceRE.ReplaceAll(in, replacement)
	var newUnique string
	if ensureUnique {
		bb := bytes.Buffer{}
		bb.WriteString(string(newString))
		bb.WriteString(string(replacement))
		// cast 64bit down to 32 to keep the discriminator small; remains deterministic
		// and should be more than sufficient to ensure uniqueness
		sum := uint32(xxhash.Sum64(in))
		bb.WriteString(strconv.FormatUint(uint64(sum), 36))
		newUnique = bb.String()
	}
	return T(newString), T(newUnique)
}

func RepeatJoin(s string, delim string, n int) string {
	return strings.Join(slices.Repeat([]string{s}, n), delim)
}

func Random(n int) string {
	shouldLower := func() bool { return mrand.Intn(10)%2 == 0 }

	txt := []byte("")
	for len(txt) < n {
		txt = append(txt, []byte(rand.Text())...)
	}

	txt = txt[:n]
	for idx := range txt {
		c := txt[idx]
		if unicode.IsLetter(rune(c)) && shouldLower() {
			txt[idx] = c + 32
		}
	}

	return string(txt)
}

// Returns the first maxLen bytes of S + "... (<n>)" where <n> is the length
// of the remaining string.
// if maxLen < 0 returns the whole string
func Sample(sany any, maxLen int) string {
	var s string
	if c, ok := sany.(string); ok {
		s = c
	} else {
		s = fmt.Sprintf("%v", sany)
	}
	return TruncateRunes(s, maxLen)
	// if len(s) <= maxLen {
	// 	return s
	// }
	// if maxLen < 0 {
	// 	return s
	// }
	// remainder := len(s) - maxLen
	// return fmt.Sprintf("%s... (%d)", s[:maxLen], remainder)
}

func Extend(s string, n int) string {
	if len(s) >= n {
		return s
	}
	return s + strings.Repeat(" ", n-len(s))
}

func SampleB(bs []byte, maxLen int) string {
	return Sample(string(bs), maxLen)
}

func Any(v any) string {
	return fmt.Sprintf("%s", v)
}

func PrefixLines(input, header string) string {
	result := strings.Builder{}
	for l := range strings.SplitSeq(input, "\n") {
		result.WriteString(fmt.Sprintf("%s%s\n", header, l))
	}
	return result.String()
}

func Oneline(s string) string {
	return strings.TrimSpace(strings.ReplaceAll(s, "\n", " "))
}

func TruncateLines(s string, maxLines int) string {
	lines := strings.Split(s, "\n")
	if len(lines) <= maxLines {
		return s
	}
	return strings.Join(lines[:maxLines], "\n") + fmt.Sprintf("\n... (%d more lines)", len(lines)-maxLines)
}

// TruncateRunes returns s cut to n runes with an ellipsis when longer. The
// byte-length check short-circuits the common short case with no allocation,
// since a rune is at least one byte.
// if n <= 0 returns the original string
func TruncateRunes(s string, n int) string {
	if n <= 0 {
		return s
	}
	if len(s) <= n {
		return s
	}
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}

var snakePartsRE = regexp.MustCompile(`[\s_-]+`)

func SnakeToPascalCase(s string) string {
	parts := snakePartsRE.Split(s, -1)
	// Split on various separators

	var result strings.Builder
	for _, part := range parts {
		if len(part) > 0 {
			result.WriteString(strings.ToUpper(part[:1]) + strings.ToLower(part[1:]))
		}
	}

	return result.String()
}

var wordBoundaryRE = regexp.MustCompile(`([a-z])([A-Z])`)
var wordSpacerRE = regexp.MustCompile(`[\s-]+`)

func AlternatingCapToSnakeCase(s string) string {
	// Handle camelCase and PascalCase
	s = wordBoundaryRE.ReplaceAllString(s, `${1}_${2}`)

	// Handle spaces and other separators
	s = wordSpacerRE.ReplaceAllString(s, "_")

	return strings.ToLower(s)
}

func IsEq(s string) func(inp string) bool {
	return func(inp string) bool {
		return s == inp
	}
}

func NotEq(s string) func(inp string) bool {
	return func(inp string) bool {
		return s != inp
	}
}

const DefaultWrapMinWidth uint = 20

// Wrap will wrap a string to a given length taking a prefix length into account.
// The resulting string will have the any lines after the first offset by prefixLen
// but the initial string will not be offset. If width - prefixLen is less than
// DefaultWrapLength then that will be used instead.
//
// Eauch resulting line will be trimmed of preceeding & trailing whitespace while
// constructing the text block. The final string will not have a trailing newline.
func Wrap(prefixLen int, s string, width int) string {
	return WrapOpt(prefixLen, s, width, DefaultWrapMinWidth)
}

func WrapOpt(prefixLen int, s string, width int, minWidth uint) string {
	wrapLen := uint(width - prefixLen)
	if minWidth < 1 {
		minWidth = 1
	}
	if wrapLen < minWidth {
		wrapLen = minWidth
	}
	out := ""
	prefix := strings.Repeat(" ", prefixLen)
	for i, line := range strings.Split(wordwrap.WrapString(s, wrapLen), "\n") {
		line = strings.TrimSpace(line)
		if i == 0 {
			out = line + "\n"
		} else {
			out += fmt.Sprintf("%s%s\n", prefix, line)
		}
	}
	return strings.TrimSuffix(out, "\n")
}
