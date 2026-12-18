package updater

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
)

func genVersionString() homun.Gen[string] {
	digitSeg := gen.Weighted(
		gen.Weight(5, gen.IntRange(0, 25).Map(func(n int) string { return fmt.Sprintf("%d", n) })),
		gen.Weight(2, gen.StringRegex(`^0{1,3}[0-9]{1,3}$`)),
		gen.Weight(1, gen.StringRegex(`^[0-9]{18,30}$`)),
	)
	preToken := gen.Weighted(
		gen.Weight(3, gen.OneOf("alpha", "beta", "rc", "RC", "dev", "pre", "a", "b", "nightly")),
		gen.Weight(2, gen.IntRange(0, 20).Map(func(n int) string { return fmt.Sprintf("%d", n) })),
		gen.Weight(1, gen.StringRegex(`^0{1,2}[0-9]{1,2}$`)),
		gen.Weight(1, gen.StringAlphaNum(1, 5)),
	)

	structured := homun.Custom(func(s *homun.Source) string {
		var b strings.Builder
		if s.Draw(gen.IntRange(0, 5)) == 0 {
			b.WriteString(s.Draw(gen.OneOf(" ", "  ", "\t")))
		}
		if s.Draw(gen.IntRange(0, 3)) == 0 {
			b.WriteString(s.Draw(gen.OneOf("v", "V")))
		}
		nCore := s.Draw(gen.IntRange(1, 5))
		for i := 0; i < nCore; i++ {
			if i > 0 {
				b.WriteByte('.')
			}
			b.WriteString(s.Draw(digitSeg))
		}
		switch s.Draw(gen.IntRange(0, 4)) {
		case 1:
			// SemVer prerelease
			b.WriteByte('-')
			nPre := s.Draw(gen.IntRange(1, 4))
			for i := 0; i < nPre; i++ {
				if i > 0 {
					b.WriteString(s.Draw(gen.OneOf(".", "-", "_")))
				}
				b.WriteString(s.Draw(preToken))
			}
		case 2:
			// Sparkle inline prerelease e.g. 1.2b10, 1.2rc1
			b.WriteString(s.Draw(gen.OneOf("a", "b", "rc", "alpha", "beta")))
			if s.Draw(gen.Bool()) {
				b.WriteString(fmt.Sprintf("%d", s.Draw(gen.IntRange(0, 20))))
			}
		}
		if s.Draw(gen.IntRange(0, 3)) == 0 {
			b.WriteByte('+')
			b.WriteString(s.Draw(gen.StringAlphaNum(0, 10)))
		}
		if s.Draw(gen.IntRange(0, 5)) == 0 {
			b.WriteString(s.Draw(gen.OneOf(" ", "\t")))
		}
		return b.String()
	})

	weird := gen.OneOf(
		"", " ", "0", "0.0", "0.0.0", "v", "V", "v0", "V0.0",
		"+", "+build", "1+", "1-", "1.-", "1..2", ".1", "..", "-", "---",
		"1.0-0", "1.0-00", "1.0-01", "1.0-1", "1.0-a", "1.0-A", "1.0a", "1.0-!",
		"a", "a.b", "v+1", "1.0-a+b", "1.0+a-b",
	)

	return gen.Weighted(
		gen.Weight(7, structured),
		gen.Weight(2, weird),
		gen.Weight(2, gen.StringUTF8Edge(0, 24)),
	)
}

