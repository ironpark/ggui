package webview

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"math"
)

const (
	// HelperFDEnv is the environment variable naming the inherited Unix socketpair
	// file descriptor used between the parent ggui process and the WPE helper.
	HelperFDEnv = "GGUI_WEBVIEW_HELPER_FD"

	// DefaultHelperFD is the default ExtraFiles descriptor index (fd 3) mapped by
	// os/exec for the first ExtraFiles entry.
	DefaultHelperFD = 3

	ipcVersion         = uint8(2)
	EventReady         = "ready"
	MethodFrameAck     = "frame_ack"
	ipcHeaderSize      = 12
	maxIPCFrameFDs     = 16
	maxIPCFramePayload = 16 << 20 // 16 MiB
	maxIPCPlanes       = 4
	maxIPCFrameDim     = 16384
	maxIPCSHMSize      = 64 << 20 // 64 MiB
)

var ipcMagic = [4]byte{'G', 'W', 'V', 'P'}

// Parent -> Helper RPC method names.
const (
	MethodInitGPU          = "init_gpu"
	MethodCreateView       = "create_view"
	MethodResize           = "resize"
	MethodSetVisible       = "set_visible"
	MethodLoadURL          = "load_url"
	MethodLoadHTML         = "load_html"
	MethodReload           = "reload"
	MethodStop             = "stop"
	MethodBack             = "back"
	MethodForward          = "forward"
	MethodSetZoom          = "set_zoom"
	MethodEvalJS           = "eval_js"
	MethodSnapshot         = "snapshot"
	MethodOpenDevTools     = "open_devtools"
	MethodInputPointer     = "input_pointer"
	MethodInputWheel       = "input_wheel"
	MethodInputKey         = "input_key"
	MethodInputIME         = "input_ime"
	MethodFocus            = "focus"
	MethodBlur             = "blur"
	MethodSchemeResponse   = "scheme_response"
	MethodNavCheckResponse = "nav_check_response"
	MethodCloseView        = "close_view"
)

// Helper -> Parent event method names.
const (
	EventFrameDMABuf    = "frame_dmabuf"
	EventFrameSHM       = "frame_shm"
	EventURL            = "url"
	EventTitle          = "title"
	EventLoading        = "loading"
	EventProgress       = "progress"
	EventNavState       = "nav_state"
	EventError          = "error"
	EventFocus          = "focus"
	EventBlur           = "blur"
	EventPopup          = "popup"
	EventClosed         = "closed"
	EventEvalResult     = "eval_result"
	EventSnapshotResult = "snapshot_result"
	EventSchemeRequest  = "scheme_request"
	EventNavCheck       = "nav_check"
)

var (
	errIPCInvalidHeader   = errors.New("webview/ipc: invalid frame header")
	errIPCFrameTooShort   = errors.New("webview/ipc: frame truncated")
	errIPCFrameTooLarge   = errors.New("webview/ipc: payload exceeds maximum size")
	errIPCTooManyFDs      = errors.New("webview/ipc: file descriptor count exceeds maximum")
	errIPCMissingMethod   = errors.New("webview/ipc: empty method name")
	errIPCFDCountMismatch = errors.New("webview/ipc: ancillary fd count mismatch")
)

// IPCMessage is the JSON-RPC envelope carried inside a framed IPC packet.
type IPCMessage struct {
	Method string          `json:"method"`
	ID     uint64          `json:"id,omitempty"`
	Params json.RawMessage `json:"params,omitempty"`
}

type IPCReady struct {
	Proto         uint8  `json:"proto"`
	WebKitVersion string `json:"webkit_version"`
	Nonce         string `json:"nonce"`
}
type IPCFrameAck struct {
	ViewID uint64 `json:"view_id"`
	Seq    uint64 `json:"seq"`
}

// IPCViewID is a common payload referencing a single view.
type IPCViewID struct {
	ViewID uint64 `json:"view_id"`
}

