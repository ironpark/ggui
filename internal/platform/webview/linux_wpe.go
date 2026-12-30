//go:build linux

package webview

import (
	"fmt"
	"runtime"
	"slices"
	"strings"
	"unsafe"

	"github.com/ebitengine/purego"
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

	// disableWebRTCUserScript is injected at document start across all frames
	// (including about:blank and srcdoc iframes) when Config.DisableWebRTC or
	// Config.Restricted is true, supplementing WebKitSettings enable-webrtc=false.
	disableWebRTCUserScript = `(function(){
  'use strict';
  const block = function() {
    throw new DOMException('WebRTC is disabled in this profile', 'SecurityError');
  };
  for (const name of ['RTCPeerConnection', 'webkitRTCPeerConnection', 'mozRTCPeerConnection', 'RTCDataChannel', 'RTCSessionDescription', 'RTCIceCandidate']) {
    try {
      Object.defineProperty(window, name, {
        value: block,
        writable: false,
        configurable: false
      });
    } catch (_) {}
  }
  try {
    if (navigator && navigator.mediaDevices) {
      Object.defineProperty(navigator.mediaDevices, 'getUserMedia', {
        value: function() { return Promise.reject(new DOMException('Media capture disabled', 'NotAllowedError')); },
        writable: false,
        configurable: false
      });
    }
  } catch (_) {}
})();`
)

// gValue mirrors GLib's GValue on 64-bit Linux (amd64/arm64).
// Its storage is initialized and mutated strictly by GLib C functions.
type gValue struct {
	_ uintptr
	_ [2]uint64
}

