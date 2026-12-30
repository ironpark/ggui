//go:build darwin && !ios

package cocoa

import (
	"sync"
	"sync/atomic"

	"github.com/ebitengine/purego/objc"
)

var (
	selDefaultCenter                 = objc.RegisterName("defaultCenter")
	selNotificationCenter            = objc.RegisterName("notificationCenter")
	selAddObserverSelectorNameObject = objc.RegisterName("addObserver:selector:name:object:")
	selRemoveObserver                = objc.RegisterName("removeObserver:")
	selOnNotification                = objc.RegisterName("gguiOnNotification:")

	observerInitOnce sync.Once
	observerClass    objc.Class

	observerMu      sync.Mutex
	observerTargets = map[objc.ID]func(objc.ID){}
	observerSeq     atomic.Uint64
)

// NotificationCenterKind chooses which macOS notification center to observe.
type NotificationCenterKind uint8

const (
	// CenterDefault is [NSNotificationCenter defaultCenter].
	CenterDefault NotificationCenterKind = iota
	// CenterWorkspace is [[NSWorkspace sharedWorkspace] notificationCenter].
	CenterWorkspace
	// CenterDistributed is [NSDistributedNotificationCenter defaultCenter].
	CenterDistributed
)

func initObserverClass() {
	observerInitOnce.Do(func() {
		cls, err := objc.RegisterClass(
			"GguiNotificationObserver",
			objc.GetClass("NSObject"),
			nil,
			nil,
			[]objc.MethodDef{
				{
					Cmd: selOnNotification,
					Fn: func(self objc.ID, _ objc.SEL, note objc.ID) {
						defer func() { _ = recover() }()
						observerMu.Lock()
						fn := observerTargets[self]
						observerMu.Unlock()
						if fn != nil {
							fn(note)
						}
					},
				},
			},
		)
		if err != nil {
			panic(err)
		}
		observerClass = cls
	})
}

func notificationCenter(kind NotificationCenterKind) objc.ID {
	switch kind {
	case CenterWorkspace:
		ws := objc.ID(objc.GetClass("NSWorkspace")).Send(SelSharedWorkspace)
		if ws == 0 {
			return 0
		}
		return ws.Send(selNotificationCenter)
	case CenterDistributed:
		cls := objc.ID(objc.GetClass("NSDistributedNotificationCenter"))
		if cls == 0 {
			return 0
		}
		return cls.Send(selDefaultCenter)
	default:
		return objc.ID(objc.GetClass("NSNotificationCenter")).Send(selDefaultCenter)
	}
}

// ObserveNotification registers fn on the chosen macOS notification center for
// the given notification name (and optional object; 0 means any sender).
// Returns an idempotent cancel function that removes the observer and releases
// the underlying ObjC target.
func ObserveNotification(kind NotificationCenterKind, name string, object objc.ID, fn func(note objc.ID)) func() {
	if fn == nil || name == "" {
		return func() {}
	}
	initObserverClass()
	var target objc.ID
	var center objc.ID
	WithAutoreleasePool(func() {
		center = notificationCenter(kind)
		if center == 0 {
			return
		}
		target = objc.ID(observerClass).Send(SelAlloc).Send(SelInit)
		_ = observerSeq.Add(1)
		observerMu.Lock()
		observerTargets[target] = fn
		observerMu.Unlock()
		center.Send(selAddObserverSelectorNameObject, target, selOnNotification, String(name), object)
	})
	if target == 0 {
		return func() {}
	}
	var once sync.Once
	return func() {
		once.Do(func() {
			observerMu.Lock()
			delete(observerTargets, target)
			observerMu.Unlock()
			WithAutoreleasePool(func() {
				if c := notificationCenter(kind); c != 0 {
					c.Send(selRemoveObserver, target)
				}
				target.Send(SelRelease)
			})
		})
	}
}
