package facet

import "math"

// Signs and arrows.
var (
	Check        = New("check", func(p *Pen) { p.Soft("M4.5 12.8l4.8 4.7"); p.Line("M9.3 17.5L19.5 6.8") })
	Close        = New("close", func(p *Pen) { p.Soft("M18 6L6 18"); p.Line("M6 6l12 12") })
	Plus         = New("plus", func(p *Pen) { p.Soft("M4.5 12h15"); p.Line("M12 4.5v15") })
	Minus        = New("minus", func(p *Pen) { p.Line("M4.5 12h15") })
	ChevronDown  = New("chevron-down", func(p *Pen) { p.Soft("M6 9.2l6 6"); p.Line("M12 15.2l6-6") })
	ChevronUp    = New("chevron-up", func(p *Pen) { p.Soft("M6 14.8l6-6"); p.Line("M12 8.8l6 6") })
	ChevronLeft  = New("chevron-left", func(p *Pen) { p.Soft("M8.8 12l6 6"); p.Line("M14.8 6l-6 6") })
	ChevronRight = New("chevron-right", func(p *Pen) { p.Soft("M15.2 12l-6 6"); p.Line("M9.2 6l6 6") })
	ArrowDown    = New("arrow-down", func(p *Pen) { p.Soft("M12 4v16"); p.Line("M5.5 13.5L12 20l6.5-6.5") })
	ArrowUp      = New("arrow-up", func(p *Pen) { p.Soft("M12 4v16"); p.Line("M5.5 10.5L12 4l6.5 6.5") })
	ArrowLeft    = New("arrow-left", func(p *Pen) { p.Soft("M4 12h16"); p.Line("M10.5 5.5L4 12l6.5 6.5") })
	ArrowRight   = New("arrow-right", func(p *Pen) { p.Soft("M4 12h16"); p.Line("M13.5 5.5L20 12l-6.5 6.5") })
	Undo         = New("undo", func(p *Pen) { p.Soft("M4 9h10.2a5.5 5.5 0 0 1 0 11H10"); p.Line("M9 4L4 9l5 5") })
	Redo         = New("redo", func(p *Pen) { p.Soft("M20 9H9.8a5.5 5.5 0 0 0 0 11H14"); p.Line("M15 4l5 5-5 5") })
	Refresh      = New("refresh", func(p *Pen) { p.Soft("M20.3 13.2A8.4 8.4 0 1 1 19 7.4l1 1.6"); p.Line("M20.5 3.8V9.3H15") })
	Sort         = New("sort", func(p *Pen) {
		p.Line("M7.5 20V4M3.5 8l4-4 4 4")
		p.Soft("M16.5 4v16M12.5 16l4 4 4-4")
	})
	TrendingUp = New("trending-up", func(p *Pen) {
		p.Soft("M3 17.5l6-6 4 4 7.5-8")
		p.Line("M15 6.8h5.8v5.8")
	})
	TrendingDown = New("trending-down", func(p *Pen) {
		p.Soft("M3 6.5l6 6 4-4 7.5 8")
		p.Line("M15 17.2h5.8v-5.8")
	})
	Loader         = New("loader", func(p *Pen) { p.Soft("M20.5 12A8.5 8.5 0 0 1 12 20.5"); p.Line("M12 20.5A8.5 8.5 0 0 1 12 3.5") })
	MoreHorizontal = New("more-horizontal", func(p *Pen) { p.SoftDot(5, 12); p.Dot(12, 12); p.SoftDot(19, 12) })
	MoreVertical   = New("more-vertical", func(p *Pen) { p.SoftDot(12, 5); p.Dot(12, 12); p.SoftDot(12, 19) })
	Grip           = New("grip", func(p *Pen) {
		for _, y := range []float64{5.5, 12, 18.5} {
			p.SoftDot(8.5, y)
			p.Dot(15.5, y)
		}
	})
	Menu = New("menu", func(p *Pen) { p.Line("M4 6.5h16M4 17.5h9"); p.Soft("M4 12h16") })
)

