# Linux

[Documentation](README.md) · [The ggui command](cli.md)

A ggui app builds for Linux from any machine, without cgo or a C
toolchain, and `ggui build --target linux` packages it for Linux
desktops: an install tree, a tarball of it, and Debian and RPM packages.
This page is about what those contain and what the app needs on the
machine it runs on. [The Linux packages](cli.md#the-linux-packages) in the
command's reference has the flags and the file names.

```sh
GOARCH=amd64 ggui build --target linux --format tar,deb,rpm
```

## On this page

- [What runs](#what-runs)
- [What the packages contain](#what-the-packages-contain)
- [The tarball, and installing for one user](#the-tarball-and-installing-for-one-user)
- [Not yet on Linux](#not-yet-on-linux)

## What runs

The program is built with `CGO_ENABLED=0` for `amd64`, `arm64` or
`riscv64`, as `GOARCH` says. It links only glibc's `libc.so.6`, `libdl.so.2`
and `libpthread.so.0` and its dynamic loader, which purego needs to load
the rest; everything else ggwd and ggfx use is opened with `dlopen` when
the app starts:

| Library | Package (Debian, Ubuntu) | Package (Fedora) | Needed for |
| --- | --- | --- | --- |
| `libX11.so.6` | `libx11-6` | `libX11` | X11 windows (`Depends`). |
| `libXrandr.so.2`, `libXi.so.6`, `libXcursor.so.1`, `libXinerama.so.1`, `libXext.so.6`, `libXrender.so.1` | `libxrandr2`, `libxi6`, `libxcursor1`, `libxinerama1`, `libxext6`, `libxrender1` | `libXrandr`, `libXi`, `libXcursor`, `libXinerama`, `libXext`, `libXrender` | X11 monitors, input, cursors and transparency (`Depends`); without one that part is limited. |
| `libwayland-client.so.0`, `libwayland-egl.so.1`, `libwayland-cursor.so.0`, `libxkbcommon.so.0` | `libwayland-client0`, `libwayland-egl1`, `libwayland-cursor0`, `libxkbcommon0` | `libwayland-client`, `libwayland-egl`, `libwayland-cursor`, `libxkbcommon` | Native Wayland windows, EGL surfaces, cursors and keyboard layout handling (`Recommends`). |
| `libOpenGL.so.0` or `libGL.so.1` with GLX/EGL, or `libGLESv2.so.2` with `libEGL.so.1` | `libgl1`, `libegl1` | `libglvnd-glx`, `libglvnd-egl` | Drawing (`Depends`). ggfx uses OpenGL ES when `libGLESv2` is there and OpenGL otherwise, and ggwd makes the context with EGL (Wayland or X11) or GLX (X11). The driver must offer OpenGL 3.3 or OpenGL ES 3.0. |

A package manager cannot see what is opened at run time, so the packages
name these as dependencies: `linux.depends_deb` and `linux.depends_rpm`
in `ggui.toml` default to the X11 and GL packages above, and
`linux.recommends_deb` and `linux.recommends_rpm` default to the Wayland
packages (`Recommends`). `libgl1` and `libegl1` are the GL vendor-neutral
dispatch libraries every desktop has; Debian's `libgl1` brings `libglx0`,
and with it Mesa's drivers, and Fedora's `libglvnd-glx` and
`libglvnd-egl` require `mesa-libGL` and `mesa-libEGL`. A GPU vendor's
driver, such as NVIDIA's, provides the same libraries. For another family,
openSUSE for one, set `depends_rpm` and `recommends_rpm` to its names, or
to the libraries themselves, such as `libX11.so.6()(64bit)`, which any RPM
distribution resolves.

**Never bundle `libwayland-client.so.0`** in an application package or
AppImage. ggwd loads the host system's `libwayland-client.so.0` and shares
its core `wl_*_interface` symbols directly with Mesa EGL and Vulkan WSI;
bundling a separate copy causes symbol/struct mismatches and crashes at
runtime.

For desktop integration on the session D-Bus, ggui prefers XDG Desktop Portal
for file dialogs (`org.freedesktop.portal.FileChooser`) and opening/revealing
files and URLs (`org.freedesktop.portal.OpenURI`, falling back to
`org.freedesktop.FileManager1` for reveal). Notifications use
`org.freedesktop.Notifications` directly on unsandboxed hosts and
`org.freedesktop.portal.Notification` inside Flatpak/Snap sandboxes (or as a
fallback when `org.freedesktop.Notifications` is unavailable). Inside sandboxes,
`platform.MoveToTrash` uses `org.freedesktop.portal.Trash` (Flatpak/Snap), and
in Flatpak `platform.SetOpenAtLogin` uses `org.freedesktop.portal.Background`
(while Snap uses `$SNAP_USER_DATA/.config/autostart`).
The app also runs helper programs for some features, and does without the
feature when both D-Bus services and fallbacks are missing: `fc-match`
(fontconfig) to find the system's UI fonts, `zenity` or `kdialog` for
message dialogs (which have no portal) and as a fallback for file dialogs
when XDG Desktop Portal is unavailable, and `xdg-open` as a fallback for
`platform.OpenURL` and `platform.Reveal`. The packages do not depend on
them; desktops have them. `ggui doctor`, run on the Linux machine, checks
the display environment, shared libraries, and those CLI helper programs.

### X11 and Wayland

ggwd supports both X11 and native Wayland (`CGO_ENABLED=0`, loading
`libwayland-client.so.0` and `libxkbcommon.so.0` via `purego`). Backend
selection is controlled by `GGWD_PLATFORM`:

- `GGWD_PLATFORM=auto` (or unset, the default): uses native Wayland on
  pure Wayland sessions (`WAYLAND_DISPLAY` or `WAYLAND_SOCKET` set with
  `DISPLAY` unset), and uses X11 / XWayland on hybrid sessions where
  `DISPLAY` is also set. In auto mode, if Wayland initialization fails
  and `DISPLAY` is available, ggwd falls back to X11.
- `GGWD_PLATFORM=wayland`: forces the native Wayland backend (requires
  `WAYLAND_DISPLAY` or `WAYLAND_SOCKET`).
- `GGWD_PLATFORM=x11`: forces the X11 backend (requires `DISPLAY`, via
  native X11 or XWayland).

Native Wayland differs from X11 in a few protocol-level ways:

- **Window positioning:** Wayland does not let clients query or set
  absolute screen coordinates (`ggwd.Capabilities().WindowPosition` is
  `false`). `Window.SetPosition` is a no-op, and remembered windows
  (`Config.PlacementKey`) restore only their size and maximized state on
  Wayland while preserving any previously saved X11 position and display
  in `windows.json`.
- **Global hotkeys:** System-wide key grabs (`platform.RegisterHotkey`)
  are not supported on Wayland and return `platform.ErrUnsupported`.
- **Outbound file drags:** Starting an OS drag of files out of the app
  (`StartFileDrag`) uses X11 XDND v5 on X11 and `wl_data_device.start_drag`
  (`wl_data_device_manager` v3+) paired with
  `org.freedesktop.portal.FileTransfer` (and `text/uri-list`) on native
  Wayland. On unsandboxed hosts, if the document portal is unavailable,
  Wayland drags fall back to `text/uri-list`; inside Flatpak/Snap sandboxes,
  `FileTransfer` is required and returns an error wrapping
  `platform.ErrUnsupported` when the portal is unavailable. Inbound file drops
  onto the window work on both X11 and Wayland.
- **Portal modal parent & window activation:** On native Wayland, file
  dialogs attach to the parent window via `zxdg_exporter_v2`
  (`wayland:<handle>`) when the compositor supports `xdg-foreign-unstable-v2`,
  and `App.SingleInstance` forwards `XDG_ACTIVATION_TOKEN` via
  `xdg_activation_v1` to raise the running instance.
- **Desktop entry matching (`app_id`):** Wayland compositors match a
  window's `xdg_toplevel` `app_id` against `<id>.desktop` (just as X11
  matches `WM_CLASS` against `StartupWMClass`). ggui sets both X11's
  `ClassName` and Wayland's `AppID` from `app.id` (linked in by
  `ggui build`) or `App.SingleInstance`.

### musl

The program needs glibc's dynamic loader, `/lib64/ld-linux-x86-64.so.2`
(or `ld-linux-aarch64.so.1`). On a musl distribution, such as Alpine,
install `gcompat`, which provides it over musl, along with the X11 and
Mesa packages (`libx11`, `libxrandr`, `libxi`, `libxcursor`,
`libxinerama`, `libxext`, `libxrender`, `mesa-gl`, `mesa-egl`). The
packages ggui makes are for glibc distributions; on Alpine use the
tarball.

## What the packages contain

```
/usr/bin/hello-world                                              the program, 0755
/usr/share/applications/com.example.hello.desktop                 the menu entry
/usr/share/icons/hicolor/{16,24,32,48,64,128,256,512}x…/apps/com.example.hello.png
/usr/share/icons/hicolor/scalable/apps/com.example.hello.svg      when app.icon is an SVG
/usr/share/metainfo/com.example.hello.metainfo.xml                for software centres
```

The program's name is the package name, made from `app.name`; the other
files are named for `app.id`. The desktop entry's `StartupWMClass` is the
ID too, and the program sets it as both its X11 window class and its
Wayland `app_id` (ggui build passes it with
`-X github.com/ironpark/ggui.buildID`), which is how GNOME Shell, KDE
Plasma and other docks put the app's windows under its entry and icon. So
set `app.id` before shipping, and keep it.

After installing and removing, the packages refresh the desktop entry and
icon caches with `update-desktop-database` and `gtk-update-icon-cache`
where those are installed; the scripts never fail the installation.

```sh
sudo apt install ./hello-world_1.2.0_amd64.deb
sudo dnf install ./hello-world-1.2.0-1.x86_64.rpm
```

Installing a local file this way resolves its dependencies; `dpkg -i`
alone does not, and `apt -f install` then fetches them.

The packages are not signed. A repository signs its own index, as
`reprepro`, `aptly` or `createrepo` with `gpg` do; for a package handed
out alone, publish its checksum.

## The tarball, and installing for one user

`hello-world-1.2.0-linux-amd64.tar.gz` holds the same tree, its paths
starting at `usr/`. Unpacked with `--strip-components=1`, `usr/bin` and
`usr/share` land as `bin` and `share` in the directory given, which suits
the two places a desktop looks besides `/usr`:

```sh
# for every user, beside what the package manager installs
sudo tar -xzf hello-world-1.2.0-linux-amd64.tar.gz -C /usr/local --strip-components=1

# for yourself alone, without root
tar -xzf hello-world-1.2.0-linux-amd64.tar.gz -C ~/.local --strip-components=1
```

The second puts the program in `~/.local/bin` and the rest in
`~/.local/share`, which is `$XDG_DATA_HOME` by default, where menus find
the desktop entry and the icons. The entry starts the program by its name,
so `~/.local/bin` must be on the `PATH` of the desktop session. Debian's
and Ubuntu's `~/.profile` add it when the directory exists at login, so
log out and in once after creating it; elsewhere, add it in your profile. Unpacking with `-C /` installs into `/usr`
as the packages do, but behind the package manager's back; prefer a
package, or `/usr/local`.

To remove a per-user install, delete the files the tarball lists:

```sh
tar -tzf hello-world-1.2.0-linux-amd64.tar.gz | grep -v '/$' | sed 's|^usr/|'"$HOME"'/.local/|' | xargs rm -f
```

## Not yet on Linux

- **Tray icons.** `app.AddTray` shows no icon on Linux yet; see
  [Platform support](windows-and-platform.md#platform-support).
- **Screen readers.** The accessibility bridge reaches VoiceOver on macOS
  and UI Automation on Windows; there is no AT-SPI bridge yet, so Orca does
  not see the app. See [Accessibility](accessibility.md).
- **Flatpak, Snap and AppImage.** ggui makes none of them; the install tree
  is a starting point for each.
