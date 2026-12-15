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
