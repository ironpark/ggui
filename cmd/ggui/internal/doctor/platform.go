package doctor

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"github.com/ironpark/ggui/cmd/ggui/internal/project"
)

// The checks below are for the machine ggui runs on, which is where apps
// built here are run during development, whatever GOOS a build targets.
// Each list follows what ggwd and ggfx open at run time:
//
//   - macOS: frameworks by absolute path through purego, every one at
//     start-up (ggwd's glfw package opens OpenGL.framework even when ggfx
//     draws with Metal), panicking when one is missing.
//   - Linux and the BSDs: native Wayland (libwayland-client, libxkbcommon,
//     libwayland-egl, libwayland-cursor) or X11 (libX11 and optional X
//     extensions), then libGLESv2, libOpenGL or libGL from ggfx, then EGL
//     or GLX from ggwd to make the context (plus libvulkan for the optional
//     zzfx Vulkan renderer). ggfx's OpenGL shaders are GLSL 3.30 or GLSL ES
//     3.00, so the driver must offer OpenGL 3.3 or OpenGL ES 3.0.
//   - Windows: Direct3D 11 through d3d11, dxgi and a d3dcompiler, with
//     OpenGL as the fallback when the compiler is missing.

func hostIsDarwin() bool { return runtime.GOOS == "darwin" }

// xcodeTools reports whether the Xcode command line tools, or Xcode, are
// installed: what a C compiler comes from on macOS.
func xcodeTools() bool {
	return exec.Command("xcode-select", "-p").Run() == nil
}

func checkPlatform(ctx context.Context, r *Report, env map[string]string, proj *project.Project) {
	wantZZFX := projectUsesZZFX(proj)
	switch runtime.GOOS {
	case "darwin":
		checkDarwin(ctx, r)
	case "linux", "freebsd", "netbsd":
		checkUnix(ctx, r, wantZZFX)
	case "windows":
		checkWindows(r, wantZZFX)
	default:
		r.warn("platform", runtime.GOOS+": ggui apps cannot run here; builds for other targets still work", "")
	}
	if env["GOOS"] == "js" {
		r.ok("browser", "a js/wasm build runs in a browser with WebGL 2: current Chrome, Edge, Firefox and Safari")
	}
}

// darwinFrameworks are the frameworks loaded at start-up.
var darwinFrameworks = []string{
	"AppKit", "Carbon", "CoreFoundation", "CoreGraphics", "CoreVideo",
	"Foundation", "IOKit", "Metal", "OpenGL", "QuartzCore",
}

// darwinMinimum is the oldest macOS a Go 1.27 program starts on, which is
// older than the oldest ggfx's Metal code needs.
const darwinMinimum = "13.0"

func checkDarwin(ctx context.Context, r *Report) {
	if v := strings.TrimSpace(run(ctx, "sw_vers", "-productVersion")); v != "" {
		if compareVersions(v, darwinMinimum) < 0 {
			r.fail("macOS", "macOS "+v+"; programs built by Go 1.27 need macOS "+darwinMinimum+" or later", "update macOS")
		} else {
			r.ok("macOS", "macOS "+v)
		}
	}
	// Since Big Sur a system framework's binary lives in the dyld shared
	// cache rather than in its directory, but the directory remains, and
	// is what a damaged or stripped-down system would lack.
	var missing []string
	for _, f := range darwinFrameworks {
		if _, err := os.Stat("/System/Library/Frameworks/" + f + ".framework"); err != nil {
			missing = append(missing, f)
		}
	}
	if len(missing) > 0 {
		r.fail("frameworks", "missing: "+strings.Join(missing, ", "), "these are part of macOS; reinstall or update it")
	} else {
		r.ok("frameworks", "Metal, OpenGL, AppKit and the others ggwd and ggfx load are present")
	}
}

// unixDisplayEnv holds the Unix display-related environment variables.
type unixDisplayEnv struct {
	display        string
	waylandDisplay string
	waylandSocket  string
	xdgRuntimeDir  string
	ggwdPlatform   string
}

func readUnixDisplayEnv(getenv func(string) string) unixDisplayEnv {
	return unixDisplayEnv{
		display:        getenv("DISPLAY"),
		waylandDisplay: getenv("WAYLAND_DISPLAY"),
		waylandSocket:  getenv("WAYLAND_SOCKET"),
		xdgRuntimeDir:  getenv("XDG_RUNTIME_DIR"),
		ggwdPlatform:   getenv("GGWD_PLATFORM"),
	}
}

