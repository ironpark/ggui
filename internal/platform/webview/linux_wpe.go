//go:build linux

package webview

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"golang.org/x/sys/unix"
)

const (
	gPriorityDefaultIdle = 200
	gSourceRemove        = 0

	gTypeBoolean uintptr = 5 << 2
	gTypeString  uintptr = 16 << 2
	gTypeObject  uintptr = 20 << 2

	webkitNetworkProxyModeCustom = 2

	webkitCredentialPersistenceForSession = 1

	webkitUserContentInjectAllFrames = 0
	webkitUserScriptInjectAtDocStart = 0

	webkitPolicyDecisionTypeNavigationAction = 0
	webkitPolicyDecisionTypeNewWindowAction  = 1

	// Linux <linux/dma-buf.h> DMA_BUF_IOCTL_EXPORT_SYNC_FILE (_IOWR('b', 2, struct dma_buf_export_sync_file)).
	dmaBufSyncRead            uint32  = 1 << 0
	dmaBufIoctlExportSyncFile uintptr = 0xc0086202

	// disableWebRTCUserScript is injected at document start across all frames
	// (including about:blank and srcdoc iframes) when Config.DisableWebRTC is true,
	// supplementing WebKitSettings enable-webrtc=false.
	disableWebRTCUserScript = `(function(){
  'use strict';
  const block = function() {
    throw new DOMException('WebRTC is disabled in this profile', 'SecurityError');
  };
  for (const name of ['RTCPeerConnection', 'webkitRTCPeerConnection', 'mozRTCPeerConnection', 'RTCDataChannel']) {
    try {
      Object.defineProperty(window, name, {
        value: block,
        writable: false,
        configurable: false
      });
    } catch (_) {}
  }
})();`
)

// gValue mirrors GLib's GValue on 64-bit Linux (amd64/arm64).
// Its storage is initialized and mutated strictly by GLib C functions.
type gValue struct {
	_ uintptr
	_ [2]uint64
}

type dmaBufExportSyncFile struct {
	Flags uint32
	FD    int32
}

