package theme

import (
	"image/color"

	"github.com/ironpark/ggui/syntax"
)

var (
	_ syntax.Palette = Theme{}
	_ syntax.Palette = (*Theme)(nil)
)

// SyntaxColor maps a semantic syntax token to a high-contrast color suited to
// t's light or dark background. TokenPlain returns nil so callers fall back to
// their base code ink.
func (t Theme) SyntaxColor(tok syntax.Token) color.Color {
	if tok == syntax.TokenPlain {
		return nil
	}
	if isDark(t.Bg) {
		return darkSyntaxColor(t, tok)
	}
	return lightSyntaxColor(t, tok)
}

func lightSyntaxColor(t Theme, tok syntax.Token) color.Color {
	switch tok {
	case syntax.TokenComment:
		return t.MutedFg
	case syntax.TokenKeyword:
		return color.RGBA{R: 0x89, G: 0x30, B: 0xa8, A: 0xff}
	case syntax.TokenOperator:
		return color.RGBA{R: 0x05, G: 0x50, B: 0xae, A: 0xff}
	case syntax.TokenPunctuation:
		return t.MutedFg
	case syntax.TokenString:
		return color.RGBA{R: 0x11, G: 0x63, B: 0x29, A: 0xff}
	case syntax.TokenStringEscape:
		return color.RGBA{R: 0x95, G: 0x38, B: 0x00, A: 0xff}
	case syntax.TokenNumber, syntax.TokenConstant:
		return color.RGBA{R: 0x95, G: 0x38, B: 0x00, A: 0xff}
	case syntax.TokenType:
		return color.RGBA{R: 0x0a, G: 0x5f, B: 0x73, A: 0xff}
	case syntax.TokenFunction, syntax.TokenMethod:
		return color.RGBA{R: 0x09, G: 0x50, B: 0xae, A: 0xff}
	case syntax.TokenProperty, syntax.TokenAttribute:
		return color.RGBA{R: 0x05, G: 0x50, B: 0xae, A: 0xff}
	case syntax.TokenVariable:
		return t.Fg
	case syntax.TokenParameter:
		return color.RGBA{R: 0x95, G: 0x38, B: 0x00, A: 0xff}
	case syntax.TokenTag:
		return color.RGBA{R: 0x11, G: 0x63, B: 0x29, A: 0xff}
	case syntax.TokenNamespace:
		return color.RGBA{R: 0x66, G: 0x39, B: 0xba, A: 0xff}
	case syntax.TokenDiffAdd:
		return color.RGBA{R: 0x11, G: 0x63, B: 0x29, A: 0xff}
	case syntax.TokenDiffDelete:
		return color.RGBA{R: 0xcf, G: 0x22, B: 0x2e, A: 0xff}
	case syntax.TokenHeading:
		return color.RGBA{R: 0x05, G: 0x50, B: 0xae, A: 0xff}
	case syntax.TokenEmphasis:
		return color.RGBA{R: 0x89, G: 0x30, B: 0xa8, A: 0xff}
	case syntax.TokenStrong:
		return color.RGBA{R: 0x95, G: 0x38, B: 0x00, A: 0xff}
	case syntax.TokenLink:
		return color.RGBA{R: 0x09, G: 0x69, B: 0xda, A: 0xff}
	case syntax.TokenCode:
		return color.RGBA{R: 0x11, G: 0x63, B: 0x29, A: 0xff}
	default:
		return nil
	}
}

func darkSyntaxColor(t Theme, tok syntax.Token) color.Color {
	switch tok {
	case syntax.TokenComment:
		return t.MutedFg
	case syntax.TokenKeyword:
		return color.RGBA{R: 0xc6, G: 0x78, B: 0xdd, A: 0xff}
	case syntax.TokenOperator:
		return color.RGBA{R: 0x79, G: 0xc0, B: 0xff, A: 0xff}
	case syntax.TokenPunctuation:
		return t.MutedFg
	case syntax.TokenString:
		return color.RGBA{R: 0x98, G: 0xc3, B: 0x79, A: 0xff}
	case syntax.TokenStringEscape:
		return color.RGBA{R: 0x56, G: 0xb6, B: 0xc2, A: 0xff}
	case syntax.TokenNumber, syntax.TokenConstant:
		return color.RGBA{R: 0xd1, G: 0x9a, B: 0x66, A: 0xff}
	case syntax.TokenType:
		return color.RGBA{R: 0xe5, G: 0xc0, B: 0x7b, A: 0xff}
	case syntax.TokenFunction, syntax.TokenMethod:
		return color.RGBA{R: 0x61, G: 0xaf, B: 0xef, A: 0xff}
	case syntax.TokenProperty, syntax.TokenAttribute:
		return color.RGBA{R: 0xe0, G: 0x6c, B: 0x75, A: 0xff}
	case syntax.TokenVariable:
		return t.Fg
	case syntax.TokenParameter:
		return color.RGBA{R: 0xd1, G: 0x9a, B: 0x66, A: 0xff}
	case syntax.TokenTag:
		return color.RGBA{R: 0xe0, G: 0x6c, B: 0x75, A: 0xff}
	case syntax.TokenNamespace:
		return color.RGBA{R: 0xe5, G: 0xc0, B: 0x7b, A: 0xff}
	case syntax.TokenDiffAdd:
		return color.RGBA{R: 0x7e, G: 0xe7, B: 0x87, A: 0xff}
	case syntax.TokenDiffDelete:
		return color.RGBA{R: 0xff, G: 0x7b, B: 0x72, A: 0xff}
	case syntax.TokenHeading:
		return color.RGBA{R: 0x79, G: 0xc0, B: 0xff, A: 0xff}
	case syntax.TokenEmphasis:
		return color.RGBA{R: 0xc6, G: 0x78, B: 0xdd, A: 0xff}
	case syntax.TokenStrong:
		return color.RGBA{R: 0xd1, G: 0x9a, B: 0x66, A: 0xff}
	case syntax.TokenLink:
		return color.RGBA{R: 0x58, G: 0xa6, B: 0xff, A: 0xff}
	case syntax.TokenCode:
		return color.RGBA{R: 0x98, G: 0xc3, B: 0x79, A: 0xff}
	default:
		return nil
	}
}