// IPCInitGPU negotiates the DRM render node and supported formats/modifiers
// between the parent Vulkan renderer and the headless WPE helper.
type IPCInitGPU struct {
	Available   bool                `json:"available"`
	RenderNode  string              `json:"render_node,omitempty"`
	RenderMajor int64               `json:"render_major,omitempty"`
	RenderMinor int64               `json:"render_minor,omitempty"`
	Formats     []uint32            `json:"formats,omitempty"`
	Modifiers   map[uint32][]uint64 `json:"modifiers,omitempty"`
	PreferSHM   bool                `json:"prefer_shm,omitempty"`
}

// IPCCreateView configures a new isolated WebKitWebView in the helper.
type IPCCreateView struct {
	ViewID              uint64   `json:"view_id"`
	StoreID             string   `json:"store_id"`
	Ephemeral           bool     `json:"ephemeral"`
	DataDir             string   `json:"data_dir,omitempty"`
	InitialURL          string   `json:"initial_url,omitempty"`
	ProxyURL            string   `json:"proxy_url,omitempty"`
	ProxyUser           string   `json:"proxy_user,omitempty"`
	ProxyPass           string   `json:"proxy_pass,omitempty"`
	Restricted          bool     `json:"restricted,omitempty"`
	BlockDirectLoopback bool     `json:"block_direct_loopback,omitempty"`
	DisableWebRTC       bool     `json:"disable_webrtc,omitempty"`
	AllowFileURLs       bool     `json:"allow_file_urls,omitempty"`
	UserAgent           string   `json:"user_agent,omitempty"`
	DevTools            bool     `json:"devtools,omitempty"`
	CustomSchemes       []string `json:"custom_schemes,omitempty"`
	HasNavCheck         bool     `json:"has_nav_check,omitempty"`
}

// IPCResize updates the WPE view's logical dimensions and device scale.
type IPCResize struct {
	ViewID uint64  `json:"view_id"`
	Width  int     `json:"width"`
	Height int     `json:"height"`
	Scale  float64 `json:"scale"`
}

// IPCSetVisible toggles the WPE view's visibility state.
type IPCSetVisible struct {
	ViewID  uint64 `json:"view_id"`
	Visible bool   `json:"visible"`
}

// IPCLoadURL requests navigation to a URL.
type IPCLoadURL struct {
	ViewID uint64 `json:"view_id"`
	URL    string `json:"url"`
}

// IPCLoadHTML loads raw HTML with an associated base URL.
type IPCLoadHTML struct {
	ViewID  uint64 `json:"view_id"`
	HTML    string `json:"html"`
	BaseURL string `json:"base_url,omitempty"`
}

// IPCSetZoom sets the page zoom factor.
type IPCSetZoom struct {
	ViewID uint64  `json:"view_id"`
	Factor float64 `json:"factor"`
}

// IPCEvalJS evaluates a JavaScript snippet in the view.
type IPCEvalJS struct {
	ViewID uint64 `json:"view_id"`
	ReqID  uint64 `json:"req_id"`
	Script string `json:"script"`
}

// IPCSnapshot requests an RGBA snapshot of the current view.
type IPCSnapshot struct {
	ViewID uint64 `json:"view_id"`
	ReqID  uint64 `json:"req_id"`
}

// IPCInputPointer forwards a pointer move/button/enter/leave event.
type IPCInputPointer struct {
	ClickCount uint32  `json:"click_count,omitempty"`
	TimeMS     uint32  `json:"time_ms,omitempty"`
	ViewID     uint64  `json:"view_id"`
	Kind       string  `json:"kind"` // "move", "down", "up", "enter", "leave"
	X          float64 `json:"x"`
	Y          float64 `json:"y"`
	Button     uint32  `json:"button,omitempty"`
	Modifiers  uint32  `json:"modifiers,omitempty"`
}

