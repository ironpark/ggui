//go:build darwin && !ios

package lookup

import (
	"math"
	"runtime"
	"testing"

	"github.com/ebitengine/purego/objc"
)

func TestTheLookedUpWordIsAsWideAsThePaintedOne(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	pool := objc.ID(objc.GetClass("NSAutoreleasePool")).Send(objc.RegisterName("new"))
	defer pool.Send(objc.RegisterName("drain"))
	for _, word := range []string{"ephemeral", "naïve", "단어", "كلمة"} {
		for _, want := range []float64{20, 62, 300} {
			if _, got := styledWord(word, fittingSize(word, want)); math.Abs(got-want) > 0.5 {
				t.Errorf("%q asked to be %v wide is %v", word, want, got)
			}
		}
	}
	view := objc.GetClass("NSView")
	if !objc.Send[bool](objc.ID(view), objc.RegisterName("instancesRespondToSelector:"), objc.RegisterName("showDefinitionForAttributedString:atPoint:")) {
		t.Error("a view cannot show a definition")
	}
}
