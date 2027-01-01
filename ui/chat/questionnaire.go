package chat

import (
	"fmt"
	"image/color"
	"slices"
	"strings"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/property"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/ui/icons"
	"github.com/ironpark/ggui/ui/internal/controlkit"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

// QuestionAnswer distinguishes unanswered, explicitly skipped and answered
// questions. Values are choice keys; Text is a freeform answer.
type QuestionAnswer struct {
	Values  []string
	Text    string
	Skipped bool
}
type QuestionAnswers map[string]QuestionAnswer
type QuestionOption struct {
	Value, Label, Description string
	Disabled                  bool
}

// NewQuestionOption constructs a choice entry with the given value and label.
func NewQuestionOption(value, label string) QuestionOption {
	return QuestionOption{Value: value, Label: label}
}

// WithDescription returns a copy of o with Description set.
func (o QuestionOption) WithDescription(description string) QuestionOption {
	o.Description = description
	return o
}

// WithDisabled returns a copy of o with Disabled set.
func (o QuestionOption) WithDisabled(disabled bool) QuestionOption {
	o.Disabled = disabled
	return o
}

// Question defines an ordered step. Optional steps still need an answer or an
// explicit Skip before advancing. Disabled steps and choices never serialize.
type Question struct {
	Name, Title, Description     string
	Choices                      []QuestionOption
	Required, Multiple, Disabled bool
	InputLabel, Placeholder      string
	Validate                     func(QuestionAnswer) string
}

// NewQuestion constructs a question step with the given stable name and title.
func NewQuestion(name, title string) Question {
	return Question{Name: name, Title: title}
}

// WithDescription returns a copy of q with Description set.
func (q Question) WithDescription(description string) Question {
	q.Description = description
	return q
}

// WithChoices returns a copy of q with Choices replaced by a clone of choices.
func (q Question) WithChoices(choices ...QuestionOption) Question {
	q.Choices = slices.Clone(choices)
	return q
}

// WithRequired returns a copy of q with Required set.
func (q Question) WithRequired(required bool) Question {
	q.Required = required
	return q
}

// WithMultiple returns a copy of q with Multiple set.
func (q Question) WithMultiple(multiple bool) Question {
	q.Multiple = multiple
	return q
}

// WithDisabled returns a copy of q with Disabled set.
func (q Question) WithDisabled(disabled bool) Question {
	q.Disabled = disabled
	return q
}

// WithInput returns a copy of q with freeform InputLabel and Placeholder set.
func (q Question) WithInput(label, placeholder string) Question {
	q.InputLabel = label
	q.Placeholder = placeholder
	return q
}

// WithValidate returns a copy of q with Validate set.
func (q Question) WithValidate(fn func(QuestionAnswer) string) Question {
	q.Validate = fn
	return q
}

type QuestionStatus string

const (
	QuestionUnanswered QuestionStatus = "unanswered"
	QuestionAnswered   QuestionStatus = "answered"
	QuestionSkipped    QuestionStatus = "skipped"
)

type QuestionnaireShortcuts string

const (
	QuestionLetters QuestionnaireShortcuts = "letters"
	QuestionNumbers QuestionnaireShortcuts = "numbers"
)

// QuestionnaireWidget owns navigation and validation around caller-bound
// answers. Keep the widget alive to preserve local errors and reset defaults.
// It composes inside cards, dialogs or sheets and performs no submission I/O.
type QuestionnaireWidget struct {
	widgetseal.Impl
	props          property.Owner
	inter          ggui.Interactive
	answers        ggui.Binding[QuestionAnswers]
	initial        QuestionAnswers
	items          []Question
	active         ggui.Binding[string]
	localActive    *ggui.StateValue[string]
	initialItem    string
	revision       *ggui.StateValue[int]
	errors         map[string]string
	externalErrors map[string]string
	view           ggui.Widget
	choices        []*questionChoice
	input          *ui.TextFieldWidget
	inputItem      string
	rtl            bool
	pendingFocus   bool
	focusChoice    int
	shortcuts      QuestionnaireShortcuts
	submitLabel    string      // as SubmitLabel set it; empty is the Strings' Submit
	words          *ui.Strings // the Strings of the last layout
	onSubmit       func(QuestionAnswers)
	onItem         func(string)
	onStatus       func(string, QuestionStatus)
}

func Questionnaire(answers ggui.Binding[QuestionAnswers], items ...Question) *QuestionnaireWidget {
	property.Require(answers, "chat.Questionnaire")
	q := &QuestionnaireWidget{answers: answers, initial: cloneAnswers(reactive.Peek(answers)), revision: ggui.State(0), errors: map[string]string{}, externalErrors: map[string]string{}, focusChoice: -1}
	q.inter.Role = ggui.RoleGroup
	q.inter.AutoKey()
	q.localActive = ggui.State("")
	q.active = q.localActive
	q.Items(items...)
	q.view = ggui.Reactive(q.build)
	return q
}
func cloneAnswers(src QuestionAnswers) QuestionAnswers {
	dst := QuestionAnswers{}
	for k, v := range src {
		v.Values = slices.Clone(v.Values)
		dst[k] = v
	}
	return dst
}

// Key assigns this control an input identity. Configure it before mount.
func (q *QuestionnaireWidget) Key(k any) *QuestionnaireWidget { q.inter.SetKey(k); return q }

// HitID implements ggui.Identified.
func (q *QuestionnaireWidget) HitID() any { return q.inter.HitID() }

// Adopt implements ggui.Adopter.
func (q *QuestionnaireWidget) Adopt(prev any) {
	if p, ok := prev.(*QuestionnaireWidget); ok {
		q.inter.Adopt(&p.inter)
		return
	}
	q.inter.Adopt(prev)
}

func (q *QuestionnaireWidget) Name(s string) *QuestionnaireWidget { q.inter.SetName(s); return q }

// BindName follows a non-nil accessible-name reader.
func (q *QuestionnaireWidget) BindName(r ggui.Readable[string]) *QuestionnaireWidget {
	q.inter.BindName(r)
	return q
}

// BindActive binds navigation to a stable question name for resume and host control.
func (q *QuestionnaireWidget) BindActive(v ggui.Binding[string]) *QuestionnaireWidget {
	property.Require(v, "BindActive")
	if property.Same(q.active, v) {
		return q
	}
	q.active = v
	q.initialItem = reactive.Peek(v)
	q.changed()
	return q
}
func (q *QuestionnaireWidget) Shortcuts(s QuestionnaireShortcuts) *QuestionnaireWidget {
	if property.Equal(q.shortcuts, s) {
		return q
	}
	defer property.Watch(&q.props, &q.shortcuts)()
	q.shortcuts = s
	q.changed()
	return q
}
func (q *QuestionnaireWidget) SubmitLabel(s string) *QuestionnaireWidget {
	if q.submitLabel == s {
		return q
	}
	defer property.Watch(&q.props, &q.submitLabel)()
	q.submitLabel = s
	q.changed()
	return q
}
func (q *QuestionnaireWidget) OnSubmit(fn func(QuestionAnswers)) *QuestionnaireWidget {
	q.onSubmit = fn
	return q
}
func (q *QuestionnaireWidget) OnItemChange(fn func(string)) *QuestionnaireWidget {
	q.onItem = fn
	return q
}
func (q *QuestionnaireWidget) OnStatusChange(fn func(string, QuestionStatus)) *QuestionnaireWidget {
	q.onStatus = fn
	return q
}

// Items replaces conditional steps and returns the questionnaire for chaining.
// Answers remain stored, but disabled or removed steps are excluded from
// validation, progress and submitted answers.
func (q *QuestionnaireWidget) Items(items ...Question) *QuestionnaireWidget {
	seen := map[string]bool{}
	for _, item := range items {
		if item.Name == "" || seen[item.Name] {
			panic("chat.Questionnaire: question names must be nonempty and unique")
		}
		seen[item.Name] = true
		values := map[string]bool{}
		for _, choice := range item.Choices {
			if choice.Value == "" || values[choice.Value] {
				panic("chat.Questionnaire: choice values must be nonempty and unique")
			}
			values[choice.Value] = true
		}
	}
	q.items = slices.Clone(items)
	for i := range q.items {
		q.items[i].Choices = slices.Clone(q.items[i].Choices)
	}
	if q.localActive != nil && q.active == q.localActive && reactive.Peek(q.localActive) == "" {
		for _, item := range q.items {
			if !item.Disabled {
				reactive.Set(q.localActive, item.Name)
				q.initialItem = item.Name
				break
			}
		}
	}
	q.changed()
	return q
}

// SetItems replaces conditional steps. It is an alias for Items.
func (q *QuestionnaireWidget) SetItems(items ...Question) *QuestionnaireWidget {
	return q.Items(items...)
}
func (q *QuestionnaireWidget) changed() {
	if q.revision != nil {
		reactive.Add(q.revision, 1)
	}
}
func (q *QuestionnaireWidget) enabled() []int {
	out := []int{}
	for i, item := range q.items {
		if !item.Disabled {
			out = append(out, i)
		}
	}
	return out
}
func (q *QuestionnaireWidget) current() int {
	if q.active == nil {
		return -1
	}
	name := reactive.Peek(q.active)
	first := -1
	for i, item := range q.items {
		if !item.Disabled {
			if first < 0 {
				first = i
			}
			if item.Name == name {
				return i
			}
		}
	}
	return first
}
func (q *QuestionnaireWidget) answer(item Question) QuestionAnswer {
	a := reactive.Peek(q.answers)[item.Name]

	selected := a.Values
	a.Values = nil
	for _, choice := range item.Choices {
		if !choice.Disabled && slices.Contains(selected, choice.Value) {
			a.Values = append(a.Values, choice.Value)
		}
	}

	if !item.Multiple && len(a.Values) > 1 {
		a.Values = a.Values[:1]
	}
	if item.InputLabel == "" {
		a.Text = ""
	}
	if item.Required {
		a.Skipped = false
	}
	return a
}
func status(a QuestionAnswer) QuestionStatus {
	if len(a.Values) > 0 || strings.TrimSpace(a.Text) != "" {
		return QuestionAnswered
	}
	if a.Skipped {
		return QuestionSkipped
	}
	return QuestionUnanswered
}
func (q *QuestionnaireWidget) Status(name string) QuestionStatus {
	for _, item := range q.items {
		if item.Name == name {
			return status(q.answer(item))
		}
	}
	return QuestionUnanswered
}
func (q *QuestionnaireWidget) store(item Question, a QuestionAnswer) {
	before := q.Status(item.Name)
	all := cloneAnswers(reactive.Peek(q.answers))
	all[item.Name] = a
	reactive.Set(q.answers, all)
	hadErr := q.errors[item.Name] != "" || q.externalErrors[item.Name] != ""
	delete(q.errors, item.Name)
	delete(q.externalErrors, item.Name)
	// Only rebuild the step tree when clearing a displayed error banner; normal
	// answer edits flow reactively to choices and the text field without teardown.
	if hadErr {
		q.changed()
	}
	if after := q.Status(item.Name); before != after && q.onStatus != nil {
		q.onStatus(item.Name, after)
	}
}
func (q *QuestionnaireWidget) selectChoice(index int) {
	i := q.current()
	if i < 0 {
		return
	}
	item := q.items[i]
	if index < 0 || index >= len(item.Choices) || item.Choices[index].Disabled {
		return
	}
	a := q.answer(item)
	value := item.Choices[index].Value
	if item.Multiple {
		if slices.Contains(a.Values, value) {
			a.Values = slices.DeleteFunc(a.Values, func(v string) bool { return v == value })
		} else {
			a.Values = append(a.Values, value)
		}
	} else {
		a.Values = []string{value}
		a.Text = ""
	}
	a.Skipped = false
	q.store(item, a)
}
func (q *QuestionnaireWidget) move(i int) {
	if i < 0 || i >= len(q.items) || q.items[i].Disabled {
		return
	}
	name := q.items[i].Name
	if name != reactive.Peek(q.active) {
		reactive.Set(q.active, name)
		if q.onItem != nil {
			q.onItem(name)
		}
	}
	q.pendingFocus = true
	q.focusChoice = -1
	q.changed()
}
func (q *QuestionnaireWidget) validate(i int) bool {
	item := q.items[i]
	a := q.answer(item)
	err := q.externalErrors[item.Name]
	if status(a) == QuestionUnanswered {
		err = unansweredError
	}
	if err == "" && item.Validate != nil {
		err = item.Validate(a)
	}
	if err != "" {
		q.errors[item.Name] = err
		q.move(i)
		return false
	}
	delete(q.errors, item.Name)
	return true
}
func (q *QuestionnaireWidget) Previous() {
	i := q.current()
	for j := i - 1; j >= 0; j-- {
		if !q.items[j].Disabled {
			q.move(j)
			return
		}
	}
}

// Next validates the active step. On the final step it validates all enabled
// steps before invoking OnSubmit, returning to the first invalid one if needed.
func (q *QuestionnaireWidget) Next() bool {
	i := q.current()
	if i < 0 || !q.validate(i) {
		return false
	}
	for j := i + 1; j < len(q.items); j++ {
		if !q.items[j].Disabled {
			q.move(j)
			return true
		}
	}
	return q.Submit()
}
func (q *QuestionnaireWidget) Skip() bool {
	i := q.current()
	if i < 0 || q.items[i].Required {
		return false
	}
	q.store(q.items[i], QuestionAnswer{Skipped: true})
	return q.Next()
}
func (q *QuestionnaireWidget) Submit() bool {
	enabled := q.enabled()
	if len(enabled) == 0 {
		return false
	}
	out := QuestionAnswers{}
	for _, i := range enabled {
		if !q.validate(i) {
			return false
		}
		a := q.answer(q.items[i])
		if !a.Skipped {
			out[q.items[i].Name] = a
		}
	}
	if q.onSubmit != nil {
		q.onSubmit(cloneAnswers(out))
	}
	return true
}
func (q *QuestionnaireWidget) Reset() {
	reactive.Set(q.answers, cloneAnswers(q.initial))
	clear(q.errors)
	clear(q.externalErrors)
	reactive.Set(q.active, q.initialItem)
	q.pendingFocus = true
	q.changed()
}

// SetError supports a host/schema validation error and returns to its step.
func (q *QuestionnaireWidget) SetError(name, message string) *QuestionnaireWidget {
	q.errors[name] = message
	q.externalErrors[name] = message
	for i, item := range q.items {
		if item.Name == name {
			q.move(i)
			return q
		}
	}
	q.changed()
	return q
}

// Error returns the message the question named name shows, or "" for none.
func (q *QuestionnaireWidget) Error(name string) string {
	return q.errorText(name, q.words.OrDefault())
}

// unansweredError is what errors holds for a question left unanswered,
// which no message can be: what it says is worded in the Strings where it
// is shown, and so follows them.
const unansweredError = "\x00unanswered"

// errorText is the message of the question named name in words.
func (q *QuestionnaireWidget) errorText(name string, words *ui.Strings) string {
	err := q.errors[name]
	if err != unansweredError {
		return err
	}
	for _, item := range q.items {
		if item.Name == name && item.Required {
			return words.AnswerRequired
		}
	}
	return words.AnswerOrSkip
}
func (q *QuestionnaireWidget) Progress() (current, total int) {
	indices := q.enabled()
	return slices.Index(indices, q.current()) + 1, len(indices)
}

// questionEmpty shows a localized ui.EmptyState when no questions are enabled,
// rebuilding the EmptyWidget only when the Strings' no-questions words change.
type questionEmpty struct {
	widgetseal.Impl
	title, detail string
	empty         *ui.EmptyWidget
}

func (e *questionEmpty) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	s := ui.StringsOf(env)
	if e.empty == nil || e.title != s.NoQuestions || e.detail != s.NoQuestionsDetail {
		e.title, e.detail = s.NoQuestions, s.NoQuestionsDetail
		e.empty = ui.EmptyState(e.title, e.detail)
	}
	return e.empty.Layout(c, env)
}