// IPCInputWheel forwards a scroll wheel event.
type IPCInputWheel struct {
	Precise   bool    `json:"precise,omitempty"`
	TimeMS    uint32  `json:"time_ms,omitempty"`
	ViewID    uint64  `json:"view_id"`
	X         float64 `json:"x"`
	Y         float64 `json:"y"`
	DeltaX    float64 `json:"delta_x"`
	DeltaY    float64 `json:"delta_y"`
	Modifiers uint32  `json:"modifiers,omitempty"`
}

// IPCInputKey forwards a keyboard press/release event.
type IPCInputKey struct {
	TimeMS    uint32 `json:"time_ms,omitempty"`
	ViewID    uint64 `json:"view_id"`
	Kind      string `json:"kind"` // "down", "up"
	KeyCode   uint32 `json:"key_code"`
	KeyVal    uint32 `json:"key_val,omitempty"`
	Unicode   rune   `json:"unicode,omitempty"`
	Modifiers uint32 `json:"modifiers,omitempty"`
	Repeat    bool   `json:"repeat,omitempty"`
}

// IPCInputIME forwards IME composition preedit/commit/cancel events.
type IPCInputIME struct {
	ViewID      uint64 `json:"view_id"`
	Kind        string `json:"kind"` // "preedit", "commit", "cancel"
	Text        string `json:"text,omitempty"`
	CursorStart int    `json:"cursor_start,omitempty"`
	CursorEnd   int    `json:"cursor_end,omitempty"`
}

// IPCSchemeResponse returns an HTTP-like response from a parent custom scheme handler.
type IPCSchemeResponse struct {
	BodySize int64               `json:"body_size,omitempty"`
	ReqID    uint64              `json:"req_id"`
	Status   int                 `json:"status"`
	Headers  map[string][]string `json:"headers,omitempty"`
	Body     []byte              `json:"body,omitempty"`
	Error    string              `json:"error,omitempty"`
}

// IPCNavCheckResponse answers an EventNavCheck query from the helper.
type IPCNavCheckResponse struct {
	ReqID uint64 `json:"req_id"`
	Allow bool   `json:"allow"`
}

// IPCPlaneMeta describes one plane of a DMA-BUF frame; its FD travels via SCM_RIGHTS.
type IPCPlaneMeta struct {
	Stride   uint32 `json:"stride"`
	Offset   uint32 `json:"offset"`
	Modifier uint64 `json:"modifier"`
}

// IPCFrameDMABuf delivers a zero-copy DMA-BUF frame with len(Planes) plane FDs
// followed by an optional sync_file FD (when HasSyncFile is true).
type IPCFrameDMABuf struct {
	ViewID      uint64         `json:"view_id"`
	BufferID    uint64         `json:"buffer_id"`
	Gen         uint64         `json:"gen"`
	Width       int            `json:"width"`
	Height      int            `json:"height"`
	FourCC      uint32         `json:"fourcc"`
	Planes      []IPCPlaneMeta `json:"planes"`
	HasSyncFile bool           `json:"has_sync_file,omitempty"`
}

// IPCFrameSHM delivers a shared-memory pixel frame with 1 ancillary memfd/SHM FD.
type IPCFrameSHM struct {
	Seq     uint64 `json:"seq,omitempty"`
	ViewID  uint64 `json:"view_id"`
	Width   int    `json:"width"`
	Height  int    `json:"height"`
	Stride  int    `json:"stride"`
	Format  uint32 `json:"format,omitempty"`
	SHMSize int64  `json:"shm_size"`
}

// IPCURL reports a URL change on a view.
type IPCURL struct {
	ViewID uint64 `json:"view_id"`
	URL    string `json:"url"`
}

// IPCTitle reports a title change on a view.
type IPCTitle struct {
	ViewID uint64 `json:"view_id"`
	Title  string `json:"title"`
}

// IPCLoading reports loading state changes.
type IPCLoading struct {
	ViewID  uint64 `json:"view_id"`
	Loading bool   `json:"loading"`
}

