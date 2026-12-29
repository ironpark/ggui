//go:build !darwin || ios

package lookup

import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/widget"
)

// Watch is a no-op outside macOS.
func (t *Tracker) Watch() func() { return func() {} }

// Area returns area unchanged outside macOS.
func (t *Tracker) Area(area *widget.SelectionAreaWidget) ggui.Widget { return area }

// Field returns child unchanged outside macOS.
func (t *Tracker) Field(_ *widget.TextInputWidget, child ggui.Widget) ggui.Widget { return child }
