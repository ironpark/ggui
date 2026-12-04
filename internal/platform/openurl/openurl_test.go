package openurl

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestFourCCConstants(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		got  uint32
		want uint32
	}{
		{"KInternetEventClass", KInternetEventClass, FourCC('G', 'U', 'R', 'L')},
		{"KAEGetURL", KAEGetURL, FourCC('G', 'U', 'R', 'L')},
		{"KCoreEventClass", KCoreEventClass, FourCC('a', 'e', 'v', 't')},
		{"KAEOpenDocuments", KAEOpenDocuments, FourCC('o', 'd', 'o', 'c')},
		{"KeyDirectObject", KeyDirectObject, FourCC('-', '-', '-', '-')},
		{"TypeFileURL", TypeFileURL, FourCC('f', 'u', 'r', 'l')},
	}
	for _, tc := range cases {
		if tc.got != tc.want {
			t.Errorf("%s = 0x%08X, want 0x%08X", tc.name, tc.got, tc.want)
		}
	}
}

func TestClassifyArgsURLSchemes(t *testing.T) {
	t.Parallel()
	args := []string{
		"myapp://oauth/callback?code=abc&state=1",
		"myapp://x/y?z=1",
		"mailto:a@b",
		"custom+v1.2-beta://host/path",
		"HTTPS://example.com/deep",
		"urn:isbn:0451450523",
	}
	urls, files := ClassifyArgs(args, "/work", func(string) bool { return false })
	if !slices.Equal(urls, args) {
		t.Fatalf("urls = %q, want %q", urls, args)
	}
	if len(files) != 0 {
		t.Fatalf("files = %q, want empty", files)
	}
}

func TestClassifyArgsWindowsDriveAndUNCPaths(t *testing.T) {
	t.Parallel()
	existing := map[string]bool{
		`C:\Users\alice\notes.md`:   true,
		`D:relative.txt`:            true,
		`\\server\share\report.pdf`: true,
	}
	args := []string{
		`C:\Users\alice\notes.md`,
		`D:relative.txt`,
		`\\server\share\report.pdf`,
		`C:\missing\file.txt`,
	}
	urls, files := ClassifyArgs(args, "/work", func(p string) bool { return existing[p] })
	if len(urls) != 0 {
		t.Fatalf("drive/UNC paths misclassified as URLs: %q", urls)
	}
	wantFiles := []string{
		`C:\Users\alice\notes.md`,
		`D:relative.txt`,
		`\\server\share\report.pdf`,
	}
	if !slices.Equal(files, wantFiles) {
		t.Fatalf("files = %q, want %q", files, wantFiles)
	}
}

func TestClassifyArgsFileURIs(t *testing.T) {
	t.Parallel()
	args := []string{
		"file:///tmp/my%20file.txt",
		"file://localhost/tmp/%ED%95%9C%EA%B8%80%20%F0%9F%8E%89.txt",
		"file:///C:/Users/Alice/My%20Docs/a+b.txt",
		"file://otherhost/share/remote.txt",
		"FILE:///tmp/upper%20scheme.txt",
		"file:///tmp/evil%00.txt",
		"file://localhost/tmp/a%00b",
		"file://%ZZ/broken",
		"file:opaque",
	}
	urls, files := ClassifyArgs(args, "/work", func(string) bool { return false })

	wantURLs := []string{"file://otherhost/share/remote.txt"}
	if !slices.Equal(urls, wantURLs) {
		t.Fatalf("urls = %q, want %q", urls, wantURLs)
	}

	wantFiles := []string{
		filepath.FromSlash("/tmp/my file.txt"),
		filepath.FromSlash("/tmp/한글 🎉.txt"),
		filepath.FromSlash("C:/Users/Alice/My Docs/a+b.txt"),
		filepath.FromSlash("/tmp/upper scheme.txt"),
	}
	if !slices.Equal(files, wantFiles) {
		t.Fatalf("files = %q, want %q", files, wantFiles)
	}
}