// IPCProgress reports estimated load progress in [0, 1].
type IPCProgress struct {
	ViewID   uint64  `json:"view_id"`
	Progress float64 `json:"progress"`
}

// IPCNavState reports back/forward navigation availability.
type IPCNavState struct {
	ViewID  uint64 `json:"view_id"`
	CanBack bool   `json:"can_back"`
	CanFwd  bool   `json:"can_fwd"`
}

// IPCError reports an asynchronous load or runtime error.
type IPCError struct {
	ViewID  uint64 `json:"view_id"`
	Message string `json:"message"`
}

// IPCPopup notifies the parent that a view opened a child popup retaining window.opener.
type IPCPopup struct {
	ViewID      uint64 `json:"view_id"`
	ChildViewID uint64 `json:"child_view_id"`
	URL         string `json:"url"`
}

// IPCEvalResult returns the stringified result or error of an EvalJS request.
type IPCEvalResult struct {
	ReqID  uint64 `json:"req_id"`
	ViewID uint64 `json:"view_id"`
	Result string `json:"result,omitempty"`
	Error  string `json:"error,omitempty"`
}

// IPCSnapshotResult returns pixel dimensions and metadata for a Snapshot request.
// When Error is empty and SHMSize > 0, 1 ancillary SHM FD accompanies the frame.
type IPCSnapshotResult struct {
	ReqID   uint64 `json:"req_id"`
	ViewID  uint64 `json:"view_id"`
	Width   int    `json:"width,omitempty"`
	Height  int    `json:"height,omitempty"`
	Stride  int    `json:"stride,omitempty"`
	Format  uint32 `json:"format,omitempty"`
	SHMSize int64  `json:"shm_size,omitempty"`
	Error   string `json:"error,omitempty"`
}

// IPCSchemeRequest bridges a custom URI scheme request to the parent http.Handler.
type IPCSchemeRequest struct {
	BodySize int64               `json:"body_size,omitempty"`
	ReqID    uint64              `json:"req_id"`
	ViewID   uint64              `json:"view_id"`
	Method   string              `json:"method"`
	URL      string              `json:"url"`
	Headers  map[string][]string `json:"headers,omitempty"`
	Body     []byte              `json:"body,omitempty"`
}

// IPCNavCheck queries the parent's Config.CheckNavigate callback.
type IPCNavCheck struct {
	ReqID            uint64 `json:"req_id"`
	ViewID           uint64 `json:"view_id"`
	URL              string `json:"url"`
	IsMainFrame      bool   `json:"is_main_frame"`
	IsExternalScheme bool   `json:"is_external_scheme"`
	IsPopup          bool   `json:"is_popup"`
}

// makeIPCMessage constructs an IPCMessage with JSON-encoded params.
func makeIPCMessage(method string, id uint64, params any) (IPCMessage, error) {
	if method == "" {
		return IPCMessage{}, errIPCMissingMethod
	}
	var raw json.RawMessage
	if params != nil {
		b, err := json.Marshal(params)
		if err != nil {
			return IPCMessage{}, fmt.Errorf("webview/ipc: marshal %s params: %w", method, err)
		}
		raw = b
	}
	return IPCMessage{Method: method, ID: id, Params: raw}, nil
}

// decodeIPCParams unmarshals msg.Params into T.
func decodeIPCParams[T any](msg IPCMessage) (T, error) {
	var out T
	if len(msg.Params) == 0 {
		return out, nil
	}
	if err := json.Unmarshal(msg.Params, &out); err != nil {
		return out, fmt.Errorf("webview/ipc: decode %s params: %w", msg.Method, err)
	}
	return out, nil
}

