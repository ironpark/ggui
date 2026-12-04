package ggui

import (
	"os"
	"slices"
	"sync"

	"github.com/ironpark/ggui/internal/platform/openurl"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/platform"
)

const openURLPendingCap = 32

type openURLSub struct {
	id uint64
	fn func(string)
}

type openFilesSub struct {
	id uint64
	fn func([]string)
}

// appOpenURLState holds per-App deep-link and file-open subscriptions, bounded
// pre-ready/pre-subscriber buffers, and platform lifecycle state.
type appOpenURLState struct {
	mu sync.Mutex

	ready  bool
	closed bool

	nextSubID  uint64
	urlSubs    []openURLSub
	filesSubs  []openFilesSub
	activeSubs map[uint64]bool

	pendingURLs   []string
	pendingFiles  [][]string
	urlDraining   bool
	filesDraining bool

	platformCleanup func()

	coldArgsCaptured   bool
	coldArgsClassified bool
	coldArgs           []string
	coldBaseDir        string
}

var (
	openURLAppsMu sync.Mutex
	openURLApps   = map[*App]*appOpenURLState{}
)

func init() {
	registerAppPreRunHook(onAppOpenURLPreRun)
	registerAppStartedHook(onAppOpenURLStarted)
	registerAppLaunchHook(onAppOpenURLLaunch)
	registerAppBeforeCloseHook(onAppOpenURLBeforeClose)
	registerAppClosedHook(onAppOpenURLClosed)
}

func (a *App) openURLState() *appOpenURLState {
	if a == nil || a.quit.Load() {
		return nil
	}
	openURLAppsMu.Lock()
	defer openURLAppsMu.Unlock()
	if a.quit.Load() {
		return nil
	}
	s := openURLApps[a]
	if s == nil {
		s = &appOpenURLState{
			activeSubs: map[uint64]bool{},
		}
		openURLApps[a] = s
	}
	return s
}

func lookupOpenURLState(a *App) *appOpenURLState {
	if a == nil {
		return nil
	}
	openURLAppsMu.Lock()
	s := openURLApps[a]
	openURLAppsMu.Unlock()
	return s
}

func onAppOpenURLPreRun(a *App) {
	s := a.openURLState()
	if s == nil {
		return
	}
	if openurl.UsesOSArgs() {
		var args []string
		if len(os.Args) > 1 {
			args = slices.Clone(os.Args[1:])
		}
		dir, _ := os.Getwd()
		s.mu.Lock()
		if !s.closed && !s.coldArgsCaptured {
			s.coldArgsCaptured = true
			s.coldArgs = args
			s.coldBaseDir = dir
		}
		s.mu.Unlock()
	}
	cleanup := openurl.Install(
		func(rawURL string) { a.emitOpenURL(s, rawURL) },
		func(paths []string) { a.emitOpenFiles(s, paths) },
	)
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		cleanup()
		return
	}
	prev := s.platformCleanup
	s.platformCleanup = cleanup
	s.mu.Unlock()
	if prev != nil {
		prev()
	}
}

func onAppOpenURLStarted(a *App) {
	s := a.openURLState()
	if s == nil {
		return
	}
	var coldArgs []string
	var coldDir string

	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	if s.coldArgsCaptured && !s.coldArgsClassified && (len(s.urlSubs) > 0 || len(s.filesSubs) > 0) {
		s.coldArgsClassified = true
		coldArgs, coldDir = s.coldArgs, s.coldBaseDir
		s.coldArgs, s.coldBaseDir = nil, ""
	}
	s.mu.Unlock()

	if len(coldArgs) > 0 {
		a.classifyAndEmitOpen(s, coldArgs, coldDir, openurl.DefaultStat)
	}

	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	s.ready = true
	drainURLs := scheduleURLDrainLocked(s)
	drainFiles := scheduleFilesDrainLocked(s)
	s.mu.Unlock()

	if drainURLs {
		a.postApp(func() { a.drainOpenURLs(s) })
	}
	if drainFiles {
		a.postApp(func() { a.drainOpenFiles(s) })
	}
}

func onAppOpenURLLaunch(a *App, l platform.Launch) {
	if a == nil || a.quit.Load() {
		return
	}
	s := a.openURLState()
	if s == nil {
		return
	}
	a.classifyAndEmitOpen(s, l.Args, l.Dir, openurl.DefaultStat)
}