func checkVersionProperties(t *homun.T) {
	a := t.Draw("a", genVersionString())
	// Occasionally derive b from a (with whitespace/v/build-meta tweaks) so
	// equivalence-class congruence (ab == 0 => ac == bc) is heavily exercised.
	b := t.Draw("b", gen.Weighted(
		gen.Weight(7, genVersionString()),
		gen.Weight(1, gen.Const("  "+a+"  ")),
	))
	c := t.Draw("c", genVersionString())

	ab := CompareVersion(a, b)
	ba := CompareVersion(b, a)
	bc := CompareVersion(b, c)
	ac := CompareVersion(a, c)
	aa := CompareVersion(a, a)

	t.Cover("compare_eq", 1, ab == 0)
	t.Cover("compare_lt", 15, ab < 0)
	t.Cover("compare_gt", 15, ab > 0)
	t.Cover("has_prerelease", 15, strings.ContainsAny(a, "-abrc"))
	t.Cover("has_build_meta", 5, strings.Contains(a, "+"))

	// Valid return domain {-1, 0, +1}.
	if ab < -1 || ab > 1 {
		t.Fatalf("CompareVersion(%q, %q) = %d; want in {-1,0,1}", a, b, ab)
	}
	// Reflexivity.
	if aa != 0 {
		t.Fatalf("reflexivity violated: CompareVersion(%q, %q) = %d", a, a, aa)
	}
	// Antisymmetry.
	if ab != -ba {
		t.Fatalf("antisymmetry violated: Compare(%q,%q)=%d vs Compare(%q,%q)=%d", a, b, ab, b, a, ba)
	}
	// Transitivity & strict weak ordering congruence.
	if ab <= 0 && bc <= 0 && ac > 0 {
		t.Fatalf("transitivity violated: %q <= %q <= %q but Compare(%q,%q)=%d", a, b, c, a, c, ac)
	}
	if ab < 0 && bc <= 0 && ac >= 0 {
		t.Fatalf("strict transitivity violated: %q < %q <= %q but Compare(%q,%q)=%d", a, b, c, a, c, ac)
	}
	if ab <= 0 && bc < 0 && ac >= 0 {
		t.Fatalf("strict transitivity violated: %q <= %q < %q but Compare(%q,%q)=%d", a, b, c, a, c, ac)
	}
	if ab == 0 && ac != bc {
		t.Fatalf("equivalence congruence violated: %q == %q but Compare(%q,%q)=%d != Compare(%q,%q)=%d", a, b, a, c, ac, b, c, bc)
	}

	// Whitespace trimming invariance (unless whitespace was internal).
	if CompareVersion(" \t"+a+" \n", a) != 0 {
		t.Fatalf("whitespace trimming invariance violated for %q", a)
	}

	// Structured domain laws.
	major := t.Draw("major", gen.IntRange(0, 100))
	minor := t.Draw("minor", gen.IntRange(0, 100))
	patch := t.Draw("patch", gen.IntRange(0, 100))
	core := fmt.Sprintf("%d.%d.%d", major, minor, patch)
	meta1 := t.Draw("meta1", gen.StringAlphaNum(1, 8))
	meta2 := t.Draw("meta2", gen.StringAlphaNum(1, 8))
	pre := t.Draw("pre", gen.OneOf("alpha.1", "beta.2", "rc.1", "0", "dev"))

	if got := CompareVersion(core, core+".0"); got != 0 {
		t.Fatalf("trailing .0 invariance failed: Compare(%q, %q) = %d", core, core+".0", got)
	}
	if got := CompareVersion("v"+core, core); got != 0 {
		t.Fatalf("leading v invariance failed for %q: %d", core, got)
	}
	if got := CompareVersion("V"+core, core); got != 0 {
		t.Fatalf("leading V invariance failed for %q: %d", core, got)
	}
	if got := CompareVersion(core+"+"+meta1, core+"+"+meta2); got != 0 {
		t.Fatalf("build metadata invariance failed: %q+%s vs %q+%s = %d", core, meta1, core, meta2, got)
	}
	if got := CompareVersion(core+"-"+pre, core); got != -1 {
		t.Fatalf("prerelease < release violated: Compare(%q-%s, %q) = %d", core, pre, core, got)
	}
}

func TestVersionCompareHomun(t *testing.T) {
	homun.Check(t, checkVersionProperties,
		homun.WithPropID("ship_updater_version_compare"),
		homun.WithSwarm(),
		homun.WithCoverageGuided(),
		homun.WithChecks(300),
	)
}

