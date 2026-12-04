package ggui

import (
	"slices"
	"sync"

	"github.com/ironpark/ggui/platform"
)

// Internal lifecycle hook registries allow feature modules (app_openurl.go,
// app_hotkey.go, app_badge.go, app_power.go, app_syspref.go, auth.go,
// filedrag.go) to attach cleanly to App and Window lifecycle events without
// coupling their state directly into App or Window struct definitions.
var (
	lifecycleMu sync.RWMutex

	appPreRunHooks      []func(*App)
	appBeforeSetupHooks []func(*App)
	appStartedHooks     []func(*App)
	appBeforeCloseHooks []func(*App)
	appClosedHooks      []func(*App)
	appLaunchHooks      []func(*App, platform.Launch)

	windowOpenedHooks    []func(*Window)
	windowReleasingHooks []func(*Window)
)

func registerAppPreRunHook(fn func(*App)) {
	lifecycleMu.Lock()
	appPreRunHooks = append(appPreRunHooks, fn)
	lifecycleMu.Unlock()
}

func registerAppBeforeSetupHook(fn func(*App)) {
	lifecycleMu.Lock()
	appBeforeSetupHooks = append(appBeforeSetupHooks, fn)
	lifecycleMu.Unlock()
}

func registerAppStartedHook(fn func(*App)) {
	lifecycleMu.Lock()
	appStartedHooks = append(appStartedHooks, fn)
	lifecycleMu.Unlock()
}

func registerAppBeforeCloseHook(fn func(*App)) {
	lifecycleMu.Lock()
	appBeforeCloseHooks = append(appBeforeCloseHooks, fn)
	lifecycleMu.Unlock()
}

func registerAppClosedHook(fn func(*App)) {
	lifecycleMu.Lock()
	appClosedHooks = append(appClosedHooks, fn)
	lifecycleMu.Unlock()
}

func registerAppLaunchHook(fn func(*App, platform.Launch)) {
	lifecycleMu.Lock()
	appLaunchHooks = append(appLaunchHooks, fn)
	lifecycleMu.Unlock()
}

func registerWindowOpenedHook(fn func(*Window)) {
	lifecycleMu.Lock()
	windowOpenedHooks = append(windowOpenedHooks, fn)
	lifecycleMu.Unlock()
}

func registerWindowReleasingHook(fn func(*Window)) {
	lifecycleMu.Lock()
	windowReleasingHooks = append(windowReleasingHooks, fn)
	lifecycleMu.Unlock()
}

func runAppHooks(hooks *[]func(*App), a *App) {
	lifecycleMu.RLock()
	fns := slices.Clone(*hooks)
	lifecycleMu.RUnlock()
	for _, fn := range fns {
		fn(a)
	}
}

func runAppLaunchHooks(a *App, l platform.Launch) {
	lifecycleMu.RLock()
	fns := slices.Clone(appLaunchHooks)
	lifecycleMu.RUnlock()
	for _, fn := range fns {
		fn(a, l)
	}
}

func runWindowHooks(hooks *[]func(*Window), w *Window) {
	lifecycleMu.RLock()
	fns := slices.Clone(*hooks)
	lifecycleMu.RUnlock()
	for _, fn := range fns {
		fn(w)
	}
}
