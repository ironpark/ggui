package linux

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/png"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/ironpark/ggui/cmd/ggui/internal/iconimg"
)

// IconSizes are the hicolor theme's fixed sizes an icon is installed at,
// those desktops look up for menus, docks, task switchers and software
// centres, which take the nearest for any other.
var IconSizes = []int{16, 24, 32, 48, 64, 128, 256, 512}

// MinIconSize is the smallest source icon accepted, shared across targets so
// that one PNG serves every target.
const MinIconSize = iconimg.MinSize

// Tree says what to assemble.
type Tree struct {
	App
	Binary string // the built program
	// Helpers are companion executables installed under usr/bin/ with
	// mode 0755 and packaged into tar, deb, and rpm outputs.
	Helpers []string
	// Libraries are shared libraries (such as libggfx_driver.so) installed
	// under usr/lib/<Package>/ with mode 0755.
	Libraries []string
	// Icon is a square PNG to scale into the hicolor sizes, or "".
	Icon string
	// IconName is what messages call the icon, as for a PNG drawn from
	// an SVG; Icon when "".
	IconName string
	// SVG is the SVG the icon was drawn from, or "", installed as the
	// scalable icon.
	SVG    string
	OutDir string // the directory the tree is made in
}

// TreeName is the install tree's directory name: Package-linux-Arch.
func TreeName(a App) string { return a.Package + "-linux-" + a.Arch }

// Paths in the tree, relative to it.
func binPath(a App) string              { return filepath.Join("usr", "bin", a.Package) }
func libPath(a App, name string) string { return filepath.Join("usr", "lib", a.Package, name) }

// LibRelPath returns the path to a bundled shared library named name
// relative to the executable's directory (usr/bin), using forward slashes.
func LibRelPath(a App, name string) string {
	return "../lib/" + a.Package + "/" + name
}
func desktopPath(a App) string { return filepath.Join("usr", "share", "applications", a.ID+".desktop") }
func metainfoPath(a App) string {
	return filepath.Join("usr", "share", "metainfo", a.ID+".metainfo.xml")
}
func iconPath(a App, size int) string {
	s := strconv.Itoa(size)
	return filepath.Join("usr", "share", "icons", "hicolor", s+"x"+s, "apps", a.ID+".png")
}
func svgPath(a App) string {
	return filepath.Join("usr", "share", "icons", "hicolor", "scalable", "apps", a.ID+".svg")
}

// Assemble makes OutDir/Package-linux-Arch, replacing one already there:
// the tree a package installs under /, with the program at mode 0755 and
// every other file at 0644. It returns the directory and any warnings
// worth showing.
func Assemble(t Tree) (dir string, warnings []string, err error) {
	if t.Package == "" || t.ID == "" || t.Arch == "" {
		return "", nil, errors.New("linux: the package name, ID and architecture must be set")
	}
	dir = filepath.Join(t.OutDir, TreeName(t.App))
	if err := os.RemoveAll(dir); err != nil {
		return "", nil, err
	}
	write := func(rel string, data []byte, mode fs.FileMode) error {
		p := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(p, data, mode); err != nil { //nolint:gosec // G703: the path is the CLI user's own argument or build output
			return err
		}
		// WriteFile's mode is cut by the umask; the tree's modes are
		// what the archives record, so they are set as given.
		return os.Chmod(p, mode)
	}

	if err := copyBinary(t.Binary, filepath.Join(dir, binPath(t.App)), 0o755); err != nil {
		return "", nil, err
	}
	for _, h := range t.Helpers {
		base := filepath.Base(h)
		if base == t.Package {
			return "", nil, fmt.Errorf("linux: bundled helper %q conflicts with main executable %q", base, t.Package)
		}
		if err := copyBinary(h, filepath.Join(dir, "usr", "bin", base), 0o755); err != nil {
			return "", nil, err
		}
	}
	for _, lib := range t.Libraries {
		if err := copyBinary(lib, filepath.Join(dir, libPath(t.App, filepath.Base(lib))), 0o755); err != nil {
			return "", nil, err
		}
	}

	if t.Icon != "" {
		iconWarnings, err := installIcons(t, write)
		if err != nil {
			return "", nil, err
		}
		warnings = append(warnings, iconWarnings...)
	}
	if err := write(desktopPath(t.App), DesktopEntry(t.App, t.Icon != ""), 0o644); err != nil {
		return "", nil, err
	}
	if err := write(metainfoPath(t.App), Metainfo(t.App), 0o644); err != nil {
		return "", nil, err
	}
	return dir, warnings, nil
}

// installIcons writes the hicolor PNG sizes for t's icon, the SVG beside
// them when one is set, and returns a warning when the source is too
// small for some sizes.
func installIcons(t Tree, write func(string, []byte, fs.FileMode) error) ([]string, error) {
	name := t.IconName
	if name == "" {
		name = t.Icon
	}
	icons, skipped, err := Icons(t.Icon)
	if err != nil {
		return nil, fmt.Errorf("icon %s: %w", name, err)
	}
	for _, ic := range icons {
		if err := write(iconPath(t.App, ic.Size), ic.PNG, 0o644); err != nil {
			return nil, err
		}
	}
	var warnings []string
	if len(skipped) > 0 {
		sizes := make([]string, len(skipped))
		for i, n := range skipped {
			sizes[i] = strconv.Itoa(n)
		}
		warnings = append(warnings, fmt.Sprintf("icon %s is smaller than %s pixels, so the hicolor theme has no icon at that size, and desktops scale a smaller one up", name, strings.Join(sizes, ", ")))
	}
	if t.SVG != "" {
		svg, err := os.ReadFile(t.SVG)
		if err != nil {
			return nil, err
		}
		if err := write(svgPath(t.App), svg, 0o644); err != nil {
			return nil, err
		}
	}
	return warnings, nil
}

// Icon is one size of the icon, as a PNG file.
type Icon struct {
	Size int
	PNG  []byte
}

// Icons scales the square PNG at path to each of IconSizes up to its own
// size, by the same resizer as the macOS and Windows icons. Larger sizes
// are left out rather than scaled up, and returned so the caller can say
// so.
func Icons(path string) (icons []Icon, skipped []int, err error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}
	src, err := png.Decode(f)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return nil, nil, err
	}
	return scaleIcons(src)
}

func scaleIcons(src image.Image) (icons []Icon, skipped []int, err error) {
	b := src.Bounds()
	if b.Dx() != b.Dy() {
		return nil, nil, fmt.Errorf("icon is %d×%d; it must be square, ideally 1024×1024", b.Dx(), b.Dy())
	}
	if b.Dx() < MinIconSize {
		return nil, nil, fmt.Errorf("icon is %d×%d; it must be at least %d×%d, ideally 1024×1024", b.Dx(), b.Dy(), MinIconSize, MinIconSize)
	}
	resizer := iconimg.NewResizer(src)
	for _, size := range IconSizes {
		if size > b.Dx() {
			skipped = append(skipped, size)
			continue
		}
		var buf bytes.Buffer
		enc := png.Encoder{CompressionLevel: png.BestCompression}
		if err := enc.Encode(&buf, resizer.Resize(size)); err != nil {
			return nil, nil, err
		}
		icons = append(icons, Icon{Size: size, PNG: buf.Bytes()})
	}
	return icons, skipped, nil
}

func copyBinary(src, dst string, mode fs.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	return os.Chmod(dst, mode)
}
