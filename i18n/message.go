package i18n

import (
	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/property"
)

// Message is text to be translated when it is read: a sentence with its
// arguments, a plural, or a date, a number or a size to be written the
// way a language writes it. T, N, NOf, Since, SinceOf, Bytes, BytesOf,
// Number, NumberOf, Date and DateOf make one.
//
// A Message is a ggui.Source[string] backed by ggui.NewLift. Reading it
// through ggui.Read.Get, ggui.FormatEnv or widget.Textf translates it in
// r.Env() directly without consulting ggui.CurrentEnv; calling Get reads
// ggui.CurrentEnv. So it goes wherever a source or reader does, and a widget
// showing it follows the language without being rebuilt:
//
//	widget.TextOf(i18n.T("New sandbox"))
//	widget.Textf("%s", i18n.T("Delete %s", name))
//	button.BindName(i18n.T("Delete %s", name))
//
// Messages without arguments compare equal with == when their text and context
// are, so a rebuilt tree handing a widget the same one again changes nothing.
// Use Equal to compare Messages that carry arguments.
type Message struct {
	ggui.Lifted[string, msgData]
	data msgData
}

var _ ggui.Source[string] = Message{}

type msgData struct {
	kind  kind
	key   string // the source sentence; a plural's singular
	other string // a plural's plural
	ctx   string
	n     int
	args  *[]any // nil when there are none, keeping msgData comparable
}

var msgEval = ggui.NewLift(func(r ggui.Read, data msgData) string {
	return Of(r.Env()).messageIn(r, data)
})

func newMessage(d msgData) Message {
	return Message{Lifted: msgEval.Bind(d), data: d}
}

func (m Message) isZero() bool {
	return m.Lifted == (ggui.Lifted[string, msgData]{})
}

// kind is what a Message holds.
type kind uint8

const (
	kindText kind = iota
	kindPlural
	kindPluralOf
	kindSince
	kindSinceOf
	kindBytes
	kindBytesOf
	kindNumber
	kindNumberOf
	kindDate
	kindDateOf
)

// T returns the message key formatted with args: key is the sentence in
// the source language, which a catalog translates, and a fmt format the
// args fill in. An argument that is itself a Message, or any
// ggui.Readable[string], is resolved as the message is, in the same
// language; one that is a ggui.Source, as a
// *ggui.StateValue has, is read. A message with no arguments is shown as
// written, so a % in it is written once.
//
//	i18n.T("New sandbox")
//	i18n.T("Delete %s?", name)            // name a string or a reader
//	i18n.T("Moved to %s", i18n.T("Trash"))
func T(key string, args ...any) Message {
	ggui.ValidateFormatArgs("i18n.T", args)
	return newMessage(msgData{kind: kindText, key: key, args: argsOf(args)})
}

// N returns a plural message: one is the source sentence for a count of
// one, other for any other count, and a catalog translates them into the
// forms of its language under one's key. n is the count, which picks the
// form, and the first argument, so the sentences start with it; args
// follow.
//
//	i18n.N(len(files), "%d file selected", "%d files selected")
//	i18n.N(n, "%d sandbox in %s", "%d sandboxes in %s", project)
func N(n int, one, other string, args ...any) Message {
	ggui.ValidateFormatArgs("i18n.N", args)
	return newMessage(msgData{kind: kindPlural, key: one, other: other, n: n, args: argsOf(args)})
}

// NOf returns a reactive plural message whose count is read from n on each
// evaluation. It panics if n is nil or invalid.
func NOf(n ggui.Source[int], one, other string, args ...any) Message {
	requireSource(n, "i18n.NOf")
	ggui.ValidateFormatArgs("i18n.NOf", args)
	all := make([]any, 1+len(args))
	all[0] = n
	copy(all[1:], args)
	return newMessage(msgData{kind: kindPluralOf, key: one, other: other, args: &all})
}

func requireSource(src any, name string) {
	property.Require(src, name)
	ggui.ValidateFormatArgs(name, []any{src})
}

// argsOf keeps a copy of args, or nil when there are none.
func argsOf(args []any) *[]any {
	if len(args) == 0 {
		return nil
	}
	a := append([]any(nil), args...)
	return &a
}

// arguments returns d's arguments.
func (d msgData) arguments() []any {
	if d.args == nil {
		return nil
	}
	return *d.args
}

// value returns the one value a format Message holds.
func (d msgData) value() any { return (*d.args)[0] }

// Context returns m distinguished by ctx from another message of the same
// source text that a language translates differently: "Open" the verb on
// a button and "Open" the state of an issue. A catalog translates it under
// the key "Open [verb]", and falls back to "Open".
//
//	i18n.T("Open").Context("verb")
func (m Message) Context(ctx string) Message {
	d := m.data
	d.ctx = ctx
	return newMessage(d)
}

// Equal reports whether m and other have the same kind, keys, context, count,
// and element-wise equal arguments.
func (m Message) Equal(other Message) bool {
	if m.isZero() != other.isZero() {
		return false
	}
	a, b := m.data, other.data
	if a.kind != b.kind || a.key != b.key || a.other != b.other || a.ctx != b.ctx || a.n != b.n {
		return false
	}
	argsA, argsB := a.arguments(), b.arguments()
	if len(argsA) != len(argsB) {
		return false
	}
	for i := range argsA {
		if !equalArg(argsA[i], argsB[i]) {
			return false
		}
	}
	return true
}

func equalArg(a, b any) bool {
	switch x := a.(type) {
	case Message:
		y, ok := b.(Message)
		return ok && x.Equal(y)
	case timeArg:
		y, ok := b.(timeArg)
		return ok && x.style == y.style && x.t.Equal(y.t)
	case dateSourceArg:
		y, ok := b.(dateSourceArg)
		return ok && x.style == y.style && property.Same(x.t, y.t)
	case numSource:
		y, ok := b.(numSource)
		return ok && property.Same(x.rawSource(), y.rawSource())
	}
	if _, ok := a.(reactive.AnyReader); ok {
		return property.Same(a, b)
	}
	if _, ok := a.(ggui.Readable[string]); ok {
		return property.Same(a, b)
	}
	return property.Equal(a, b)
}

// In returns m translated by the Localizer of env, for a widget of your
// own reading it in Layout with the Env it was given.
func (m Message) In(env ggui.Env) string {
	if m.isZero() {
		return ""
	}
	return ggui.FormatEnv(env, "%s", []any{m})
}

// String returns m in the source language, as written in the code.
func (m Message) String() string { return source.message(m) }
