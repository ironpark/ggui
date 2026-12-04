package taskbar

import "github.com/ironpark/ggui/internal/platform/dbus"

const (
	unityLauncherPath      = "/com/canonical/unity/launcherentry/1"
	unityLauncherInterface = "com.canonical.Unity.LauncherEntry"
	unityLauncherMember    = "Update"
	unityLauncherSig       = "sa{sv}"
)

func buildLauncherEntryUpdate(appID, badge string, state ProgressState, value float64) (string, []dbus.DictEntry) {
	if appID == "" {
		appID = "ggui"
	}
	uri := "application://" + appID + ".desktop"
	count, countVisible := ParseBadgeCount(badge)
	progress := NormalizeProgress(value)
	progressVisible := state != ProgressNone
	if !progressVisible {
		progress = 0
	}
	props := []dbus.DictEntry{
		{Key: "count", Val: dbus.Variant{Sig: "x", Val: count}},
		{Key: "count-visible", Val: dbus.Variant{Sig: "b", Val: countVisible}},
		{Key: "progress", Val: dbus.Variant{Sig: "d", Val: progress}},
		{Key: "progress-visible", Val: dbus.Variant{Sig: "b", Val: progressVisible}},
	}
	return uri, props
}

func emitLauncherEntryUpdate(conn *dbus.Conn, appID, badge string, state ProgressState, value float64) error {
	uri, props := buildLauncherEntryUpdate(appID, badge, state, value)
	return conn.EmitSignal(unityLauncherPath, unityLauncherInterface, unityLauncherMember, unityLauncherSig, uri, props)
}