func FuzzVersionCompareHomun(f *testing.F) {
	homun.Fuzz(f, checkVersionProperties,
		homun.WithPropID("ship_updater_version_compare"),
	)
}

// -----------------------------------------------------------------------------
// Rollout, OS/Arch, Appcast XML & SelectRelease Differential Suite
// -----------------------------------------------------------------------------

func genAppcastModel() homun.Gen[*Appcast] {
	osGen := gen.OneOf("macos", "windows", "linux", "darwin", "windows-x64", "windows-arm64", "")
	archGen := gen.OneOf("", "amd64", "arm64", "universal", "x86_64", "aarch64")
	channelGen := gen.OneOf("", "", "stable", "beta", "beta", "nightly")
	verGen := gen.OneOf("0.9.0", "1.0.0", "1.1.0-beta.1", "1.1.0", "1.2.0-rc.1", "1.2.0", "2.0.0", "2.1.0", "3.0.0")
	minOSGen := gen.OneOf("", "", "10.0", "12.0", "14.0", "15.0")
	urlSuffixGen := gen.OneOf("app.zip", "app-setup.exe", "app_setup.exe", "app.msi", "app.tar.gz", "app.dmg")

	encGen := homun.Custom(func(s *homun.Source) Enclosure {
		rawURL := ""
		if s.Draw(gen.IntRange(0, 7)) != 0 {
			scheme := s.Draw(gen.OneOf("https", "https", "https", "http"))
			suffix := s.Draw(urlSuffixGen)
			rawURL = fmt.Sprintf("%s://updates.example.com/releases/%s", scheme, suffix)
		}
		return Enclosure{
			URL:                rawURL,
			Length:             s.Draw(gen.IntRange[int64](0, 100<<20)),
			Type:               s.Draw(gen.OneOf("", "application/octet-stream", "application/zip")),
			EdSignature:        s.Draw(gen.OneOf("", "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA==")),
			SHA256:             s.Draw(gen.OneOf("", "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef")),
			OS:                 s.Draw(osGen),
			Arch:               s.Draw(archGen),
			InstallerArguments: s.Draw(gen.OneOf("", "/SILENT", "--silent --no-desktop")),
		}
	})

	baseTime := time.Date(2026, time.November, 1, 0, 0, 0, 0, time.UTC)

	itemGen := homun.Custom(func(s *homun.Source) Item {
		ver := s.Draw(verGen)
		shortVer := ver
		if s.Draw(gen.Bool()) {
			shortVer = ""
		}
		var pubDate time.Time
		if s.Draw(gen.IntRange(0, 4)) != 0 {
			offHours := s.Draw(gen.IntRange(-240, 240))
			pubDate = baseTime.Add(time.Duration(offHours) * time.Hour)
		}
		var rollout time.Duration
		if s.Draw(gen.Bool()) {
			rollout = time.Duration(s.Draw(gen.IntRange(0, 168))) * time.Hour
		}
		critical := s.Draw(gen.IntRange(0, 4)) == 0
		critBelow := ""
		if critical && s.Draw(gen.Bool()) {
			critBelow = s.Draw(verGen)
		}
		notes := s.Draw(gen.OneOf(
			"",
			"Bug fixes and performance improvements.",
			"<h2>Release</h2><p>Fixes &amp; speedups</p>",
			"Tricky CDATA end ]]> inside <notes> & more ]]> end",
			"Plain text with ]]> without angle? No > is angle!",
		))
		return Item{
			Title:                 "Release " + ver,
			Version:               ver,
			ShortVersion:          shortVer,
			PubDate:               pubDate,
			MinimumSystemVersion:  s.Draw(minOSGen),
			Channel:               s.Draw(channelGen),
			PhasedRolloutInterval: rollout,
			CriticalUpdate:        critical,
			CriticalBelowVersion:  critBelow,
			ReleaseNotes:          notes,
			ReleaseNotesLink:      s.Draw(gen.OneOf("", "https://example.com/notes")),
			Enclosures:            s.Draw(gen.SliceOf(encGen, 1, 4)),
		}
	})

	return homun.Custom(func(s *homun.Source) *Appcast {
		return &Appcast{
			Title:       "Test Feed",
			Link:        "https://updates.example.com/appcast.xml",
			Description: "Generated appcast feed",
			Language:    "en",
			Items:       s.Draw(gen.SliceOf(itemGen, 0, 10)),
		}
	})
}

