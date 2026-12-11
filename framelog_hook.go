package ggui

import (
	"fmt"
	"os"

	"github.com/ironpark/ggui/internal/framestats"
)

// logFramesIfAsked starts the frame log GGUI_FRAMELOG names, if it is set,
// to run while the app does, and returns what stops it. A log that cannot
// be opened is reported and the app runs on without it.
func logFramesIfAsked() (stop func()) {
	if err := framestats.StartEnvLog(); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
	return framestats.StopEnvLog
}