// Status.
var (
	Alert = New("alert", func(p *Pen) {
		p.Body(p.Disc(12, 12, 9))
		p.Mark("M12 7.2v5.6")
		p.MarkDot(12, 16.4)
	})
	Info = New("info", func(p *Pen) {
		p.Body(p.Disc(12, 12, 9))
		p.Mark("M12 11.2v5.6")
		p.MarkDot(12, 7.6)
	})
	Help = New("help", func(p *Pen) {
		p.Body(p.Disc(12, 12, 9))
		p.Mark("M9.4 9.6a2.65 2.65 0 1 1 4 2.3c-.9.5-1.4 1-1.4 1.9")
		p.MarkDot(12, 16.9)
	})
	Success = New("success", func(p *Pen) {
		p.Body(p.Disc(12, 12, 9))
		p.Mark("M7.8 12.4l2.9 2.9 5.5-5.9")
	})
	Error = New("error", func(p *Pen) {
		p.Body(p.Disc(12, 12, 9))
		p.Mark("M9 9l6 6M15 9l-6 6")
	})
	Warning = New("warning", func(p *Pen) {
		p.Body(p.Poly(P{12, 2.8, .9}, P{21.8, 20.2, .8}, P{2.2, 20.2, .8}))
		p.Mark("M12 9.3v4.4")
		p.MarkDot(12, 16.9)
	})
	Bell = New("bell", func(p *Pen) {
		p.Body(p.Poly(P{6, 3.2, 1.6}, P{18, 3.2, Facet}, P{18, 14, .4}, P{20, 17.3, .5}, P{4, 17.3, .5}, P{6, 14, .4}))
		p.Line("M10 20.8h4")
	})
	Shield = New("shield", func(p *Pen) {
		p.Body(p.Poly(P{4.3, 3.5, .8}, P{19.7, 3.5, Facet}, P{19.7, 14.5, 1.6}, P{12, 21.6, .7}, P{4.3, 14.5, 1.6}))
		p.Mark("M8.6 11.8l2.5 2.5 4.4-4.6")
	})
	Bolt = New("bolt", func(p *Pen) {
		p.Body(p.Poly(P{13.6, 2.6, .4}, P{13.2, 9.8, 0}, P{19.6, 9.8, .4}, P{10.4, 21.4, .4}, P{10.8, 14.2, 0}, P{4.4, 14.2, .4}))
	})
)

