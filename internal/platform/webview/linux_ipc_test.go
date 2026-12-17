package webview

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func TestIPCFrameRoundTrip(t *testing.T) {
	msg, err := makeIPCMessage(MethodCreateView, 42, IPCCreateView{
		ViewID:              7,
		StoreID:             "node-a:dev",
		Ephemeral:           true,
		ProxyURL:            "http://127.0.0.1:9999",
		BlockDirectLoopback: true,
		DisableWebRTC:       true,
		CustomSchemes:       []string{"mako-artifact"},
	})
	if err != nil {
		t.Fatalf("makeIPCMessage: %v", err)
	}
	frame, err := encodeIPCFrame(msg, 0)
	if err != nil {
		t.Fatalf("encodeIPCFrame: %v", err)
	}

	got, numFDs, consumed, err := decodeIPCFrame(frame)
	if err != nil {
		t.Fatalf("decodeIPCFrame: %v", err)
	}
	if consumed != len(frame) {
		t.Fatalf("consumed = %d, want %d", consumed, len(frame))
	}
	if numFDs != 0 || got.Method != MethodCreateView || got.ID != 42 {
		t.Fatalf("decoded = (%+v, fds=%d), want create_view id=42 fds=0", got, numFDs)
	}
	params, err := decodeIPCParams[IPCCreateView](got)
	if err != nil {
		t.Fatalf("decodeIPCParams: %v", err)
	}
	if params.ViewID != 7 || params.StoreID != "node-a:dev" || !params.BlockDirectLoopback || !params.DisableWebRTC {
		t.Fatalf("params = %+v", params)
	}
}

func TestIPCFrameRejectsInvalidHeadersAndFDCounts(t *testing.T) {
	// Bad magic.
	bad := make([]byte, ipcHeaderSize+4)
	copy(bad[0:4], "NOPE")
	if _, _, _, err := decodeIPCFrame(bad); err == nil {
		t.Fatal("expected error for bad magic")
	}

	// Oversized payload length must be rejected before allocating.
	oversize := make([]byte, ipcHeaderSize)
	copy(oversize[0:4], ipcMagic[:])
	oversize[4] = ipcVersion
	binary.BigEndian.PutUint32(oversize[8:12], maxIPCFramePayload+1)
	if _, _, err := decodeIPCFrameHeader(oversize); err == nil {
		t.Fatal("expected error for oversized payload")
	}

	// Excess FDs rejected.
	tooManyFDs := make([]byte, ipcHeaderSize)
	copy(tooManyFDs[0:4], ipcMagic[:])
	tooManyFDs[4] = ipcVersion
	binary.BigEndian.PutUint16(tooManyFDs[6:8], maxIPCFrameFDs+1)
	binary.BigEndian.PutUint32(tooManyFDs[8:12], 10)
	if _, _, err := decodeIPCFrameHeader(tooManyFDs); err == nil {
		t.Fatal("expected error for too many FDs")
	}

	// DMA-BUF frame with mismatched FD count rejected.
	dmaMsg, err := makeIPCMessage(EventFrameDMABuf, 0, IPCFrameDMABuf{
		ViewID:      1,
		BufferID:    1,
		Gen:         1,
		Width:       64,
		Height:      64,
		FourCC:      DRMFormatARGB8888,
		Planes:      []IPCPlaneMeta{{Stride: 256, Offset: 0, Modifier: 0}},
		HasSyncFile: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := encodeIPCFrame(dmaMsg, 1) // needs 2 (1 plane + 1 sync_file)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := decodeIPCFrame(raw); err == nil {
		t.Fatal("expected FD count mismatch error")
	}
}

func FuzzDecodeIPCFrame(f *testing.F) {
	// Seed with valid control, DMA-BUF, SHM, and scheme frames.
	seeds := []struct {
		method string
		params any
		fds    int
	}{
		{MethodResize, IPCResize{ViewID: 1, Width: 800, Height: 600, Scale: 2.0}, 0},
		{MethodReleaseBuffer, IPCReleaseBuffer{ViewID: 1, BufferID: 3, Gen: 2}, 0},
		{EventFrameDMABuf, IPCFrameDMABuf{
			ViewID:      1,
			BufferID:    1,
			Gen:         1,
			Width:       128,
			Height:      64,
			FourCC:      DRMFormatARGB8888,
			Planes:      []IPCPlaneMeta{{Stride: 512, Offset: 0, Modifier: DRMFormatModLinear}},
			HasSyncFile: true,
		}, 2},
		{EventFrameSHM, IPCFrameSHM{
			ViewID:   1,
			BufferID: 2,
			Gen:      1,
			Width:    16,
			Height:   16,
			Stride:   64,
			Format:   DRMFormatARGB8888,
			SHMSize:  1024,
		}, 1},
		{EventSchemeRequest, IPCSchemeRequest{
			ReqID:  9,
			ViewID: 1,
			Method: "GET",
			URL:    "mako-artifact://doc/index.html",
		}, 0},
	}
	for _, s := range seeds {
		msg, err := makeIPCMessage(s.method, 1, s.params)
		if err != nil {
			f.Fatal(err)
		}
		raw, err := encodeIPCFrame(msg, s.fds)
		if err != nil {
			f.Fatal(err)
		}
		f.Add(raw)
	}
	f.Add([]byte("GWVP\x01\x00\x00\x00\x00\x00\x00\x02{}"))
	f.Add([]byte{})

	f.Fuzz(func(t *testing.T, data []byte) {
		msg, numFDs, consumed, err := decodeIPCFrame(data)
		if err != nil {
			return
		}
		if consumed <= ipcHeaderSize || consumed > len(data) {
			t.Fatalf("invalid consumed=%d for len=%d", consumed, len(data))
		}
		if numFDs > maxIPCFrameFDs {
			t.Fatalf("decoded numFDs=%d > max %d", numFDs, maxIPCFrameFDs)
		}
		if msg.Method == "" {
			t.Fatal("decoded empty method")
		}
		// Re-encoding any valid decoded frame must succeed and decode identically.
		reencoded, err := encodeIPCFrame(msg, int(numFDs))
		if err != nil {
			t.Fatalf("re-encode failed: %v", err)
		}
		msg2, numFDs2, consumed2, err := decodeIPCFrame(reencoded)
		if err != nil {
			t.Fatalf("re-decode failed: %v", err)
		}
		if numFDs2 != numFDs || msg2.Method != msg.Method || consumed2 != len(reencoded) {
			t.Fatalf("roundtrip mismatch: (%s,%d) vs (%s,%d)", msg.Method, numFDs, msg2.Method, numFDs2)
		}
		if !bytes.Equal(bytes.TrimSpace(msg.Params), bytes.TrimSpace(msg2.Params)) && len(msg.Params) > 0 && len(msg2.Params) > 0 {
			// Canonical JSON key ordering may normalize; ensure re-encode is valid.
			if err := validateIPCMessage(msg2, numFDs2); err != nil {
				t.Fatalf("re-decoded message invalid: %v", err)
			}
		}
	})
}
