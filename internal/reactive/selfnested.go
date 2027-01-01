package reactive

import "fmt"

// PanicSelfNested reports widget, made at origin if that is known, met again
// within its own measurement. A tree that holds itself has no size, and
// measuring on would overflow the stack, which ends the process with no word
// of the widget. A builder runs as its widget mounts, by when a variable the
// widget was assigned to holds the widget, and no longer what it held before.
func PanicSelfNested(widget any, origin string) {
	if origin != "" {
		origin = " made at " + origin
	}
	panic(fmt.Sprintf("ggui: %T%s contains itself; a builder that returns the variable its own widget is assigned to, "+
		"as in list = View(v, func(T) Widget { return list }), returns that widget: give the inner one a variable of its own", widget, origin))
}