// Things and people.
var (
	Search = New("search", func(p *Pen) { p.Body(p.Disc(10.5, 10.5, 7)); p.Line("M15.8 15.8l4.7 4.7") })
	Home   = New("home", func(p *Pen) {
		p.Body(p.Poly(P{3.5, 10.2, .5}, P{12, 2.8, .5}, P{20.5, 10.2, .5}, P{20.5, 20.7, 1}, P{3.5, 20.7, 1}))
		p.Mark("M9.2 16.4h5.6")
	})
	Settings = New("settings", func(p *Pen) {
		// Six teeth, each a flat facet.
		var pts []P
		for tooth := range 6 {
			for _, c := range [4][2]float64{{-23, 7}, {-14, 9.6}, {14, 9.6}, {23, 7}} {
				sin, cos := math.Sincos((float64(60*tooth) - 90 + c[0]) * math.Pi / 180)
				pts = append(pts, P{12 + c[1]*cos, 12 + c[1]*sin, .3})
			}
		}
		p.Body(p.Poly(pts...))
		p.MarkShape(p.Disc(12, 12, 2.8))
	})
	Sliders = New("sliders", func(p *Pen) {
		p.Body(p.Disc(6.7, 7, 3.2))
		p.Body(p.Disc(17.3, 17, 3.2))
		p.Soft("M13 7h7.5M3.5 17H11")
	})
	User  = New("user", func(p *Pen) { p.Body(p.Disc(12, 7.5, 4.3)); p.Body(p.Rect(4, 14.8, 16, 6.2)) })
	Users = New("users", func(p *Pen) {
		p.Body(p.Disc(9, 7.8, 4))
		p.Body(p.Rect(2.5, 14.8, 13, 5.7))
		p.Soft("M16 4.4a3.8 3.8 0 0 1 0 6.9M19 15.2a3 3 0 0 1 2.4 3v2.3")
	})
	Lock = New("lock", func(p *Pen) {
		p.Line("M8 11V7.2a4 4 0 0 1 8 0V11")
		p.Body(p.Rect(4.5, 11, 15, 10))
		p.Mark("M12 14.8v2.4")
	})
	Unlock = New("unlock", func(p *Pen) {
		p.Line("M8 11V7.2a4 4 0 0 1 7.7-1.5")
		p.Body(p.Rect(4.5, 11, 15, 10))
		p.Mark("M12 14.8v2.4")
	})
	Key = New("key", func(p *Pen) {
		p.Body(p.Disc(8, 16, 4.8))
		p.Line("M11.2 12.8L20.3 3.7M16.3 7.7l3.2 3.2")
	})
	Eye = New("eye", func(p *Pen) {
		p.Body(p.Free("M2.6 12C5 7.4 8.2 5.2 12 5.2h1.9C16.9 5.9 19.4 8.1 21.4 12c-2.4 4.6-5.6 6.8-9.4 6.8S5 16.6 2.6 12Z", 2.6, 5.2, 18.8, 13.6))
		p.MarkShape(p.Disc(12, 12, 3))
	})
	EyeOff = New("eye-off", func(p *Pen) {
		p.Body(p.Free("M2.6 12C5 7.4 8.2 5.2 12 5.2h1.9C16.9 5.9 19.4 8.1 21.4 12c-2.4 4.6-5.6 6.8-9.4 6.8S5 16.6 2.6 12Z", 2.6, 5.2, 18.8, 13.6))
		p.Over("M4.5 4.5l15 15")
	})
	Heart = New("heart", func(p *Pen) {
		p.Body(p.Free("M12 20.6L4.1 12.7a4.9 4.9 0 0 1 6.9-6.9l1 1 1-1A4.9 4.9 0 0 1 16.57 4.4A1.96 1.96 0 0 1 17.93 4.97L20.83 7.87A1.96 1.96 0 0 1 21.4 9.23A4.9 4.9 0 0 1 19.96 12.7Z", 2.7, 4.4, 18.7, 16.2))
	})
	Star = New("star", func(p *Pen) {
		pts := make([]P, 10)
		for i, xy := range [10][2]float64{{12, 2.6}, {14.8, 8.6}, {21.4, 9.4}, {16.5, 13.9}, {17.8, 20.5}, {12, 17.2}, {6.2, 20.5}, {7.5, 13.9}, {2.6, 9.4}, {9.2, 8.6}} {
			pts[i] = P{xy[0], xy[1], .25}
		}
		p.Body(p.Poly(pts...))
	})
	Sparkle = New("sparkle", func(p *Pen) {
		p.Body(p.Free("M10.5 4.5c1 5.2 3.3 7.5 8.5 8.5-5.2 1-7.5 3.3-8.5 8.5C9.5 16.3 7.2 14 2 13c5.2-1 7.5-3.3 8.5-8.5Z", 2, 4.5, 17, 17))
		p.Soft("M18.5 2.8v5M16 5.3h5")
	})
	Bookmark = New("bookmark", func(p *Pen) {
		p.Body(p.Poly(P{5.5, 3, 1}, P{18.5, 3, Facet}, P{18.5, 21, .4}, P{12, 16.8, .3}, P{5.5, 21, .4}))
	})
	Tag = New("tag", func(p *Pen) {
		p.Body(p.Poly(P{3, 3, 1}, P{12, 3, .5}, P{21, 12, .5}, P{12, 21, .7}, P{3, 12, .5}))
		p.MarkDot(7.9, 7.9)
	})
	Flag = New("flag", func(p *Pen) {
		p.Body(p.Poly(P{5, 3.8, 0}, P{20, 3.8, Facet}, P{20, 14.8, .8}, P{5, 14.8, 0}))
		p.Line("M5 3.8v17.4")
	})
	Clock    = New("clock", func(p *Pen) { p.Body(p.Disc(12, 12, 9)); p.Mark("M12 7v5.3l3.4 2.2") })
	Calendar = New("calendar", func(p *Pen) {
		p.Body(p.Rect(3.5, 5, 17, 16))
		p.Mark("M3.5 10.7h17")
		p.Line("M8 2.8V7M14.5 2.8V7")
	})
	Bag = New("bag", func(p *Pen) {
		p.Line("M8.5 8V6.5a3.5 3.5 0 0 1 7 0V8")
		p.Body(p.Rect(4, 8.2, 16, 12.8))
		p.Mark("M9 12.6a3 3 0 0 0 6 0")
	})
	Cart = New("cart", func(p *Pen) {
		p.Line("M2.5 3.5h2.4l.6 3")
		p.Body(p.Poly(P{5.5, 6.5, 0}, P{21.3, 6.5, Facet}, P{19.3, 15.8, .8}, P{7.3, 15.8, .5}))
		p.Dot(9, 20)
		p.Dot(17.5, 20)
	})
	Card = New("card", func(p *Pen) {
		p.Body(p.Rect(2.5, 5, 19, 14))
		p.Mark("M2.5 10.8h19M6.5 15.2h3")
	})
	Pin = New("pin", func(p *Pen) {
		p.Body(p.Free("M12 21.5C7.4 17.4 5 13.7 5 10.2a7 7 0 0 1 7-7h1.5L19 8.7v1.5c0 3.5-2.4 7.2-7 11.3Z", 5, 3.2, 14, 18.3))
		p.MarkShape(p.Disc(12, 10.3, 2.3))
	})
	Globe = New("globe", func(p *Pen) {
		p.Body(p.Disc(12, 12, 9))
		p.Mark("M3 12h18M12 3c-4.8 5.4-4.8 12.6 0 18M12 3c4.8 5.4 4.8 12.6 0 18")
	})
	Cloud = New("cloud", func(p *Pen) {
		p.Body(p.Free("M7 19a4.5 4.5 0 0 1-.7-8.95A6 6 0 0 1 12 5h1.7l4.4 4.4v.9A4.4 4.4 0 0 1 17.5 19Z", 2.5, 5, 19.3, 14))
	})
	Sun = New("sun", func(p *Pen) {
		p.Body(p.Disc(12, 12, 4.3))
		p.Soft("M12 2.5v1.5M12 20v1.5M2.5 12H4M20 12h1.5M5.3 5.3l1 1M17.7 17.7l1 1M5.3 18.7l1-1M17.7 6.3l1-1")
	})
	Moon = New("moon", func(p *Pen) {
		p.Body(p.Free("M20.8 14A9 9 0 1 1 10 3.2a7.2 7.2 0 0 0 2.3 8.5A7.2 7.2 0 0 0 20.8 14Z", 3, 3.2, 17.8, 17.8))
	})
)

