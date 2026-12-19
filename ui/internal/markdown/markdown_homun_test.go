package markdown

import (
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
)

var homunMarkdownTokens = []string{
	// Headings, quotes, lists, tasks, thematic breaks
	"# ", "## ", "###### ", "####### ", " #", "\n===\n", "\n---\n", "\n***\n",
	"> ", ">> ", "> > ", "- ", "* ", "+ ", "1. ", "999999999) ", "  - ", "\t- ", "- [ ] ", "- [x] ", "- [X] ",
	// Code fences & indented code
	"```", "```go\n", "````", "~~~", "~~~~\n", "    ", "\t", "```a`b\n",
	// Tables & escaped pipes
	"| a | b |\n", "|:-|:-:|\n", "|---|-:|\n", "| x\\|y | z |\n", "|", "||", ":-:", "\\|",
	// Emphasis, delimiters, code spans
	"*", "**", "***", "_", "__", "___", "~", "~~", "~~~", "`", "``", "```", "a*b*c", "a_b_c",
	// Links, images, brackets, autolinks
	"[", "]", "![", "](", ")(", "(\"", "\"", "('", "'", "(", ")", "<", ">",
	"<https://example.com/a>", "<user@example.com>", "www.example.com/path_(1).", "https://ex.io/a&amp;",
	// HTML entities, raw HTML, escapes
	"&amp;", "&lt;", "&nonsense;", "&#0;", "&#x0;", "&#x1F600;", "&#xD800;", "&#x110000;", "&#99999999;", "&",
	"<div>", "</div>", "<!--c-->", "\\*", "\\\\", "\\",
	// Text, Unicode, line endings, NUL
	"word", " ", "\n", "\r\n", "\r", "\n\n", "\r\r\n", "\x00",
	"한글", "e\u0301", "\U0001F469\U0001F3FD\u200d\U0001F4BB",
}

func genMarkdownInput() homun.Gen[string] {
	return homun.Custom(func(s *homun.Source) string {
		switch s.Draw(gen.IntRange(0, 9)) {
		case 0:
			// Raw bytes (invalid UTF-8, control chars, random delimiters).
			return string(s.Draw(gen.Bytes(0, 128)))
		case 1:
			// Deeply nested quotes / lists / brackets / delimiter storms.
			pat := s.Draw(gen.OneOf("> ", "- ", "  - ", "[", "]", "*_", "~~", "`", "|", "&amp;", "(", ")", "```"))
			n := s.Draw(gen.IntRange(1, 64))
			suffix := s.Draw(gen.OneOf("x", "", "](u)", "**", "\n", " \n- a"))
			return strings.Repeat(pat, n) + suffix
		default:
			parts := s.Draw(gen.SliceOf(gen.OneOfSlice(homunMarkdownTokens), 0, 48))
			return strings.Join(parts, "")
		}
	})
}

func checkMarkdownInlines(t *homun.T, src string, valid bool, inlines []Inline, depth int) {
	if depth > 256 {
		t.FailureID("markdown:inline_depth")
		t.Fatalf("inline nesting exceeded 256 on %q", src)
	}
	for _, in := range inlines {
		switch in.Kind {
		case Text, CodeSpan, Emphasis, Strong, Strike, Link, Image, SoftBreak, HardBreak:
		default:
			t.FailureID("markdown:inline_kind")
			t.Fatalf("invalid InlineKind %d on %q", in.Kind, src)
		}
		if valid {
			if !utf8.ValidString(in.Text) || !utf8.ValidString(in.URL) || !utf8.ValidString(in.Title) {
				t.FailureID("markdown:inline_invalid_utf8")
				t.Fatalf("invalid UTF-8 in inline %+v for %q", in, src)
			}
		}
		checkMarkdownInlines(t, src, valid, in.Children, depth+1)
	}
	if valid && !utf8.ValidString(PlainText(inlines)) {
		t.FailureID("markdown:plaintext_invalid_utf8")
		t.Fatalf("PlainText invalid UTF-8 on %q", src)
	}
}

