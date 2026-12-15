package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/ui/chat"
	"github.com/ironpark/ggui/ui/icons"
	"github.com/ironpark/ggui/ui/theme"
	"github.com/ironpark/ggui/widget"
)

// These previews keep transcript and questionnaire instances alive while the
// gallery filters or theme change. No network or file access is needed.
func newChatPreviews(b ggui.Build) func(*theme.Theme) []ggui.Widget {
	upload := ggui.State(chat.AttachmentIdle)
	states := []chat.AttachmentState{chat.AttachmentIdle, chat.AttachmentUploading, chat.AttachmentProcessing, chat.AttachmentError, chat.AttachmentDone}
	files := ggui.State([]string{"brief.pdf", "customers.csv", "renderer.go"})
	attachmentAction := ggui.State("Open a file preview or remove an attachment.")
	thumb, desk, office := chatImage(b, "workspace.jpg"), chatImage(b, "desk.jpg"), chatImage(b, "office.jpg")
	you, oliver := chatImage(b, "avatar-you.png"), chatImage(b, "avatar-oliver.png")
	variants := ggui.State(false)
	attachmentVariants := ggui.State(false)
	showUpload, showSource := ggui.State(true), ggui.State(true)
	reaction := ggui.State(0)
	expanded := ggui.State(false)
	bubbleAction := ggui.State("Choose a suggested reply.")
	// The Markdown reply streams in a piece at a time, a button press each,
	// and starts out whole.
	mdPieces := markdownPieces(markdownReply)
	mdShown, mdStreaming := ggui.State(markdownReply), ggui.State(false)
	mdAt := len(mdPieces)
	mdNote := ggui.State("Stream the reply to watch it arrive; open blocks show as closed until it ends.")
	rows := ggui.State([]chat.MessageEntry{
		{ID: "welcome", Content: chat.Marker(widget.Text("Today")).Separator()},
		{ID: "hello", Content: chat.Message(chat.Bubble(widget.Text("Can you review this patch?")).End()).End(), Anchor: true},
		{ID: "reply", Content: chat.Message(chat.Bubble(widget.Text("I will check the implementation and tests.")).Secondary()).Avatar(ui.Avatar("Reviewer").Size(32))},
	})
	scroller := chat.MessageScroller(rows).Height(260).AutoScroll(true).Name("Preview conversation")
	sequence, history := 0, 0
	var saved chat.TranscriptPosition
	scrollNote := ggui.State("Scroll up to pause following. Jump to the end to resume.")
	answers := ggui.State(chat.QuestionAnswers{})
	submission := ggui.State("Your answers stay local to this preview.")
	questionnaire := chat.Questionnaire(answers,
		chat.Question{
			Name:        "scope",
			Title:       "What should the agent build next?",
			Description: "Choose a direction or describe another task.",
			Required:    true,
			Choices: []chat.QuestionOption{
				{
					Value:       "timeline",
					Label:       "Tool call timeline",
					Description: "Show what the agent ran and what came back.",
				},
				{
					Value:       "approvals",
					Label:       "Approval checkpoints",
					Description: "Ask before sensitive or destructive actions.",
				},
				{
					Value:       "handoffs",
					Label:       "Sub-agent handoffs",
					Description: "Make delegated work and results easier to follow.",
				},
			},
			InputLabel:  "Another feature",
			Placeholder: "Describe another feature…",
		},
		chat.Question{
			Name:        "updates",
			Title:       "What should updates include?",
			Description: "Select multiple items, or explicitly skip this step.",
			Multiple:    true,
			Choices: []chat.QuestionOption{
				{Value: "progress", Label: "Progress updates"},
				{Value: "decisions", Label: "Decisions"},
				{Value: "risks", Label: "Risks"},
			},
		},
		chat.Question{
			Name:        "context",
			Title:       "Who will use this?",
			Description: "Add a short audience description.",
			Required:    true,
			InputLabel:  "Audience",
			Placeholder: "EachKeyed example, our support team",
			Validate: func(a chat.QuestionAnswer) string {
				if len([]rune(a.Text)) < 3 {
					return "Please use at least three characters."
				}
				return ""
			},
		},
	).Shortcuts(chat.QuestionLetters).SubmitLabel("Save answers").OnSubmit(func(a chat.QuestionAnswers) {
		ggui.RunAction(func(u ggui.UI) {
			u.Set(submission, fmt.Sprintf("Saved %d answers. Audience: %s", len(a), a["context"].Text))
		})
	})

	return func(t *theme.Theme) []ggui.Widget {
		return []ggui.Widget{
			preview("Attachment", widget.Column(
				chatSurface(t, widget.Column(
					chat.AttachmentGroup(
						chat.Attachment("workspace.png", "PNG · 820 KB").Image(thumb, "Workspace").Vertical().Trigger("Preview workspace", func() { ggui.RunAction(ggui.SetTo(attachmentAction, "Preview opened: workspace.png")) }),
						chat.Attachment("desk-reference.jpg", "JPG · 1.1 MB").Image(desk, "Desk").Vertical(),
						chat.Attachment("office-reference.jpg", "JPG · 940 KB").Image(office, "Office").Vertical(),
					).Name("Image attachments"),
					ggui.If(showUpload, func() ggui.Widget {
						return chat.Attachment("sales-dashboard.pdf", "Uploading · 64%").Media(ui.Spinner().Size(16)).State(chat.AttachmentUploading).
							Actions(chat.AttachmentAction("Cancel upload", ui.Icon(icons.Close), func() {
								ggui.RunAction(func(u ggui.UI) {
									u.Set(showUpload, false)
									u.Set(attachmentAction, "Upload cancelled.")
								})
							}))
					}),
					ggui.If(showSource, func() ggui.Widget {
						return chat.Attachment("message-renderer.tsx", "TypeScript · 12 KB").Media(ui.Icon(icons.File)).
							Actions(chat.AttachmentAction("Remove source attachment", ui.Icon(icons.Close), func() {
								ggui.RunAction(func(u ggui.UI) {
									u.Set(showSource, false)
									u.Set(attachmentAction, "Source attachment removed.")
								})
							}))
					}),
				).Gap(12).Stretch()),
				ui.Select(upload).Options(states).Name("Upload state"),
				chat.Attachment("design-system.zip", "Choose an upload state above").Media(widget.Text("ZIP").Size(11)).BindState(upload).
					Actions(chat.AttachmentAction("Retry upload", widget.Text("↻"), func() { ggui.RunAction(ggui.SetTo(upload, chat.AttachmentUploading)) })),
				ggui.View(files, func(names []string) *chat.AttachmentGroupWidget {
					cards := []*chat.AttachmentWidget{}
					for _, name := range names {
						cards = append(cards, chat.Attachment(name, "Ready to upload").State(chat.AttachmentIdle).Width(180).Media(ui.Icon(icons.File)).
							Trigger("Preview "+name, func() { ggui.RunAction(ggui.SetTo(attachmentAction, "Preview opened: "+name)) }).
							Actions(chat.AttachmentAction("Remove "+name, ui.Icon(icons.Close), func() { ggui.RunAction(func(u ggui.UI) { u.Remove(files, func(v string) bool { return v == name }) }) })))
					}
					return chat.AttachmentGroup(cards...).Name("Attached files")
				}),
				ui.CaptionOf(attachmentAction),
				ui.Button("Restore attachments", func(u ggui.UI) {
					u.Set(showUpload, true)
					u.Set(showSource, true)
					u.Set(files, []string{"brief.pdf", "customers.csv", "renderer.go"})
				}).Outline(),
				ui.Collapsible(attachmentVariants, "Attachment sizes", widget.Wrap(
					chat.Attachment("Default", "PDF · 2.4 MB"),
					chat.Attachment("Small", "CSV · 18 KB").Size(chat.AttachmentSmall),
					chat.Attachment("Extra small", "").Size(chat.AttachmentExtraSmall),
				).Gap(8)),
			).Gap(12).Stretch()),
			preview("Bubble", widget.Column(
				chatSurface(t, widget.Column(
					chat.Bubble(widget.Text("Hey there! what's up?")).End(),
					chat.BubbleGroup(
						chat.Bubble(widget.Text("Hey! Want to see chat bubbles?")).Muted(),
						chat.Bubble(widget.Text("I can group messages, switch sides, and keep the whole thread easy to scan.")).Muted().Reactions(widget.Text("👍").Size(20)),
					),
					chat.Bubble(widget.Text("Sure. Hit me with your best demo.")).End(),
					chat.Bubble(widget.Text("Yes. You are reading a demo that is demoing itself. Very meta. Very on-brand.")).Muted().Reactions(widget.Row(widget.Text("👍").Size(20), widget.Text("🔥").Size(20), widget.Text("👀").Size(20), widget.Text("+2")).Gap(4)),
				).Gap(32).Stretch()),
				ui.Collapsible(variants, "More bubble variants", widget.Column(
					chat.Bubble(widget.Text("Secondary conversation surface.")).Secondary(),
					chat.Bubble(widget.Text("A subtle primary tint.")).Tinted(),
					chat.Bubble(widget.Text("Choose this suggestion")).Outline().Action("Choose suggestion", func() { ggui.RunAction(ggui.SetTo(bubbleAction, "Suggestion selected.")) }),
					chat.Bubble(widget.Text("Upload failed. Please retry.")).Destructive(),
					chat.Bubble(widget.Text("Ghost content uses the full width.")).Ghost(),
					chat.Bubble(ui.Collapsible(expanded, "Show more", widget.Text("Long content keeps its state."))).Secondary().Reactions(ui.ButtonWith(widget.Textf("Like · %d", reaction), ggui.AddBy(reaction, 1)).Name("Like bubble").Ghost().Pad(2, 6)),
					widget.Padding(ui.CaptionOf(bubbleAction), 16, 0, 0, 0),
				).Gap(16).Stretch()),
			).Gap(16).Stretch()),
			preview("Message", chatSurface(t, widget.Column(
				chat.Message(chat.Bubble(widget.Text("Deploying to prod real quick."))).End().Avatar(ui.Avatar("You").Image(you).Size(32)),
				chat.Message(chat.Bubble(widget.Text("It's 4:55 PM. On a Friday.")).Muted()).Avatar(ui.Avatar("Oliver").Image(oliver).Size(32)),
				chat.Message(chat.Bubble(widget.Text("It's a one-line change."))).End().Avatar(ui.Avatar("You").Image(you).Size(32)).Footer(widget.Text("Delivered")),
				chat.Message(chat.BubbleGroup(
					chat.Bubble(widget.Text("It's always a one-line change 😭.")).Muted(),
					chat.Bubble(widget.Text("Alright, let me take a look.")).Muted().Reactions(widget.Text("👍").Size(20)),
				)).Avatar(ui.Avatar("Oliver").Image(oliver).Size(32)),
				chat.Marker(widget.Text("Oliver is typing…")),
			).Gap(24).Stretch())),
			preview("Markdown", widget.Column(
				chatSurface(t, widget.Column(
					chat.Message(chat.Bubble(widget.Text("How do I show a streaming reply?")).End()).End(),
					chat.Message(chat.Bubble(ui.Markdown("").BindContent(mdShown).BindStreaming(mdStreaming).
						OnLink(func(url string) { ggui.RunAction(ggui.SetTo(mdNote, "Link tapped: "+url)) })).Ghost()),
				).Gap(24).Stretch(), 448),
				widget.Wrap(
					ui.Button("Stream a piece", func(u ggui.UI) {
						if mdAt == len(mdPieces) {
							mdAt = 0
							u.Set(mdShown, "")
						}
						u.Set(mdShown, u.Peek(mdShown)+mdPieces[mdAt])
						mdAt++
						u.Set(mdStreaming, mdAt < len(mdPieces))
					}),
					ui.Button("Show it all", func(u ggui.UI) {
						mdAt = len(mdPieces)
						u.Set(mdShown, markdownReply)
						u.Set(mdStreaming, false)
					}).Outline(),
				).Gap(8),
				ui.CaptionOf(mdNote),
			).Gap(12).Stretch()),
			preview("Marker", chatSurface(t, widget.Column(
				chat.Marker(widget.Text("Switched to a new branch")).Icon(&chatIcon{kind: "branch"}),
				chat.Marker(widget.Text("Thinking…")).Icon(ui.Spinner().Size(16)),
				chat.Marker(widget.Text("Conversation compacted")).Separator(),
				chat.Marker(widget.Text("Explored 4 files")).Icon(ui.Icon(icons.Search)),
			).Gap(32).Stretch())),
			preview("Message Scroller", widget.Column(
				chatSurface(t, widget.Box(scroller).Border(1, t.Border).Radius(t.Radius)),
				widget.Wrap(
					ui.Button("Send turn", func(u ggui.UI) {
						sequence++
						id := fmt.Sprintf("turn-%d", sequence)
						u.Append(rows,
							chat.MessageEntry{ID: id, Content: chat.Message(chat.Bubble(widget.Text(fmt.Sprintf("Review request %d", sequence))).End()).End(), Anchor: true},
							chat.MessageEntry{ID: id + "-reply", Content: chat.Message(chat.Bubble(widget.Text("Starting the review…")).Secondary())})
					}),
					ui.Button("Stream reply", func(u ggui.UI) {
						if len(u.Peek(rows)) == 0 {
							return
						}
						sequence++
						// Update copies the slice first: State is shallow, so editing
						// the entry in place would not publish the change.
						u.Update(rows, func(prev []chat.MessageEntry) []chat.MessageEntry {
							next := slices.Clone(prev)
							next[len(next)-1].Content = chat.Message(chat.Bubble(widget.Text(fmt.Sprintf("Review in progress. Pass %d. ", sequence) + repeatReview(sequence))).Secondary())
							return next
						})
					}).Outline(),
					ui.Button("Load earlier", func(u ggui.UI) {
						history++
						u.Update(rows, func(prev []chat.MessageEntry) []chat.MessageEntry {
							note := chat.MessageEntry{ID: fmt.Sprintf("history-%d", history), Content: chat.Marker(widget.Text(fmt.Sprintf("Earlier note %d: the reader stays in place.", history))).Border()}
							return append([]chat.MessageEntry{note}, prev...)
						})
					}).Outline(),
					ui.Button("Save position", func(u ggui.UI) {
						saved = scroller.Save()
						u.Set(scrollNote, "Saved the current reading position.")
					}).Outline(),
					ui.Button("Restore position", func(u ggui.UI) {
						scroller.Restore(saved)
						u.Set(scrollNote, "Restored the saved reading position.")
					}).Outline(),
				).Gap(8), ui.CaptionOf(scrollNote),
			).Gap(12).Stretch()),
			preview("Questionnaire", widget.Column(
				chatSurface(t, questionnaire, 448),
				ui.CaptionOf(submission),
				ui.Button("Reset questionnaire", func(u ggui.UI) {
					questionnaire.Reset()
					u.Set(submission, "Your answers stay local to this preview.")
				}).Outline(),
			).Gap(16).Stretch()),
		}
	}
}