// Files, messages and tools.
var (
	File     = New("file", func(p *Pen) { p.Body(p.Rect(5, 2.8, 14, 18.4)) })
	FileText = New("file-text", func(p *Pen) {
		p.Body(p.Rect(5, 2.8, 14, 18.4))
		p.Mark("M9 11.5h6M9 15.7h3.5")
	})
	Folder = New("folder", func(p *Pen) {
		p.Body(p.Poly(P{3, 4.3, .8}, P{9.3, 4.3, .4}, P{11.6, 7.3, .4}, P{21, 7.3, Facet * .7}, P{21, 19.8, 1}, P{3, 19.8, 1}))
	})
	Archive = New("archive", func(p *Pen) {
		p.Body(p.Rect(3, 4, 18, 16.5))
		p.Mark("M3 9.7h18M10 13.8h4")
	})
	Image = New("image", func(p *Pen) {
		p.Body(p.Rect(3, 4, 18, 16))
		p.MarkDot(8.3, 9.3)
		p.Mark("M3.5 17.8l5-4.3 3.5 3 3.7-4.5 4.9 5")
	})
	Camera = New("camera", func(p *Pen) {
		p.Body(p.Poly(P{3, 7, .8}, P{7.3, 7, .3}, P{9, 4.2, .4}, P{15, 4.2, .4}, P{16.7, 7, .3}, P{21, 7, .8}, P{21, 19.8, 1}, P{3, 19.8, 1}))
		p.MarkShape(p.Disc(12, 13, 3.3))
	})
	Mail = New("mail", func(p *Pen) {
		p.Body(p.Rect(3, 4.5, 18, 15))
		p.Mark("M7 9.7l5 4 5-4")
	})
	Message = New("message", func(p *Pen) {
		p.Body(p.Poly(P{3, 4, 1}, P{21, 4, Facet}, P{21, 17, 1}, P{11.5, 17, .2}, P{6.5, 21.3, .3}, P{6.5, 17, .2}, P{3, 17, 1}))
		p.Mark("M8 10.5h8")
	})
	Send = New("send", func(p *Pen) {
		p.Body(p.Poly(P{21.2, 2.8, .3}, P{14.5, 21, .3}, P{10.3, 13.7, .2}, P{3, 9.5, .3}))
		p.Mark("M10.5 13.5l4-4")
	})
	Mobile = New("mobile", func(p *Pen) { p.Body(p.Rect(6, 2.5, 12, 19)); p.Mark("M10.7 17.8h2.6") })
	Trash  = New("trash", func(p *Pen) {
		p.Body(p.Poly(P{5.5, 6.5, 0}, P{18.5, 6.5, 0}, P{17.5, 21, .8}, P{6.5, 21, .8}))
		p.Over("M3.8 6.5h16.4")
		p.Line("M9.5 2.9h5")
		p.Mark("M10.2 12v4.5M13.8 12v4.5")
	})
	Edit = New("edit", func(p *Pen) {
		p.Body(p.Poly(P{3.6, 20.4, .2}, P{4.7, 15.3, .3}, P{15.8, 4.2, .4}, P{19.8, 8.2, .4}, P{8.7, 19.3, .3}))
		p.Mark("M12.8 7.2l4 4")
	})
	Copy = New("copy", func(p *Pen) { p.Body(p.Rect(3, 3, 13, 13)); p.Front(p.Rect(8.5, 8.5, 12.5, 12.5)) })
	Link = New("link", func(p *Pen) {
		p.Line("M10.3 13.7a4.2 4.2 0 0 0 5.9 0l3.3-3.3a4.2 4.2 0 0 0-5.9-5.9l-1.2 1.2")
		p.Soft("M13.7 10.3a4.2 4.2 0 0 0-5.9 0l-3.3 3.3a4.2 4.2 0 0 0 5.9 5.9l1.2-1.2")
	})
	Share = New("share", func(p *Pen) {
		p.Body(p.Disc(18, 5.5, 2.8))
		p.Body(p.Disc(6, 12, 2.8))
		p.Body(p.Disc(18, 18.5, 2.8))
		p.Soft("M9.1 10.3l5.8-3.1M9.1 13.7l5.8 3.1")
	})
	Download = New("download", func(p *Pen) {
		p.Soft(p.Bend(P{4, 15.5}, P{4, 20.3, 1}, P{20, 20.3, 1}, P{20, 15.5}))
		p.Line("M12 3.5v11.8M7 10.5l5 5 5-5")
	})
	Upload = New("upload", func(p *Pen) {
		p.Soft(p.Bend(P{4, 15.5}, P{4, 20.3, 1}, P{20, 20.3, 1}, P{20, 15.5}))
		p.Line("M12 15.5V3.7M7 8.5l5-5 5 5")
	})
	External = New("external", func(p *Pen) {
		p.Soft(p.Bend(P{10.5, 4.5}, P{4, 4.5, 1}, P{4, 20, 1}, P{19.5, 20, 1}, P{19.5, 13.5}))
		p.Line("M15 3.5h5.5V9M20.2 3.8L11 13")
	})
	LogIn = New("log-in", func(p *Pen) {
		p.Soft(p.Bend(P{13, 3.8}, P{20, 3.8, 1}, P{20, 20.2, 1}, P{13, 20.2}))
		p.Line("M3.5 12h11M10 7.5l4.5 4.5-4.5 4.5")
	})
	LogOut = New("log-out", func(p *Pen) {
		p.Soft(p.Bend(P{11, 3.8}, P{4, 3.8, 1}, P{4, 20.2, 1}, P{11, 20.2}))
		p.Line("M9.5 12h11M16 7.5l4.5 4.5-4.5 4.5")
	})
	Filter = New("filter", func(p *Pen) {
		p.Body(p.Poly(P{3, 4, .5}, P{21, 4, .5}, P{14.5, 12.3, .3}, P{14.5, 18, .3}, P{9.5, 20.8, .4}, P{9.5, 12.3, .3}))
	})
	Play  = New("play", func(p *Pen) { p.Body(p.Poly(P{6, 3.5, .7}, P{20.5, 12, .7}, P{6, 20.5, .7})) })
	Pause = New("pause", func(p *Pen) { p.Body(p.Rect(4.5, 4, 5.2, 16)); p.Body(p.Rect(14.3, 4, 5.2, 16)) })
	Stop  = New("stop", func(p *Pen) { p.Body(p.Rect(4.5, 4.5, 15, 15)) })
	Mic   = New("mic", func(p *Pen) {
		p.Body(p.Poly(P{8.5, 2.7, 2}, P{15.5, 2.7, Facet}, P{15.5, 14.7, 2}, P{8.5, 14.7, 2}))
		p.Soft("M5 11.5a7 7 0 0 0 14 0")
		p.Line("M12 18.7v2.6")
	})
	Volume = New("volume", func(p *Pen) {
		p.Body(p.Poly(P{3, 9, .4}, P{7.2, 9, .3}, P{12.5, 4.3, .3}, P{12.5, 19.7, .3}, P{7.2, 15, .3}, P{3, 15, .4}))
		p.Soft("M16 8.9a4.4 4.4 0 0 1 0 6.2M18.7 6.2a8.2 8.2 0 0 1 0 11.6")
	})
	Code     = New("code", func(p *Pen) { p.Line("M7.5 7l-5 5 5 5M16.5 7l5 5-5 5"); p.Soft("M13.7 4.5l-3.4 15") })
	Terminal = New("terminal", func(p *Pen) {
		p.Body(p.Rect(3, 4, 18, 16))
		p.Mark("M7 9.3l3 3-3 3M12.7 15.3h4")
	})
)

