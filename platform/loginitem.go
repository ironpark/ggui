package platform

import (
	"encoding/xml"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/ironpark/ggui/internal/robustio"
)

// SetOpenAtLogin has the system open the app when the user logs in, or
// stops it doing so. It registers the executable running now, so call it
// from the installed app, and again after the app moves. It may be called
// from any goroutine, before Run too.
//
// id names the registration, typically ggui.AppID() (a reverse-DNS id such
// as "com.example.editor"). Keep it the same from one release to the next,
// so that a later version finds what an earlier one registered. Characters
// not valid in a file or registry name are replaced with underscores; an
// empty id is rejected.
//
// args are passed to the app when the system opens it, each as one
// argument, whatever spaces, quotes or percent signs it holds, and
// registering again replaces them. With them, an app the system opens can
// tell it was not opened by the user, and start in its tray rather than in
// a window:
//
//	platform.SetOpenAtLogin(ggui.AppID(), true, "--hidden")
//
//	// and in main, before Run:
//	if slices.Contains(os.Args[1:], "--hidden") {
//		app.Setup(app.HideToTray)
//	}
//
// macOS is given a LaunchAgent, ~/Library/LaunchAgents/<id>.plist, run at
// load; from the next login it lists the app under Login Items in System
// Settings, where the user can turn it off. Windows is given a value in the
// user's HKCU\Software\Microsoft\Windows\CurrentVersion\Run key, which
// Task Manager's Startup apps list shows. Linux and the BSDs are given an
// XDG autostart entry, $XDG_CONFIG_HOME/autostart/<id>.desktop (or
// $SNAP_USER_DATA/.config/autostart/<id>.desktop inside a confined Snap).
// Inside a Flatpak sandbox, SetOpenAtLogin uses the XDG Desktop Portal
// Background interface (org.freedesktop.portal.Background) for the Flatpak
// app itself (id is still validated, arguments containing whitespace, quotes,
// backslashes, control characters, $, or % return ErrUnsupported, and because
// the portal may show an interactive prompt, UI handlers should call it via
// ggui.Async); OpenAtLogin returns ErrUnsupported in Flatpak because the
// portal provides no read-only query API. The browser has nothing of the
// kind, and there both return an error wrapping ErrUnsupported (and
// errors.ErrUnsupported).
func SetOpenAtLogin(id string, enabled bool, args ...string) error {
	safeID, err := sanitizeLoginID(id)
	if err != nil {
		return err
	}
	return setOpenAtLogin(safeID, enabled, args)
}

// OpenAtLogin reports whether the app named id is registered to open at
// login, as SetOpenAtLogin registers it, with whatever arguments. On
// Windows an entry the user turned off in Task Manager counts as not
// registered.
func OpenAtLogin(id string) (bool, error) {
	safeID, err := sanitizeLoginID(id)
	if err != nil {
		return false, err
	}
	return openAtLogin(safeID)
}

// loginExecutable is the path of the running executable, links resolved:
// inside an app bundle, its Contents/MacOS/<name>.
func loginExecutable() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	return exe, nil
}

// sanitizeLoginID makes id a single file and registry value name: control
// characters and path/registry separators become underscores, and leading
// or trailing dots and spaces are trimmed. An empty result is rejected so a
// blank or punctuation-only id never touches a shared name.
func sanitizeLoginID(id string) (string, error) {
	name := strings.Map(func(r rune) rune {
		switch {
		case r < ' ', strings.ContainsRune(`/\:*?"<>|`, r):
			return '_'
		}
		return r
	}, id)
	name = strings.Trim(name, ". ")
	if name == "" {
		return "", errors.New("platform: login item id is empty")
	}
	return name, nil
}

// launchAgentPath is where the LaunchAgent named id lives in dir, the
// user's ~/Library/LaunchAgents.
func launchAgentPath(dir, id string) string { return filepath.Join(dir, id+".plist") }