// wpeLibs holds dynamically loaded purego handles and function pointers for
// GLib, GObject, GIO, WPEPlatform 2.0, and WPEWebKit 2.0.
type wpeLibs struct {
	handles                                  []uintptr
	getMajor, getMinor, getMicro             func() uint32
	wpeViewGetToplevel                       func(uintptr) uintptr
	wpeToplevelResize                        func(uintptr, int32, int32) int32
	wpeToplevelScaleChanged                  func(uintptr, float64)
	wpeViewSetVisible                        func(uintptr, int32)
	authRetry                                func(uintptr) int32
	frameName                                func(uintptr) *byte
	requestHeaders, requestBody, requestView func(uintptr) uintptr
	streamRead                               func(uintptr, *byte, uintptr, uintptr, *uintptr) int
	headersNew                               func(int32) uintptr
	headersAppend                            func(uintptr, string, string)
	headersForeach                           func(uintptr, uintptr, uintptr)
	setHeaders                               func(uintptr, uintptr)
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
	gQuarkFromString    func(str *byte) uint32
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
	wpeDisplayHeadlessNew    func() uintptr
	wpeDisplayConnect        func(display uintptr, gerr *uintptr) int32
	wpeViewResized           func(view uintptr, width, height int32)
	wpeViewFocusIn           func(view uintptr)             // optional
	wpeViewFocusOut          func(view uintptr)             // optional
	wpeViewEvent             func(view uintptr, ev uintptr) // optional
	wpeBufferGetWidth        func(buf uintptr) int32
	wpeBufferGetHeight       func(buf uintptr) int32
	wpeBufferImportToPixels  func(buf uintptr, gerr *uintptr) uintptr
	wpeEventPointerMoveNew   func(kind uint32, view uintptr, source uint32, time uint32, mods uint32, x, y, dx, dy float64) uintptr // optional
	wpeEventPointerButtonNew func(kind uint32, view uintptr, source uint32, time uint32, mods uint32, button uint32, x, y float64, pressCount uint32) uintptr
	wpeEventScrollNew        func(view uintptr, source uint32, time uint32, mods uint32, dx, dy float64, precise int32, stop int32, x, y float64) uintptr
	wpeEventKeyboardNew      func(kind uint32, view uintptr, source uint32, time uint32, mods uint32, keyCode, keyVal uint32) uintptr
	wpeEventUnref            func(ev uintptr) // optional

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

func (l *wpeLibs) close() {
	for i := len(l.handles) - 1; i >= 0; i-- {
		_ = purego.Dlclose(l.handles[i])
	}
	l.handles = nil
}

func openWPELibs() (*wpeLibs, error) {
	kit, err := purego.Dlopen(wpeSoname, purego.RTLD_NOW)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	libs := &wpeLibs{handles: []uintptr{kit}}
	// dlsym searches the dependencies of WebKit, including GLib and libsoup.
	// Try split platform libraries only for missing WPE exports.
	fallback := []string{"libWPEPlatformHeadless-2.0.so.0", "libWPEPlatform-2.0.so.0"}
	bind := func(name string, fn any) bool {
		for _, h := range libs.handles {
			if sym, err := purego.Dlsym(h, name); err == nil {
				purego.RegisterFunc(fn, sym)
				return true
			}
		}
		for strings.HasPrefix(name, "wpe_") && len(fallback) > 0 {
			path := fallback[0]
			fallback = fallback[1:]
			h, err := purego.Dlopen(path, purego.RTLD_NOW)
			if err != nil {
				continue
			}
			if slices.Contains(libs.handles, h) {
				_ = purego.Dlclose(h)
				continue
			}
			libs.handles = append(libs.handles, h)
			if sym, err := purego.Dlsym(h, name); err == nil {
				purego.RegisterFunc(fn, sym)
				return true
			}
		}
		return false
	}
	// Required GLib/GObject/GIO symbols.
	for _, s := range []struct {
		name string
		fn   any
	}{
		{"g_main_context_default", &libs.gMainContextDefault},
		{"g_main_loop_new", &libs.gMainLoopNew},
		{"g_main_loop_run", &libs.gMainLoopRun},
		{"g_main_loop_quit", &libs.gMainLoopQuit},
		{"g_main_loop_unref", &libs.gMainLoopUnref},
		{"g_idle_add_full", &libs.gIdleAddFull},
		{"g_free", &libs.gFree},
		{"g_error_free", &libs.gErrorFree},
		{"g_error_new_literal", &libs.gErrorNewLiteral},
		{"g_quark_from_string", &libs.gQuarkFromString},
		{"g_bytes_new", &libs.gBytesNew},
		{"g_bytes_get_data", &libs.gBytesGetData},
		{"g_bytes_unref", &libs.gBytesUnref},

		{"g_object_new_with_properties", &libs.gObjectNewWithProperties},
		{"g_object_ref", &libs.gObjectRef},
		{"g_object_unref", &libs.gObjectUnref},
		{"g_value_init", &libs.gValueInit},
		{"g_value_unset", &libs.gValueUnset},
		{"g_value_set_boolean", &libs.gValueSetBoolean},
		{"g_value_set_string", &libs.gValueSetString},
		{"g_value_set_object", &libs.gValueSetObject},
		{"g_signal_connect_data", &libs.gSignalConnectData},
		{"g_type_check_instance_is_a", &libs.gTypeCheckInstanceIsA},

		{"g_memory_input_stream_new_from_bytes", &libs.gMemoryInputStreamNewFromBytes},

		{"webkit_get_major_version", &libs.getMajor}, {"webkit_get_minor_version", &libs.getMinor}, {"webkit_get_micro_version", &libs.getMicro},
		{"webkit_authentication_request_is_retry", &libs.authRetry},
		{"wpe_buffer_import_to_pixels", &libs.wpeBufferImportToPixels},
		{"g_input_stream_read", &libs.streamRead},
		{"wpe_display_headless_new", &libs.wpeDisplayHeadlessNew},
		{"wpe_display_connect", &libs.wpeDisplayConnect},
		{"wpe_view_resized", &libs.wpeViewResized},
		{"wpe_buffer_get_width", &libs.wpeBufferGetWidth},
		{"wpe_buffer_get_height", &libs.wpeBufferGetHeight},

		// Required WPEWebKit 2.0 symbols.
		{"webkit_web_view_get_type", &libs.webkitWebViewGetType},
		{"webkit_web_view_get_wpe_view", &libs.webkitWebViewGetWPEView},
		{"webkit_web_view_load_uri", &libs.webkitWebViewLoadURI},
		{"webkit_web_view_load_html", &libs.webkitWebViewLoadHTML},
		{"webkit_web_view_reload", &libs.webkitWebViewReload},
		{"webkit_web_view_stop_loading", &libs.webkitWebViewStopLoading},
		{"webkit_web_view_go_back", &libs.webkitWebViewGoBack},
		{"webkit_web_view_go_forward", &libs.webkitWebViewGoForward},
		{"webkit_web_view_can_go_back", &libs.webkitWebViewCanGoBack},
		{"webkit_web_view_can_go_forward", &libs.webkitWebViewCanGoForward},
		{"webkit_web_view_get_uri", &libs.webkitWebViewGetURI},
		{"webkit_web_view_get_title", &libs.webkitWebViewGetTitle},
		{"webkit_web_view_is_loading", &libs.webkitWebViewIsLoading},
		{"webkit_web_view_get_estimated_load_progress", &libs.webkitWebViewGetProgress},
		{"webkit_web_view_set_zoom_level", &libs.webkitWebViewSetZoomLevel},
		{"webkit_web_view_evaluate_javascript", &libs.webkitWebViewEvalJS},
		{"webkit_web_view_evaluate_javascript_finish", &libs.webkitWebViewEvalJSFinish},
		{"webkit_settings_new", &libs.webkitSettingsNew},
		{"webkit_settings_set_user_agent", &libs.webkitSettingsSetUserAgent},
		{"webkit_settings_set_enable_developer_extras", &libs.webkitSettingsSetDevExtras},
		{"webkit_user_content_manager_new", &libs.webkitUCMNew},
		{"webkit_user_script_new", &libs.webkitUserScriptNew},
		{"webkit_user_content_manager_add_script", &libs.webkitUCMAddScript},
		{"webkit_user_script_unref", &libs.webkitUserScriptUnref},
		{"webkit_network_session_new_ephemeral", &libs.webkitNetSessionNewEphemeral},
		{"webkit_network_session_new", &libs.webkitNetSessionNew},
		{"webkit_network_proxy_settings_new", &libs.webkitNetProxySettingsNew},
		{"webkit_network_proxy_settings_free", &libs.webkitNetProxySettingsFree},
		{"webkit_network_session_set_proxy_settings", &libs.webkitNetSessionSetProxy},
		{"webkit_web_context_new", &libs.webkitWebContextNew},
		{"webkit_web_context_register_uri_scheme", &libs.webkitWebContextRegisterScheme},
		{"webkit_uri_scheme_request_get_uri", &libs.webkitSchemeReqGetURI},
		{"webkit_uri_scheme_response_new", &libs.webkitSchemeRespNew},
		{"webkit_uri_scheme_response_set_status", &libs.webkitSchemeRespSetStatus},
		{"webkit_uri_scheme_response_set_content_type", &libs.webkitSchemeRespSetContentType},
		{"webkit_uri_scheme_request_finish_with_response", &libs.webkitSchemeReqFinishWithResp},
		{"webkit_uri_scheme_request_finish_error", &libs.webkitSchemeReqFinishError},
		{"webkit_authentication_request_is_for_proxy", &libs.webkitAuthReqIsForProxy},
		{"webkit_authentication_request_get_host", &libs.webkitAuthReqGetHost},
		{"webkit_authentication_request_get_port", &libs.webkitAuthReqGetPort},
		{"webkit_authentication_request_authenticate", &libs.webkitAuthReqAuthenticate},
		{"webkit_authentication_request_cancel", &libs.webkitAuthReqCancel},
		{"webkit_credential_new", &libs.webkitCredentialNew},
		{"webkit_credential_free", &libs.webkitCredentialFree},
		{"webkit_policy_decision_use", &libs.webkitPolicyDecisionUse},
		{"webkit_policy_decision_ignore", &libs.webkitPolicyDecisionIgnore},
		{"webkit_navigation_policy_decision_get_type", &libs.webkitNavPolicyDecisionGetType},
		{"webkit_navigation_policy_decision_get_navigation_action", &libs.webkitNavPolicyDecisionGetAct},
		{"webkit_navigation_action_get_request", &libs.webkitNavActionGetRequest},
		{"webkit_uri_request_get_uri", &libs.webkitURIRequestGetURI},
	} {
		if !bind(s.name, s.fn) {
			libs.close()
			return nil, fmt.Errorf("%w: missing symbol %s", ErrUnavailable, s.name)
		}
	}
	bind("wpe_view_get_toplevel", &libs.wpeViewGetToplevel)
	bind("wpe_toplevel_resize", &libs.wpeToplevelResize)
	bind("wpe_toplevel_scale_changed", &libs.wpeToplevelScaleChanged)
	bind("wpe_view_set_visible", &libs.wpeViewSetVisible)
	bind("webkit_navigation_action_get_frame_name", &libs.frameName)
	bind("webkit_uri_scheme_request_get_web_view", &libs.requestView)
	bind("webkit_uri_scheme_request_get_http_headers", &libs.requestHeaders)
	bind("webkit_uri_scheme_request_get_http_body", &libs.requestBody)
	bind("webkit_uri_scheme_response_set_http_headers", &libs.setHeaders)
	bind("soup_message_headers_new", &libs.headersNew)
	bind("soup_message_headers_append", &libs.headersAppend)
	bind("soup_message_headers_foreach", &libs.headersForeach)
	// Optional WPEPlatform / WPEWebKit symbols (version-dependent or SHM/input helpers).
	bind("wpe_view_focus_in", &libs.wpeViewFocusIn)
	bind("wpe_view_focus_out", &libs.wpeViewFocusOut)
	bind("wpe_view_event", &libs.wpeViewEvent)
	bind("wpe_event_pointer_move_new", &libs.wpeEventPointerMoveNew)
	bind("wpe_event_pointer_button_new", &libs.wpeEventPointerButtonNew)
	bind("wpe_event_scroll_new", &libs.wpeEventScrollNew)
	bind("wpe_event_keyboard_new", &libs.wpeEventKeyboardNew)
	bind("wpe_event_unref", &libs.wpeEventUnref)

	bind("jsc_value_to_string", &libs.jscValueToString)
	bind("webkit_web_view_get_inspector", &libs.webkitWebViewGetInspector)
	bind("webkit_web_inspector_show", &libs.webkitWebInspectorShow)
	bind("webkit_settings_set_enable_webrtc", &libs.webkitSettingsSetEnableWebRTC)
	bind("webkit_uri_scheme_request_get_http_method", &libs.webkitSchemeReqGetHTTPMethod)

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
