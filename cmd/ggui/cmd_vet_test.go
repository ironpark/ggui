package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ironpark/ggui/cmd/ggui/internal/vet"
)

func TestRunVet(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	badPath := filepath.Join(dir, "bad.go")
	badSrc := `package p
func f(sig *StateValue[int]) {
	go func() {
		sig.Set(1)
	}()
}
`
	if err := os.WriteFile(badPath, []byte(badSrc), 0o600); err != nil {
		t.Fatal(err)
	}

	var out, errOut bytes.Buffer
	err := runVet([]string{dir}, nil, vet.Options{}, &out, &errOut)
	if !errors.Is(err, errFailed) {
		t.Fatalf("runVet(bad) = %v, want errFailed", err)
	}
	if !strings.Contains(out.String(), "[offthread]") {
		t.Fatalf("stdout = %q, want [offthread]", out.String())
	}

	// Clean file passes with exit 0.
	cleanDir := t.TempDir()
	cleanSrc := `package p
func ok() {}
`
	if err := os.WriteFile(filepath.Join(cleanDir, "ok.go"), []byte(cleanSrc), 0o600); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errOut.Reset()
	if err := runVet([]string{cleanDir}, nil, vet.Options{}, &out, &errOut); err != nil {
		t.Fatalf("runVet(clean) = %v, want nil", err)
	}
	if out.Len() != 0 {
		t.Fatalf("unexpected stdout on clean dir: %q", out.String())
	}

	// Test files are skipped unless --tests is set.
	testOnlyDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(testOnlyDir, "bad_test.go"), []byte(badSrc), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := runVet([]string{testOnlyDir}, nil, vet.Options{IncludeTests: false}, &out, &errOut); err != nil {
		t.Fatalf("runVet(tests=false) = %v, want nil", err)
	}
	if err := runVet([]string{testOnlyDir}, nil, vet.Options{IncludeTests: true}, &out, &errOut); !errors.Is(err, errFailed) {
		t.Fatalf("runVet(tests=true) = %v, want errFailed", err)
	}

	// Extra arguments after -- are a usage error.
	if err := runVet([]string{cleanDir}, []string{"extra"}, vet.Options{}, &out, &errOut); !errors.Is(err, errUsage) {
		t.Fatalf("runVet(rest) = %v, want errUsage", err)
	}
}

func TestRunVetExitCodes(t *testing.T) {
	t.Parallel()

	// Exit 0 on clean directory.
	cleanDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(cleanDir, "ok.go"), []byte("package p\nfunc ok() {}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := run([]string{"vet", cleanDir}, &out, &errOut); code != 0 {
		t.Fatalf("vet clean exit = %d, want 0 (stderr=%q)", code, errOut.String())
	}

	// Exit 1 when diagnostics are found.
	badDir := t.TempDir()
	badSrc := "package p\nfunc f(sig *StateValue[int]) { go sig.Set(1) }\n"
	if err := os.WriteFile(filepath.Join(badDir, "bad.go"), []byte(badSrc), 0o600); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errOut.Reset()
	if code := run([]string{"vet", badDir}, &out, &errOut); code != 1 {
		t.Fatalf("vet diagnostics exit = %d, want 1 (stdout=%q stderr=%q)", code, out.String(), errOut.String())
	}

	// Exit 2 on parse error.
	parseErrDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(parseErrDir, "broken.go"), []byte("package p\nfunc (\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errOut.Reset()
	if code := run([]string{"vet", parseErrDir}, &out, &errOut); code != 2 {
		t.Fatalf("vet parse error exit = %d, want 2 (stderr=%q)", code, errOut.String())
	}

	// Exit 2 on missing path.
	out.Reset()
	errOut.Reset()
	if code := run([]string{"vet", filepath.Join(cleanDir, "does-not-exist")}, &out, &errOut); code != 2 {
		t.Fatalf("vet missing path exit = %d, want 2 (stderr=%q)", code, errOut.String())
	}

	// Exit 2 on usage error (unexpected args after --).
	out.Reset()
	errOut.Reset()
	if code := run([]string{"vet", cleanDir, "--", "extra"}, &out, &errOut); code != 2 {
		t.Fatalf("vet usage error exit = %d, want 2 (stderr=%q)", code, errOut.String())
	}
}
