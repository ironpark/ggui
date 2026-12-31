# Windows and the desktop

[Documentation](README.md) · [Getting started](getting-started.md) · [Windows example](../examples/windows)

An `App` is the process's GUI: one event loop, one UI thread, one reactive
graph, and any number of windows. This page covers the windows and what an
app asks of the desktop around them: menus, a tray icon, message boxes,
notifications, the system appearance and a single running instance.

## On this page

- [Several windows](#several-windows)
- [Controlling a window](#controlling-a-window)
- [Reopening where it was](#reopening-where-it-was)
- [Reaching the host from a widget](#reaching-the-host-from-a-widget)
- [Slow calls from a handler](#slow-calls-from-a-handler)
- [App menus](#app-menus)
- [Context menus](#context-menus)
- [Tray icons](#tray-icons)
- [Message dialogs](#message-dialogs)
- [Light and dark](#light-and-dark)
- [One instance](#one-instance)
- [The app's id](#the-apps-id)
- [System languages](#system-languages)
- [Open at login](#open-at-login)
- [Notifications](#notifications)
- [Keychain](#keychain)
- [Platform support](#platform-support)

## Several windows

`ggui.NewApp` creates the main window. Use `app.MainWindow()` for window
methods such as `SetTitle`. `app.OpenWindow` adds
another, with a `Config` and a builder of its own:

```go
inspector, err := app.OpenWindow(ggui.Config{
    Title: "Inspector", Width: 320, Height: 240, AlwaysOnTop: true,
}, func() ggui.Widget {
    return widget.Textf("shared count: %d", count)
})
```

Called before `Run`, the window waits and opens with the main one; called while
the app runs, it opens at once and its builder runs before `OpenWindow`
returns. Each window has its own root owner, disposed when it closes, and its
own shortcuts, close handlers, dialogs and inspector.

State is shared by being ordinary signals. A write in one window repaints every
window that reads it, including a window that is covered or minimized, whose
effects run straight away and whose paint waits for it to show. What a handler
of a click, a key, a menu item or a shortcut changed shows in every window, kept
in a signal or not. An animation, a timer or posted work repaints only the
windows that read the signals it writes, so keep what it changes in one.

`Window.Close` closes one window without asking its `OnCloseRequest` handlers.
`Run` returns when the last window closes. `app.Close` closes them all from the
UI thread, and `app.Quit` does the same from any goroutine.

## Controlling a window

Every `Window`, the main one included, can be changed while it is open. Before
it opens, the same calls change the `Config` it will open with.

| Call | Does |
| --- | --- |
| `SetTitle`, `Title` | Change or read the title. |
| `SetSize`, `Size` | Resize the content, in logical pixels. |
| `SetPosition`, `Position` | Move the window on its screen, from the screen's top-left corner. |
| `SetSizeLimits(min, max)` | Bound the size the user can resize to. |
| `SetResizable`, `SetFrameless`, `SetAlwaysOnTop`, `SetIcon` | Change what `Config` set. |
| `StartDrag`, `TitlebarDoubleClick` | Drag the window or run the system's title-bar double-click action from a custom header on macOS (with `Config.TitlebarHidden` and optional `Config.TrafficLights`). |
| `Minimize`, `Maximize`, `Restore`, `SetFullscreen` | Change the window's state. |
| `Show`, `Hide`, `Visible` | Show or hide the window without closing it. |
| `Focus`, `RequestAttention` | Bring it forward, or bounce the dock icon. |
| `Screen`; `ggui.Screens()` | The display the window is on; every display, the primary first. |

A `Screen` has a `Name` for people and an `ID` to save, which tells two displays
of one model apart and is the same after a restart. `Position` is the display's
corner in the desktop, `Size` its size and `WorkArea` the part the menu bar,
dock and taskbar leave to windows. `Config.Screen` opens a window on the display
of that `ID`, with `Config.Position` on it; a display that is not connected
leaves the window to the default one.

What the window is doing is readable as signals, so a widget follows it like any
other state:

```go
status := ggui.Combine(w.Focused(), w.Viewport(), func(focused bool, size ggui.Size) string {
    return fmt.Sprintf("focused: %t · %.0f×%.0f", focused, size.W, size.H)
})
```

`Focused` follows the keyboard focus, `Viewport` the content size, and `State`
whether the window is normal, minimized, maximized or fullscreen, whether the
app, the user or the OS changed it. `Scale` follows the device pixels per
logical pixel of the screen the window is on; a widget, which has no window
to ask, follows it with `ggui.WindowScale()`.

## Reopening where it was

`AppConfig.PlacementKey` names a window's placement, and the window reopens where it
was last closed: on the same display, at the same position and size, and
maximized if it was.

```go
app := ggui.NewApp(ggui.AppConfig{
    ID: "com.example.notes", Title: "Notes", Width: 900, Height: 640, Resizable: true,
    PlacementKey: "main",
}, build)
prefs, err := app.OpenWindow(ggui.Config{Title: "Preferences", PlacementKey: "preferences"}, settings)
```

The window keeps its placement when it closes, by its close button, `Close`,
`app.Close`, `app.Quit` or the platform's Quit. What it keeps is the frame it
had while it was last shown normally: closed maximized, it reopens maximized,
and `Restore` takes it back to that frame. A frame it had while minimized or
fullscreen is never kept.

The placement is kept as the display's `ID` and the position on that display,
so a window comes back to its display even after the displays were rearranged,
and two displays of one model are not confused. When the window opens, a saved
placement takes the place of `Screen`, `Position`, `Width`, `Height` and
`Maximized`, and the window is placed on its display before it first shows.
The size stays within `MinWidth`, `MinHeight`, `MaxWidth` and `MaxHeight`, and
within the display's work area. A position that would leave the window's top
edge out of reach, as after the display's resolution was lowered, is moved just
far enough to put the window in the work area. When the display is no longer
connected, the window keeps its saved size and opens where `Screen` and
`Position` put it, centered on the default display when they are empty.

The placements of an app's windows live in `windows.json`, in a directory of
`os.UserConfigDir()` named for the app: its [id](#the-apps-id) when it has
one, from `ggui build` or `app.SingleInstance`, such as
`~/Library/Application Support/com.example.notes`, and otherwise the main
window's title as `New` was given it, or the executable's name when it was
given none. Each window of an
app needs a `PlacementKey` of its own. A file that cannot be read or written
never stops the app: the window opens as its `Config` says, and the trouble is
said once on stderr.

Nothing is kept under a `Probe` or a `WindowProbe`, in a browser, or in the
viewer of `ggui dev`, whose one window is the viewer's.

Run by `ggui dev` in a window of its own (`--display window`), an app whose
`Config` was edited to place the window otherwise, in its `Screen`,
`Position`, `Width`, `Height` or `Maximized`, opens as the code now says
rather than where it was last closed, and says so once: the edit is what was
just asked for. The placement is kept again from there. An app run by itself
never does this, so its users' placements outlive a release that changes the
defaults.

## Reaching the host from a widget

`ggui.CurrentHost()` returns the `Host` a component was built in or a handler was
called from: the `Window` under an app, the `Probe` under a test. It reaches
dialogs, the clipboard and `Post` without the model carrying them.
`ggui.CurrentWindow()` returns the `Window`, or nil under a probe. Outside any
window or probe `CurrentHost` panics; `ggui.LookupHost()` reports false there
instead, for a widget that may also be laid out on its own and can do
without the host.

```go
ui.Button("Close", func(ggui.UI) { ggui.CurrentWindow().Close() })
```

A component captures the host while it is built to use it later from a
goroutine.

## Slow calls from a handler

`u.Async(input, work, done)` runs `work` on a goroutine and hands its result to
`done` on the UI thread. Pass a snapshot to the worker. The completion
callback receives a fresh `ggui.UI`. Disposing the owner or calling the
returned cleanup cancels the context and suppresses the callback.

```go
ui.Button("Open…", func(u ggui.UI) {
    host := ggui.CurrentHost()
    u.Async("Open", func(_ context.Context, title string) (string, error) {
        return host.Dialogs().OpenFile(platform.FileDialog{Title: title})
    }, func(u ggui.UI, path string, err error) {
        if err == nil {
            u.Set(m.Path, path)
        }
    })
})
```

`Resource` is the form for a value that follows a signal and is cancelled when
it changes. Use `u.Async` for a one-off action.

## App menus

`app.SetMenu` installs the app's menus from `ggui.Menu`, `ggui.MenuAction` and
`ggui.MenuSeparator`. An action takes a chord, and can follow a signal for its
enabled state and for a check mark:

```go
app.SetMenu(
    ggui.Menu("File",
        ggui.MenuAction("New", "cmd+n", m.create),
        ggui.MenuAction("Save", "cmd+s", m.save).BindEnabled(m.Dirty),
        ggui.MenuSeparator(),
        ggui.Menu("Recent", recent...),
    ),
    ggui.Menu("View",
        ggui.MenuAction("Dark Mode", "", func() { ggui.RunAction(ggui.ToggleOn(m.Dark)) }).BindChecked(m.Dark),
    ),
)
```

On macOS the menus go in the menu bar, between the application menu (About,
Hide, Quit) and the Window menu, and their chords are the menu's key
equivalents. Elsewhere every window runs the chords as shortcuts, and
`ui.AppMenubar` draws the menus inside a window. It draws nothing on macOS, so
one tree serves every platform:

```go
widget.Column(ui.AppMenubar(app.Menu()), widget.Expanded(content))
```

`ggui.EditMenu` is the usual Edit menu: Undo, Redo, Cut, Copy, Paste and
Select All. A focused text field takes its own editing chords ahead of any
shortcut or menu action on them, so with a field focused Edit ▸ Undo, or ⌘Z,
undoes the typing, and with none it runs the app's action:

```go
app.SetMenu(fileMenu, ggui.EditMenu(ggui.EditActions{Undo: m.undo, Redo: m.redo}))
```

A widget of your own keeps chords the same way by implementing
`ggui.ChordClaimer`.

An action runs on the UI thread, where `CurrentWindow` is the window that last had
the focus. `ggui.NativeMenuSupported()` reports whether the menu bar shows the menus.
`Chord.Label` writes a chord the way the platform shows it: `⇧⌘S` on macOS,
`Ctrl+Shift+S` elsewhere.

## Context menus

`ui.NativeContextMenu` wraps content with a native context menu on macOS.
It accepts the same `ggui.MenuItem` model as the menu bar and tray, including
submenus, separators, enabled state, and check marks:

```go
ui.NativeContextMenu(widget.Text("Right-click me"),
    ggui.MenuAction("Open", "", open),
    ggui.MenuAction("Save", "", save).BindEnabled(dirty),
    ggui.MenuSeparator(),
    ggui.Menu("More", ggui.MenuAction("Duplicate", "", duplicate)),
)
```

`ui.NativeContextMenuFunc(content,
func() []ggui.MenuItem { ... })` builds entries at invocation time. Secondary
click, Shift+F10, Enter, Space, and accessibility actions can open the menu.
Under `ggui dev`'s remote viewer on macOS, native context menus are forwarded
to the viewer's host window. Windows, Linux, browsers, and probes use the
regular widget context menu; its submenus are displayed inline, as with
`ui.AppMenubar`.

For custom controls, `window.ShowContextMenu(position, items...)` opens the
native menu directly. Positions are logical content coordinates from the
window's top-left corner. Call it on the UI thread; it waits for dismissal,
runs the selected action, and releases the temporary entries. It returns
false when unavailable; `ggui.NativeContextMenuSupported()` reports platform support.

## Tray icons

`app.AddTray` puts an icon in the system tray, with a menu of the same items or
a click handler:

```go
tray := app.AddTray(ggui.TrayConfig{
    Icon: icon, Template: true, Tooltip: "Sync",
    Menu: []ggui.MenuItem{
        ggui.MenuAction("Show", "", func() { app.MainWindow().Show(); app.MainWindow().Focus() }),
        ggui.MenuSeparator(),
        ggui.MenuAction("Quit", "", app.Quit),
    },
})
b.Watch(pending, func(_ ggui.UI, n int) ggui.Cleanup {
    tray.SetTitle(fmt.Sprint(n))
    return nil
})
```

A `Template` icon is drawn from its alpha alone in the menu bar's own color,
which suits a monochrome glyph. `SetTitle`, `SetTooltip`, `SetIcon` and
`SetMenu` change a tray, and `Remove` takes it away. `ggui.TraySupported()`
reports whether the platform supports tray icons, like `ggui.NativeMenuSupported()` and
`ggui.NativeContextMenuSupported()`.

On Windows the icon goes in the taskbar's notification area. A `Template` icon
is drawn white on a dark taskbar and black on a light one, following the
setting as it changes. The tray shows no text beside the icon, so when both
`Tooltip` and `Title` are set and distinct, Windows composes them into the
hover tooltip (`"Tooltip — Title"`), falling back to `Title` when `Tooltip` is
empty; a tray without an `Icon` shows the executable's. Right-click opens
`Menu`, while left-click (or Enter) runs `OnClick` when set and otherwise opens
`Menu`. The icons come back if Explorer restarts. Under `ggui dev`'s remote
viewer, tray icons are forwarded to the viewer on macOS and Windows.

The app runs as long as a window is open, so an app that lives in the tray
keeps its window and hides it rather than closing it:

```go
app.MainWindow().OnCloseRequest(func() bool { app.MainWindow().Hide(); return false })
```

`app.HideToTray()` does that for every window and, on macOS, takes the app out
of the Dock and the ⌘-Tab switcher as well (call `app.SetHideDockInTray(false)`
to keep the Dock icon visible); `app.ShowFromTray()` puts it back, shows the
windows `HideToTray` hid (restoring any that were minimized) and brings the app
forward:

```go
app.MainWindow().OnCloseRequest(func() bool { app.HideToTray(); return false })
app.OnReopen(app.ShowFromTray)
app.AddTray(ggui.TrayConfig{Icon: icon, Menu: []ggui.MenuItem{
    ggui.MenuAction("Show", "", app.ShowFromTray),
    ggui.MenuAction("Quit", "", app.Quit),
}})
```

On macOS, `OnQuitRequest` tells ⌘Q from the close button. Work posted to a
hidden window, like a tray action, still runs.

## Message dialogs

`Dialogs().Message` asks a question in the platform's own message box and
returns the index of the button pressed, the default first:

```go
host := ggui.CurrentHost()
u.Async("Discard changes?", func(_ context.Context, title string) (int, error) {
    return host.Dialogs().Message(platform.Message{
        Kind:    platform.MessageWarning,
        Title:   title,
        Detail:  "Your edits will be lost.",
        Buttons: []string{"Discard", "Cancel"},
    })
}, func(_ ggui.UI, answer int, err error) {
    if err == nil && answer == 0 {
        m.discard()
    }
})
```

On macOS it is an alert attached to the window as a sheet; on Linux `zenity` or
`kdialog`; in a browser `alert` or `confirm`. The Windows message box has fixed
buttons whatever the labels say: one is OK, two are OK and Cancel (Yes and No
for a `MessageQuestion`), three are Yes, No and Cancel. A `Probe` answers with
its stub's `Button`.

## Light and dark

`ggui.SystemDark()` follows whether the desktop is set to a dark appearance, so
an app follows the system with one line:

```go
return theme.Provide(ggui.Map(ggui.SystemDark(), theme.Preset{}.For), page)
```

Use `ggui.SetAppearance` to set the title bar appearance directly.

## One instance

`app.SingleInstance` keeps one process of the app running for the user. A later
launch hands its arguments and working directory to the first and gets
`platform.ErrRunning`, which is its cue to exit:

```go
err := app.SingleInstance("com.example.editor", func(l platform.Launch) {
    app.MainWindow().Show()
    app.MainWindow().Focus()
    m.open(l.Dir, l.Args...)
})
if errors.Is(err, platform.ErrRunning) {
    return
}
```

The callback runs on the UI thread. The instances meet at a local socket that
only the same user can reach.

## The app's id

`ggui.AppID()` is the reverse-DNS id the app is known by, `com.example.editor`:
the first of

1. on macOS, the bundle identifier of the bundle the app runs from;
2. the id `ggui build` linked into the executable, the project's `id`, which
   is also the bundle identifier of the bundle it makes and the name of the
   Linux package's desktop file;
3. the id given to `app.SingleInstance`, once it is called;
4. the executable's name without its extension.

A binary `ggui build` made returns its project's id from the start of `main`.
On macOS, `ggui dev --display=window` runs the app inside its development
bundle (`<Name>.dev.app`), so `AppID` returns `<app.id>.dev` to keep dev
settings, placements, and notifications separate from a release build (see
[The macOS development bundle](cli.md#the-macos-development-bundle)). A
`go run` or `go build` has no linked id, so it returns the `SingleInstance`
id, or before that call or without it the executable's name, which under `go
run` is a temporary one. Give `SingleInstance` the project's id, and call it
before reading `AppID`, to have a dev run and the built app agree. The id names
the app's [login item](#open-at-login), the directory its windows'
[placements](#reopening-where-it-was) are kept in, and its windows' class on
Linux. It suits a directory of the app's own as well:

```go
dir, err := os.UserConfigDir()
if err == nil {
    dir = filepath.Join(dir, ggui.AppID())
}
```

`ggui build` sets the id by linking with
`-ldflags "-X github.com/ironpark/ggui.buildID=<id>"`; a build of another
making can pass the same flag.

On Linux, a dock or task bar finds the desktop file of a window through its
X11 class, the `WM_CLASS` property, which it matches against the file's
`StartupWMClass`. When the id comes from `ggui build` or `SingleInstance`, the
windows' class is the id, so the `<id>.desktop` the package installs, with
`StartupWMClass=<id>`, claims them; the instance half of `WM_CLASS` stays the
executable's name. Without such an id the class is the executable's name,
capitalised. The icon the dock shows comes from that desktop file. A window
has an icon of its own only when `Config.Icon` or `SetIcon` gives it one,
which title bars and the window switcher show and which a dock falls back on
when no desktop file matches the window.

## System languages

`platform.SystemLanguages()` returns the languages the user prefers, most preferred
first, as BCP 47 tags: `["ko-KR", "en-US"]`. An app picks its translation from
them:

```go
lang := i18n.Match([]string{"en", "ko", "ja"}, platform.SystemLanguages())
```

It asks the platform on every call, from any goroutine, so a change in the
system's settings shows in the next call; it returns an empty list when the
platform says nothing. macOS gives the list in Language & Region settings
(`CFLocaleCopyPreferredLanguages`), Windows the user's preferred display
languages (`GetUserPreferredUILanguages`, else the user's locale), and a
browser `navigator.languages`. Linux and the BSDs read `LANGUAGE`, a list
separated by colons, then the first of `LC_ALL`, `LC_MESSAGES` and `LANG`; as
in gettext, a `C` or `POSIX` locale asks for no translation and leaves
`LANGUAGE` unread. A POSIX name such as `ko_KR.UTF-8@mod` becomes `ko-KR`, and
each tag appears once.

## Open at login

`platform.SetOpenAtLogin(id, true)` has the system start the app when the user
logs in, and `platform.SetOpenAtLogin(id, false)` stops it;
`platform.OpenAtLogin(id)` reports whether it will. Pass `ggui.AppID()` as `id`,
call them from a setting the user changes (not on every launch), and show
`OpenAtLogin` as that setting's state:

```go
id := ggui.AppID()
on, err := platform.OpenAtLogin(id)
openAtLogin := ggui.State(err == nil && on)
ui.Switch(ggui.Bind(
    func(r ggui.Read) bool { return r.Get(openAtLogin) },
    func(u ggui.UI, v bool) {
        u.Async(v, func(_ context.Context, enabled bool) (bool, error) {
            return enabled, platform.SetOpenAtLogin(id, enabled)
        }, func(u ggui.UI, enabled bool, err error) {
            if err == nil { u.Set(openAtLogin, enabled) }
        })
    },
), "Open at login")
```

Arguments after `enabled` are passed to the app when the system opens it, each
as one argument whatever spaces, quotes or percent signs it holds;
registering again replaces them, and `OpenAtLogin` reports a registration
whatever its arguments. They let an app tell that the system opened it, not
the user, and start in its tray instead of in a window:

```go
platform.SetOpenAtLogin(ggui.AppID(), v, "--hidden")

// in main, before app.Run():
if slices.Contains(os.Args[1:], "--hidden") {
    app.Setup(app.HideToTray)
}
```

`HideToTray` belongs on the UI thread, and the Dock can be left only while the
app runs, so call it from `Setup` rather than before `Run`: `Setup` runs on
the UI thread as the app starts, before any window is shown, so the windows
open hidden and the app leaves the Dock. `ShowFromTray`, from the tray's menu
or `OnReopen`, brings them out.
Only macOS and Windows have tray icons: elsewhere an app started hidden needs another way
back, such as a `SingleInstance` handler that calls `ShowFromTray` when the user
opens the app again.

What is registered is the executable running now, links resolved, so call it
from the installed app; an app inside a bundle registers its
`Contents/MacOS/<name>`. Pass the [app's id](#the-apps-id) (`ggui.AppID()`) and
keep it the same between releases, so a new version finds what an old one
registered.

| Platform | Registration |
| --- | --- |
| macOS | A LaunchAgent, `~/Library/LaunchAgents/<id>.plist`, with `RunAtLoad` and the path and arguments in `ProgramArguments`. It takes effect from the next login, and System Settings lists it under Login Items. |
| Windows | A value named `<id>` in `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`, holding the quoted path followed by the arguments, quoted as `syscall.EscapeArg` quotes them. An entry the user turned off in Task Manager counts as off, and `SetOpenAtLogin` turns it back on. |
| Linux and BSD | An XDG autostart entry, `$XDG_CONFIG_HOME/autostart/<id>.desktop` (`~/.config/autostart` by default, or `$SNAP_USER_DATA/.config/autostart/<id>.desktop` inside a confined Snap), whose `Exec` quotes the path and each argument as the Desktop Entry specification says, a `%` doubled. Inside a Flatpak sandbox, `SetOpenAtLogin` calls `org.freedesktop.portal.Background` (`OpenAtLogin` returns `platform.ErrUnsupported`, arguments with whitespace/quotes/backslashes/`$`/`%` return `platform.ErrUnsupported`, and UI handlers should call `SetOpenAtLogin` via `u.Async` because the portal may prompt). |
| Browser | Unsupported: both return an error wrapping `platform.ErrUnsupported` (and `errors.ErrUnsupported`). |

The files are written whole through a temporary file renamed over the old one.

## Notifications

`app.Notify` shows a desktop notification, and `app.OnNotification` hears the
clicks on it:

```go
app.OnNotification(func(r ggui.NotificationResponse) {
    switch r.Action {
    case "": // the notification itself
        m.openChat(r.Data)
    case "read":
        m.markRead(r.Data)
    }
})
...
err := app.Notify(ggui.Notification{
    ID:    "chat-42", // a later one with this ID replaces it
    Title: "Ada Lovelace",
    Body:  "Are the engines ready?",
    Sound: true,
    Actions: []ggui.NotificationAction{
        {ID: "reply", Title: "Reply", Foreground: true},
        {ID: "read", Title: "Mark as read"},
    },
    Data: "chat/42", // handed back with the click
})
```

`Notify` may be called from any goroutine, the UI thread included, and returns
at once: the platform's work runs on a goroutine of its own. It returns an
error only for what is known at once: `ErrNotificationsUnavailable` where the
platform has no notifications for the app, `ErrNotificationsDenied` once the
platform has said the user turned them off, and a notification with no text or
an action with no ID. What the platform says later is written once on stderr.
`app.RemoveNotification(id)` withdraws one; widgets reach all three through
`ggui.CurrentHost()`.

The handlers run on the UI thread. A click on the notification itself, or on a
button marked `Foreground`, also brings the app forward as `ShowFromTray`
does, before the handlers run: a tray app's hidden windows come back. A
button without `Foreground`, such as Mark as read, leaves the app where it is.
A click that arrives before the windows are open, as when a click launched
the app on macOS, waits for them and for a handler; register the handler
before `Run` to hear it.

On macOS the first notification asks the user to allow them.
`app.RequestNotificationPermission(fn)` asks at a moment of the app's
choosing instead, as when the user turns on a setting that sends them, and
reports the answer, now or later, on the UI thread:

```go
app.RequestNotificationPermission(func(granted bool) { ggui.RunAction(ggui.SetTo(notifyOn, granted)) })
```

| Platform | How | What it needs | Shows |
| --- | --- | --- | --- |
| macOS | UserNotifications | An app bundle, as `ggui build --target macos` makes; the user's leave, asked at the first notification | Title, subtitle, body, sound, buttons in the notification's Options menu, threads by `Group`; shown while the app is in front too |
| macOS outside a bundle | `osascript` | Nothing | Title, subtitle, body, sound; no buttons, no replacing or removing, no clicks |
| Windows 10 and 11 | WinRT toasts | The app's id registered as an AppUserModelID, which `Notify` does | Title, subtitle as the second line, body, sound, up to five buttons |
| Linux and BSD | The freedesktop notification service over D-Bus | A session bus and a notification service, which desktops run | Title, body with the subtitle above it, buttons where the service shows them (GNOME and KDE do), the icon of the app's desktop file |
| Browser | The Notification API | The page's permission, asked at the first notification | Title, body with the subtitle above it; no buttons |
| Elsewhere | None | | `ErrNotificationsUnavailable` |

On macOS, UserNotifications posts only for an app with a bundle identifier.
An executable run on its own, by `go run` or `go build`, has none: its
notifications are shown by `osascript` instead, with no buttons and no
response to a click, which the app says once on stderr; macOS may show them
under Script Editor's name and icon, and the first one may ask to allow Script
Editor's notifications. Under `ggui dev`, the two display modes differ (see
[The macOS development bundle](cli.md#the-macos-development-bundle)): with
`--display=remote` (the default) the app binary runs outside `<Name>.dev.app`,
so it falls back to `osascript` banners; with `--display=window` the app
itself runs inside `<Name>.dev.app` with bundle identifier `<app.id>.dev`, so
UserNotifications posts full notifications with buttons and click handling.
Build the release bundle to test them under the release identifier:
`ggui build --target macos`, then open the app. macOS also
refuses a bundle it will not vouch for, such as one opened from a temporary
directory, with "Notifications are not allowed for this application", which
the app writes on stderr: open it from a folder such as `/Applications` or the
project's. A
notification shown by an earlier run carries its `Data` and the buttons that
bring the app forward, so a click that launches the app is answered in full.

On Windows a toast is shown under an AppUserModelID, the
[app's id](#the-apps-id) with spaces made dots, registered for the user under
`HKCU\Software\Classes\AppUserModelId\<id>` with the main window's title as
`DisplayName`. That is what lets Windows show the toasts of an app that has
no Start menu shortcut, as a `ggui build` executable has none; the process's
own AppUserModelID is left alone, so the taskbar button stays with a pinned
shortcut. The toast shows Windows' generic icon, not the app's. Clicks are
heard while the app runs; a click on a toast after the app has exited does
nothing, since that needs a COM activator registered for the id, which ggui
does not register. A toast is known by its tag, the `ID`, so `Group` is not
used on Windows.

On Linux and the BSDs, notifications go to `org.freedesktop.Notifications`
on the session bus on unsandboxed hosts, and to
`org.freedesktop.portal.Notification` (v1/v2) inside Flatpak/Snap sandboxes
(or as a fallback when `org.freedesktop.Notifications` is unavailable), through
a D-Bus client of ggui's own: the title as the summary, the main window's title
as the app name, and the [app's id](#the-apps-id) as the `desktop-entry` hint
(or registered via `org.freedesktop.host.portal.Registry` on portal fallback),
from which the desktop shows the app's icon. A later notification with the same
ID replaces the one shown by this run, and on `org.freedesktop.Notifications`
a body is escaped for a service that reads markup in it. Without a session bus,
`Notify` returns `ErrNotificationsUnavailable`.

Under `ggui dev`'s viewer the app posts its notifications itself, as the
process on the same desktop that it is; nothing goes through the viewer.

In a test, a `Probe` records what `Notify` shows instead of showing it, and
`ClickNotification` clicks one:

```go
p := ggui.ProbeBuilder(chat, ggui.Sz(400, 300))
p.Tap("Send")
if n := p.Notifications(); len(n) != 1 || n[0].ID != "chat-42" {
    t.Fatalf("notifications %+v", n)
}
p.ClickNotification("chat-42", "read") // the handlers run in a frame
```

## Keychain

`Host.Keychain` exposes the operating system's credential store through
[`github.com/ironpark/keychain`](https://github.com/ironpark/keychain):
macOS Keychain, Linux/BSD Secret Service over D-Bus, and Windows Credential
Manager, all without cgo. Under an `App` the system keychain is opened lazily
on first use and shared by every window of the app; under a `Probe` or
`WindowProbe` each probe starts with an isolated `*keychain.Memory` so tests
never touch the user's keychain.

`ggui.CurrentAppKeychain()` binds `ggui.CurrentKeychain()` to `ggui.AppID()`,
so an app's secrets live under its own reverse-DNS bundle or build identifier.
Because OS keychain calls may block on an unlock or permission prompt,
capture `CurrentAppKeychain()` (or `h.Keychain()`) on the UI thread before
entering `u.Async`, `ggui.Resource`, or a goroutine:

```go
kc := ggui.CurrentAppKeychain()
u.Async("api-token", func(ctx context.Context, key string) (string, error) {
    return kc.Get(ctx, key)
}, func(u ggui.UI, tok string, err error) {
    if errors.Is(err, keychain.ErrNotFound) {
        return
    }
    if err != nil {
        u.Set(status, err.Error())
        return
    }
    u.Set(token, tok)
})
```

In development runs without a linked build ID (`go run`, `go build`, or
`ggui dev` viewer mode), call `app.SingleInstance(id, ...)` before
`CurrentAppKeychain()` so `AppID()` resolves to your app's ID rather than a
temporary executable name (see [The app's id](#the-apps-id)). Under
`ggui dev --display=window` on macOS, `AppID()` is `<app.id>.dev` and ad-hoc
re-signing between rebuilds may re-prompt macOS Keychain access dialogs.

Replace the store app-wide with `App.SetKeychain`, per window with
`Window.SetKeychain`, or in a test with `Probe.SetKeychain`; passing `nil`
restores the default (inheriting the app's store on a window, or a fresh
`*keychain.Memory` on a `Probe`/`WindowProbe`). When no system keychain is
available (a headless Linux session, a browser, or a test touching the system
store directly), calls return an error wrapping `keychain.ErrUnavailable`.

## Desktop integration services

- **Deep links and file associations**: `App.OnOpenURL(fn)` and `App.OnOpenFiles(fn)` deliver incoming URLs and opened files on the UI thread, buffering cold-launch events until the app starts and a handler is registered. On Windows and Linux they also integrate with `App.SingleInstance` (which accepts a `nil` callback when only URL/file dispatch is needed).
- **Global shortcuts**: `App.GlobalShortcut(chord, fn)` registers a system-wide hotkey active even when the app is unfocused or hidden in the tray, returning a `*GlobalShortcutHandle` with `Remove()` and `Chord()`. Check `GlobalShortcutSupported()` before offering the feature; registration is available from `App.Setup` onward.
- **Dock / taskbar badge and progress**: `App.SetBadge(label)` sets the app icon badge (`""` clears), and `Window.SetProgress(state, value)` shows task progress (`ProgressNone`, `ProgressNormal`, `ProgressIndeterminate`, `ProgressPaused`, `ProgressError`).
- **Move to trash**: `platform.MoveToTrash(path)` moves a file or directory to the OS trash/recycle bin without falling back to permanent deletion.
- **System preferences and power**: `SystemReducedMotion()`, `SystemHighContrast()`, `SystemAccentColor()` (`A == 0` when unavailable), and `SystemPowerSource()` (`PowerUnknown` / `PowerAC` / `PowerBattery`) expose live reactive `Readable[T]` signals. `App.OnPowerEvent(fn)` reports suspend, resume, and screen lock/unlock transitions; `platform.PreventSleep(kind, reason)` inhibits idle or display sleep until its release callback runs.
- **Subscription cleanup**: `App.OnOpenURL`, `App.OnOpenFiles`, and `App.OnPowerEvent` each return an idempotent unsubscribe `func()`. When called inside a live reactive owner (such as a secondary window's `Setup`), the owner also registers cleanup automatically; otherwise the subscription lasts until `App.Close()`.
- **Standard app directories and shell environment**: `platform.AppDirs(id)` and `ggui.AppDirs()` return OS-standard `Config`, `Data`, `Cache`, and `Logs` directories without creating them. `platform.ShellEnv(ctx)` and `platform.LoadShellEnv()` recover login-shell `PATH` and environment variables when a GUI app is launched from Finder/Dock/desktop launcher (or refresh `PATH` from the Windows environment block).
- **Local user authentication**: `Window.Authenticate(ctx, reason, done)` / `Probe.Authenticate(...)` prompt via Touch ID / Windows Hello off the UI thread and post the result back to the UI thread. Use `CurrentAuthenticator()` or `AuthHost` in widgets, and `App.SetAuthenticator` / `Window.SetAuthenticator` / `Probe.SetAuthenticator` with `platform.StubAuthenticator` in tests.
- **Outbound file drag**: `ggui.StartFileDrag(d)` / `Window.StartFileDrag(d)` starts a copy-only OS file drag to Finder, Explorer, or a Linux/BSD file manager (X11 XDND or Wayland `wl_data_device` + FileTransfer Portal), or pass a `ggui.FileDrag` value directly to `widget.DragSource` to promote automatically at the drag threshold.

## Platform support

| Feature | macOS | Windows | Linux | Browser |
| --- | --- | --- | --- | --- |
| Several windows, window control | Yes | Yes | Yes | One window |
| `Config.PlacementKey` | Yes | Yes | Yes | No |
| App menus in the menu bar | Yes | Drawn with `ui.AppMenubar` | Drawn with `ui.AppMenubar` | Drawn with `ui.AppMenubar` |
| Native context menus | Yes | Widget fallback | Widget fallback | Widget fallback |
| Tray icon | Yes | Yes | No | No |
| Message dialogs | Alert sheet | Message box | `zenity` / `kdialog` | `alert` / `confirm` |
| Clipboard | Pasteboard API | Clipboard API | X11 `CLIPBOARD` selection | Paste events and `navigator.clipboard` |
| Keychain (`Host.Keychain`) | macOS Keychain | Credential Manager | Secret Service over D-Bus | No (`keychain.ErrUnavailable`) |
| `SystemDark` | Yes | Yes | Yes | Yes |
| `SystemReducedMotion` / `SystemHighContrast` / `SystemAccentColor` | NSWorkspace / NSColor | SPI / WinRT UISettings | XDG Settings Portal | `matchMedia` (no accent) |
| `SingleInstance` | Yes | Yes | Yes | Every tab is one |
| `App.OnOpenURL` / `App.OnOpenFiles` | Apple Events (`GURL`/`odoc`) | `os.Args` + `SingleInstance` | `os.Args`/`%U` + `SingleInstance` | No-op |
| `App.GlobalShortcut` | Carbon `RegisterEventHotKey` | `RegisterHotKey` | X11 `GrabKey` (No on Wayland) | No (`ErrUnsupported`) |
| `App.SetBadge` / `Window.SetProgress` | Dock tile badge & bar | `ITaskbarList3` overlay & bar | `LauncherEntry` D-Bus signal | No-op |
| `platform.MoveToTrash` | `NSFileManager.trashItemAtURL:` | `IFileOperation` (recycle-only) | FreeDesktop Trash Spec 1.0 (Portal `Trash` in sandbox) | No (`ErrUnsupported`) |
| `platform.PreventSleep` | IOKit `IOPMAssertion` | `PowerCreateRequest` | Portal / GNOME / ScreenSaver D-Bus | No (`ErrUnsupported`) |
| `SystemPowerSource` / `App.OnPowerEvent` | IOKit / NSWorkspace | `WM_POWERBROADCAST` / WTS | `login1` / `UPower` / ScreenSaver D-Bus | No-op (`PowerUnknown`) |
| `platform.AppDirs` / `ggui.AppDirs` | `~/Library/...` | `%APPDATA%` / `%LOCALAPPDATA%` | XDG Base Directory Spec | No (`ErrUnsupported`) |
| `platform.ShellEnv` / `LoadShellEnv` | Login shell probe | `CreateEnvironmentBlock` | Login shell probe | No (`ErrUnsupported`) |
| `Window.Authenticate` / `platform.Authenticator` | Touch ID / passcode (`LAContext`) | Windows Hello (Win11 22000+) | No (`ErrUnsupported`) | No (`ErrUnsupported`) |
| `StartFileDrag` / `Window.StartFileDrag` | `NSDraggingSession` (copy) | `SHDoDragDrop` (copy) | X11 XDND v5 / Wayland `wl_data_device` + Portal `FileTransfer` (copy) | No (`ErrUnsupported`) |
| `platform.SystemLanguages` | Yes | Yes | Environment | `navigator.languages` |
| `platform.SetOpenAtLogin` | LaunchAgent | `Run` key | XDG autostart (Portal `Background` in Flatpak) | No |
| `Notify` | UserNotifications in a bundle, else `osascript` | Toasts | freedesktop service / Portal `Notification` over D-Bus | Notification API |
| `platform.OpenURL` | `open` | Default handler | Portal `OpenURI`, else `xdg-open` | New tab |
| `platform.Reveal` | Selected in Finder | Selected in Explorer | Portal `OpenDirectory` / FileManager1 over D-Bus, else the folder | No |
