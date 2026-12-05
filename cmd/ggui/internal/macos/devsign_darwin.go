//go:build darwin

package macos

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/ironpark/ggui/cmd/ggui/internal/machosign"
	"github.com/ironpark/zapp/pkg/plist"
	zmacos "github.com/ironpark/zapp/pkg/signing/macos"
)

// listKeychainIdentities returns valid signing identities from the macOS
// keychain using zapp's security find-identity wrapper.
func listKeychainIdentities(ctx context.Context) ([]KeychainIdentity, error) {
	ids, err := zmacos.ListIdentities(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]KeychainIdentity, len(ids))
	for i, id := range ids {
		out[i] = KeychainIdentity{
			Fingerprint: id.Fingerprint,
			Description: id.Description,
			Type:        id.Type,
		}
	}
	return out, nil
}

// signDevPath signs a dev bundle or standalone binary on macOS.
// Ad-hoc bundles use pure-Go machosign; keychain identities invoke codesign
// with --timestamp=none (offline, fast, no hardened runtime) so TCC
// permissions persist across rebuilds without slowing down the dev loop.
func signDevPath(ctx context.Context, ds DevSigning, path string, isBundle bool, identifier string) error {
	if ds.AdHoc() {
		if isBundle {
			return signAdHoc(path, ds.Entitlements)
		}
		if ds.Entitlements == "" && identifier == "" {
			return nil
		}
		ents, err := readEntitlements(ds.Entitlements)
		if err != nil {
			return err
		}
		return machosign.SignFile(path, machosign.Options{
			Identifier:   identifier,
			Entitlements: ents,
		})
	}
	if isBundle {
		if err := signNestedKeychain(ctx, ds, path); err != nil {
			return err
		}
	}
	args := []string{"--force", "--sign", ds.Target, "--timestamp=none"}
	if !isBundle && identifier != "" {
		args = append(args, "--identifier", identifier)
	}
	if ds.Entitlements != "" {
		args = append(args, "--entitlements", ds.Entitlements)
	}
	args = append(args, path)
	return runCodesign(ctx, ds.Display, args...)
}

func signNestedKeychain(ctx context.Context, ds DevSigning, app string) error {
	contents := filepath.Join(app, "Contents")
	var mainExe string
	if info, err := os.ReadFile(filepath.Join(contents, "Info.plist")); err == nil {
		if d, err := plist.ParseDict(info); err == nil {
			mainExe, _ = d["CFBundleExecutable"].(string)
		}
	}
	macosDir := filepath.Join(contents, "MacOS")
	entries, err := os.ReadDir(macosDir)
	if err != nil {
		return nil
	}
	for _, e := range entries {
		if e.IsDir() || e.Name() == mainExe {
			continue
		}
		if err := runCodesign(ctx, ds.Display, "--force", "--sign", ds.Target, "--timestamp=none", filepath.Join(macosDir, e.Name())); err != nil {
			return err
		}
	}
	return nil
}

func runCodesign(ctx context.Context, display string, args ...string) error {
	cmd := exec.CommandContext(ctx, "codesign", args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(out))
		hint := ""
		if strings.Contains(msg, "errSecInternalComponent") {
			hint = "; keychain may be locked (unlock it with `security unlock-keychain` or pass --sign - to sign ad hoc)"
		}
		if msg != "" {
			return fmt.Errorf("codesign %s: %s%s", display, msg, hint)
		}
		return fmt.Errorf("codesign %s: %w%s", display, err, hint)
	}
	return nil
}