// unixSession summarizes the active and available Unix display backends.
type unixSession struct {
	hasX11        bool
	hasWayland    bool
	waylandActive bool
	x11Active     bool
	pureWayland   bool
}

func checkUnix(ctx context.Context, r *Report, wantZZFX bool) {
	env := readUnixDisplayEnv(os.Getenv)
	sess := checkUnixDisplay(r, env, os.Stat)

	libs := newLibIndex(ctx)
	hasVulkan := checkRequiredLibraries(r, libs, wantZZFX, sess)
	checkGLVersionWith(ctx, r, sess, wantZZFX, hasVulkan, exec.LookPath, run)
	if !sess.pureWayland {
		checkXExtensions(r, libs)
	}
	checkFeaturePrograms(r)
}

// checkUnixDisplay inspects DISPLAY, WAYLAND_DISPLAY, WAYLAND_SOCKET,
// XDG_RUNTIME_DIR and GGWD_PLATFORM to report display status and determine
// which backend ggwd will choose.
func checkUnixDisplay(r *Report, env unixDisplayEnv, stat func(string) (os.FileInfo, error)) unixSession {
	hasX11 := env.display != ""
	hasWayland := env.waylandDisplay != "" || env.waylandSocket != ""

	wlDesc := ""
	wlSockPath := ""
	wlSocketStale := false
	switch {
	case env.waylandSocket != "":
		wlDesc = "WAYLAND_SOCKET=" + env.waylandSocket
	case env.waylandDisplay != "":
		wlDesc = env.waylandDisplay
		if filepath.IsAbs(env.waylandDisplay) {
			wlSockPath = env.waylandDisplay
		} else if env.xdgRuntimeDir != "" {
			wlSockPath = filepath.Join(env.xdgRuntimeDir, env.waylandDisplay)
		}
		if wlSockPath == "" {
			wlSocketStale = true
		} else if _, err := stat(wlSockPath); err != nil {
			wlSocketStale = true
		}
	}

	staleDetail := func() string {
		if wlSockPath == "" {
			return fmt.Sprintf("WAYLAND_DISPLAY=%s is set but XDG_RUNTIME_DIR is empty; Wayland socket path cannot be resolved", env.waylandDisplay)
		}
		return fmt.Sprintf("WAYLAND_DISPLAY=%s points to missing socket %s (stale Wayland environment)", env.waylandDisplay, wlSockPath)
	}

	platRaw := strings.TrimSpace(env.ggwdPlatform)
	plat := strings.ToLower(platRaw)
	sess := unixSession{hasX11: hasX11, hasWayland: hasWayland}

	switch plat {
	case "wayland":
		sess.waylandActive = true
		sess.pureWayland = !hasX11
		switch {
		case !hasWayland:
			r.fail("display", "GGWD_PLATFORM=wayland forces Wayland, but neither WAYLAND_DISPLAY nor WAYLAND_SOCKET is set",
				"run in a Wayland session, or unset GGWD_PLATFORM")
		case wlSocketStale:
			r.warn("display", staleDetail()+"; GGWD_PLATFORM=wayland forces Wayland",
				"check WAYLAND_DISPLAY and XDG_RUNTIME_DIR, or restart the Wayland session")
		default:
			r.ok("display", fmt.Sprintf("Wayland (%s); GGWD_PLATFORM=wayland forces Wayland", wlDesc))
		}
	case "x11":
		sess.x11Active = true
		if !hasX11 {
			r.fail("display", "GGWD_PLATFORM=x11 forces X11, but DISPLAY is not set",
				"set DISPLAY, enable XWayland, or use GGWD_PLATFORM=wayland")
		} else {
			r.ok("display", fmt.Sprintf("X11 display %s; GGWD_PLATFORM=x11 forces X11", env.display))
		}
	case "", "auto":
		autoNote := ""
		if plat == "auto" {
			autoNote = " (GGWD_PLATFORM=auto)"
		}
		switch {
		case hasWayland && !hasX11:
			sess.waylandActive = true
			sess.pureWayland = true
			if wlSocketStale {
				r.warn("display", staleDetail()+autoNote,
					"check WAYLAND_DISPLAY and XDG_RUNTIME_DIR, or restart the Wayland session")
			} else {
				r.ok("display", fmt.Sprintf("Wayland (%s); selecting native Wayland%s", wlDesc, autoNote))
			}
		case hasWayland && hasX11:
			sess.x11Active = true
			if wlSocketStale {
				r.warn("display", fmt.Sprintf("X11 display %s is available, but %s%s", env.display, staleDetail(), autoNote),
					"clean up stale WAYLAND_DISPLAY or restart the Wayland session")
			} else {
				r.ok("display", fmt.Sprintf("X11 (%s) and Wayland (%s); selecting X11 by default%s (set GGWD_PLATFORM=wayland for native Wayland)", env.display, wlDesc, autoNote))
			}
		case hasX11:
			sess.x11Active = true
			r.ok("display", fmt.Sprintf("X11 display %s%s", env.display, autoNote))
		default:
			r.fail("display", "no display: DISPLAY, WAYLAND_DISPLAY and WAYLAND_SOCKET are not set",
				"run the app in a graphical session; building works without one")
		}
	default:
		r.fail("display", fmt.Sprintf("unknown GGWD_PLATFORM %q (expected wayland, x11 or auto)", platRaw),
			"set GGWD_PLATFORM to wayland, x11 or auto, or unset it")
	}

	return sess
}

