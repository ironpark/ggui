//go:build ggui_debug

package widget

import (
	"bytes"
	"log"
	"math"
	"strings"
	"testing"

	"github.com/ironpark/ggui"
)

func TestDebugReportsMisplacedFlexAndUnboundedScroll(t *testing.T) {
	var out bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&out)
	defer log.SetOutput(prev)

	// Valid usage must stay silent: bounded Row with Expanded, bounded Column with Expanded(Scroll), HugY(Scroll).
	valid := Column(
		Row(Expanded(EmptyBox().Size(10, 10))),
		Expanded(Scroll(EmptyBox().Size(50, 200))),
		HugY(Scroll(EmptyBox().Size(50, 20))),
	)
	pv := ggui.NewProbe(valid, ggui.Sz(200, 200))
	pv.Frame()
	pv.Close()
	if out.Len() != 0 {
		t.Fatalf("valid flex/scroll layout logged unexpected diagnostics:\n%s", out.String())
	}

	// Misplaced Flex inside Box panics immediately in Phase 2.
	func() {
		defer func() {
			r := recover()
			if r == nil || !strings.Contains(r.(string), "must be placed inside a Row or Column") {
				t.Fatalf("Box(Expanded(...)) panic = %v, want misplaced-flex panic", r)
			}
		}()
		pm := ggui.NewProbe(Box(Expanded(EmptyBox().Size(10, 10))), ggui.Sz(200, 200))
		defer pm.Close()
		pm.Frame()
	}()

	// Unbounded Column(Expanded) + nested unbounded Scroll inside Scroll log debug diagnostics.
	bad := Column(
		Expanded(Scroll(Column(
			Expanded(EmptyBox().Size(10, 10)),
			Scroll(EmptyBox().Size(50, 200)),
		))),
	)
	pb := ggui.NewProbe(bad, ggui.Sz(200, 200))
	pb.Frame()
	pb.Frame()
	pb.Close()

	logs := out.String()
	if n := strings.Count(logs, "Flex/Expanded/Spacer was laid out inside an unbounded Row or Column"); n != 1 {
		t.Fatalf("logged %d unbounded-flex diagnostics, want 1:\n%s", n, logs)
	}
	if !strings.Contains(logs, "received an unbounded constraint, such as inside a Scroll") {
		t.Fatalf("expected unbounded-constraint hint for Flex inside Scroll:\n%s", logs)
	}
	if n := strings.Count(logs, "vertical Scroll received an unbounded height constraint"); n != 1 {
		t.Fatalf("logged %d unbounded-scroll diagnostics, want 1:\n%s", n, logs)
	}
	if !strings.Contains(logs, "debug_test.go") {
		t.Fatalf("diagnostics did not name call site:\n%s", logs)
	}
}

func TestDebugReportsNaNWidgetMeasurements(t *testing.T) {
	var out bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&out)
	defer log.SetOutput(prev)

	nanChild := ggui.FromFuncs(
		func(ggui.Constraints, ggui.Env) ggui.Size { return ggui.Sz(10, math.NaN()) },
		func(*ggui.Canvas, ggui.Rect) {},
	)
	measureWidget(nanChild, ggui.Loose(ggui.Sz(50, ggui.Unbounded)), ggui.Env{})

	// Legal Unbounded (+Inf) must not warn; NaN size must warn.
	logs := out.String()
	if strings.Contains(logs, "received NaN constraints") {
		t.Fatalf("legal Unbounded (+Inf) triggered NaN constraints warning:\n%s", logs)
	}
	if !strings.Contains(logs, "returned NaN size") {
		t.Fatalf("expected NaN size diagnostic, got:\n%s", logs)
	}

	out.Reset()
	okChild := EmptyBox().Size(10, 10)
	measureWidget(okChild, ggui.Constraints{MaxW: math.NaN(), MaxH: 50}, ggui.Env{})
	if !strings.Contains(out.String(), "received NaN constraints") {
		t.Fatalf("expected NaN constraints diagnostic, got:\n%s", out.String())
	}
}