// wpeLibs holds dynamically loaded purego handles and function pointers for
// GLib, GObject, GIO, WPEPlatform 2.0, and WPEWebKit 2.0.
type wpeLibs struct {
	glibHandle    uintptr
	gobjectHandle uintptr
	gioHandle     uintptr
	wpePlatHandle uintptr
	wpeKitHandle  uintptr

	// GLib
	gMainContextDefault func() uintptr
	gMainLoopNew        func(ctx uintptr, isRunning int32) uintptr
	gMainLoopRun        func(loop uintptr)
	gMainLoopQuit       func(loop uintptr)
	gMainLoopUnref      func(loop uintptr)
	gIdleAddFull        func(priority int32, fn, data, notify uintptr) uint32
	gFree               func(mem uintptr)
	gErrorFree          func(gerr uintptr)
	gErrorNewLiteral    func(domain uint32, code int32, msg *byte) uintptr
	gQuarkFromStatic    func(str *byte) uint32
	gBytesNew           func(data *byte, size uintptr) uintptr
	gBytesGetData       func(b uintptr, size *uintptr) *byte
	gBytesUnref         func(b uintptr)

	// GObject
	gObjectNewWithProperties func(objectType uintptr, nProps uint32, names **byte, values *gValue) uintptr
	gObjectRef               func(obj uintptr) uintptr
	gObjectUnref             func(obj uintptr)
	gValueInit               func(val *gValue, gtype uintptr) uintptr
	gValueUnset              func(val *gValue)
	gValueSetBoolean         func(val *gValue, v int32)
	gValueSetString          func(val *gValue, v *byte)
	gValueSetObject          func(val *gValue, v uintptr)
	gSignalConnectData       func(instance uintptr, signal *byte, cHandler, data, destroyData uintptr, flags uint32) uint64
	gTypeCheckInstanceIsA    func(instance, ifaceType uintptr) int32

	// GIO
	gMemoryInputStreamNewFromBytes func(bytes uintptr) uintptr

	// WPEPlatform 2.0
	wpeDisplayHeadlessNew     func() uintptr
	wpeDisplayConnect         func(display uintptr, gerr *uintptr) int32
	wpeDisplayGetDRMNode      func(display uintptr) *byte // optional
	wpeViewResized            func(view uintptr, width, height int32)
	wpeViewSetScale           func(view uintptr, scale float64) // optional
	wpeViewMap                func(view uintptr)                // optional
	wpeViewUnmap              func(view uintptr)                // optional
	wpeViewFocusIn            func(view uintptr)                // optional
	wpeViewFocusOut           func(view uintptr)                // optional
	wpeViewEvent              func(view uintptr, ev uintptr)    // optional
	wpeViewBufferRendered     func(view, buf uintptr)
	wpeViewBufferReleased     func(view, buf uintptr)
	wpeBufferGetWidth         func(buf uintptr) int32
	wpeBufferGetHeight        func(buf uintptr) int32
	wpeBufferImportToPixels   func(buf uintptr, gerr *uintptr) uintptr // optional
	wpeBufferDMABufGetType    func() uintptr
	wpeBufferDMABufGetFormat  func(buf uintptr) uint32
	wpeBufferDMABufGetNPlanes func(buf uintptr) uint32
	wpeBufferDMABufGetFD      func(buf uintptr, plane uint32) int32
	wpeBufferDMABufGetStride  func(buf uintptr, plane uint32) uint32
	wpeBufferDMABufGetOffset  func(buf uintptr, plane uint32) uint32
	wpeBufferDMABufGetMod     func(buf uintptr) uint64
	wpeBufferSHMGetType       func() uintptr // optional
	wpeBufferSHMGetData       func(buf uintptr) *byte
	wpeBufferSHMGetStride     func(buf uintptr) uint32
	wpeBufferSHMGetFormat     func(buf uintptr) uint32
	wpeEventPointerMoveNew    func(kind uint32, view uintptr, source uint32, time uint32, mods uint32, x, y, dx, dy float64) uintptr // optional
	wpeEventPointerButtonNew  func(kind uint32, view uintptr, source uint32, time uint32, mods uint32, button uint32, x, y float64, pressCount uint32) uintptr
	wpeEventScrollNew         func(view uintptr, source uint32, time uint32, mods uint32, dx, dy float64, precise int32, stop int32, x, y float64) uintptr
	wpeEventKeyboardNew       func(kind uint32, view uintptr, source uint32, time uint32, mods uint32, keyCode, keyVal uint32) uintptr
	wpeEventUnref             func(ev uintptr) // optional

	// WPEWebKit 2.0
	webkitWebViewGetType           func() uintptr
	webkitWebViewGetWPEView        func(wv uintptr) uintptr
	webkitWebViewLoadURI           func(wv uintptr, uri *byte)
	webkitWebViewLoadHTML          func(wv uintptr, html, baseURI *byte)
	webkitWebViewReload            func(wv uintptr)
	webkitWebViewStopLoading       func(wv uintptr)
	webkitWebViewGoBack            func(wv uintptr)
	webkitWebViewGoForward         func(wv uintptr)
	webkitWebViewCanGoBack         func(wv uintptr) int32
	webkitWebViewCanGoForward      func(wv uintptr) int32
	webkitWebViewGetURI            func(wv uintptr) *byte
	webkitWebViewGetTitle          func(wv uintptr) *byte
	webkitWebViewIsLoading         func(wv uintptr) int32
	webkitWebViewGetProgress       func(wv uintptr) float64
	webkitWebViewSetZoomLevel      func(wv uintptr, zoom float64)
	webkitWebViewEvalJS            func(wv uintptr, script *byte, length int64, worldName, sourceURI *byte, cancellable, cb, userData uintptr)
	webkitWebViewEvalJSFinish      func(wv, res uintptr, gerr *uintptr) uintptr
	jscValueToString               func(val uintptr) *byte // optional
	webkitWebViewGetInspector      func(wv uintptr) uintptr
	webkitWebInspectorShow         func(insp uintptr)
	webkitSettingsNew              func() uintptr
	webkitSettingsSetUserAgent     func(settings uintptr, ua *byte)
	webkitSettingsSetDevExtras     func(settings uintptr, enabled int32)
	webkitSettingsSetEnableWebRTC  func(settings uintptr, enabled int32) // optional
	webkitUCMNew                   func() uintptr
	webkitUserScriptNew            func(source *byte, frames, time int32, allow, block uintptr) uintptr
	webkitUCMAddScript             func(ucm, script uintptr)
	webkitUserScriptUnref          func(script uintptr)
	webkitNetSessionNewEphemeral   func() uintptr
	webkitNetSessionNew            func(dataDir, cacheDir *byte) uintptr
	webkitNetProxySettingsNew      func(proxyURI *byte, ignoreHosts **byte) uintptr
	webkitNetProxySettingsFree     func(settings uintptr)
	webkitNetSessionSetProxy       func(session uintptr, mode int32, settings uintptr)
	webkitWebContextNew            func() uintptr
	webkitWebContextRegisterScheme func(ctx uintptr, scheme *byte, cb, userData, destroy uintptr)
	webkitSchemeReqGetURI          func(req uintptr) *byte
	webkitSchemeReqGetHTTPMethod   func(req uintptr) *byte // optional
	webkitSchemeRespNew            func(stream uintptr, length int64) uintptr
	webkitSchemeRespSetStatus      func(resp uintptr, code uint32, reason *byte)
	webkitSchemeRespSetContentType func(resp uintptr, ct *byte)
	webkitSchemeReqFinishWithResp  func(req, resp uintptr)
	webkitSchemeReqFinishError     func(req, gerr uintptr)
	webkitAuthReqIsForProxy        func(req uintptr) int32
	webkitAuthReqGetHost           func(req uintptr) *byte
	webkitAuthReqGetPort           func(req uintptr) uint32
	webkitAuthReqAuthenticate      func(req, cred uintptr)
	webkitAuthReqCancel            func(req uintptr)
	webkitCredentialNew            func(user, pass *byte, persistence int32) uintptr
	webkitCredentialFree           func(cred uintptr)
	webkitPolicyDecisionUse        func(decision uintptr)
	webkitPolicyDecisionIgnore     func(decision uintptr)
	webkitNavPolicyDecisionGetType func() uintptr
	webkitNavPolicyDecisionGetAct  func(decision uintptr) uintptr
	webkitNavActionGetRequest      func(action uintptr) uintptr
	webkitURIRequestGetURI         func(req uintptr) *byte
}