// Data and layout.
var (
	Table = New("table", func(p *Pen) {
		p.Body(p.Rect(3, 4, 18, 16))
		p.Mark("M3 10h18M3 15h18M9.3 10V20")
	})
	Columns   = New("columns", func(p *Pen) { p.Body(p.Rect(3, 4, 18, 16)); p.Mark("M9 4v16M15 4v16") })
	PanelLeft = New("panel-left", func(p *Pen) { p.Body(p.Rect(3, 4, 18, 16)); p.Mark("M9 4v16") })
	Grid      = New("grid", func(p *Pen) {
		p.Body(p.Rect(3.5, 3.5, 7, 7))
		p.Body(p.Rect(13.5, 3.5, 7, 7))
		p.Body(p.Rect(3.5, 13.5, 7, 7))
		p.Body(p.Rect(13.5, 13.5, 7, 7))
	})
	List = New("list", func(p *Pen) {
		p.Soft("M9 6h11.5M9 12h11.5M9 18h7")
		p.Dot(4.3, 6)
		p.Dot(4.3, 12)
		p.Dot(4.3, 18)
	})
	Kanban = New("kanban", func(p *Pen) {
		p.Body(p.Rect(3, 3.5, 3.8, 17))
		p.Body(p.Rect(10.1, 3.5, 3.8, 10))
		p.Body(p.Rect(17.2, 3.5, 3.8, 13.5))
	})
	Database = New("database", func(p *Pen) {
		p.Body(p.Free("M4 6.5C4 4.5 7.6 3 12 3h3L20 6v11.5c0 2-3.6 3.5-8 3.5s-8-1.5-8-3.5Z", 4, 3, 16, 18))
		p.Mark("M4 7.2c1 1.7 4.2 2.8 8 2.8s7-1.1 8-2.8M4 12.9c1 1.7 4.2 2.8 8 2.8s7-1.1 8-2.8")
	})
	Server = New("server", func(p *Pen) {
		p.Body(p.Rect(3, 3.3, 18, 6.9))
		p.Body(p.Rect(3, 13.8, 18, 6.9))
		p.MarkDot(7.2, 6.75)
		p.MarkDot(7.2, 17.25)
	})
	Layers = New("layers", func(p *Pen) {
		p.Body(p.Poly(P{12, 2.8, .4}, P{21.2, 7.8, .4}, P{12, 12.8, .4}, P{2.8, 7.8, .4}))
		p.Soft("M3.2 12.3L12 17l8.8-4.7M3.2 16.5L12 21.2l8.8-4.7")
	})
	Tree = New("tree", func(p *Pen) {
		p.Soft(p.Bend(P{6, 16}, P{6, 12.2, .5}, P{18, 12.2, .5}, P{18, 16}) + "M12 8v4.2")
		p.Body(p.Rect(8.7, 2.8, 6.6, 5.4))
		p.Body(p.Rect(2.7, 15.8, 6.6, 5.4))
		p.Body(p.Rect(14.7, 15.8, 6.6, 5.4))
	})
	Timeline = New("timeline", func(p *Pen) {
		p.Body(p.Disc(6, 6, 2.8))
		p.Body(p.Disc(6, 18, 2.8))
		p.Soft("M6 11.2v1.6")
		p.Line("M12.5 6h8M12.5 18h5")
	})
	Hash     = New("hash", func(p *Pen) { p.Soft("M4.5 9h16M3.5 15h16"); p.Line("M9.5 4l-2 16M16.5 4l-2 16") })
	ChartBar = New("chart-bar", func(p *Pen) {
		p.Body(p.Rect(3, 12.5, 3.8, 8))
		p.Body(p.Rect(10.1, 8, 3.8, 12.5))
		p.Body(p.Rect(17.2, 3.5, 3.8, 17))
	})
	ChartLine = New("chart-line", func(p *Pen) {
		p.Soft(p.Bend(P{3.5, 3.5}, P{3.5, 20.5, 1}, P{20.5, 20.5}))
		p.Line("M7.5 15.5l4-5 3.3 3L20.5 6")
	})
	ChartPie = New("chart-pie", func(p *Pen) {
		p.Body(p.Free("M10.5 13.5V5A8.5 8.5 0 1 0 19 13.5Z", 2, 5, 17, 17))
		p.Body(p.Free("M14.2 2.8h.9L21.2 8.9v.9h-7Z", 14.2, 2.8, 7, 7))
	})
)