func (e *questionEmpty) Paint(dst *ggui.Canvas, r ggui.Rect) {
	if e.empty != nil {
		dst.Paint(e.empty, r)
	}
}

func (q *QuestionnaireWidget) build() ggui.Widget {
	reactive.Get(q.revision)
	reactive.Get(q.active)
	q.choices = nil
	q.input = nil
	q.inputItem = ""
	i := q.current()
	if i < 0 {
		return &questionEmpty{}
	}
	item := q.items[i]
	current, total := q.Progress()
	// The title in the heading style, the description at the text size in
	// the muted color, and the progress a medium-weight caption.
	heading := []ggui.Widget{ui.Heading(item.Title)}
	if item.Description != "" {
		heading = append(heading, widget.Text(item.Description).Color(theme.MutedFg))
	}
	// shadcn's Questionnaire is flex-col gap-4 around the progress, the
	// item and the actions, and its item a fieldset, flex-col gap-4 too,
	// whose title is the legend: a legend stands outside the flex box, so
	// the description follows it with no gap, and without one the title's
	// mb-4 is the gap to the choices. One gap between every part here is
	// the same thing.
	// The words are put on the parts at layout, in the Strings the
	// questionnaire is laid out under: see the localize below.
	progress := ui.Caption("").Weight(ggui.WeightMedium)
	body := []ggui.Widget{
		&questionProgress{Widget: progress, current: current, total: total},
		widget.Column(heading...).Gap(0).Align(widget.AlignStretch),
	}
	rows := q.choiceRows(item)
	if item.InputLabel != "" {
		rows = append(rows, q.answerInput(item))
	}
	body = append(body, widget.Column(rows...).Gap(8).Align(widget.AlignStretch))
	var message *widget.TextWidget
	if q.errors[item.Name] != "" {
		// The error's mt-2, beside the gap.
		message = widget.Text("")
		body = append(body, widget.Box(&questionError{message}).Pad(8, 0, 0, 0))
	}
	var previous, skip *questionButton
	actions := []ggui.Widget{}
	if current > 1 {
		previous = q.button(q.Previous, true)
		actions = append(actions, previous)
	}
	if !item.Required {
		skip = q.button(func() { q.Skip() }, true)
		actions = append(actions, skip)
	}
	next := q.button(func() { q.Next() }, false)
	actions = append(actions, next)
	body = append(body, &questionActions{children: actions, previous: current > 1})
	return localize(&questionStack{widget.Column(body...).Align(widget.AlignStretch)}, func(s *ui.Strings) {
		progress.Content(fmt.Sprintf(s.QuestionFormat, current, total))
		if message != nil {
			message.Content(q.errorText(item.Name, s))
		}
		if previous != nil {
			previous.Relabel(s.Previous)
		}
		if skip != nil {
			skip.Relabel(s.Skip)
		}
		next.Relabel(pick(current == total, pick(q.submitLabel != "", q.submitLabel, s.Submit), s.Next))
	})
}

