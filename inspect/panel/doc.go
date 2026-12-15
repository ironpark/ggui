// Package panel is the widget inspector's panel: a CanvasOverlay in the shape
// of a browser's element panel, showing the frames of the inspect package
// that Window.OnInspect hands out. Importing it registers it, so that
// Window.Inspector and the key AppConfig.Inspector binds turn it on:
//
//	import _ "github.com/ironpark/ggui/inspect/panel"
//
// It ships only in builds tagged ggui_inspector; without the tag the
// package is empty and Window.Inspector does nothing, so a release binary
// carries none of it. Window.OnInspect needs neither the import nor the tag.
package panel
