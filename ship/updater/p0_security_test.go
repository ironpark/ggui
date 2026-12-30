package updater

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestUpdaterApplyRejectsDowngrade(t *testing.T) {
	t.Parallel()
	pub, priv, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}
	mock := &mockApplier{}
	u, err := New(Config{
		FeedURL:        "https://example.com/appcast.xml",
		PublicKey:      pub,
		CurrentVersion: "2.0.0",
		StateDir:       t.TempDir(),
		CacheDir:       t.TempDir(),
		Applier:        mock,
	})
	if err != nil {
		t.Fatal(err)
	}

	payload := []byte("signed-old-version")
	sig, err := SignBytes(priv, payload)
	if err != nil {
		t.Fatal(err)
	}
	f := filepath.Join(t.TempDir(), "old.zip")
	if err := os.WriteFile(f, payload, 0o600); err != nil {
		t.Fatal(err)
	}

	for _, ver := range []string{"1.9.9", "2.0.0"} {
		upd := &DownloadedUpdate{
			Release: Release{
				Item:      Item{Version: ver},
				Enclosure: Enclosure{EdSignature: sig},
			},
			FilePath: f,
			Verified: true,
		}
		err := u.Apply(context.Background(), upd, ApplyOptions{})
		if !errors.Is(err, ErrDowngrade) {
			t.Errorf("Apply(%s against 2.0.0) = %v, want ErrDowngrade", ver, err)
		}
	}
	if mock.calls != 0 {
		t.Fatalf("applier was called %d times on downgrade attempts", mock.calls)
	}
}

func TestVerifyFileBoundedRejectsOversized(t *testing.T) {
	t.Parallel()
	pub, priv, err := GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}
	payload := make([]byte, 2048)
	sig, err := SignBytes(priv, payload)
	if err != nil {
		t.Fatal(err)
	}
	f := filepath.Join(t.TempDir(), "big.bin")
	if err := os.WriteFile(f, payload, 0o600); err != nil {
		t.Fatal(err)
	}

	if err := verifyFileBounded(pub, f, sig, "", 1024); !errors.Is(err, ErrDownloadTooLarge) {
		t.Fatalf("verifyFileBounded(oversized) = %v, want ErrDownloadTooLarge", err)
	}
	if err := verifyFileBounded(pub, f, sig, "", 2048); err != nil {
		t.Fatalf("verifyFileBounded(exact limit) = %v, want nil", err)
	}
}