func checkMarkdownBlockSlice(t *homun.T, src string, valid bool, blocks []Block, minPos, maxEnd, depth int) {
	if depth > 2*maxDepth {
		t.FailureID("markdown:block_depth")
		t.Fatalf("block nesting %d > %d on %q", depth, 2*maxDepth, src)
	}
	prevEnd := minPos
	for i, b := range blocks {
		if b.Pos < minPos || b.End < b.Pos || b.End > maxEnd || b.End > len(src) {
			t.FailureID("markdown:span_out_of_bounds")
			t.Fatalf("block %d (%s) span [%d:%d] outside [%d:%d] on %q", i, dump(blocks[i:i+1]), b.Pos, b.End, minPos, maxEnd, src)
		}
		if b.Pos < prevEnd {
			t.FailureID("markdown:span_overlap")
			t.Fatalf("block %d (%s) Pos=%d overlaps prevEnd=%d on %q", i, dump(blocks[i:i+1]), b.Pos, prevEnd, src)
		}
		if valid && !utf8.ValidString(src[b.Pos:b.End]) {
			t.FailureID("markdown:span_invalid_utf8")
			t.Fatalf("block %d (%s) slice [%d:%d] is invalid UTF-8 on %q", i, dump(blocks[i:i+1]), b.Pos, b.End, src)
		}
		prevEnd = b.End

		switch b.Kind {
		case Paragraph:
			checkMarkdownInlines(t, src, valid, b.Inlines, 0)
		case Heading:
			if b.Level < 1 || b.Level > 6 {
				t.FailureID("markdown:heading_level")
				t.Fatalf("heading level %d on %q", b.Level, src)
			}
			checkMarkdownInlines(t, src, valid, b.Inlines, 0)
		case ThematicBreak:
		case CodeBlock:
			if valid && (!utf8.ValidString(b.Info) || !utf8.ValidString(b.Code) || !utf8.ValidString(b.Lang())) {
				t.FailureID("markdown:code_invalid_utf8")
				t.Fatalf("code block invalid UTF-8 on %q", src)
			}
			if strings.IndexByte(b.Code, 0) >= 0 {
				t.FailureID("markdown:code_contains_nul")
				t.Fatalf("code block contains raw NUL byte on %q", src)
			}
		case Quote:
			checkMarkdownBlockSlice(t, src, valid, b.Children, b.Pos, b.End, depth+1)
		case List:
			for _, item := range b.Children {
				if item.Kind != Item {
					t.FailureID("markdown:list_non_item")
					t.Fatalf("list contains %v on %q", item.Kind, src)
				}
			}
			checkMarkdownBlockSlice(t, src, valid, b.Children, b.Pos, b.End, depth+1)
		case Item:
			if b.Task > TaskDone {
				t.FailureID("markdown:item_task")
				t.Fatalf("invalid Task %d on %q", b.Task, src)
			}
			checkMarkdownBlockSlice(t, src, valid, b.Children, b.Pos, b.End, depth+1)
		case Table:
			if len(b.Header) != len(b.Align) {
				t.FailureID("markdown:table_header_cols")
				t.Fatalf("table header %d != align %d on %q", len(b.Header), len(b.Align), src)
			}
			for _, a := range b.Align {
				if a > AlignRight {
					t.FailureID("markdown:table_align")
					t.Fatalf("invalid Align %d on %q", a, src)
				}
			}
			for _, c := range b.Header {
				checkMarkdownInlines(t, src, valid, c, 0)
			}
			for _, row := range b.Rows {
				if len(row) != len(b.Align) {
					t.FailureID("markdown:table_row_cols")
					t.Fatalf("table row %d != align %d on %q", len(row), len(b.Align), src)
				}
				for _, c := range row {
					checkMarkdownInlines(t, src, valid, c, 0)
				}
			}
		default:
			t.FailureID("markdown:block_kind")
			t.Fatalf("invalid Kind %d on %q", b.Kind, src)
		}
	}
}

