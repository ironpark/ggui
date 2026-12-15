package ggui

import (
	"fmt"
	"slices"

	"github.com/ironpark/ggui/internal/reactive"
)

// Diagnostic is a structured non-fatal runtime issue reported by the engine
// or widgets (for example duplicate keys in a virtualized list, cycle guards,
// or misplaced roles). Tests running under Probe capture diagnostics and fail
// on unexpected ones in strict mode; outside any diagnostic sink, each unique
// diagnostic is logged once via reactive.ReportOnce.
type Diagnostic struct {
	Kind    string
	Message string
	Origin  string
}

// String formats d for logs and test failure messages.
func (d Diagnostic) String() string {
	switch {
	case d.Kind != "" && d.Origin != "":
		return fmt.Sprintf("[%s] %s (%s)", d.Kind, d.Message, d.Origin)
	case d.Kind != "":
		return fmt.Sprintf("[%s] %s", d.Kind, d.Message)
	case d.Origin != "":
		return fmt.Sprintf("%s (%s)", d.Message, d.Origin)
	default:
		return d.Message
	}
}

// ReportDiagnostic records d on the active world's diagnostic sink when one is
// installed (such as a Probe), or falls back to logging once via
// reactive.ReportOnce when no sink is active.
func ReportDiagnostic(d Diagnostic) {
	if d.Origin == "" && reactive.Debug {
		d.Origin = reactive.Origin()
	}
	if w := boundWorld(); w != nil && w.recordDiagnostic(d) {
		return
	}
	key := "diag:" + d.Kind + ":" + d.Origin + ":" + d.Message
	reactive.ReportOnce(key, "ggui: diagnostic %s", d.String())
}

func (w *world) installDiagnosticSink() {
	w.diagMu.Lock()
	w.diagSink = true
	w.diagMu.Unlock()
}

func (w *world) recordDiagnostic(d Diagnostic) bool {
	w.diagMu.Lock()
	defer w.diagMu.Unlock()
	if !w.diagSink {
		return false
	}
	w.diags = append(w.diags, d)
	return true
}

func (w *world) diagnostics() []Diagnostic {
	w.diagMu.Lock()
	defer w.diagMu.Unlock()
	if len(w.diags) == 0 {
		return nil
	}
	return slices.Clone(w.diags)
}

func (w *world) clearDiagnostics() {
	w.diagMu.Lock()
	clear(w.diags)
	w.diags = w.diags[:0]
	w.diagMu.Unlock()
}