func onAppOpenURLBeforeClose(a *App) {
	s := lookupOpenURLState(a)
	if s == nil {
		return
	}
	s.mu.Lock()
	cleanup := s.platformCleanup
	s.platformCleanup = nil
	s.mu.Unlock()
	if cleanup != nil {
		cleanup()
	}
}

func onAppOpenURLClosed(a *App) {
	if a == nil {
		return
	}
	openURLAppsMu.Lock()
	s := openURLApps[a]
	delete(openURLApps, a)
	openURLAppsMu.Unlock()
	if s == nil {
		return
	}
	s.mu.Lock()
	s.closed = true
	s.urlSubs = nil
	s.filesSubs = nil
	clear(s.activeSubs)
	s.pendingURLs = nil
	s.pendingFiles = nil
	s.coldArgs = nil
	s.coldBaseDir = ""
	cleanup := s.platformCleanup
	s.platformCleanup = nil
	s.mu.Unlock()
	if cleanup != nil {
		cleanup()
	}
}

// OnOpenURL registers fn to run on the UI thread when the OS asks the app
// to open a custom URL (e.g., "myapp://oauth/callback"). Returns an idempotent
// unsubscribe function. If registered inside a reactive owner, cleanup is also
// registered with OnCleanup; otherwise it lives until App.Close.
func (a *App) OnOpenURL(fn func(rawURL string)) func() {
	if a == nil || fn == nil {
		return func() {}
	}
	s := a.openURLState()
	if s == nil {
		return func() {}
	}

	var coldArgs []string
	var coldDir string

	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return func() {}
	}
	s.nextSubID++
	id := s.nextSubID
	s.urlSubs = append(s.urlSubs, openURLSub{id: id, fn: fn})
	s.activeSubs[id] = true
	if s.ready && s.coldArgsCaptured && !s.coldArgsClassified {
		s.coldArgsClassified = true
		coldArgs, coldDir = s.coldArgs, s.coldBaseDir
		s.coldArgs, s.coldBaseDir = nil, ""
	}
	drain := scheduleURLDrainLocked(s)
	s.mu.Unlock()

	if len(coldArgs) > 0 {
		a.classifyAndEmitOpen(s, coldArgs, coldDir, openurl.DefaultStat)
	}
	if drain {
		a.postApp(func() { a.drainOpenURLs(s) })
	}

	var once sync.Once
	unsub := func() {
		once.Do(func() {
			s.mu.Lock()
			if s.activeSubs[id] {
				delete(s.activeSubs, id)
				s.urlSubs = slices.DeleteFunc(s.urlSubs, func(sub openURLSub) bool { return sub.id == id })
			}
			s.mu.Unlock()
		})
	}
	if reactive.CurrentOwner() != nil {
		OnCleanup(unsub)
	}
	return unsub
}

// OnOpenFiles registers fn to run on the UI thread when the OS asks the app
// to open one or more files. Returns an idempotent unsubscribe function.
// If registered inside a reactive owner, cleanup is also registered with
// OnCleanup; otherwise it lives until App.Close.
func (a *App) OnOpenFiles(fn func(paths []string)) func() {
	if a == nil || fn == nil {
		return func() {}
	}
	s := a.openURLState()
	if s == nil {
		return func() {}
	}

	var coldArgs []string
	var coldDir string

	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return func() {}
	}
	s.nextSubID++
	id := s.nextSubID
	s.filesSubs = append(s.filesSubs, openFilesSub{id: id, fn: fn})
	s.activeSubs[id] = true
	if s.ready && s.coldArgsCaptured && !s.coldArgsClassified {
		s.coldArgsClassified = true
		coldArgs, coldDir = s.coldArgs, s.coldBaseDir
		s.coldArgs, s.coldBaseDir = nil, ""
	}
	drain := scheduleFilesDrainLocked(s)
	s.mu.Unlock()

	if len(coldArgs) > 0 {
		a.classifyAndEmitOpen(s, coldArgs, coldDir, openurl.DefaultStat)
	}
	if drain {
		a.postApp(func() { a.drainOpenFiles(s) })
	}

	var once sync.Once
	unsub := func() {
		once.Do(func() {
			s.mu.Lock()
			if s.activeSubs[id] {
				delete(s.activeSubs, id)
				s.filesSubs = slices.DeleteFunc(s.filesSubs, func(sub openFilesSub) bool { return sub.id == id })
			}
			s.mu.Unlock()
		})
	}
	if reactive.CurrentOwner() != nil {
		OnCleanup(unsub)
	}
	return unsub
}

