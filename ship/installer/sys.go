package installer

import (
	"os"
	"strconv"
	"strings"
)

// UninstallEntry holds the metadata recorded in Windows Add/Remove Programs.
type UninstallEntry struct {
	Meta              Metadata
	InstallDir        string
	ExecutablePath    string
	UninstallExePath  string
	EstimatedSizeKB   uint32
	UninstallCommand  string
	QuietUninstallCmd string
}

// Backend abstracts OS-specific installer actions (Windows Registry, COM
// shortcuts, shell notifications, environment variables, PATH updates, and
// detached process launch) so the core engine and custom ggui wizards can be
// unit-tested on any host.
type Backend interface {
	DefaultInstallDir(meta Metadata) string
	ExistingInstall(meta Metadata) (dir, version string, ok bool)
	StartMenuDir(scope string) string
	DesktopDir(scope string) string
	CreateShortcut(lnkPath, targetPath, workDir, desc, iconPath string) error
	RemoveShortcut(lnkPath string) error
	NotifyShell()
	WriteUninstallEntry(entry UninstallEntry) error
	DeleteUninstallEntry(meta Metadata) error

	GetEnv(scope, name string) (value string, ok bool, err error)
	SetEnv(scope, name, value string) error
	DeleteEnv(scope, name string) error
	AddToPath(scope, dir string) error
	RemoveFromPath(scope, dir string) error

	RegistryKeyExists(root RegistryRoot, keyPath string) (bool, error)
	GetRegistryValue(root RegistryRoot, keyPath, name string) (RegistryValue, bool, error)
	SetRegistryValue(root RegistryRoot, keyPath, name string, val RegistryValue) error
	DeleteRegistryValue(root RegistryRoot, keyPath, name string) error
	DeleteRegistryKey(root RegistryRoot, keyPath string, onlyIfEmpty bool) error

	Launch(exePath string) error
	SelfExe() (string, error)
	RelaunchForUninstall(installDir string, silent bool) (bool, error)
	ScheduleTempDelete(selfExe string)
}

// DefaultBackend returns the host platform's default Backend implementation
// (Windows Registry + COM shortcuts on Windows; portable fallback elsewhere).
func DefaultBackend() Backend { return defaultBackend() }

// expandWindowsEnv expands Windows-style %VAR% references using getenv.
func expandWindowsEnv(s string, getenv func(string) string) string {
	if !strings.Contains(s, "%") {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); {
		if s[i] == '%' {
			end := strings.IndexByte(s[i+1:], '%')
			if end > 0 {
				name := s[i+1 : i+1+end]
				if v := getenv(name); v != "" {
					b.WriteString(v)
					i += end + 2
					continue
				}
			}
		}
		b.WriteByte(s[i])
		i++
	}
	return b.String()
}

func defaultSelfExe() (string, error) {
	return os.Executable()
}

// windowsTempDeleteScript is a static PowerShell script (zero string
// interpolation) that waits for GGUI_INSTALLER_PID to exit (up to 30s) and
// retries Remove-Item -LiteralPath on GGUI_INSTALLER_SELF.
const windowsTempDeleteScript = `$ErrorActionPreference = 'SilentlyContinue'; $pidVal = 0; if ([int]::TryParse($env:GGUI_INSTALLER_PID, [ref]$pidVal) -and $pidVal -gt 0) { try { $p = [System.Diagnostics.Process]::GetProcessById($pidVal); $p.WaitForExit(30000) | Out-Null } catch {} }; $target = $env:GGUI_INSTALLER_SELF; if (-not [string]::IsNullOrEmpty($target)) { for ($i = 0; $i -lt 20; $i++) { if (-not (Test-Path -LiteralPath $target)) { break }; Remove-Item -LiteralPath $target -Force -ErrorAction SilentlyContinue; if (-not (Test-Path -LiteralPath $target)) { break }; Start-Sleep -Milliseconds 250 } }`

type windowsTempDeleteSpec struct {
	Exe  string
	Args []string
	Env  []string
}

func resolveWindowsPowerShellExe(systemRoot string) string {
	root := strings.TrimSpace(systemRoot)
	if root == "" || strings.ContainsAny(root, "\x00\r\n") {
		root = `C:\Windows`
	}
	root = strings.TrimRight(root, `\/`)
	if root == "" {
		root = `C:\Windows`
	}
	return root + `\System32\WindowsPowerShell\v1.0\powershell.exe`
}

// buildWindowsTempDeleteHelper builds a static PowerShell helper invocation
// that passes pid and selfExe exclusively through environment variables so no
// shell/cmd.exe metacharacter or %VAR% interpolation can occur.
func buildWindowsTempDeleteHelper(pid int, selfExe, systemRoot string) (*windowsTempDeleteSpec, bool) {
	if selfExe == "" || strings.ContainsAny(selfExe, "\x00\r\n") {
		return nil, false
	}
	return &windowsTempDeleteSpec{
		Exe: resolveWindowsPowerShellExe(systemRoot),
		Args: []string{
			"-NoProfile",
			"-NonInteractive",
			"-WindowStyle", "Hidden",
			"-Command", windowsTempDeleteScript,
		},
		Env: []string{
			"GGUI_INSTALLER_PID=" + strconv.Itoa(pid),
			"GGUI_INSTALLER_SELF=" + selfExe,
		},
	}, true
}

func mergeEnv(base, overrides []string) []string {
	overrideKeys := make(map[string]struct{}, len(overrides))
	for _, kv := range overrides {
		if k, _, ok := strings.Cut(kv, "="); ok {
			overrideKeys[strings.ToUpper(k)] = struct{}{}
		}
	}
	out := make([]string, 0, len(base)+len(overrides))
	for _, kv := range base {
		if k, _, ok := strings.Cut(kv, "="); ok {
			if _, drop := overrideKeys[strings.ToUpper(k)]; drop {
				continue
			}
		}
		out = append(out, kv)
	}
	out = append(out, overrides...)
	return out
}
