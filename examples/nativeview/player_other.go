//go:build (!darwin || ios) && !windows

package main

import "github.com/ironpark/ggui"

type player struct{ host *ggui.NativeHost }

func newPlayer() *player { return nil }

func (*player) Open(string)   {}
func (*player) SetMuted(bool) {}
func (*player) Close()        {}