// choiceRows makes item's choices and keeps them for focus. Each enabled
// choice takes the next letter or number the shortcuts setting gives.
func (q *QuestionnaireWidget) choiceRows(item Question) []ggui.Widget {
	rows := []ggui.Widget{}
	shortcut := 0
	for ci, choice := range item.Choices {
		c := &questionChoice{q: q, item: item, option: choice, index: ci}
		c.Role = pick(item.Multiple, ggui.RoleCheckbox, ggui.RoleRadio)
		c.SetName(choice.Label)
		c.SetInert(choice.Disabled)
		if !choice.Disabled {
			if q.shortcuts == QuestionLetters && shortcut < 26 {
				c.shortcut = string(rune('A' + shortcut))
			}
			if q.shortcuts == QuestionNumbers && shortcut < 9 {
				c.shortcut = fmt.Sprint(shortcut + 1)
			}
			shortcut++
		}
		q.choices = append(q.choices, c)
		rows = append(rows, c)
	}
	return rows
}

// answerInput makes item's free-text answer field. Enter moves on once the
// field holds text, or with Ctrl or Cmd; an arrow leaves an empty field for
// the choices.
func (q *QuestionnaireWidget) answerInput(item Question) *questionInput {
	binding := questionTextBinding{q, item}
	q.input = ui.TextField(reactive.Bind(binding.get, binding.set)).Name(item.InputLabel).Placeholder(item.Placeholder)
	q.inputItem = item.Name
	q.input.Input().Key(childKey{ownerOf(&q.inter, q), questionInputKey(item.Name)})
	q.input.OnKey(func(ev ggui.KeyEvent) bool {
		if ev.Key == ggui.KeyEnter && (ev.Mods.Ctrl || ev.Mods.Meta || strings.TrimSpace(q.answer(item).Text) != "") {
			q.Next()
			return true
		}
		if q.answer(item).Text == "" && (ev.Key == ggui.KeyArrowUp || ev.Key == ggui.KeyArrowDown) {
			q.focusAnswer(pick(ev.Key == ggui.KeyArrowUp, -1, 1), len(q.choices))
			return true
		}
		return false
	})
	return &questionInput{TextFieldWidget: q.input}
}