var (
	wpeLibsOnce sync.Once
	wpeLibsInst *wpeLibs
	wpeLibsErr  error
)

// wpeLibrariesAvailable probes for WPEPlatform 2.0 and WPEWebKit 2.0 shared
// libraries without cgo.
func wpeLibrariesAvailable() bool {
	_, err := loadWPELibs()
	return err == nil
}

func loadWPELibs() (*wpeLibs, error) {
	wpeLibsOnce.Do(func() {
		wpeLibsInst, wpeLibsErr = openWPELibs()
	})
	return wpeLibsInst, wpeLibsErr
}

func openWPELibs() (*wpeLibs, error) {
	libs := &wpeLibs{}
	var err error
	closeAll := func() {
		for _, h := range []uintptr{libs.wpeKitHandle, libs.wpePlatHandle, libs.gioHandle, libs.gobjectHandle, libs.glibHandle} {
			if h != 0 {
				_ = purego.Dlclose(h)
			}
		}
	}

	if libs.glibHandle, err = purego.Dlopen("libglib-2.0.so.0", purego.RTLD_NOW|purego.RTLD_GLOBAL); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	if libs.gobjectHandle, err = purego.Dlopen("libgobject-2.0.so.0", purego.RTLD_NOW|purego.RTLD_GLOBAL); err != nil {
		closeAll()
		return nil, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	if libs.gioHandle, err = purego.Dlopen("libgio-2.0.so.0", purego.RTLD_NOW|purego.RTLD_GLOBAL); err != nil {
		closeAll()
		return nil, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	if libs.wpePlatHandle, err = purego.Dlopen("libWPEPlatform-2.0.so.0", purego.RTLD_NOW|purego.RTLD_GLOBAL); err != nil {
		closeAll()
		return nil, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	if libs.wpeKitHandle, err = purego.Dlopen("libWPEWebKit-2.0.so.1", purego.RTLD_NOW|purego.RTLD_GLOBAL); err != nil {
		closeAll()
		return nil, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}

	bindReq := func(h uintptr, name string, fptr any) error {
		sym, err := purego.Dlsym(h, name)
		if err != nil {
			return fmt.Errorf("%w: missing symbol %s: %v", ErrUnavailable, name, err)
		}
		purego.RegisterFunc(fptr, sym)
		return nil
	}
	bindOpt := func(h uintptr, name string, fptr any) {
		if sym, err := purego.Dlsym(h, name); err == nil {
			purego.RegisterFunc(fptr, sym)
		}
	}

	// Required GLib/GObject/GIO symbols.
	for _, s := range []struct {
		h    uintptr
		name string
		fn   any
	}{
		{libs.glibHandle, "g_main_context_default", &libs.gMainContextDefault},
		{libs.glibHandle, "g_main_loop_new", &libs.gMainLoopNew},
		{libs.glibHandle, "g_main_loop_run", &libs.gMainLoopRun},
		{libs.glibHandle, "g_main_loop_quit", &libs.gMainLoopQuit},
		{libs.glibHandle, "g_main_loop_unref", &libs.gMainLoopUnref},
		{libs.glibHandle, "g_idle_add_full", &libs.gIdleAddFull},
		{libs.glibHandle, "g_free", &libs.gFree},
		{libs.glibHandle, "g_error_free", &libs.gErrorFree},
		{libs.glibHandle, "g_error_new_literal", &libs.gErrorNewLiteral},
		{libs.glibHandle, "g_quark_from_static_string", &libs.gQuarkFromStatic},
		{libs.glibHandle, "g_bytes_new", &libs.gBytesNew},
		{libs.glibHandle, "g_bytes_get_data", &libs.gBytesGetData},
		{libs.glibHandle, "g_bytes_unref", &libs.gBytesUnref},

		{libs.gobjectHandle, "g_object_new_with_properties", &libs.gObjectNewWithProperties},
		{libs.gobjectHandle, "g_object_ref", &libs.gObjectRef},
		{libs.gobjectHandle, "g_object_unref", &libs.gObjectUnref},
		{libs.gobjectHandle, "g_value_init", &libs.gValueInit},
		{libs.gobjectHandle, "g_value_unset", &libs.gValueUnset},
		{libs.gobjectHandle, "g_value_set_boolean", &libs.gValueSetBoolean},
		{libs.gobjectHandle, "g_value_set_string", &libs.gValueSetString},
		{libs.gobjectHandle, "g_value_set_object", &libs.gValueSetObject},
		{libs.gobjectHandle, "g_signal_connect_data", &libs.gSignalConnectData},
		{libs.gobjectHandle, "g_type_check_instance_is_a", &libs.gTypeCheckInstanceIsA},

		{libs.gioHandle, "g_memory_input_stream_new_from_bytes", &libs.gMemoryInputStreamNewFromBytes},

		// Required WPEPlatform 2.0 symbols.
		{libs.wpePlatHandle, "wpe_display_headless_new", &libs.wpeDisplayHeadlessNew},
		{libs.wpePlatHandle, "wpe_display_connect", &libs.wpeDisplayConnect},
		{libs.wpePlatHandle, "wpe_view_resized", &libs.wpeViewResized},
		{libs.wpePlatHandle, "wpe_view_buffer_rendered", &libs.wpeViewBufferRendered},
		{libs.wpePlatHandle, "wpe_view_buffer_released", &libs.wpeViewBufferReleased},
		{libs.wpePlatHandle, "wpe_buffer_get_width", &libs.wpeBufferGetWidth},
		{libs.wpePlatHandle, "wpe_buffer_get_height", &libs.wpeBufferGetHeight},
		{libs.wpePlatHandle, "wpe_buffer_dma_buf_get_type", &libs.wpeBufferDMABufGetType},
		{libs.wpePlatHandle, "wpe_buffer_dma_buf_get_format", &libs.wpeBufferDMABufGetFormat},
		{libs.wpePlatHandle, "wpe_buffer_dma_buf_get_n_planes", &libs.wpeBufferDMABufGetNPlanes},
		{libs.wpePlatHandle, "wpe_buffer_dma_buf_get_fd", &libs.wpeBufferDMABufGetFD},
		{libs.wpePlatHandle, "wpe_buffer_dma_buf_get_stride", &libs.wpeBufferDMABufGetStride},
		{libs.wpePlatHandle, "wpe_buffer_dma_buf_get_offset", &libs.wpeBufferDMABufGetOffset},
		{libs.wpePlatHandle, "wpe_buffer_dma_buf_get_modifier", &libs.wpeBufferDMABufGetMod},

		// Required WPEWebKit 2.0 symbols.
		{libs.wpeKitHandle, "webkit_web_view_get_type", &libs.webkitWebViewGetType},
		{libs.wpeKitHandle, "webkit_web_view_get_wpe_view", &libs.webkitWebViewGetWPEView},
		{libs.wpeKitHandle, "webkit_web_view_load_uri", &libs.webkitWebViewLoadURI},
		{libs.wpeKitHandle, "webkit_web_view_load_html", &libs.webkitWebViewLoadHTML},
		{libs.wpeKitHandle, "webkit_web_view_reload", &libs.webkitWebViewReload},
		{libs.wpeKitHandle, "webkit_web_view_stop_loading", &libs.webkitWebViewStopLoading},
		{libs.wpeKitHandle, "webkit_web_view_go_back", &libs.webkitWebViewGoBack},
		{libs.wpeKitHandle, "webkit_web_view_go_forward", &libs.webkitWebViewGoForward},
		{libs.wpeKitHandle, "webkit_web_view_can_go_back", &libs.webkitWebViewCanGoBack},
		{libs.wpeKitHandle, "webkit_web_view_can_go_forward", &libs.webkitWebViewCanGoForward},
		{libs.wpeKitHandle, "webkit_web_view_get_uri", &libs.webkitWebViewGetURI},
		{libs.wpeKitHandle, "webkit_web_view_get_title", &libs.webkitWebViewGetTitle},
		{libs.wpeKitHandle, "webkit_web_view_is_loading", &libs.webkitWebViewIsLoading},
		{libs.wpeKitHandle, "webkit_web_view_get_estimated_load_progress", &libs.webkitWebViewGetProgress},
		{libs.wpeKitHandle, "webkit_web_view_set_zoom_level", &libs.webkitWebViewSetZoomLevel},
		{libs.wpeKitHandle, "webkit_web_view_evaluate_javascript", &libs.webkitWebViewEvalJS},
		{libs.wpeKitHandle, "webkit_web_view_evaluate_javascript_finish", &libs.webkitWebViewEvalJSFinish},
		{libs.wpeKitHandle, "webkit_settings_new", &libs.webkitSettingsNew},
		{libs.wpeKitHandle, "webkit_settings_set_user_agent", &libs.webkitSettingsSetUserAgent},
		{libs.wpeKitHandle, "webkit_settings_set_enable_developer_extras", &libs.webkitSettingsSetDevExtras},
		{libs.wpeKitHandle, "webkit_user_content_manager_new", &libs.webkitUCMNew},
		{libs.wpeKitHandle, "webkit_user_script_new", &libs.webkitUserScriptNew},
		{libs.wpeKitHandle, "webkit_user_content_manager_add_script", &libs.webkitUCMAddScript},
		{libs.wpeKitHandle, "webkit_user_script_unref", &libs.webkitUserScriptUnref},
		{libs.wpeKitHandle, "webkit_network_session_new_ephemeral", &libs.webkitNetSessionNewEphemeral},
		{libs.wpeKitHandle, "webkit_network_session_new", &libs.webkitNetSessionNew},
		{libs.wpeKitHandle, "webkit_network_proxy_settings_new", &libs.webkitNetProxySettingsNew},
		{libs.wpeKitHandle, "webkit_network_proxy_settings_free", &libs.webkitNetProxySettingsFree},
		{libs.wpeKitHandle, "webkit_network_session_set_proxy_settings", &libs.webkitNetSessionSetProxy},
		{libs.wpeKitHandle, "webkit_web_context_new", &libs.webkitWebContextNew},
		{libs.wpeKitHandle, "webkit_web_context_register_uri_scheme", &libs.webkitWebContextRegisterScheme},
		{libs.wpeKitHandle, "webkit_uri_scheme_request_get_uri", &libs.webkitSchemeReqGetURI},
		{libs.wpeKitHandle, "webkit_uri_scheme_response_new", &libs.webkitSchemeRespNew},
		{libs.wpeKitHandle, "webkit_uri_scheme_response_set_status", &libs.webkitSchemeRespSetStatus},
		{libs.wpeKitHandle, "webkit_uri_scheme_response_set_content_type", &libs.webkitSchemeRespSetContentType},
		{libs.wpeKitHandle, "webkit_uri_scheme_request_finish_with_response", &libs.webkitSchemeReqFinishWithResp},
		{libs.wpeKitHandle, "webkit_uri_scheme_request_finish_error", &libs.webkitSchemeReqFinishError},
		{libs.wpeKitHandle, "webkit_authentication_request_is_for_proxy", &libs.webkitAuthReqIsForProxy},
		{libs.wpeKitHandle, "webkit_authentication_request_get_host", &libs.webkitAuthReqGetHost},
		{libs.wpeKitHandle, "webkit_authentication_request_get_port", &libs.webkitAuthReqGetPort},
		{libs.wpeKitHandle, "webkit_authentication_request_authenticate", &libs.webkitAuthReqAuthenticate},
		{libs.wpeKitHandle, "webkit_authentication_request_cancel", &libs.webkitAuthReqCancel},
		{libs.wpeKitHandle, "webkit_credential_new", &libs.webkitCredentialNew},
		{libs.wpeKitHandle, "webkit_credential_free", &libs.webkitCredentialFree},
		{libs.wpeKitHandle, "webkit_policy_decision_use", &libs.webkitPolicyDecisionUse},
		{libs.wpeKitHandle, "webkit_policy_decision_ignore", &libs.webkitPolicyDecisionIgnore},
		{libs.wpeKitHandle, "webkit_navigation_policy_decision_get_type", &libs.webkitNavPolicyDecisionGetType},
		{libs.wpeKitHandle, "webkit_navigation_policy_decision_get_navigation_action", &libs.webkitNavPolicyDecisionGetAct},
		{libs.wpeKitHandle, "webkit_navigation_action_get_request", &libs.webkitNavActionGetRequest},
		{libs.wpeKitHandle, "webkit_uri_request_get_uri", &libs.webkitURIRequestGetURI},
	} {
		if err := bindReq(s.h, s.name, s.fn); err != nil {
			closeAll()
			return nil, err
		}
	}

	// Optional WPEPlatform / WPEWebKit symbols (version-dependent or SHM/input helpers).
	bindOpt(libs.wpePlatHandle, "wpe_display_get_drm_render_node", &libs.wpeDisplayGetDRMNode)
	bindOpt(libs.wpePlatHandle, "wpe_view_set_scale", &libs.wpeViewSetScale)
	bindOpt(libs.wpePlatHandle, "wpe_view_map", &libs.wpeViewMap)
	bindOpt(libs.wpePlatHandle, "wpe_view_unmap", &libs.wpeViewUnmap)
	bindOpt(libs.wpePlatHandle, "wpe_view_focus_in", &libs.wpeViewFocusIn)
	bindOpt(libs.wpePlatHandle, "wpe_view_focus_out", &libs.wpeViewFocusOut)
	bindOpt(libs.wpePlatHandle, "wpe_view_event", &libs.wpeViewEvent)
	bindOpt(libs.wpePlatHandle, "wpe_buffer_import_to_pixels", &libs.wpeBufferImportToPixels)
	bindOpt(libs.wpePlatHandle, "wpe_buffer_shm_get_type", &libs.wpeBufferSHMGetType)
	bindOpt(libs.wpePlatHandle, "wpe_buffer_shm_get_data", &libs.wpeBufferSHMGetData)
	bindOpt(libs.wpePlatHandle, "wpe_buffer_shm_get_stride", &libs.wpeBufferSHMGetStride)
	bindOpt(libs.wpePlatHandle, "wpe_buffer_shm_get_format", &libs.wpeBufferSHMGetFormat)
	bindOpt(libs.wpePlatHandle, "wpe_event_pointer_move_new", &libs.wpeEventPointerMoveNew)
	bindOpt(libs.wpePlatHandle, "wpe_event_pointer_button_new", &libs.wpeEventPointerButtonNew)
	bindOpt(libs.wpePlatHandle, "wpe_event_scroll_new", &libs.wpeEventScrollNew)
	bindOpt(libs.wpePlatHandle, "wpe_event_keyboard_new", &libs.wpeEventKeyboardNew)
	bindOpt(libs.wpePlatHandle, "wpe_event_unref", &libs.wpeEventUnref)

	bindOpt(libs.wpeKitHandle, "jsc_value_to_string", &libs.jscValueToString)
	bindOpt(libs.wpeKitHandle, "webkit_web_view_get_inspector", &libs.webkitWebViewGetInspector)
	bindOpt(libs.wpeKitHandle, "webkit_web_inspector_show", &libs.webkitWebInspectorShow)
	bindOpt(libs.wpeKitHandle, "webkit_settings_set_enable_webrtc", &libs.webkitSettingsSetEnableWebRTC)
	bindOpt(libs.wpeKitHandle, "webkit_uri_scheme_request_get_http_method", &libs.webkitSchemeReqGetHTTPMethod)

	return libs, nil
}

// gObjectProp describes one GObject construct property passed to g_object_new_with_properties.
type gObjectProp struct {
	name   string
	kind   uintptr // gTypeObject, gTypeBoolean, or gTypeString
	obj    uintptr
	boolV  bool
	strVal string
}

// newGObjectWithProps constructs a GObject strictly via g_object_new_with_properties
// (avoiding varargs g_object_new for purego ABI safety on amd64 and arm64).
func (l *wpeLibs) newGObjectWithProps(gtype uintptr, props []gObjectProp) uintptr {
	if len(props) == 0 {
		return l.gObjectNewWithProperties(gtype, 0, nil, nil)
	}
	cNames := make([][]byte, len(props))
	namePtrs := make([]*byte, len(props))
	vals := make([]gValue, len(props))
	cStrs := make([][]byte, 0)

	for i, p := range props {
		cNames[i] = cStringBytes(p.name)
		namePtrs[i] = &cNames[i][0]
		l.gValueInit(&vals[i], p.kind)
		switch p.kind {
		case gTypeObject:
			l.gValueSetObject(&vals[i], p.obj)
		case gTypeBoolean:
			b := int32(0)
			if p.boolV {
				b = 1
			}
			l.gValueSetBoolean(&vals[i], b)
		case gTypeString:
			sb := cStringBytes(p.strVal)
			cStrs = append(cStrs, sb)
			l.gValueSetString(&vals[i], &sb[0])
		}
	}

	obj := l.gObjectNewWithProperties(gtype, uint32(len(props)), &namePtrs[0], &vals[0])

	for i := range vals {
		l.gValueUnset(&vals[i])
	}
	runtime.KeepAlive(cNames)
	runtime.KeepAlive(namePtrs)
	runtime.KeepAlive(cStrs)
	runtime.KeepAlive(vals)
	return obj
}

func cStringBytes(s string) []byte {
	b := make([]byte, len(s)+1)
	copy(b, s)
	return b
}

func goStringFromC(p *byte) string {
	if p == nil {
		return ""
	}
	const maxScan = 1 << 20
	sl := unsafe.Slice(p, maxScan)
	for i, b := range sl {
		if b == 0 {
			return string(sl[:i])
		}
	}
	return ""
}

// exportDMABufSyncFile exports a read-sync fence FD from dmabufFD via
// DMA_BUF_IOCTL_EXPORT_SYNC_FILE. On kernels without this ioctl, it falls back
// to polling dmabufFD for POLLIN so producer GPU writes settle before sampling.
func exportDMABufSyncFile(dmabufFD int) (int, bool) {
	if dmabufFD < 0 {
		return -1, false
	}
	arg := dmaBufExportSyncFile{
		Flags: dmaBufSyncRead,
		FD:    -1,
	}
	_, _, errno := unix.Syscall(
		unix.SYS_IOCTL,
		uintptr(dmabufFD),
		dmaBufIoctlExportSyncFile,
		uintptr(unsafe.Pointer(&arg)),
	)
	if errno == 0 && arg.FD > 0 {
		unix.CloseOnExec(int(arg.FD))
		return int(arg.FD), true
	}
	if errno == 0 && arg.FD == 0 {
		_ = unix.Close(0)
	}
	// Fallback: wait on implicit dma-buf fence via poll(POLLIN) up to 16ms.
	pfd := []unix.PollFd{{Fd: int32(dmabufFD), Events: unix.POLLIN}}
	_, _ = unix.Poll(pfd, 16)
	return -1, false
}

// createSHMMemfd allocates an anonymous shared memory FD populated with data.
// Uses Linux memfd_create(MFD_CLOEXEC) with an unlinked temp-file fallback.
func createSHMMemfd(data []byte) (int, error) {
	if len(data) == 0 {
		return -1, errors.New("webview/wpe: empty shm buffer")
	}
	fd, err := unix.MemfdCreate("ggui-webview-shm", unix.MFD_CLOEXEC)
	if err != nil {
		// Fallback for restricted seccomp environments without memfd_create.
		f, terr := os.CreateTemp("", "ggui-webview-shm-*")
		if terr != nil {
			return -1, fmt.Errorf("webview/wpe: memfd_create (%v) and temp fallback (%v) failed", err, terr)
		}
		_ = os.Remove(f.Name())
		dup, derr := dupFD(int(f.Fd()))
		_ = f.Close()
		if derr != nil {
			return -1, derr
		}
		fd = dup
	}
	if err := unix.Ftruncate(fd, int64(len(data))); err != nil {
		_ = unix.Close(fd)
		return -1, fmt.Errorf("webview/wpe: ftruncate shm: %w", err)
	}
	mapped, err := unix.Mmap(fd, 0, len(data), unix.PROT_READ|unix.PROT_WRITE, unix.MAP_SHARED)
	if err != nil {
		_ = unix.Close(fd)
		return -1, fmt.Errorf("webview/wpe: mmap shm write: %w", err)
	}
	copy(mapped, data)
	_ = unix.Munmap(mapped)
	return fd, nil
}
