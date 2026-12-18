//go:build unix && !linux && !js

package webview

const ipcSocketFlags = 0

func createSHMMemfd(data []byte) (int, error) { return tempPayload(data) }

func immutablePayload(int) bool { return false }
