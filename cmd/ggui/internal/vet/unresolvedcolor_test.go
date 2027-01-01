package vet

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUnresolvedColor(t *testing.T) {
	t.Parallel()
	const src = `package app
import (
	"image/color"
	g "github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui/theme"
)
type Token = theme.Color
type Style = g.TextStyle
type Other struct{}
func (Other) FillRect(int, color.Color) {}
func (Other) Bg(color.Color) {}
func draw(dst *g.Canvas, env g.Env, token g.EnvColor, plain color.Color) {
	dst.FillRect(0, theme.Primary) // want
	var alias Token = theme.Primary
	dst.StrokeRect(0, alias) // want
	dst.StrokeLine(0, (color.Color(alias))) // want
	dst.FillCircle(0, g.EnvColor(alias)) // want
	dst.StrokeCircle(0, token) // want
	dst.StrokeRounded(0, &alias) // want
	dst.FillRounded(0, color.Color(g.EnvColor(alias))) // want
	(*g.Canvas).FillPath(dst, 0, alias) // want
	dst.StrokePath(0, theme.Primary) // want
	dst.DrawText("x", theme.Primary) // want
	dst.DrawTextStyle("x", g.TextStyle{Size: 12, Color: theme.Primary}) // want
	dst.DrawTextCells("x", Style{Color: color.Color(alias)}) // want
	dst.DrawTextStyle("x", Style{12, token}) // want
	dst.FillPathGradient(0, token, theme.Primary) // want want

	dst.FillRect(0, g.ResolveColor(theme.Primary, env))
	dst.FillRect(0, color.Color(g.ResolveColor(alias, env)))
	dst.FillRect(0, plain)
	dst.FillRect(0, color.Black)
	dst.DrawTextStyle("x", Style{Color: g.ResolveColor(alias, env)})
	dst.DrawTextStyle("x", Style{Size: 14})
	Other{}.Bg(theme.Primary)
	Other{}.FillRect(0, theme.Primary)
	env.WithText(g.TextStyle{Color: theme.Primary})
	dst.FillRect(0, missing.Token)
	unknown.FillRect(0, theme.Primary)
}
`
	root := t.TempDir()
	for file, body := range map[string]string{
		"go.mod": "module github.com/ironpark/ggui\n\ngo 1.24\n",
		"ggui.go": `package ggui
import "image/color"
type Env struct{}
type EnvColor interface { color.Color; Resolve(Env) color.Color }
type TextStyle struct { Size int; Color color.Color }
func (Env) WithText(TextStyle) {}
func ResolveColor(c color.Color, env Env) color.Color { return c }
type Canvas struct{}
func (*Canvas) FillRect(int, color.Color) {}
func (*Canvas) StrokeRect(int, color.Color) {}
func (*Canvas) StrokeLine(int, color.Color) {}
func (*Canvas) FillCircle(int, color.Color) {}
func (*Canvas) StrokeCircle(int, color.Color) {}
func (*Canvas) StrokeRounded(int, color.Color) {}
func (*Canvas) FillRounded(int, color.Color) {}
func (*Canvas) FillPath(int, color.Color) {}
func (*Canvas) StrokePath(int, color.Color) {}
func (*Canvas) FillPathGradient(int, color.Color, color.Color) {}
func (*Canvas) DrawText(string, color.Color) {}
func (*Canvas) DrawTextStyle(string, TextStyle) {}
func (*Canvas) DrawTextCells(string, TextStyle) {}
`,
		"ui/theme/theme.go": `package theme
import (
	"image/color"
	"github.com/ironpark/ggui"
)
type Color struct{ color.NRGBA }
func (Color) Resolve(ggui.Env) color.Color { return color.Black }
var Primary Color
`,
		"app/draw.go": src,
	} {
		path := filepath.Join(root, file)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	ds, err := AnalyzePaths([]string{filepath.Join(root, "app")}, Options{})
	if err != nil {
		t.Fatal(err)
	}
	counts := make(map[int]int)
	for _, d := range ds {
		if d.Check != "unresolvedcolor" || !strings.Contains(d.Msg, "ggui.ResolveColor") {
			t.Errorf("unexpected diagnostic %v", d)
		}
		counts[d.Pos.Line]++
	}
	for i, line := range strings.Split(src, "\n") {
		if got, want := counts[i+1], strings.Count(line, "want"); got != want {
			t.Errorf("line %d: got %d diagnostics, want %d for %s", i+1, got, want, line)
		}
	}
}

func TestUnresolvedColorWithoutTypes(t *testing.T) {
	t.Parallel()
	const src = `package app
import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui/theme"
)
func draw(dst *ggui.Canvas) {
	dst.FillRect(rect, theme.Primary)
	dst.DrawTextStyle("x", ggui.TextStyle{Color: theme.Primary}, pt)
}
`
	if ds := filterCheck(checkSrc(t, src), "unresolvedcolor"); len(ds) != 0 {
		t.Fatalf("diagnostics without type information: %v", ds)
	}
}