// checkRequiredLibraries checks for the libraries no window opens
// without: Wayland and/or X11 client libraries, libGLESv2/libOpenGL/libGL,
// and EGL or GLX for the context, plus the Vulkan loader for the optional
// zzfx Vulkan renderer. It reports whether libvulkan was found.
func checkRequiredLibraries(r *Report, libs *libIndex, wantZZFX bool, sess unixSession) bool {
	x11Lib := libs.find("libX11.so.6", "libX11.so")
	wlClient := libs.find("libwayland-client.so.0", "libwayland-client.so")
	xkbCommon := libs.find("libxkbcommon.so.0", "libxkbcommon.so")
	wlEGL := libs.find("libwayland-egl.so.1", "libwayland-egl.so")
	wlCursor := libs.find("libwayland-cursor.so.0", "libwayland-cursor.so")
	vk := libs.find("libvulkan.so.1", "libvulkan.so")

	waylandCoreOK := wlClient != "" && xkbCommon != ""
	var missingWL []string
	for _, wl := range []struct{ name, path string }{
		{"libwayland-client.so.0", wlClient},
		{"libxkbcommon.so.0", xkbCommon},
		{"libwayland-egl.so.1", wlEGL},
		{"libwayland-cursor.so.0", wlCursor},
	} {
		if wl.path == "" {
			missingWL = append(missingWL, wl.name)
		}
	}

	// X11 library check: in a pure/forced Wayland session with usable Wayland
	// libraries, missing libX11 only disables X11 fallback (warn, not fail).
	switch {
	case x11Lib != "":
		r.ok("libX11", x11Lib)
	case sess.waylandActive && waylandCoreOK:
		r.warn("libX11", "not found; X11 fallback is unavailable (native Wayland libraries are present)",
			installHint("libx11-6", "libX11"))
	default:
		r.fail("libX11", "not found; windows cannot open without X11 or Wayland libraries",
			installHint("libx11-6", "libX11"))
	}

	// Wayland libraries check.
	wlHint := installHint("libwayland-client0 libwayland-egl1 libwayland-cursor0 libxkbcommon0",
		"libwayland-client libwayland-egl libwayland-cursor libxkbcommon")
	switch {
	case len(missingWL) == 0:
		r.ok("Wayland", "libwayland-client, libxkbcommon, libwayland-egl and libwayland-cursor found")
	case !waylandCoreOK && (sess.waylandActive || x11Lib == ""):
		r.fail("Wayland", "missing "+strings.Join(missingWL, ", ")+"; native Wayland windows cannot open without them", wlHint)
	case waylandCoreOK && wlEGL == "" && sess.waylandActive && (!wantZZFX || vk == ""):
		r.fail("Wayland", "missing "+strings.Join(missingWL, ", ")+"; Wayland OpenGL needs libwayland-egl.so.1", wlHint)
	case sess.waylandActive:
		r.warn("Wayland", "missing "+strings.Join(missingWL, ", "), wlHint)
	default:
		r.warn("Wayland", "missing "+strings.Join(missingWL, ", ")+" (optional under X11; needed for native Wayland)", wlHint)
	}

	if vk != "" {
		r.ok("Vulkan", "Vulkan loader through "+vk+" (used by the zzfx renderer)")
	} else if wantZZFX && runtime.GOOS == "linux" {
		r.warn("Vulkan", "libvulkan.so.1 not found; the zzfx renderer falls back to OpenGL without Vulkan",
			installHint("libvulkan1", "vulkan-loader"))
	}

	gles := libs.find("libGLESv2.so", "libGLESv2.so.2", "libGLESv2.so.1", "libGLESv2.so.0")
	gl := libs.find("libOpenGL.so.0", "libOpenGL.so", "libGL.so", "libGL.so.2", "libGL.so.1", "libGL.so.0")
	switch {
	case gles != "":
		r.ok("OpenGL", "OpenGL ES through "+gles)
	case gl != "":
		r.ok("OpenGL", "OpenGL through "+gl)
	default:
		r.fail("OpenGL", "neither libGLESv2, libOpenGL nor libGL found; ggfx has no other renderer on this system",
			installHint("libgl1 libgles2", "mesa-libGL mesa-libGLES"))
	}
	glx := libs.find("libGLX.so.0", "libGL.so.1", "libGL.so")
	egl := libs.find("libEGL.so.1", "libEGL.so")
	switch {
	case sess.waylandActive && egl == "":
		if wantZZFX && vk != "" {
			r.warn("context", "no libEGL: Vulkan is available, but Wayland OpenGL fallback needs libEGL",
				installHint("libegl1", "mesa-libEGL"))
		} else {
			r.fail("context", "libEGL not found; Wayland OpenGL requires EGL",
				installHint("libegl1", "mesa-libEGL"))
		}
	case gles != "" && egl == "":
		// ggwd makes an OpenGL ES context with GLX only when glxinfo
		// lists GLX_EXT_create_context_es2_profile, and with EGL
		// otherwise.
		r.warn("context", "no libEGL: an OpenGL ES context needs GLX's ES profile extension, which glxinfo must report",
			installHint("libegl1", "mesa-libEGL"))
	case glx == "" && egl == "":
		r.fail("context", "neither GLX nor EGL found to make an OpenGL context", installHint("libglx0 libegl1", "mesa-libGL mesa-libEGL"))
	default:
		r.ok("context", strings.Trim(strings.Join([]string{glx, egl}, ", "), ", "))
	}
	return vk != ""
}