// button makes an action button, worded at layout.
func (q *QuestionnaireWidget) button(fn func(), outline bool) *questionButton {
	var onTap ggui.Action
	if fn != nil {
		onTap = func(ggui.UI) { fn() }
	}
	b := ui.Button("", onTap)
	if outline {
		b.Outline()
	}
	return &questionButton{ButtonWidget: b, q: q}
}
func (q *QuestionnaireWidget) focusAnswer(direction, from int) {
	// The text input, when present, is the slot after the last choice.
	enabled := func(i int) bool {
		if i < len(q.choices) {
			return !q.choices[i].IsInert()
		}
		return q.input != nil
	}
	next := controlkit.StepIndex(from, direction, len(q.choices)+1, enabled)
	if !enabled(next) {
		return
	}
	q.pendingFocus = true
	q.focusChoice = next
	if next < len(q.choices) && !q.choices[next].item.Multiple {
		q.selectChoice(next)
	}
}
func (q *QuestionnaireWidget) shortcut(ev ggui.KeyEvent) bool {
	if ev.Kind != ggui.KeyPress {
		return false
	}
	if ev.Key == ggui.KeyEnter && (ev.Mods.Ctrl || ev.Mods.Meta) {
		q.Next()
		return true
	}
	if ev.Mods.Ctrl || ev.Mods.Meta || ev.Mods.Alt {
		return false
	}
	for i, c := range q.choices {
		if c.shortcut != "" && strings.EqualFold(strings.TrimPrefix(ev.Key.String(), "Digit"), c.shortcut) {
			q.selectChoice(i)
			q.pendingFocus = true
			q.focusChoice = i
			return true
		}
	}
	return false
}
func (q *QuestionnaireWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	defer q.props.Layout().EndLayout()
	q.words = ui.StringsOf(env)
	q.rtl = env.Direction() == ggui.DirRTL
	size := ggui.MeasureWidget(q.view, c, env)
	// The choices and input are built before a Key given after Questionnaire,
	// so they take the questionnaire's identity here; see childKey.
	owner := ownerOf(&q.inter, q)
	for _, c := range q.choices {
		c.SetKey(childKey{owner, [2]string{c.item.Name, c.option.Value}})
	}
	if q.input != nil {
		q.input.Input().Key(childKey{owner, questionInputKey(q.inputItem)})
	}
	return size
}

