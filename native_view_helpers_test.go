package ggui

// leaseGen is h's lease generation now: what the engine view of a WebView
// leased under it reports with.
func (h *nativeHost) leaseGen() uint64 {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.gen
}
