package grapheme

// LineBreak returns the length in bytes of the hard line break s has at
// byte i, or 0 when it has none there. A line break is a character UAX #14
// breaks a line after whatever follows it: "\n", "\v", "\f", "\r", U+0085,
// U+2028 and U+2029, which are also where the text engine ends the line it
// measures. "\r\n" is one break.
func LineBreak(s string, i int) int {
	if i < 0 || i >= len(s) {
		return 0
	}
	switch s[i] {
	case '\n', '\v', '\f':
		return 1
	case '\r':
		if i+1 < len(s) && s[i+1] == '\n' {
			return 2
		}
		return 1
	case 0xC2: // U+0085
		if i+1 < len(s) && s[i+1] == 0x85 {
			return 2
		}
	case 0xE2: // U+2028, U+2029
		if i+2 < len(s) && s[i+1] == 0x80 && (s[i+2] == 0xA8 || s[i+2] == 0xA9) {
			return 3
		}
	}
	return 0
}

// NextLineBreak returns where the first hard line break of s at or after
// byte from starts and its length, or len(s) and 0 when there is none.
func NextLineBreak(s string, from int) (at, n int) {
	if from < 0 {
		from = 0
	}
	i := from
	for len(s)-i >= 8 {
		w := loadLE64(s, i)
		if (w&0x8080808080808080) == 0 && ((w-0x0E0E0E0E0E0E0E0E)&^w&0x8080808080808080) == 0 {
			i += 8
			continue
		}
		end := i + 8
		for ; i < end; i++ {
			if c := s[i]; c > '\r' && c != 0xC2 && c != 0xE2 || c < '\n' {
				continue
			}
			if n := LineBreak(s, i); n > 0 {
				return i, n
			}
		}
	}
	for ; i < len(s); i++ {
		// Every break starts with one of these bytes; few others do.
		if c := s[i]; c > '\r' && c != 0xC2 && c != 0xE2 || c < '\n' {
			continue
		}
		if n := LineBreak(s, i); n > 0 {
			return i, n
		}
	}
	return len(s), 0
}

// LineBreakBefore returns where the last hard line break of s that ends at
// or before byte to starts and its length, or 0 and 0 when there is none:
// the line that holds byte to starts at at+n.
func LineBreakBefore(s string, to int) (at, n int) {
	i := min(to, len(s)) - 1
	for i >= 7 {
		w := loadLE64(s, i-7)
		if (w&0x8080808080808080) == 0 && ((w-0x0E0E0E0E0E0E0E0E)&^w&0x8080808080808080) == 0 {
			i -= 8
			continue
		}
		stop := i - 7
		for ; i >= stop; i-- {
			if c := s[i]; c > '\r' && c != 0x85 && c != 0xA8 && c != 0xA9 || c < '\n' {
				continue
			}
			if start, n := lineBreakEndingAt(s, i); n > 0 {
				return start, n
			}
		}
	}
	for ; i >= 0; i-- {
		if c := s[i]; c > '\r' && c != 0x85 && c != 0xA8 && c != 0xA9 || c < '\n' {
			continue
		}
		if start, n := lineBreakEndingAt(s, i); n > 0 {
			return start, n
		}
	}
	return 0, 0
}

func lineBreakEndingAt(s string, i int) (start, n int) {
	// The break's first byte: "\r\n" and the multi-byte ones end here.
	start = i
	switch s[i] {
	case '\n':
		if i > 0 && s[i-1] == '\r' {
			start = i - 1
		}
	case 0x85:
		start = i - 1
	case 0xA8, 0xA9:
		start = i - 2
	}
	if start >= 0 {
		if n = LineBreak(s, start); n > 0 && start+n == i+1 {
			return start, n
		}
	}
	return 0, 0
}