type questionInputKey string

func (q *QuestionnaireWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	dst.DescribeNode(r, q, func(dst *ggui.Canvas) { dst.Paint(q.view, r) })
	if q.pendingFocus {
		target := q.focusChoice
		if target < 0 {
			for i, c := range q.choices {
				if !c.IsInert() {
					target = i
					break
				}
			}
			if target < 0 && q.input != nil {
				target = len(q.choices)
			}
		}
		if target >= 0 && target < len(q.choices) {
			dst.RequestFocus(q.choices[target])
		} else if target == len(q.choices) && q.input != nil {
			dst.RequestFocus(q.input.Input())
		}
		q.pendingFocus = false
	}
}
func (q *QuestionnaireWidget) name() string {
	return pick(q.inter.SemanticName() != "", q.inter.SemanticName(), q.words.OrDefault().QuestionnaireName)
}

// Semantics implements ggui.Semantic, including the built-in fallback name.
func (q *QuestionnaireWidget) Semantics() (ggui.Role, string) { return q.inter.Role, q.name() }

func (q *QuestionnaireWidget) Describe() ggui.SemanticsNode {
	return ggui.SemanticsNode{Role: ggui.RoleGroup, Name: q.name()}
}

type questionTextBinding struct {
	q    *QuestionnaireWidget
	item Question
}

