package ui

import (
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// Base UI's typeahead resets: a Select waits useTypeahead's default, a menu
// the shorter TYPEAHEAD_RESET_MS its root passes.
const (
	selectTypeaheadReset = 750 * time.Millisecond
	menuTypeaheadReset   = 500 * time.Millisecond
)

// typeahead is a search of a list's labels by typing, as Base UI's
// useTypeahead runs it: letters typed within reset of one another spell a
// prefix, and the search for it starts just after the row the session
// began on, wrapping round. One letter typed again steps through the rows
// under it instead, unless a row starts with a doubled letter, which the
// pair may be spelling. A letter that finds nothing ends the session.
type typeahead struct {
	typed string    // what the session has spelled, lower-cased
	at    time.Time // when its last character came
	prev  int       // the row the search starts after
	match int       // the row last found
}

// active reports whether a session is under way at now: a Space typed then
// is part of the search and activates nothing.
func (t *typeahead) active(now time.Time, reset time.Duration) bool {
	return t.typed != "" && now.Sub(t.at) <= reset
}

// clear ends the session.
func (t *typeahead) clear() { t.typed = "" }

// typeaheadRows are the rows a typeahead searches: n of them, label
// giving a row's text and available saying whether it can be found.
type typeaheadRows struct {
	n         int
	label     func(int) string
	available func(int) bool
}

// lowerQuery lowercases s without allocating when s is already lowercase ASCII.
func lowerQuery(s string) string {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= utf8.RuneSelf || (c >= 'A' && c <= 'Z') {
			return strings.ToLower(s)
		}
	}
	return s
}

// hasFoldedPrefix reports whether strings.HasPrefix(strings.ToLower(s), lowerPrefix)
// without allocating. lowerPrefix must already be lowercased.
func hasFoldedPrefix(s, lowerPrefix string) bool {
	i, j := 0, 0
	for j < len(lowerPrefix) {
		if i >= len(s) {
			return false
		}
		cs, cp := s[i], lowerPrefix[j]
		if cs < utf8.RuneSelf && cp < utf8.RuneSelf {
			if cs >= 'A' && cs <= 'Z' {
				cs += 'a' - 'A'
			}
			if cs != cp {
				return false
			}
			i++
			j++
			continue
		}
		rs, ns := utf8.DecodeRuneInString(s[i:])
		rp, np := utf8.DecodeRuneInString(lowerPrefix[j:])
		if unicode.ToLower(rs) != rp {
			return false
		}
		i += ns
		j += np
	}
	return true
}

// hasDoubledInitial reports whether strings.ToLower(s) starts with the same
// rune twice, without allocating.
func hasDoubledInitial(s string) bool {
	if len(s) < 2 {
		return false
	}
	if s[0] < utf8.RuneSelf && s[1] < utf8.RuneSelf {
		a, b := s[0], s[1]
		if a >= 'A' && a <= 'Z' {
			a += 'a' - 'A'
		}
		if b >= 'A' && b <= 'Z' {
			b += 'a' - 'A'
		}
		return a == b
	}
	a, size := utf8.DecodeRuneInString(s)
	if size == 0 || size >= len(s) {
		return false
	}
	b, _ := utf8.DecodeRuneInString(s[size:])
	return unicode.ToLower(a) == unicode.ToLower(b)
}

// search adds text to the session and returns the row it finds among
// rows, or -1. start is the row a new session begins after, -1 for none.
func (t *typeahead) search(text string, now time.Time, reset time.Duration, start int, rows typeaheadRows) int {
	n := rows.n
	text = lowerQuery(text)
	if text == "" || n == 0 {
		return -1
	}
	if !t.active(now, reset) {
		t.typed = ""
	}
	if t.typed == "" {
		if strings.TrimSpace(text) == "" {
			return -1 // a space starts no search
		}
		t.prev = start
	} else if t.typed == text && utf8.RuneCountInString(text) == 1 && !rows.doubledInitial() {
		// The same letter again: on to the next row under it.
		t.typed, t.prev = "", t.match
	}
	t.typed, t.at = t.typed+text, now
	from := ((t.prev+1)%n + n) % n
	for k := range n {
		i := (from + k) % n
		if rows.available(i) && hasFoldedPrefix(rows.label(i), t.typed) {
			t.match = i
			return i
		}
	}
	if strings.TrimSpace(text) != "" {
		t.typed = ""
	}
	return -1
}

// doubledInitial reports whether an available row's label starts with the
// same letter twice, as "llama" does.
func (rows typeaheadRows) doubledInitial() bool {
	for i := range rows.n {
		if !rows.available(i) {
			continue
		}
		if hasDoubledInitial(rows.label(i)) {
			return true
		}
	}
	return false
}