// launchAgent is the property list of a LaunchAgent, labelled id, that
// runs exe with args when it is loaded, which a user's agents are at
// login. launchd runs it directly, with no shell between, so each argument
// is one string of the array, escaped only as XML.
func launchAgent(id, exe string, args ...string) []byte {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key>
	<string>`)
	xmlText(&b, id)
	b.WriteString(`</string>
	<key>ProgramArguments</key>
	<array>
		<string>`)
	xmlText(&b, exe)
	b.WriteString(`</string>`)
	for _, a := range args {
		b.WriteString("\n\t\t<string>")
		xmlText(&b, a)
		b.WriteString("</string>")
	}
	b.WriteString(`
	</array>
	<key>RunAtLoad</key>
	<true/>
</dict>
</plist>
`)
	return []byte(b.String())
}

// xmlText writes s to b escaped as XML character data.
func xmlText(b *strings.Builder, s string) {
	// Writing to a strings.Builder does not fail.
	_ = xml.EscapeText(b, []byte(s))
}

// autostartDir is the XDG autostart directory, given the environment:
// $XDG_CONFIG_HOME/autostart, or ~/.config/autostart where that is unset
// or not absolute, as the specification says to treat it.
func autostartDir(getenv func(string) string, home string) string {
	config := getenv("XDG_CONFIG_HOME")
	if !filepath.IsAbs(config) {
		config = filepath.Join(home, ".config")
	}
	return filepath.Join(config, "autostart")
}

// autostartPath is where the autostart entry named id lives in dir.
func autostartPath(dir, id string) string { return filepath.Join(dir, id+".desktop") }

// autostartEntry is the desktop entry that starts exe with args at login,
// shown to the user as name.
func autostartEntry(name, exe string, args ...string) []byte {
	var exec strings.Builder
	exec.WriteString(execArg(exe))
	for _, a := range args {
		exec.WriteString(" " + execArg(a))
	}
	return []byte("[Desktop Entry]\n" +
		"Type=Application\n" +
		"Name=" + desktopString(name) + "\n" +
		"Exec=" + desktopString(exec.String()) + "\n" +
		"X-GNOME-Autostart-enabled=true\n")
}

// execArg quotes s as one argument of a desktop entry's Exec key: in
// double quotes, with the characters the specification reserves inside
// them escaped, and a percent sign doubled so it is not a field code.
func execArg(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"', '`', '$', '\\':
			b.WriteByte('\\')
		case '%':
			b.WriteByte('%')
		}
		b.WriteRune(r)
	}
	b.WriteByte('"')
	return b.String()
}

// desktopString escapes s as a desktop entry's string value, whose
// backslashes and line breaks are escaped before any rule of the key's own
// applies.
func desktopString(s string) string {
	return strings.NewReplacer(`\`, `\\`, "\n", `\n`, "\r", `\r`, "\t", `\t`).Replace(s)
}

// runCommand is the data of the Run value that starts exe with args: its
// path in quotes, as Windows reads a path that may hold a space, then each
// argument quoted as syscall.EscapeArg quotes one, which is how the C
// runtime and CommandLineToArgvW, and so os.Args, split them again.
func runCommand(exe string, args ...string) string {
	var cmd strings.Builder
	cmd.WriteString(`"` + exe + `"`)
	for _, a := range args {
		cmd.WriteString(" " + windowsArg(a))
	}
	return cmd.String()
}

// windowsArg is syscall.EscapeArg, which only Windows builds have: s as it
// is when it holds no space, tab, quote or backslash; otherwise each quote
// escaped with a backslash and the backslashes before it doubled, and s
// put in quotes when it holds a space or tab, the backslashes before the
// closing quote doubled too. The empty argument is "".
func windowsArg(s string) string {
	if s == "" {
		return `""`
	}
	special, space := false, false
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '"', '\\':
			special = true
		case ' ', '\t':
			space = true
		}
	}
	if !special && !space {
		return s
	}
	if !special {
		return `"` + s + `"`
	}
	var b strings.Builder
	if space {
		b.WriteByte('"')
	}
	slashes := writeEscapedArg(&b, s)
	if space {
		for ; slashes > 0; slashes-- {
			b.WriteByte('\\')
		}
		b.WriteByte('"')
	}
	return b.String()
}

// writeEscapedArg writes s to b with each quote escaped with a backslash
// and the backslashes before it doubled, and returns how many backslashes
// s ends with, which a closing quote doubles too.
func writeEscapedArg(b *strings.Builder, s string) int {
	slashes := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch c {
		case '\\':
			slashes++
		case '"':
			for ; slashes > 0; slashes-- {
				b.WriteByte('\\')
			}
			b.WriteByte('\\')
		default:
			slashes = 0
		}
		b.WriteByte(c)
	}
	return slashes
}

// setLoginFile writes data to path when enabled, or removes path when not,
// a file already gone included.
func setLoginFile(path string, data []byte, enabled bool) error {
	if !enabled {
		if err := robustio.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		return nil
	}
	return robustio.ReplaceFile(path, data, 0o644)
}

// loginFileExists reports whether the login item at path is there.
func loginFileExists(path string) (bool, error) {
	_, err := os.Stat(path)
	switch {
	case err == nil:
		return true, nil
	case errors.Is(err, fs.ErrNotExist):
		return false, nil
	}
	return false, err
}