func (b questionTextBinding) get() string { reactive.Get(b.q.answers); return b.q.answer(b.item).Text }
func (b questionTextBinding) set(s string) {
	a := b.q.answer(b.item)
	a.Text = s
	a.Skipped = false
	if !b.item.Multiple && strings.TrimSpace(s) != "" {
		a.Values = nil
	}
	b.q.store(b.item, a)
}

type questionProgress struct {
	ggui.Widget
	current, total int
	words          *ui.Strings // the Strings of the last layout
}

func (p *questionProgress) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	p.words = ui.StringsOf(env)
	return ggui.MeasureWidget(p.Widget, c, env)
}

func (p *questionProgress) Paint(dst *ggui.Canvas, r ggui.Rect) {
	dst.Node(r, ggui.SemanticsNode{Role: ggui.RoleProgress, Name: p.words.OrDefault().QuestionnaireProgress, Min: 0, Max: float64(p.total), Now: float64(p.current)}, func(dst *ggui.Canvas) { dst.Paint(p.Widget, r) })
}

type questionButton struct {
	*ui.ButtonWidget
	q      *QuestionnaireWidget
	cursor ggui.CursorShape
}

func (b *questionButton) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	b.cursor = controlkit.ControlCursor(themeOf(env), ui.ControlCursorKey)
	return b.ButtonWidget.Layout(c, env)
}

func (b *questionButton) Paint(dst *ggui.Canvas, r ggui.Rect) {
	b.ButtonWidget.Paint(dst.Inert(), r)
	if !b.ButtonWidget.Describe().Disabled {
		dst.HitPointer(r, b)
		dst.HitKey(r, b)
		dst.HitCursor(r, b.cursor)
	}
	dst.Describe(r, b)
}
func (b *questionButton) Adopt(prev any) {
	if p, ok := prev.(*questionButton); ok {
		b.ButtonWidget.Adopt(p.ButtonWidget)
		return
	}
	b.ButtonWidget.Adopt(prev)
}
func (b *questionButton) HandleKey(ev ggui.KeyEvent) {
	if b.q.shortcut(ev) {
		return
	}
	dir := controlkit.DirectionalKey(ev, b.q.rtl)
	if dir.Kind == ggui.KeyPress && dir.Key == ggui.KeyArrowLeft {
		b.q.Previous()
		return
	}
	if dir.Kind == ggui.KeyPress && dir.Key == ggui.KeyArrowRight {
		b.q.Next()
		return
	}
	b.ButtonWidget.HandleKey(ev)
}

type questionChoice struct {
	widgetseal.Impl
	ggui.Interactive
	q        *QuestionnaireWidget
	item     Question
	option   QuestionOption
	index    int
	shortcut string
	body     *widget.BoxWidget
	theme    *theme.Theme

	// The parts of body, kept to restyle across layouts.
	label, description, key *widget.TextWidget
	glyphBox, keyBox        *widget.BoxWidget
	text                    *widget.ColumnWidget
	row                     *widget.RowWidget
	builtMono               ggui.TextStyle // the theme's mono style the shortcut was built with
	env                     ggui.Env
}

func (c *questionChoice) selected() bool {
	return slices.Contains(c.q.answer(c.item).Values, c.option.Value)
}
func (c *questionChoice) Layout(cs ggui.Constraints, env ggui.Env) ggui.Size {
	c.theme = themeOf(env)
	c.env = env
	t := c.theme
	tokens := t.Chat
	// The parts are built once, and again only when the theme's Mono style
	// changes (Style merges, so a dropped field would stick), so the label's
	// shaping and the boxes' layout caches survive a relayout. The label and
	// description are the text size at a snug line height, the label in the
	// regular weight.
	if c.body == nil || !property.Equal(c.builtMono, t.Mono) {
		c.label = widget.Text(c.option.Label).LineHeight(1.375)
		text := []ggui.Widget{c.label}
		c.description = nil
		if c.option.Description != "" {
			c.description = widget.Text(c.option.Description).LineHeight(1.375)
			text = append(text, c.description)
		}
		c.glyphBox = widget.EmptyBox()
		c.text = widget.Column(text...)
		parts := []ggui.Widget{c.glyphBox, widget.Expanded(c.text)}
		c.keyBox, c.key = nil, nil
		if c.shortcut != "" {
			c.key = widget.Text(c.shortcut).Style(t.Mono).Weight(ggui.WeightMedium).LineHeight(1)
			c.keyBox = widget.Box(widget.Center(c.key))
			parts = append(parts, c.keyBox)
		}
		c.row = widget.Row(parts...).Align(widget.AlignStart)
		c.body = widget.Box(c.row)
		c.builtMono = t.Mono
	}
	// A disabled choice is drawn at half strength, as shadcn's opacity-50.
	strength := pick(c.IsInert(), 1-t.DisabledMix, 1.0)
	c.label.Color(fade(t.Fg, strength))
	if c.description != nil {
		c.description.Color(fade(t.MutedFg, strength))
	}
	c.glyphBox.Width(t.ControlSize).Height(t.ControlSize)
	c.text.Gap(tokens.QuestionTextGap)
	if c.keyBox != nil {
		key := t.ControlSize + 4
		c.key.Size(t.Caption.Size * 5 / 6).Color(t.MutedFg)
		c.keyBox.Width(key).Height(key).Radius(t.RadiusSm).Fill(t.Bg).Border(t.BorderWidth, t.InputBorder)
	}
	c.row.Gap(tokens.QuestionChoiceGap)
	c.body.Padding(tokens.QuestionChoicePadding)
	s := c.body.Layout(cs, env)
	s.H = max(44, s.H)
	return cs.Constrain(s)
}