// checkXExtensions checks for the optional X extensions input,
// monitors, cursors and transparency need.
func checkXExtensions(r *Report, libs *libIndex) {
	var missing []string
	for _, l := range [][]string{
		{"libXi.so.6", "libXi.so"},
		{"libXrandr.so.2", "libXrandr.so"},
		{"libXcursor.so.1", "libXcursor.so"},
		{"libXinerama.so.1", "libXinerama.so"},
		{"libXrender.so.1", "libXrender.so"},
		{"libXext.so.6", "libXext.so"},
	} {
		if libs.find(l...) == "" {
			missing = append(missing, strings.TrimSuffix(l[1], ".so"))
		}
	}
	if len(missing) > 0 {
		r.warn("X extensions", "missing "+strings.Join(missing, ", ")+": input, monitors, cursors or transparency will be limited",
			installHint("libxi6 libxrandr2 libxcursor1 libxinerama1 libxrender1 libxext6", "libXi libXrandr libXcursor libXinerama libXrender libXext"))
	} else {
		r.ok("X extensions", "Xi, Xrandr, Xcursor, Xinerama, Xrender and Xext found")
	}
}

// checkFeaturePrograms checks for the programs ggui runs for a feature;
// without one only that feature is missing.
func checkFeaturePrograms(r *Report) {
	tools := []struct{ names, what, fix string }{
		{"fc-match", "ggui finds the system's UI fonts with it, and finds none without it", installHint("fontconfig", "fontconfig")},
		{"zenity kdialog", "message dialogs, and file dialog fallback when XDG Desktop Portal is unavailable", installHint("zenity", "zenity")},
		{"xdg-open", "fallback for OpenURL and Reveal when XDG Desktop Portal or FileManager1 is unavailable", installHint("xdg-utils", "xdg-utils")},
	}
	for _, t := range tools {
		found := ""
		for n := range strings.FieldsSeq(t.names) {
			if p, err := exec.LookPath(n); err == nil {
				found = p
				break
			}
		}
		name := strings.Fields(t.names)[0]
		if found != "" {
			r.ok(name, found)
		} else {
			r.warn(name, "not found: "+t.what, t.fix)
		}
	}
}