func checkMarkdownProps(t *homun.T, src string, cut int, recordCoverage bool) {
	if recordCoverage {
		hasQuote := strings.Contains(src, ">")
		hasTable := strings.Contains(src, "|")
		hasFence := strings.Contains(src, "```") || strings.Contains(src, "~~~")
		hasLink := strings.Contains(src, "[") && strings.Contains(src, "]")
		hasEntity := strings.Contains(src, "&")
		t.CoverBool("md:quote", 15, 15, hasQuote)
		t.CoverBool("md:table", 10, 20, hasTable)
		t.CoverBool("md:fence", 10, 20, hasFence)
		t.CoverBool("md:link", 15, 15, hasLink)
		t.CoverBool("md:entity", 10, 20, hasEntity)
		t.CoverBool("md:valid_utf8", 30, 5, utf8.ValidString(src))
	}

	valid := utf8.ValidString(src)
	at := cut % (len(src) + 1)
	if at < 0 {
		at = 0
	}
	for _, stream := range []bool{false, true} {
		start := time.Now()
		blocks := parse(src, stream)
		if elapsed := time.Since(start); elapsed > 500*time.Millisecond {
			t.FailureID("markdown:slow_parse")
			t.Fatalf("parse(len=%d, stream=%v) took %v", len(src), stream, elapsed)
		}
		checkMarkdownBlockSlice(t, src, valid, blocks, 0, len(src), 0)

		prev := parse(src[:at], stream)
		again := Reparse(prev, src[:at], src, stream)
		if len(again) != len(blocks) {
			t.FailureID("markdown:reparse_len")
			t.Fatalf("stream=%v cut=%d on %q: reparse=%d parse=%d", stream, at, src, len(again), len(blocks))
		}
		for i := range blocks {
			if !Equal(again[i], blocks[i]) || again[i].Pos != blocks[i].Pos || again[i].End != blocks[i].End {
				t.FailureID("markdown:reparse_mismatch")
				t.Fatalf("stream=%v cut=%d on %q: block %d reparsed=%s parsed=%s", stream, at, src, i, dump(again[i:i+1]), dump(blocks[i:i+1]))
			}
		}
	}
}

func TestMarkdownHomun(t *testing.T) {
	homun.Check(t, func(t *homun.T) {
		src := t.Draw("src", genMarkdownInput())
		cut := t.Draw("cut", gen.IntRange(0, max(len(src), 0)))
		checkMarkdownProps(t, src, cut, true)
	}, homun.WithPropID("markdown_parse"), homun.WithChecks(200))
}

func FuzzMarkdownHomun(f *testing.F) {
	homun.Fuzz(f, func(t *homun.T) {
		src := t.Draw("src", genMarkdownInput())
		cut := t.Draw("cut", gen.IntRange(0, max(len(src), 0)))
		checkMarkdownProps(t, src, cut, false)
	}, homun.WithPropID("markdown_parse"))
}

// TestMarkdownAdversarialRuntimeHomun verifies bounded linear-ish runtime on
// adversarial repeated constructs.
func TestMarkdownAdversarialRuntimeHomun(t *testing.T) {
	cases := []struct {
		name string
		src  string
	}{
		{"quotes", strings.Repeat("> ", 2000) + "x"},
		{"lists", strings.Repeat("- ", 2000) + "x"},
		{"brackets", strings.Repeat("[", 2000) + strings.Repeat("]", 2000)},
		{"images", strings.Repeat("![", 1500) + strings.Repeat("](x)", 1500)},
		{"emphasis", strings.Repeat("*a _b ~c ", 500)},
		{"ticks", strings.Repeat("`", 2000) + "x" + strings.Repeat("`", 1999)},
		{"pipes", strings.Repeat("|a", 2000) + "\n" + strings.Repeat("|-", 2000)},
		{"entities", strings.Repeat("&", 2000) + "amp;"},
		{"parens", strings.Repeat("[x](", 500) + strings.Repeat("(", 500) + strings.Repeat(")", 500)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for _, stream := range []bool{false, true} {
				start := time.Now()
				blocks := parse(tc.src, stream)
				if elapsed := time.Since(start); elapsed > 500*time.Millisecond {
					t.Fatalf("%s (stream=%v) took %v", tc.name, stream, elapsed)
				}
				if len(blocks) == 0 && tc.src != "" {
					t.Fatalf("%s (stream=%v) returned 0 blocks", tc.name, stream)
				}
			}
		})
	}
}