// encodeIPCFrame serializes msg into the framed binary wire format:
//
//	[0..3]  magic "GWVP"
//	[4]     version (1)
//	[5]     flags (0)
//	[6..7]  numFDs (uint16 big-endian)
//	[8..11] payloadLen (uint32 big-endian)
//	[12..]  JSON-encoded IPCMessage
func encodeIPCFrame(msg IPCMessage, numFDs int) ([]byte, error) {
	if msg.Method == "" {
		return nil, errIPCMissingMethod
	}
	if numFDs < 0 || numFDs > maxIPCFrameFDs {
		return nil, errIPCTooManyFDs
	}
	payload, err := json.Marshal(msg)
	if err != nil {
		return nil, fmt.Errorf("webview/ipc: marshal message: %w", err)
	}
	if len(payload) == 0 || len(payload) > maxIPCFramePayload {
		return nil, errIPCFrameTooLarge
	}
	buf := make([]byte, ipcHeaderSize+len(payload))
	copy(buf[0:4], ipcMagic[:])
	buf[4] = ipcVersion
	buf[5] = 0
	binary.BigEndian.PutUint16(buf[6:8], uint16(numFDs))
	binary.BigEndian.PutUint32(buf[8:12], uint32(len(payload)))
	copy(buf[ipcHeaderSize:], payload)
	return buf, nil
}

// decodeIPCFrameHeader validates and parses the fixed 12-byte IPC header.
func decodeIPCFrameHeader(hdr []byte) (numFDs uint16, payloadLen uint32, err error) {
	if len(hdr) != ipcHeaderSize {
		return 0, 0, errIPCInvalidHeader
	}
	if hdr[0] != ipcMagic[0] || hdr[1] != ipcMagic[1] || hdr[2] != ipcMagic[2] || hdr[3] != ipcMagic[3] {
		return 0, 0, errIPCInvalidHeader
	}
	if hdr[4] != ipcVersion || hdr[5] != 0 {
		return 0, 0, errIPCInvalidHeader
	}
	numFDs = binary.BigEndian.Uint16(hdr[6:8])
	if numFDs > maxIPCFrameFDs {
		return 0, 0, errIPCTooManyFDs
	}
	payloadLen = binary.BigEndian.Uint32(hdr[8:12])
	if payloadLen == 0 || payloadLen > maxIPCFramePayload {
		return 0, 0, errIPCFrameTooLarge
	}
	return numFDs, payloadLen, nil
}

// decodeIPCFrame parses one complete IPC frame from raw, returning the decoded
// message, declared ancillary FD count, and total bytes consumed.
func decodeIPCFrame(raw []byte) (IPCMessage, uint16, int, error) {
	if len(raw) < ipcHeaderSize {
		return IPCMessage{}, 0, 0, errIPCFrameTooShort
	}
	numFDs, payloadLen, err := decodeIPCFrameHeader(raw[:ipcHeaderSize])
	if err != nil {
		return IPCMessage{}, 0, 0, err
	}
	if uint64(len(raw)-ipcHeaderSize) < uint64(payloadLen) {
		return IPCMessage{}, 0, 0, errIPCFrameTooShort
	}
	total := ipcHeaderSize + int(payloadLen)
	var msg IPCMessage
	if err := json.Unmarshal(raw[ipcHeaderSize:total], &msg); err != nil {
		return IPCMessage{}, 0, 0, fmt.Errorf("webview/ipc: unmarshal message: %w", err)
	}
	if msg.Method == "" {
		return IPCMessage{}, 0, 0, errIPCMissingMethod
	}
	if err := validateIPCMessage(msg, numFDs); err != nil {
		return IPCMessage{}, 0, 0, err
	}
	return msg, numFDs, total, nil
}

