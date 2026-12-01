//go:build !windows

package robustio

import "os"

func open(name string) (*os.File, error) { return os.Open(name) }