// The slots that keep a choice's hover and its chosen surface easing
// across frames.
var (
	questionHoverSlot  = ggui.NewSlot[*ggui.Motion]("question choice hover")
	questionChosenSlot = ggui.NewSlot[*ggui.Motion]("question choice chosen")
)

func (c *questionChoice) Paint(dst *ggui.Canvas, r ggui.Rect) {
	t := themeOrDefault(c.theme)
	_ = reactive.Get(c.q.answers)
	selected := c.selected()
	strength := pick(c.IsInert(), 1-t.DisabledMix, 1.0)
	// shadcn's choice is clear inside the input border, a fifth of the input
	// color on a dark page; half the muted surface under the pointer; and
	// the muted surface inside a faint primary border once chosen.
	// The colors ease from one to the next, as transition-colors has them.
	var fill color.Color = color.Transparent
	if controlkit.IsDark(t.Bg) {
		fill = fade(t.InputBorder, .2)
	}
	motion := c.env.Motion(t.MotionFast)
	hover := controlkit.Ease(dst, t, c.Anchor(r), questionHoverSlot, pick(c.Hovered && !c.IsInert(), 1.0, 0.0), motion)
	chosen := controlkit.Ease(dst, t, c.Anchor(r), questionChosenSlot, pick(selected, 1.0, 0.0), motion)
	fill = mix(mix(fill, fade(t.Muted, .5), hover), t.Muted, chosen)
	border := mix(t.InputBorder, fade(t.Primary, .4), chosen)
	if c.q.errors[c.item.Name] != "" {
		border = t.Destructive
	}
	tokens := t.Chat
	dst.FillRoundRect(r, tokens.QuestionRadius, fade(fill, strength))
	dst.StrokeRoundRect(r, tokens.QuestionRadius, t.BorderWidth, fade(border, strength))
	c.Hit(dst, r, c, controlkit.ControlCursor(t, ui.ControlCursorKey))
	dst.Paint(c.body, r)
	// The indicator is a checkbox's 4px-round square, or a radio's circle,
	// with a 14px check or an 8px dot, as the Checkbox and RadioGroup draw.
	glyphSize := controlkit.SquareGlyph(t)
	glyphX := r.Origin.X + tokens.QuestionChoicePadding.Left
	if c.env.Direction() == ggui.DirRTL {
		glyphX = r.Origin.X + r.Size.W - tokens.QuestionChoicePadding.Right - glyphSize.W
	}
	glyph := ggui.Rct(ggui.Pt(glyphX, r.Origin.Y+tokens.QuestionChoicePadding.Top+2), glyphSize)
	radius := pick(c.item.Multiple, 4, t.ControlSize/2)
	dst.FillRoundRect(glyph, radius, fade(pick(selected, t.Primary, t.Input), strength))
	dst.StrokeRoundRect(glyph, radius, t.BorderWidth, fade(pick(selected, t.Primary, t.InputBorder), strength))
	if selected && c.item.Multiple {
		controlkit.PaintIconAt(dst, c.env, controlkit.IconMark{Role: icons.Check, Center: glyph.Center(), Size: 14, Color: t.PrimaryFg})
	} else if selected {
		dst.FillCircle(glyph.Center(), 4, t.PrimaryFg)
	}
	ui.FocusRing(dst, &c.Interactive, ui.Ring{Theme: t, Rect: r, Radius: tokens.QuestionRadius, Color: t.Ring, Motion: motion})
}
func (c *questionChoice) HandlePointer(ev ggui.PointerEvent) bool {
	if ev.Kind != ggui.PointerCancel && c.IsInert() {
		return false
	}
	return c.Pointer(ev, func() { c.q.selectChoice(c.index) })
}
func (c *questionChoice) HandleKey(ev ggui.KeyEvent) {
	if c.IsInert() || c.q.shortcut(ev) {
		return
	}
	if ev.Kind == ggui.KeyPress && c.keyPress(ev) {
		return
	}
	c.Keyboard(ev, func() { c.q.selectChoice(c.index) })
}