// validateIPCMessage enforces bounded dimensions and exact ancillary FD expectations
// for well-known message methods.
func validateIPCMessage(msg IPCMessage, numFDs uint16) error {
	switch msg.Method {
	case EventSchemeRequest, MethodSchemeResponse:
		p, err := decodeIPCParams[struct {
			BodySize int64 `json:"body_size"`
		}](msg)
		if err != nil {
			return err
		}
		if p.BodySize < 0 || p.BodySize > maxIPCSHMSize || numFDs > 1 || (numFDs == 1) != (p.BodySize > 0) {
			return errIPCFDCountMismatch
		}
	case EventFrameDMABuf:
		p, err := decodeIPCParams[IPCFrameDMABuf](msg)
		if err != nil {
			return err
		}
		if p.Width <= 0 || p.Height <= 0 || p.Width > maxIPCFrameDim || p.Height > maxIPCFrameDim {
			return fmt.Errorf("webview/ipc: invalid dmabuf dimensions %dx%d", p.Width, p.Height)
		}
		if len(p.Planes) == 0 || len(p.Planes) > maxIPCPlanes {
			return fmt.Errorf("webview/ipc: invalid dmabuf plane count %d", len(p.Planes))
		}
		wantFDs := len(p.Planes)
		if p.HasSyncFile {
			wantFDs++
		}
		if int(numFDs) != wantFDs {
			return fmt.Errorf("%w: frame_dmabuf got %d want %d", errIPCFDCountMismatch, numFDs, wantFDs)
		}
	case EventFrameSHM:
		p, err := decodeIPCParams[IPCFrameSHM](msg)
		if err != nil {
			return err
		}
		if err := validateSHMGeometry(p.Width, p.Height, p.Stride, p.SHMSize); err != nil {
			return err
		}
		if numFDs != 1 {
			return fmt.Errorf("%w: frame_shm got %d want 1", errIPCFDCountMismatch, numFDs)
		}
	case EventSnapshotResult:
		p, err := decodeIPCParams[IPCSnapshotResult](msg)
		if err != nil {
			return err
		}
		if p.Error == "" && p.SHMSize > 0 {
			if err := validateSHMGeometry(p.Width, p.Height, p.Stride, p.SHMSize); err != nil {
				return err
			}
			if numFDs != 1 {
				return fmt.Errorf("%w: snapshot_result got %d want 1", errIPCFDCountMismatch, numFDs)
			}
		} else if numFDs != 0 {
			return fmt.Errorf("%w: snapshot_result error/empty got %d want 0", errIPCFDCountMismatch, numFDs)
		}
	case MethodResize:
		p, err := decodeIPCParams[IPCResize](msg)
		if err != nil {
			return err
		}
		if p.Width < 0 || p.Height < 0 || p.Width > maxIPCFrameDim || p.Height > maxIPCFrameDim {
			return fmt.Errorf("webview/ipc: invalid resize %dx%d", p.Width, p.Height)
		}
		if math.IsNaN(p.Scale) || math.IsInf(p.Scale, 0) || p.Scale < 0 {
			return fmt.Errorf("webview/ipc: invalid scale %v", p.Scale)
		}
		if numFDs != 0 {
			return fmt.Errorf("%w: %s expects 0 fds, got %d", errIPCFDCountMismatch, msg.Method, numFDs)
		}
	default:
		if numFDs != 0 {
			return fmt.Errorf("%w: %s expects 0 fds, got %d", errIPCFDCountMismatch, msg.Method, numFDs)
		}
	}
	return nil
}

func validateSHMGeometry(width, height, stride int, shmSize int64) error {
	if width <= 0 || height <= 0 || width > maxIPCFrameDim || height > maxIPCFrameDim {
		return fmt.Errorf("webview/ipc: invalid shm dimensions %dx%d", width, height)
	}
	minStride := int64(width) * 4
	if int64(stride) < minStride || int64(stride) > maxIPCSHMSize {
		return fmt.Errorf("webview/ipc: invalid shm stride %d for width %d", stride, width)
	}
	need := int64(stride) * int64(height)
	if shmSize < need || shmSize > maxIPCSHMSize {
		return fmt.Errorf("webview/ipc: invalid shm size %d (need >= %d)", shmSize, need)
	}
	return nil
}
