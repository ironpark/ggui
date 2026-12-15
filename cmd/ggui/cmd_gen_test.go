package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ironpark/ggui/cmd/ggui/internal/gen"
)

func TestRunGen(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	src := `package sample

import (
	"image/color"

	"github.com/ironpark/ggui"
)

//gguigen:fluent
//gguigen:prop Fill color.Color bind field=fill src=fillSrc
type CardWidget struct {
	fill    color.Color
	fillSrc ggui.Source[color.Color]
}
`
	if err := os.WriteFile(filepath.Join(dir, "card.go"), []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	outPath := filepath.Join(dir, gen.DefaultOutFilename)

	// 1. --check fails before generation.
	var out, errOut bytes.Buffer
	err := runGen([]string{dir}, nil, gen.Options{Check: true}, &out, &errOut)
	if !errors.Is(err, errFailed) {
		t.Fatalf("runGen(--check missing) = %v, want errFailed", err)
	}
	if !strings.Contains(errOut.String(), "drift detected") {
		t.Fatalf("stderr = %q, want drift detected", errOut.String())
	}

	// 2. Write mode creates the file.
	out.Reset()
	errOut.Reset()
	if err := runGen([]string{dir}, nil, gen.Options{}, &out, &errOut); err != nil {
		t.Fatalf("runGen(write) = %v, want nil", err)
	}
	if !strings.Contains(out.String(), "wrote "+outPath) {
		t.Fatalf("stdout = %q, want wrote %s", out.String(), outPath)
	}

	// 3. --check passes once generated.
	out.Reset()
	errOut.Reset()
	if err := runGen([]string{dir}, nil, gen.Options{Check: true}, &out, &errOut); err != nil {
		t.Fatalf("runGen(--check clean) = %v, want nil (stderr=%q)", err, errOut.String())
	}

	// 4. Extra arguments after -- are a usage error.
	if err := runGen([]string{dir}, []string{"extra"}, gen.Options{}, &out, &errOut); !errors.Is(err, errUsage) {
		t.Fatalf("runGen(rest) = %v, want errUsage", err)
	}
}