// glVersion matches glxinfo's and eglinfo's version lines.
var glVersion = regexp.MustCompile(`(?m)^\s*OpenGL (core profile |ES profile )?version string: (OpenGL ES )?([0-9]+\.[0-9]+)`)

// checkGLVersionWith asks eglinfo or glxinfo, when installed, which OpenGL
// the driver offers: ggfx's shaders need 3.3, or ES 3.0.
func checkGLVersionWith(
	ctx context.Context,
	r *Report,
	sess unixSession,
	wantZZFX, hasVulkan bool,
	lookPath func(string) (string, error),
	runCmd func(context.Context, string, ...string) string,
) {
	var tools []string
	switch {
	case sess.waylandActive:
		tools = append(tools, "eglinfo")
		if sess.hasX11 {
			tools = append(tools, "glxinfo")
		}
	case sess.hasX11:
		tools = append(tools, "glxinfo", "eglinfo")
	}

	best, bestES, sawTool := "", false, ""
	for _, tool := range tools {
		p, err := lookPath(tool)
		if err != nil {
			continue
		}
		sawTool = tool
		out := runCmd(ctx, p, "-B")
		for _, m := range glVersion.FindAllStringSubmatch(out, -1) {
			isES := strings.HasPrefix(m[1], "ES") || m[2] != ""
			need := "3.3"
			if isES {
				need = "3.0"
			}
			if compareVersions(m[3], need) >= 0 {
				r.ok("OpenGL version", strings.TrimSpace(m[0]))
				return
			}
			best, bestES = m[3], isES
		}
	}

	if best != "" {
		kind := "OpenGL"
		if bestES {
			kind = "OpenGL ES"
		}
		r.fail("OpenGL version", fmt.Sprintf("the driver offers %s %s; ggfx needs OpenGL 3.3 or OpenGL ES 3.0", kind, best),
			"update the graphics driver or Mesa")
		return
	}
	if sawTool != "" {
		r.warn("OpenGL version", sawTool+" did not report one", "")
		return
	}
	if wantZZFX && hasVulkan {
		r.ok("OpenGL version", "not checked (glxinfo/eglinfo unavailable); zzfx Vulkan renderer is available, OpenGL fallback needs 3.3 or ES 3.0")
		return
	}
	if sess.pureWayland {
		r.warn("OpenGL version", "not checked: eglinfo not found (glxinfo requires X11); the driver must offer OpenGL 3.3 or OpenGL ES 3.0",
			installHint("mesa-utils-extra", "egl-utils"))
		return
	}
	r.warn("OpenGL version", "not checked: needs glxinfo or eglinfo and a display; the driver must offer OpenGL 3.3 or OpenGL ES 3.0",
		installHint("mesa-utils", "glx-utils"))
}

// installHint names the packages to install on Debian and Fedora
// families, which is most Linux desktops.
func installHint(debian, fedora string) string {
	if runtime.GOOS != "linux" {
		return "install it with the system's package manager"
	}
	return fmt.Sprintf("sudo apt install %s  (Fedora: sudo dnf install %s)", debian, fedora)
}

// libIndex finds shared libraries as the dynamic loader would: through the
// loader's cache when ldconfig can print it, and otherwise in the usual
// directories and those LD_LIBRARY_PATH and ld.so.conf name.
type libIndex struct {
	cache map[string]string
	dirs  []string
}

func newLibIndex(ctx context.Context) *libIndex {
	ix := &libIndex{cache: map[string]string{}}
	for _, ldconfig := range []string{"ldconfig", "/sbin/ldconfig", "/usr/sbin/ldconfig"} {
		out := run(ctx, ldconfig, "-p")
		if out == "" {
			continue
		}
		// Lines read "\tlibX11.so.6 (libc6,x86-64) => /lib/x86_64-linux-gnu/libX11.so.6".
		sc := bufio.NewScanner(strings.NewReader(out))
		for sc.Scan() {
			name, path, ok := strings.Cut(sc.Text(), "=>")
			if !ok {
				continue
			}
			name = strings.TrimSpace(name)
			if i := strings.IndexByte(name, ' '); i >= 0 {
				name = name[:i]
			}
			if _, seen := ix.cache[name]; !seen {
				ix.cache[name] = strings.TrimSpace(path)
			}
		}
		break
	}
	for _, d := range filepath.SplitList(os.Getenv("LD_LIBRARY_PATH")) {
		if d != "" {
			ix.dirs = append(ix.dirs, d)
		}
	}
	ix.dirs = append(ix.dirs, ldConfDirs("/etc/ld.so.conf", 0)...)
	ix.dirs = append(ix.dirs, "/lib", "/usr/lib", "/lib64", "/usr/lib64", "/usr/local/lib", "/usr/X11R7/lib", "/usr/pkg/lib")
	if m, _ := filepath.Glob("/usr/lib/*-linux-gnu*"); len(m) > 0 {
		ix.dirs = append(ix.dirs, m...)
	}
	if m, _ := filepath.Glob("/lib/*-linux-gnu*"); len(m) > 0 {
		ix.dirs = append(ix.dirs, m...)
	}
	return ix
}