// keyPress handles a pressed key and reports whether it was one: up and
// down move among the answers, left and right among a radio's answers or,
// on a checkbox, between the questions, and Enter chooses the answer or,
// once it is chosen, moves on.
func (c *questionChoice) keyPress(ev ggui.KeyEvent) bool {
	dir := controlkit.DirectionalKey(ev, c.env.Direction() == ggui.DirRTL)
	switch dir.Key {
	case ggui.KeyArrowUp, ggui.KeyArrowDown:
		c.q.focusAnswer(pick(dir.Key == ggui.KeyArrowUp, -1, 1), c.index)
	case ggui.KeyArrowLeft, ggui.KeyArrowRight:
		if !c.item.Multiple {
			c.q.focusAnswer(pick(dir.Key == ggui.KeyArrowLeft, -1, 1), c.index)
		} else if dir.Key == ggui.KeyArrowLeft {
			c.q.Previous()
		} else {
			c.q.Next()
		}
	case ggui.KeyEnter:
		if c.selected() {
			c.q.Next()
		} else {
			c.q.selectChoice(c.index)
		}
	default:
		return false
	}
	return true
}
func (c *questionChoice) ConsumesKey(ev ggui.KeyEvent) bool {
	switch ev.Key {
	case ggui.KeyArrowUp, ggui.KeyArrowDown, ggui.KeyArrowLeft, ggui.KeyArrowRight:
		return ev.Kind == ggui.KeyPress
	}
	return c.Interactive.ConsumesKey(ev)
}
func (c *questionChoice) Describe() ggui.SemanticsNode {
	return ggui.SemanticsNode{Role: c.Role, Name: c.SemanticName(), Description: c.option.Description, Checked: ggui.Tri(c.selected()), Disabled: c.IsInert(), Actions: ggui.ActionPress | ggui.ActionSelect | ggui.ActionFocus}
}
func (c *questionChoice) Act(a ggui.SemanticsAction) bool {
	if c.IsInert() || (a.Kind != ggui.ActionPress && a.Kind != ggui.ActionSelect) {
		return false
	}
	if a.Kind == ggui.ActionPress || !c.selected() {
		c.q.selectChoice(c.index)
	}
	return true
}

// Keep navigation at the trailing edge, but wrap instead of clipping when a
// questionnaire is embedded in a narrow sheet or a large-text environment.
type questionActions struct {
	widgetseal.Impl
	children []ggui.Widget
	previous bool
	body     ggui.Widget
	wrap     *widget.WrapWidget // body when the actions do not fit on a line
	row      *widget.RowWidget  // body when they do
}

func (a *questionActions) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	width := float64(max(0, len(a.children)-1)) * 8
	for _, child := range a.children {
		width += ggui.MeasureWidget(child, c.Loosen(), env).W
	}
	// Both bodies are built once, so their layout caches survive switching.
	if width > c.MaxW {
		if a.wrap == nil {
			a.wrap = widget.Wrap(a.children...).Gap(8)
		}
		a.body = a.wrap
	} else {
		if a.row == nil {
			parts := slices.Clone(a.children)
			at := 0
			if a.previous {
				at = 1
			}
			parts = slices.Insert(parts, at, ggui.Widget(widget.Spacer()))
			a.row = widget.Row(parts...).Gap(8)
		}
		a.body = a.row
	}
	return ggui.MeasureWidget(a.body, c, env)
}
func (a *questionActions) Paint(dst *ggui.Canvas, r ggui.Rect) { dst.Paint(a.body, r) }

// The questionnaire input uses the compact 32px chrome from its reference,
// while preserving the editor's normal focus, IME and clipboard handling.
type questionInput struct {
	*ui.TextFieldWidget
	derivedEnvIn  ggui.Env
	derivedEnvOut ggui.Env
	derivedEnvSet bool
}

func (f *questionInput) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	if !f.derivedEnvSet || env != f.derivedEnvIn {
		t := *themeOf(env)
		t.FieldPad = ggui.Insets(5, 10)
		t.Radius = t.Chat.QuestionInputRadius
		f.derivedEnvIn = env
		f.derivedEnvOut = t.Apply(env)
		f.derivedEnvSet = true
	}
	c.MinH = min(c.MaxH, max(c.MinH, 32))
	return f.TextFieldWidget.Layout(c, f.derivedEnvOut)
}

// Theme-dependent presentation resolves at layout, including under Themed.
// A palette swap must not reconstruct the editor or reset the answers.
type questionStack struct {
	*widget.ColumnWidget
}

func (s *questionStack) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	s.Gap(themeOf(env).Chat.QuestionGap)
	return s.ColumnWidget.Layout(c, env)
}

type questionError struct {
	*widget.TextWidget
}

func (e *questionError) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	e.Color(themeOf(env).Destructive)
	return e.TextWidget.Layout(c, env)
}

// Active detaches navigation from its reader and selects a local question.
func (q *QuestionnaireWidget) Active(v string) *QuestionnaireWidget {
	reactive.Set(q.localActive, v)
	q.initialItem = v
	return q.BindActive(q.localActive)
}
