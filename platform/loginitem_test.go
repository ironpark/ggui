package platform

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSanitizeLoginID(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		in      string
		want    string
		wantErr bool
	}{
		{"com.example.app", "com.example.app", false},
		{"Hello World", "Hello World", false},
		{"a/b:c", "a_b_c", false},
		{" .com.example.app. ", "com.example.app", false},
		{"", "", true},
		{"   ", "", true},
		{"...", "", true},
	} {
		got, err := sanitizeLoginID(c.in)
		if c.wantErr {
			if err == nil {
				t.Errorf("sanitizeLoginID(%q) = %q, nil; want error", c.in, got)
			}
			continue
		}
		if err != nil || got != c.want {
			t.Errorf("sanitizeLoginID(%q) = %q, %v; want %q, nil", c.in, got, err, c.want)
		}
	}
	if err := SetOpenAtLogin("", true); err == nil {
		t.Error("SetOpenAtLogin with empty id succeeded; want error")
	}
	if _, err := OpenAtLogin("..."); err == nil {
		t.Error("OpenAtLogin with dot-only id succeeded; want error")
	}
}

func TestLaunchAgent(t *testing.T) {
	t.Parallel()
	got := string(launchAgent("com.example.a&b", "/Applications/A & B.app/Contents/MacOS/A <B>"))
	for _, want := range []string{
		"<key>Label</key>\n\t<string>com.example.a&amp;b</string>",
		"<array>\n\t\t<string>/Applications/A &amp; B.app/Contents/MacOS/A &lt;B&gt;</string>\n\t</array>",
		"<key>RunAtLoad</key>\n\t<true/>",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("plist lacks %q:\n%s", want, got)
		}
	}
	if p := launchAgentPath("/Users/me/Library/LaunchAgents", "com.example.app"); p != filepath.Join("/Users/me/Library/LaunchAgents", "com.example.app.plist") {
		t.Errorf("path = %q", p)
	}
}

func TestAutostartEntry(t *testing.T) {
	t.Parallel()
	got := string(autostartEntry("My App", `/opt/my app/100%$run"x\y`))
	want := "[Desktop Entry]\n" +
		"Type=Application\n" +
		"Name=My App\n" +
		`Exec="/opt/my app/100%%\\$run\\"x\\\\y"` + "\n" +
		"X-GNOME-Autostart-enabled=true\n"
	if got != want {
		t.Errorf("entry =\n%s\nwant\n%s", got, want)
	}
	if p := autostartPath("/home/me/.config/autostart", "hello"); p != filepath.Join("/home/me/.config/autostart", "hello.desktop") {
		t.Errorf("path = %q", p)
	}
	env := map[string]string{}
	getenv := func(k string) string { return env[k] }
	if d := autostartDir(getenv, "/home/me"); d != filepath.Join("/home/me", ".config", "autostart") {
		t.Errorf("default dir = %q", d)
	}
	env["XDG_CONFIG_HOME"] = filepath.Join(t.TempDir(), "cfg")
	if d := autostartDir(getenv, "/home/me"); d != filepath.Join(env["XDG_CONFIG_HOME"], "autostart") {
		t.Errorf("XDG dir = %q", d)
	}
	env["XDG_CONFIG_HOME"] = "relative"
	if d := autostartDir(getenv, "/home/me"); d != filepath.Join("/home/me", ".config", "autostart") {
		t.Errorf("relative XDG_CONFIG_HOME was used: %q", d)
	}
}

func TestRunCommandQuotes(t *testing.T) {
	t.Parallel()
	if got := runCommand(`C:\Program Files\App\app.exe`); got != `"C:\Program Files\App\app.exe"` {
		t.Errorf("got %s", got)
	}
	got := runCommand(`C:\Program Files\App\app.exe`, "--hidden", "two words", `say "hi"`, `C:\dir\`, `C:\my dir\`, "100%", "")
	want := `"C:\Program Files\App\app.exe" --hidden "two words" "say \"hi\"" C:\dir\ "C:\my dir\\" 100% ""`
	if got != want {
		t.Errorf("with args:\n got %s\nwant %s", got, want)
	}
}

func TestWindowsArg(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ in, want string }{
		{"", `""`},
		{"plain", "plain"},
		{"a b", `"a b"`},
		{"a\tb", "\"a\tb\""},
		{`a"b`, `a\"b`},
		{`a\"b`, `a\\\"b`},
		{`a\b`, `a\b`},
		{`a b\`, `"a b\\"`},
		{`a "b" \\`, `"a \"b\" \\\\"`},
		{"%PATH%", "%PATH%"},
	} {
		if got := windowsArg(c.in); got != c.want {
			t.Errorf("windowsArg(%q) = %s, want %s", c.in, got, c.want)
		}
	}
}

func TestLaunchAgentArgs(t *testing.T) {
	t.Parallel()
	got := string(launchAgent("com.example.app", "/x/App", "--hidden", `a "b" & <c>`, "100%"))
	want := "<array>\n" +
		"\t\t<string>/x/App</string>\n" +
		"\t\t<string>--hidden</string>\n" +
		"\t\t<string>a &#34;b&#34; &amp; &lt;c&gt;</string>\n" +
		"\t\t<string>100%</string>\n" +
		"\t</array>"
	if !strings.Contains(got, want) {
		t.Errorf("plist lacks %q:\n%s", want, got)
	}
}

func TestAutostartEntryArgs(t *testing.T) {
	t.Parallel()
	got := string(autostartEntry("app", "/opt/app", "--hidden", "two words", `say "hi"`, "100%u", `$HOME\x`))
	want := `Exec="/opt/app" "--hidden" "two words" "say \\"hi\\"" "100%%u" "\\$HOME\\\\x"` + "\n"
	if !strings.Contains(got, want) {
		t.Errorf("entry lacks %q:\n%s", want, got)
	}
}

func TestLoginFileRoundTrip(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "LaunchAgents", "com.example.app.plist")
	if on, err := loginFileExists(path); err != nil || on {
		t.Fatalf("before = %v, %v", on, err)
	}
	data := launchAgent("com.example.app", "/x/app")
	if err := setLoginFile(path, data, true); err != nil {
		t.Fatal(err)
	}
	if err := setLoginFile(path, data, true); err != nil {
		t.Fatalf("again: %v", err)
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != string(data) {
		t.Fatalf("written = %q, %v", got, err)
	}
	if on, err := loginFileExists(path); err != nil || !on {
		t.Fatalf("after = %v, %v", on, err)
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil || len(entries) != 1 {
		t.Fatalf("directory holds %v, %v; want the one file", entries, err)
	}
	for range 2 {
		if err := setLoginFile(path, nil, false); err != nil {
			t.Fatal(err)
		}
	}
	if on, err := loginFileExists(path); err != nil || on {
		t.Fatalf("removed = %v, %v", on, err)
	}
}