// ldConfDirs reads the directories an ld.so.conf names, following its
// include lines.
func ldConfDirs(path string, depth int) []string {
	if depth > 4 {
		return nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var dirs []string
	for line := range strings.SplitSeq(string(data), "\n") {
		line = strings.TrimSpace(line)
		if i := strings.IndexByte(line, '#'); i >= 0 {
			line = strings.TrimSpace(line[:i])
		}
		switch {
		case line == "":
		case strings.HasPrefix(line, "include "):
			pattern := strings.TrimSpace(strings.TrimPrefix(line, "include "))
			if !filepath.IsAbs(pattern) {
				pattern = filepath.Join(filepath.Dir(path), pattern)
			}
			matches, _ := filepath.Glob(pattern)
			for _, m := range matches {
				dirs = append(dirs, ldConfDirs(m, depth+1)...)
			}
		default:
			dirs = append(dirs, line)
		}
	}
	return dirs
}

// find returns the path of the first of names that exists, or "".
func (ix *libIndex) find(names ...string) string {
	for _, n := range names {
		if p, ok := ix.cache[n]; ok {
			return p
		}
	}
	for _, n := range names {
		for _, d := range ix.dirs {
			p := filepath.Join(d, n)
			if _, err := os.Stat(p); err == nil {
				return p
			}
		}
	}
	return ""
}

// checkWindows looks in System32 for the libraries ggfx draws with. Go
// 1.21 and later run on Windows 10 or later only, so the version needs no
// check: an older Windows could not have started this command.
func checkWindows(r *Report, wantZZFX bool) {
	root := os.Getenv("SystemRoot")
	if root == "" {
		root = `C:\Windows`
	}
	sys := filepath.Join(root, "System32")
	has := func(name string) bool {
		_, err := os.Stat(filepath.Join(sys, name)) //nolint:gosec // G703: the path is the CLI user's own argument or build output
		return err == nil
	}
	compiler := ""
	for _, n := range []string{"d3dcompiler_47.dll", "d3dcompiler_46.dll", "d3dcompiler_43.dll"} {
		if has(n) {
			compiler = n
			break
		}
	}
	d3d := has("d3d11.dll") && has("dxgi.dll")
	d3d12 := has("d3d12.dll") && has("dxgi.dll")
	gl := has("opengl32.dll")
	switch {
	case d3d && d3d12 && compiler != "":
		r.ok("graphics", "Direct3D 11 & 12 (d3d11.dll, d3d12.dll, dxgi.dll, "+compiler+")")
	case d3d && compiler != "":
		r.ok("graphics", "Direct3D 11 (d3d11.dll, dxgi.dll, "+compiler+")")
		if wantZZFX {
			r.warn("Direct3D 12", "d3d12.dll not found; the zzfx renderer falls back to Direct3D 11", "install Windows updates and a DirectX 12 GPU driver")
		}
	case d3d12 && wantZZFX:
		r.ok("graphics", "Direct3D 12 (d3d12.dll, dxgi.dll)")
	case gl:
		r.warn("graphics", "Direct3D 11 is not usable (no d3d11, dxgi or d3dcompiler); ggfx falls back to OpenGL 3.3, which needs the GPU vendor's driver",
			"install the GPU driver, or the DirectX runtime for d3dcompiler_47.dll")
	default:
		r.fail("graphics", "neither Direct3D 11 nor OpenGL found in "+sys, "install the GPU driver and Windows updates")
	}
	if has("uiautomationcore.dll") {
		r.ok("accessibility", "UI Automation available")
	} else {
		r.warn("accessibility", "uiautomationcore.dll not found: screen readers will not see the app", "")
	}
}