// markdownReply is the Markdown preview's reply.
const markdownReply = "## Streaming a reply\n\n" +
	"Bind the **reply** to a `State` and append to it as pieces arrive; see the [chat guide](https://github.com/ironpark/ggui/blob/main/docs/chat.md).\n\n" +
	"1. Create the state\n2. Bind it with `BindContent`\n   - and `Streaming` until it ends\n\n" +
	"- [x] Headings, lists and ~~plain text~~ tasks\n- [ ] Your next feature\n\n" +
	"> Only the block still growing is rebuilt.\n\n" +
	"```go\nreply := ggui.State(\"\")\nui.Markdown(\"\").BindContent(reply)\n```\n\n" +
	"| Block | Shown with |\n|:--|:--|\n| Code | `CodeBlock` |\n| Rule | `Divider` |\n"

// markdownPieces cuts a reply into the pieces a stream would bring: a few
// words at a time.
func markdownPieces(reply string) []string {
	words := strings.SplitAfter(reply, " ")
	var pieces []string
	for i := 0; i < len(words); i += 3 {
		pieces = append(pieces, strings.Join(words[i:min(i+3, len(words))], ""))
	}
	return pieces
}

func repeatReview(n int) string {
	var out strings.Builder
	for range min(n, 20) {
		out.WriteString("The layout, keyboard behavior and state changes are being checked. ")
	}
	return out.String()
}
