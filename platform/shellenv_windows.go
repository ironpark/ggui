//go:build windows

package platform

import (
	"context"
	"fmt"
	"os"

	"golang.org/x/sys/windows"
)

func shellEnv(ctx context.Context) (map[string]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("platform: shell env: %w", err)
	}
	var tok windows.Token
	err := windows.OpenProcessToken(
		windows.CurrentProcess(),
		windows.TOKEN_QUERY|windows.TOKEN_DUPLICATE,
		&tok,
	)
	if err != nil {
		return nil, fmt.Errorf("platform: open process token: %w", err)
	}
	defer tok.Close()

	entries, err := tok.Environ(false)
	if err != nil {
		return nil, fmt.Errorf("platform: read user environment block: %w", err)
	}
	return parseEnvironStrings(entries), nil
}

func loadShellEnv() error {
	fresh, err := shellEnv(context.Background())
	if err != nil {
		return err
	}
	return mergeWindowsShellEnv(fresh, os.Environ(), os.Setenv)
}
