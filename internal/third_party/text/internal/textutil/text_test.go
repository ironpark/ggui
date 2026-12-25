// Copyright 2025 The Ebitengine Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package textutil_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/ironpark/ggui/internal/third_party/text/internal/textutil"
)

func TestLines(t *testing.T) {
	testCases := []struct {
		In  string
		Out []string
	}{
		{
			In:  "",
			Out: nil,
		},
		{
			In:  "\n",
			Out: []string{"\n"},
		},
		{
			In:  "aaa\nbbb\nccc",
			Out: []string{"aaa\n", "bbb\n", "ccc"},
		},
		{
			In:  "aaa\nbbb\nccc\n",
			Out: []string{"aaa\n", "bbb\n", "ccc\n"},
		},
		{
			In:  "aaa\u0085bbb\r\nccc\rddd\u2028eee",
			Out: []string{"aaa\u0085", "bbb\r\n", "ccc\r", "ddd\u2028", "eee"},
		},
	}
	for _, tc := range testCases {
		t.Run(fmt.Sprintf("%q", tc.In), func(t *testing.T) {
			got := slices.Collect(textutil.Lines(tc.In))
			want := tc.Out
			if len(got) != len(want) {
				t.Errorf("len(got): %d, len(want): %d", len(got), len(want))
			}
			for i := range got {
				if got[i] != want[i] {
					t.Errorf("got[%d]: %q, want[%d]: %q", i, got[i], i, want[i])
				}
			}
		})
	}
}

func TestTrimTailingLineBreak(t *testing.T) {
	testCases := []struct {
		In  string
		Out string
	}{
		{
			In:  "",
			Out: "",
		},
		{
			In:  "aaa",
			Out: "aaa",
		},
		{
			In:  "aaa\n",
			Out: "aaa",
		},
		{
			In:  "aaa\n\n",
			Out: "aaa\n",
		},
		{
			In:  "aaa\r\n",
			Out: "aaa",
		},
		{
			In:  "aaa\r",
			Out: "aaa",
		},
		{
			In:  "aaa\u0085",
			Out: "aaa",
		},
		{
			In:  "aaa\u0085\u2028",
			Out: "aaa\u0085",
		},
		{
			In:  "aaa\nbbb\n",
			Out: "aaa\nbbb",
		},
	}
	for _, tc := range testCases {
		t.Run(fmt.Sprintf("%q", tc.In), func(t *testing.T) {
			got := textutil.TrimTailingLineBreak(tc.In)
			want := tc.Out
			if got != want {
				t.Errorf("got: %q, want: %q", got, want)
			}
		})
	}
}

func firstLineLenScalar(str string) int {
	for i, r := range str {
		if textutil.IsLineBreak(r) {
			return i
		}
	}
	return len(str)
}

func TestFirstLineLenSWARExhaustive(t *testing.T) {
	t.Parallel()
	tokens := []string{
		"", "a", "\t", "\x00", "\x0e", "\n", "\v", "\f", "\r", "\r\n",
		"\u0085", "\u2028", "\u2029", "한", "😀", "שלום", "\xc2", "\xe2\x80", "\xff",
	}
	for preLen := 0; preLen <= 32; preLen++ {
		for _, pre := range []string{
			strings.Repeat("x", preLen),
			strings.Repeat("\t", preLen),
			strings.Repeat("한", preLen/3) + strings.Repeat("a", preLen%3),
		} {
			for _, tok := range tokens {
				for _, suf := range []string{"", "tail", "12345678", "\nend"} {
					s := pre + tok + suf
					if got, want := textutil.FirstLineLen(s), firstLineLenScalar(s); got != want {
						t.Fatalf("FirstLineLen(%q) = %d, want %d", s, got, want)
					}
				}
			}
		}
	}
	// Every byte value 0x00..0xFF at every lane 0..7.
	for lane := range 8 {
		for bv := range 256 {
			var buf [16]byte
			for k := range buf {
				buf[k] = 'a'
			}
			buf[lane] = byte(bv)
			s := string(buf[:])
			if got, want := textutil.FirstLineLen(s), firstLineLenScalar(s); got != want {
				t.Fatalf("lane=%d byte=%#02x: FirstLineLen=%d, want %d", lane, bv, got, want)
			}
		}
	}
}