func TestClassifyArgsFlagsAndDoubleDash(t *testing.T) {
	t.Parallel()
	baseDir := "/workspace"
	dashFile := filepath.Clean(filepath.Join(baseDir, "-leading-dash.txt"))
	normalFile := filepath.Clean(filepath.Join(baseDir, "doc.md"))
	existing := map[string]bool{
		dashFile:   true,
		normalFile: true,
	}

	args := []string{
		"-psn_0_12345",
		"-v",
		"--profile=dev",
		"doc.md",
		"--",
		"-leading-dash.txt",
		"myapp://after-dash",
	}
	urls, files := ClassifyArgs(args, baseDir, func(p string) bool { return existing[p] })

	wantURLs := []string{"myapp://after-dash"}
	if !slices.Equal(urls, wantURLs) {
		t.Fatalf("urls = %q, want %q", urls, wantURLs)
	}
	wantFiles := []string{normalFile, dashFile}
	if !slices.Equal(files, wantFiles) {
		t.Fatalf("files = %q, want %q", files, wantFiles)
	}
}

func TestClassifyArgsRelativeResolutionAndStatFilter(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	sub := filepath.Join(dir, "sub")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	f1 := filepath.Join(dir, "hello.txt")
	f2 := filepath.Join(sub, "nested file.md")
	if err := os.WriteFile(f1, []byte("hi"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f2, []byte("nested"), 0o600); err != nil {
		t.Fatal(err)
	}

	args := []string{
		"",
		"hello.txt",
		"./sub/../sub/nested file.md",
		"does-not-exist.txt",
		"not_a_scheme:foo",
		"1bad:foo",
		"foo/bar:baz",
		"x:single-letter-nonexistent",
		f1,
	}
	urls, files := ClassifyArgs(args, dir, DefaultStat)
	if len(urls) != 0 {
		t.Fatalf("urls = %q, want empty", urls)
	}
	wantFiles := []string{f1, f2, f1}
	if !slices.Equal(files, wantFiles) {
		t.Fatalf("files = %q, want %q", files, wantFiles)
	}
}

func TestClassifyArgsWindowsDriveRootRelative(t *testing.T) {
	t.Parallel()
	existing := map[string]bool{
		`C:\foo\bar.txt`:           true,
		`C:\baz.txt`:               true,
		`\\server\share\docs\a.md`: true,
	}

	urls, files := ClassifyArgs([]string{`\foo\bar.txt`, `\foo\..\baz.txt`}, `C:\Users\alice\docs`, func(p string) bool { return existing[p] })
	if len(urls) != 0 {
		t.Fatalf("urls = %q, want empty", urls)
	}
	want := []string{`C:\foo\bar.txt`, `C:\baz.txt`}
	if !slices.Equal(files, want) {
		t.Fatalf("drive-root-relative files = %q, want %q", files, want)
	}

	urls, files = ClassifyArgs([]string{`\docs\a.md`}, `\\server\share\sub`, func(p string) bool { return existing[p] })
	if len(urls) != 0 {
		t.Fatalf("urls = %q, want empty", urls)
	}
	wantUNC := []string{`\\server\share\docs\a.md`}
	if !slices.Equal(files, wantUNC) {
		t.Fatalf("UNC root-relative files = %q, want %q", files, wantUNC)
	}
}

func TestClassifyArgsNilStatDoesNotPanic(t *testing.T) {
	t.Parallel()
	urls, files := ClassifyArgs([]string{"myapp://ok", "plain.txt", "file:///tmp/a.txt"}, "/work", nil)
	if !slices.Equal(urls, []string{"myapp://ok"}) {
		t.Fatalf("urls = %q", urls)
	}
	if !slices.Equal(files, []string{filepath.FromSlash("/tmp/a.txt")}) {
		t.Fatalf("files = %q", files)
	}
}
