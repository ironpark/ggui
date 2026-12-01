package ggui

import (
	"fmt"
	"os"

	"github.com/ironpark/ggui/internal/kernel"
)

// recordIfAsked runs the recording kernel.RecordEnv asks for and exits, when
// it is set, and returns when it is not. A program that does not import
// package record has no tours: it says so and exits with status 2.
func recordIfAsked() {
	req, ok := os.LookupEnv(kernel.RecordEnv)
	if !ok {
		return
	}
	if kernel.Record == nil {
		fmt.Fprintf(os.Stderr, "ggui: %s is set, but this program has no tours to record: "+
			"it does not import github.com/ironpark/ggui/dev/record; "+
			"register one with record.Register (see docs/recording.md)\n", kernel.RecordEnv)
		os.Exit(2)
	}
	os.Exit(kernel.Record(req))
}