func (a *App) classifyAndEmitOpen(s *appOpenURLState, args []string, baseDir string, stat func(string) bool) {
	urls, files := openurl.ClassifyArgs(args, baseDir, stat)
	for _, u := range urls {
		a.emitOpenURL(s, u)
	}
	if len(files) > 0 {
		a.emitOpenFiles(s, files)
	}
}

func (a *App) emitOpenURL(s *appOpenURLState, rawURL string) {
	if rawURL == "" || s == nil {
		return
	}
	s.mu.Lock()
	if s.closed || a.quit.Load() {
		s.mu.Unlock()
		return
	}
	if len(s.pendingURLs) >= openURLPendingCap {
		copy(s.pendingURLs, s.pendingURLs[1:])
		s.pendingURLs[len(s.pendingURLs)-1] = rawURL
	} else {
		s.pendingURLs = append(s.pendingURLs, rawURL)
	}
	drain := scheduleURLDrainLocked(s)
	s.mu.Unlock()

	if drain {
		a.postApp(func() { a.drainOpenURLs(s) })
	}
}

func (a *App) emitOpenFiles(s *appOpenURLState, paths []string) {
	if len(paths) == 0 || s == nil {
		return
	}
	batch := slices.Clone(paths)
	s.mu.Lock()
	if s.closed || a.quit.Load() {
		s.mu.Unlock()
		return
	}
	if len(s.pendingFiles) >= openURLPendingCap {
		copy(s.pendingFiles, s.pendingFiles[1:])
		s.pendingFiles[len(s.pendingFiles)-1] = batch
	} else {
		s.pendingFiles = append(s.pendingFiles, batch)
	}
	drain := scheduleFilesDrainLocked(s)
	s.mu.Unlock()

	if drain {
		a.postApp(func() { a.drainOpenFiles(s) })
	}
}

func scheduleURLDrainLocked(s *appOpenURLState) bool {
	if s.closed || !s.ready || len(s.urlSubs) == 0 || len(s.pendingURLs) == 0 || s.urlDraining {
		return false
	}
	s.urlDraining = true
	return true
}

func scheduleFilesDrainLocked(s *appOpenURLState) bool {
	if s.closed || !s.ready || len(s.filesSubs) == 0 || len(s.pendingFiles) == 0 || s.filesDraining {
		return false
	}
	s.filesDraining = true
	return true
}

func (a *App) drainOpenURLs(s *appOpenURLState) {
	cleared := false
	defer func() {
		if !cleared {
			s.mu.Lock()
			s.urlDraining = false
			s.mu.Unlock()
		}
	}()

	for {
		s.mu.Lock()
		if s.closed || a.quit.Load() || len(s.pendingURLs) == 0 || len(s.urlSubs) == 0 {
			s.urlDraining = false
			cleared = true
			s.mu.Unlock()
			return
		}
		rawURL := s.pendingURLs[0]
		copy(s.pendingURLs, s.pendingURLs[1:])
		s.pendingURLs[len(s.pendingURLs)-1] = ""
		s.pendingURLs = s.pendingURLs[:len(s.pendingURLs)-1]
		subs := slices.Clone(s.urlSubs)
		s.mu.Unlock()

		for _, sub := range subs {
			s.mu.Lock()
			alive := !s.closed && !a.quit.Load() && s.activeSubs[sub.id]
			s.mu.Unlock()
			if !alive {
				continue
			}
			sub.fn(rawURL)
		}
	}
}

func (a *App) drainOpenFiles(s *appOpenURLState) {
	cleared := false
	defer func() {
		if !cleared {
			s.mu.Lock()
			s.filesDraining = false
			s.mu.Unlock()
		}
	}()

	for {
		s.mu.Lock()
		if s.closed || a.quit.Load() || len(s.pendingFiles) == 0 || len(s.filesSubs) == 0 {
			s.filesDraining = false
			cleared = true
			s.mu.Unlock()
			return
		}
		batch := s.pendingFiles[0]
		copy(s.pendingFiles, s.pendingFiles[1:])
		s.pendingFiles[len(s.pendingFiles)-1] = nil
		s.pendingFiles = s.pendingFiles[:len(s.pendingFiles)-1]
		subs := slices.Clone(s.filesSubs)
		s.mu.Unlock()

		for _, sub := range subs {
			s.mu.Lock()
			alive := !s.closed && !a.quit.Load() && s.activeSubs[sub.id]
			s.mu.Unlock()
			if !alive {
				continue
			}
			sub.fn(slices.Clone(batch))
		}
	}
}