func checkAppcastAndRolloutProperties(t *homun.T) {
	// 1. Rollout monotonicity & numeric stability (including extreme durations & edge buckets).
	baseTime := time.Date(2026, time.November, 1, 12, 0, 0, 0, time.UTC)
	elapsedSec := t.Draw("elapsed_sec", gen.IntRange[int64](-86400, 86400*14))
	now := baseTime.Add(time.Duration(elapsedSec) * time.Second)
	interval := t.Draw("interval", gen.Weighted(
		gen.Weight(5, gen.IntRange[int64](1, 86400*14).Map(func(s int64) time.Duration { return time.Duration(s) * time.Second })),
		gen.Weight(2, gen.OneOf(time.Duration(0), -time.Hour, time.Nanosecond, time.Duration(math.MaxInt64), time.Duration(math.MaxInt64-500))),
	))
	// Check pct1 <= pct2 monotonicity (higher rollout % => eligible(pct1) => eligible(pct2)).
	// In Sparkle's phased rollout, effective rollout % at `now` is (now-pubDate)/interval,
	// so increasing `now` (increasing pct) or decreasing `bucket` must monotonically preserve eligibility.
	b1 := t.Draw("bucket1", gen.FloatRange(0.0, 1.0))
	b2 := t.Draw("bucket2", gen.FloatRange(0.0, 1.0))
	if b1 > b2 {
		b1, b2 = b2, b1
	}
	eB1 := isRolloutEligible(now, baseTime, interval, b1)
	eB2 := isRolloutEligible(now, baseTime, interval, b2)
	if eB2 && !eB1 {
		t.Fatalf("rollout bucket monotonicity violated: now=%v pub=%v iv=%v b1=%g(elig=%v) b2=%g(elig=%v)",
			now, baseTime, interval, b1, eB1, b2, eB2)
	}

	// Time monotonicity (pct1 <= pct2):
	deltaSec := t.Draw("delta_sec", gen.IntRange[int64](0, 86400*7))
	now2 := now.Add(time.Duration(deltaSec) * time.Second)
	eT1 := isRolloutEligible(now, baseTime, interval, b1)
	eT2 := isRolloutEligible(now2, baseTime, interval, b1)
	if eT1 && !eT2 {
		t.Fatalf("rollout time/pct monotonicity violated: now1=%v(elig=true) now2=%v(elig=false) pub=%v iv=%v b=%g",
			now, now2, baseTime, interval, b1)
	}

	// Interval monotonicity (for now >= pubDate and 0 < iv1 <= iv2, shorter interval => higher rollout %).
	if interval > 0 && !now.Before(baseTime) {
		iv2 := t.Draw("interval2", gen.Weighted(
			gen.Weight(4, gen.IntRange[int64](int64(interval), math.MaxInt64).Map(func(n int64) time.Duration { return time.Duration(n) })),
			gen.Weight(1, gen.Const(time.Duration(math.MaxInt64))),
		))
		if isRolloutEligible(now, baseTime, iv2, b2) && !isRolloutEligible(now, baseTime, interval, b2) {
			t.Fatalf("rollout interval monotonicity violated: iv1=%v(false) iv2=%v(true) elapsed=%v b=%g",
				interval, iv2, now.Sub(baseTime), b2)
		}
	}

	// Edge bucket: NaN must not bypass rollout when release is not yet finished rolling out.
	if interval > 0 && now.Before(baseTime.Add(interval)) {
		if isRolloutEligible(now, baseTime, interval, math.NaN()) {
			t.Fatalf("NaN rollout bucket granted early eligibility at now=%v pub=%v iv=%v", now, baseTime, interval)
		}
	}

	// 2. normalizeOSArch invariants.
	rawOS := t.Draw("raw_os", gen.Weighted(
		gen.Weight(4, gen.OneOf("", "macos", "darwin", "osx", "windows", "windows-x64", "windows-arm64", "linux", "linux-amd64", "linux-arm64", "freebsd", "freebsd-amd64")),
		gen.Weight(2, gen.OneOf("-amd64", "-arm64", "-x64", " -arm64", "unknown-amd64", "macos-universal", "windows-x86-64")),
		gen.Weight(1, gen.StringUTF8Edge(0, 16)),
	))
	rawArch := t.Draw("raw_arch", gen.OneOf("", "amd64", "arm64", "x86_64", "aarch64", "universal", "386", "mips"))
	normOS, normArch := normalizeOSArch(rawOS, rawArch)
	// Idempotence:
	normOS2, normArch2 := normalizeOSArch(normOS, normArch)
	if normOS != normOS2 || normArch != normArch2 {
		t.Fatalf("normalizeOSArch not idempotent: (%q,%q) -> (%q,%q) -> (%q,%q)", rawOS, rawArch, normOS, normArch, normOS2, normArch2)
	}
	// Leading-dash OS like "-amd64" has no OS name and MUST NOT silently classify as "macos".
	trimmedOS := strings.TrimSpace(rawOS)
	if strings.HasPrefix(trimmedOS, "-") && normOS == "macos" {
		t.Fatalf("normalizeOSArch(%q, %q) wrongly classified leading-dash OS as macos: (%q, %q)", rawOS, rawArch, normOS, normArch)
	}

	// 3. Appcast Marshal -> Parse round-trip and SelectRelease differential check.
	feed := t.Draw("feed", genAppcastModel())
	xmlBytes, err := MarshalAppcast(feed)
	if err != nil {
		t.Fatalf("MarshalAppcast failed: %v", err)
	}
	parsed, err := ParseAppcast(bytes.NewReader(xmlBytes))
	if err != nil {
		t.Fatalf("ParseAppcast(MarshalAppcast) failed: %v\nXML:\n%s", err, string(xmlBytes))
	}
	if len(parsed.Items) != len(feed.Items) {
		t.Fatalf("round-trip item count mismatch: got %d want %d", len(parsed.Items), len(feed.Items))
	}
	for i := range feed.Items {
		want := feed.Items[i]
		got := parsed.Items[i]
		if got.ReleaseNotes != want.ReleaseNotes {
			t.Fatalf("item %d ReleaseNotes mismatch after round-trip: got %q want %q", i, got.ReleaseNotes, want.ReleaseNotes)
		}
		if got.CriticalUpdate != want.CriticalUpdate || got.CriticalBelowVersion != want.CriticalBelowVersion {
			t.Fatalf("item %d CriticalUpdate mismatch: got (%v,%q) want (%v,%q)", i, got.CriticalUpdate, got.CriticalBelowVersion, want.CriticalUpdate, want.CriticalBelowVersion)
		}
		if !want.PubDate.IsZero() && !got.PubDate.Equal(want.PubDate.Truncate(time.Second)) {
			t.Fatalf("item %d PubDate mismatch: got %v want %v", i, got.PubDate, want.PubDate)
		}
		if len(got.Enclosures) != len(want.Enclosures) {
			t.Fatalf("item %d enclosure count mismatch: got %d want %d", i, len(got.Enclosures), len(want.Enclosures))
		}
	}

	// 4. SelectRelease differential verification against independent specification.
	hostOS := t.Draw("host_os", gen.OneOf("macos", "windows", "linux"))
	hostArch := t.Draw("host_arch", gen.OneOf("amd64", "arm64"))
	hostOSVer := t.Draw("host_os_ver", gen.OneOf("", "12.0", "14.5", "15.2"))
	curVer := t.Draw("cur_ver", gen.OneOf("0.5.0", "1.0.0", "1.1.0", "1.5.0", "2.5.0"))
	wantChan := t.Draw("want_chan", gen.OneOf("", "stable", "beta", "beta", "nightly"))
	skippedVer := t.Draw("skipped_ver", gen.OneOf("", "", "1.1.0", "2.0.0"))
	preferSetup := t.Draw("prefer_setup", gen.Bool())
	opts := CheckOptions{
		Manual:         t.Draw("manual", gen.Bool()),
		IncludeSkipped: t.Draw("include_skipped", gen.Bool()),
	}
	bucket := t.Draw("host_bucket", gen.FloatRange(0.0, 0.999999))

	u := &Updater{
		cfg: Config{
			CurrentVersion:     curVer,
			OS:                 hostOS,
			Arch:               hostArch,
			OSVersion:          hostOSVer,
			PreferWindowsSetup: preferSetup,
			Now:                func() time.Time { return now },
		},
		state: &stateStore{
			state: persistentState{
				SkippedVersion: skippedVer,
				RolloutSeed:    bucket,
				HasRolloutSeed: true,
			},
		},
		channel: normalizeChannel(wantChan),
	}

	// Temporarily stub windowsInstalledFunc safely? No — avoid global mutation so
	// homun remains concurrency-safe; only test PreferWindowsSetup or non-windows,
	// and on macOS/linux windowsInstalledFunc is never called when hostOS != "windows".
	// When hostOS == "windows" on macOS/linux test host, windowsInstalledFunc returns false
	// (no install-manifest.json beside test binary).
	rel, ok := u.SelectRelease(parsed, opts)

	t.Cover("select_found", 20, ok)
	t.Cover("select_none", 10, !ok)
	t.Cover("select_beta", 5, ok && normalizeChannel(wantChan) == "beta")
	t.Cover("select_windows", 5, ok && hostOS == "windows")

	// Independent verification of EVERY candidate item.
	anyEligible := false
	for _, item := range parsed.Items {
		if !channelMatches(item.Channel, wantChan) {
			continue
		}
		ver := itemCompareVersion(item)
		if ver == "" || CompareVersion(ver, curVer) <= 0 {
			continue
		}
		if minOS := strings.TrimSpace(item.MinimumSystemVersion); minOS != "" && hostOSVer != "" {
			if CompareVersion(hostOSVer, minOS) < 0 {
				continue
			}
		}
		crit := isCriticalFor(item, curVer)
		if !opts.Manual && !opts.IncludeSkipped && !crit && strings.TrimSpace(skippedVer) != "" {
			if CompareVersion(ver, skippedVer) <= 0 {
				continue
			}
		}
		if !opts.Manual && !crit && !isRolloutEligible(now, item.PubDate, item.PhasedRolloutInterval, bucket) {
			continue
		}
		enc, score, encOK := selectBestEnclosure(item.Enclosures, hostOS, hostArch, preferSetup)
		if !encOK {
			continue
		}
		_ = enc
		anyEligible = true

		if !ok {
			t.Fatalf("SelectRelease returned ok=false, but item %q (chan=%q) is eligible", ver, item.Channel)
		}
		cmp := CompareVersion(ver, rel.CompareVersion())
		if cmp > 0 {
			t.Fatalf("SelectRelease picked %q but strictly newer eligible item %q exists", rel.CompareVersion(), ver)
		}
		if cmp == 0 {
			selScore, selOK := scoreEnclosure(rel.Enclosure, hostOS, hostArch, preferSetup)
			if !selOK {
				t.Fatalf("SelectRelease picked ineligible enclosure: %+v", rel.Enclosure)
			}
			if score > selScore {
				t.Fatalf("SelectRelease picked lower-score enclosure (%d) when equal-version higher-score (%d) exists", selScore, score)
			}
		}
	}

	if ok && !anyEligible {
		t.Fatalf("SelectRelease returned %+v when NO items were eligible", rel)
	}
	if ok {
		if CompareVersion(rel.CompareVersion(), curVer) <= 0 {
			t.Fatalf("selected version %q is not strictly newer than %q", rel.CompareVersion(), curVer)
		}
		if !channelMatches(rel.Item.Channel, wantChan) {
			t.Fatalf("selected item channel %q does not match want %q", rel.Item.Channel, wantChan)
		}
		encOS, encArch := normalizeOSArch(rel.Enclosure.OS, rel.Enclosure.Arch)
		if encOS != hostOS {
			t.Fatalf("selected enclosure OS %q != host %q", encOS, hostOS)
		}
		if encArch != "" && encArch != hostArch && !(encArch == "universal" && hostOS == "macos") {
			t.Fatalf("selected enclosure arch %q incompatible with host (%q,%q)", encArch, hostOS, hostArch)
		}
	}

	// 5. Adversarial ParseAppcast never panics on garbage XML.
	rawXML := t.Draw("raw_xml", gen.Weighted(
		gen.Weight(3, gen.StringUTF8Edge(0, 128)),
		gen.Weight(1, gen.OneOf(
			"<rss><channel><item><enclosure url='https://x/a'/></item></channel></rss>",
			"<rss><channel><item><sparkle:phasedRolloutInterval>99999999999999999999999999999</sparkle:phasedRolloutInterval></item></channel></rss>",
			"<rss><channel><item><sparkle:phasedRolloutInterval>-99999999999999999999999999999</sparkle:phasedRolloutInterval></item></channel></rss>",
			"<notrss/>",
			"",
		)),
	))
	_, _ = ParseAppcast(strings.NewReader(rawXML))

	// 6. URL redaction & safe download filename invariants.
	rawName := t.Draw("raw_filename", gen.Weighted(
		gen.Weight(2, gen.StringUTF8Edge(0, 32)),
		gen.Weight(2, gen.OneOf("CON", "con.exe", "NUL.txt", "COM1.zip", "LPT9", "..", ".", "a/b/c", `..\..\evil.exe`, "   ...", "update\x00.zip")),
	))
	safeName := safeDownloadFilename(&url.URL{Path: "/" + rawName}, &Release{Item: Item{Version: curVer}})
	if safeName == "" || safeName == "." || safeName == ".." ||
		strings.ContainsAny(safeName, `/\`) || strings.ContainsRune(safeName, '\x00') ||
		isWindowsReservedDeviceName(safeName) {
		t.Fatalf("safeDownloadFilename(%q) produced unsafe name %q", rawName, safeName)
	}
	joined := filepath.Join("/tmp/cache", safeName)
	if !isSubpath("/tmp/cache", joined) {
		t.Fatalf("safeDownloadFilename(%q) = %q escaped cache dir", rawName, safeName)
	}

	// Redaction never exposes secret userinfo/query/fragment.
	secret := "SUPER_SECRET_TOKEN_12345"
	rawSecretURL := t.Draw("secret_url", gen.OneOf(
		"https://user:"+secret+"@example.com/app.zip?sig="+secret+"#"+secret,
		"https://"+secret+"@example.com/bad url?token="+secret,
		"http://user:"+secret+"@host:badport/path?k="+secret,
	))
	redacted := redactURLString(rawSecretURL)
	if strings.Contains(redacted, secret) {
		t.Fatalf("redactURLString(%q) leaked secret in %q", rawSecretURL, redacted)
	}

	// 7. Ed25519 Sign/Verify & SHA-256 normalization invariants.
	payload := t.Draw("sig_payload", gen.Bytes(0, 64))
	pub, priv, genErr := GenerateKeyPair()
	if genErr != nil {
		t.Fatalf("GenerateKeyPair: %v", genErr)
	}
	sig, signErr := SignBytes(priv, payload)
	if signErr != nil {
		t.Fatalf("SignBytes: %v", signErr)
	}
	if err := VerifyBytes(pub, payload, sig); err != nil {
		t.Fatalf("VerifyBytes failed on valid signature: %v", err)
	}
	// Flip a byte in payload (when non-empty) and confirm ErrInvalidSignature.
	if len(payload) > 0 {
		tampered := append([]byte(nil), payload...)
		idx := t.Draw("tamper_idx", gen.IntRange(0, len(tampered)-1))
		tampered[idx] ^= 0x01
		if err := VerifyBytes(pub, tampered, sig); !errors.Is(err, ErrInvalidSignature) {
			t.Fatalf("VerifyBytes accepted tampered payload: err=%v", err)
		}
	}
	sum := sha256.Sum256(payload)
	hexSum := hex.EncodeToString(sum[:])
	if normalizeSHA256("  SHA256: "+strings.ToUpper(hexSum)+" \n") != hexSum {
		t.Fatalf("normalizeSHA256 failed to canonicalize %q", hexSum)
	}
}

func TestAppcastAndRolloutHomun(t *testing.T) {
	homun.Check(t, checkAppcastAndRolloutProperties,
		homun.WithPropID("ship_updater_version_appcast"),
		homun.WithSwarm(),
		homun.WithCoverageGuided(),
		homun.WithChecks(300),
	)
}

func FuzzAppcastAndRolloutHomun(f *testing.F) {
	homun.Fuzz(f, checkAppcastAndRolloutProperties,
		homun.WithPropID("ship_updater_version_appcast"),
	)
}

// Regression tests for bugs mined by TestAppcastAndRolloutHomun.
func TestRolloutNaNAndOverflowRegression(t *testing.T) {
	pub := time.Date(2026, time.November, 1, 12, 0, 0, 0, time.UTC)

	// Shrunk token: HOMUN_REPLAY=v1:e244d45d:12:5d34371c97e89ded:000000000000000000000000
	// NaN rollout bucket previously bypassed bucket clamping and granted early eligibility.
	if isRolloutEligible(pub, pub, time.Second, math.NaN()) {
		t.Fatalf("NaN rollout bucket must not grant eligibility before interval elapses")
	}
	if !isRolloutEligible(pub.Add(time.Second), pub, time.Second, math.NaN()) {
		t.Fatalf("NaN rollout bucket should become eligible once full interval has elapsed")
	}

	// Huge interval near math.MaxInt64 with bucket=1.0 must not overflow time.Duration negative.
	maxIv := time.Duration(math.MaxInt64)
	if isRolloutEligible(pub.Add(time.Hour), pub, maxIv, 1.0) {
		t.Fatalf("MaxInt64 interval with bucket=1.0 overflowed and granted early eligibility")
	}
	if isRolloutEligible(pub.Add(time.Hour), pub, maxIv, 0.9999999999999999) {
		t.Fatalf("MaxInt64 interval with bucket~1.0 overflowed and granted early eligibility")
	}
}

func TestNormalizeOSArchLeadingDashRegression(t *testing.T) {
	// Shrunk token: HOMUN_REPLAY=v1:e244d45d:15:a7371742eda1af86:010000000000000000000000010000
	// Leading-dash rawOS like "-amd64" previously split to base="" which defaulted to "macos".
	for _, rawOS := range []string{"-amd64", "-arm64", "-x64", " -universal"} {
		osName, _ := normalizeOSArch(rawOS, "")
		if osName == "macos" {
			t.Fatalf("normalizeOSArch(%q, \"\") wrongly defaulted to macos", rawOS)
		}
	}
}
