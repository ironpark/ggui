// Package chart renders native area, bar, line, pie, radar, and radial charts
// directly through ggui's GPU canvas, sharing theme tokens, tooltips, legends,
// keyboard navigation, and reduced-motion support.
package chart

import (
	"image/color"
	"math"
	"strings"
	"time"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/reactive"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/property"
	"github.com/ironpark/ggui/ui"
	"github.com/ironpark/ggui/ui/icons"
	"github.com/ironpark/ggui/ui/internal/controlkit"
	"github.com/ironpark/ggui/ui/theme"
)

// Kind selects a native chart renderer. All kinds share config, tooltips,
// legends, keyboard navigation, theme tokens and reduced-motion support.
type Kind uint8

const (
	KindArea Kind = iota
	KindBar
	KindLine
	KindPie
	KindRadar
	KindRadial
)

// polar reports whether the kind renders around a center rather than on x/y
// axes. Kinds ask through this rather than comparing against KindLine, so the
// iota order of the block above stays an implementation detail.
func (k Kind) polar() bool { return k == KindPie || k == KindRadar || k == KindRadial }

// Curve controls interpolation between observations.
type Curve uint8

const (
	CurveNatural Curve = iota
	CurveLinear
	CurveStep
	CurveMonotone
)

// Stack controls series accumulation. Positive and negative values have
// separate baselines; expanded stacks normalize each category to 100 percent.
type Stack uint8

const (
	StackUnstacked Stack = iota
	StackStacked
	StackExpanded
)

// Indicator selects the tooltip's series marker.
type Indicator uint8

const (
	IndicatorDot Indicator = iota
	IndicatorLine
	IndicatorDashed
)

// Series describes one numeric data key. Zero-valued colors use Theme.Chart.
// Icon is optional and is shared by tooltip and legend.
type Series struct {
	// ColorIndex is a 0-based Theme.Chart palette index (0 = first chart color,
	// 1 = second, etc.). Negative values wrap cleanly. Leaving ColorIndex at 0
	// with UseColorIndex false auto-assigns this series to its order in Config;
	// set UseColorIndex (or call WithColorIndex(0)) to explicitly pin a series
	// to Theme.Chart[0]. Setting ColorIndex to any non-zero value applies only
	// to this series and never alters other series.
	ColorIndex    int
	UseColorIndex bool
	ThemeColor    func(*theme.Theme) color.Color
	// Optional per-series polar radii are fractions of the chart radius.
	InnerRadius, OuterRadius float64
	FillOpacity              *float64
	Key, Label               string
	Color                    color.Color
	Icon                     icons.Role
}

// WithColorIndex returns a copy of s explicitly pinned to the 0-based
// Theme.Chart palette index i (including 0).
func (s Series) WithColorIndex(i int) Series {
	s.ColorIndex = i
	s.UseColorIndex = true
	return s
}

// Config is an ordered list of chart series.
type Config []Series

// Datum is a category and its keyed values. Missing/non-finite values are
// gaps, never zero. Color and Icon optionally override a category's appearance.
type Datum struct {
	// ColorIndex is a 0-based Theme.Chart palette index. Negative values wrap
	// cleanly. Leaving ColorIndex at 0 with UseColorIndex false falls back to
	// categoryColors or the series color; set UseColorIndex (or call
	// WithColorIndex(0)) to explicitly pin this datum to Theme.Chart[0].
	// Setting ColorIndex on one datum never overrides unset datums.
	ColorIndex    int
	UseColorIndex bool
	Label         string
	Values        map[string]float64
	Color         color.Color
	Icon          icons.Role
}

// WithColorIndex returns a copy of d explicitly pinned to the 0-based
// Theme.Chart palette index i (including 0).
func (d Datum) WithColorIndex(i int) Datum {
	d.ColorIndex = i
	d.UseColorIndex = true
	return d
}

// TooltipOptions customize the built-in content without affecting hit tests.
// FormatValue and FormatLabel also format the accessible data description.
// Formatters and content callbacks must treat the supplied data as read-only.
type TooltipOptions struct {
	ShowTotal  bool
	TotalLabel string
	FormatName func(Series, Datum) string
	// Content replaces the popup body with any ggui widget.
	Content                            func(TooltipPayload) ggui.Widget
	HideLabel, HideIndicator, Disabled bool
	Indicator                          Indicator
	Label                              string
	FormatLabel                        func(string) string
	FormatValue                        func(float64, Series, Datum) string
}

// TooltipPayload provides typed data to custom tooltip content.
type TooltipPayload struct {
	Index  int
	Datum  Datum
	Config Config
}

// PolarGrid describes radar grid variants. Rings defaults to 5.
type PolarGrid struct {
	Circle, Fill, HideSpokes, HideRings bool
	Rings                               int
}

// PointContext is passed to optional custom point and label painters.
type PointContext struct {
	Plot               ggui.Rect
	Env                ggui.Env
	Index, SeriesIndex int
	Datum              Datum
	Series             Series
	Value              float64
	Position           ggui.Point
	Color              color.Color
	Active             bool
}

// Chart is implemented by CartesianChartWidget and RadialChartWidget, allowing
// standalone helpers such as Legend and Tooltip to accept either chart type.
type Chart interface {
	ggui.Widget
	chartCore() *chartCore
}

// chartCore holds the shared layout, geometry, painting, input, and animation
// state behind CartesianChartWidget and RadialChartWidget.
type chartCore struct {
	widgetseal.Impl
	props                                                          property.Owner
	dataProp                                                       property.Value[[]Datum]
	dataDerived                                                    *reactive.DerivedValue[chartDataSnapshot]
	dataSnapRev                                                    uint64
	words                                                          *ui.Strings // the Strings of the last layout
	pointer                                                        controlkit.PointerMotion
	tickPaint                                                      func(*ggui.Canvas, PointContext)
	activeRing                                                     bool
	radialTrack                                                    bool
	labelInside                                                    bool
	inter                                                          ggui.Interactive
	kind                                                           Kind
	mat                                                            *chartMatrix
	config                                                         Config
	height                                                         float64
	heightSet                                                      bool
	curve                                                          Curve
	stack                                                          Stack
	horizontal, grid, xAxis, yAxis, legend, dots, labels, gradient bool
	categoryColors, separators, tooltipCursor                      bool
	inner, outer, corner, stroke, opacity                          float64
	startAngle, endAngle                                           ggui.Angle
	domainMin, domainMax                                           float64
	domainSet                                                      bool
	centerValue, centerLabel                                       string
	polarGrid                                                      PolarGrid
	tooltip                                                        TooltipOptions
	customTip                                                      *customTooltip
	tickFormat                                                     func(string) string
	labelFormat                                                    func(PointContext) string
	dotPaint                                                       func(*ggui.Canvas, PointContext)
	labelPaint                                                     func(*ggui.Canvas, PointContext)
	onSelect                                                       func(int, Datum)
	duration                                                       time.Duration
	delay                                                          time.Duration
	env                                                            ggui.Env
	theme                                                          *theme.Theme
	reduced                                                        bool
	gridLine                                                       color.Color // the cartesian grid, resolved each layout
	active, selected                                               int
	plot                                                           ggui.Rect
	geometry                                                       chartGeometry
	cacheSize                                                      ggui.Size
	revision, cacheRevision                                        uint64
	dataCacheRev, sampleCacheRev                                   uint64
	sampleCacheBuckets                                             int
	sampleCacheHoriz                                               bool
	started                                                        time.Time
	textCache                                                      map[chartTextKey]*chartText
	textCachePrev                                                  map[chartTextKey]*chartText
	textLayout                                                     uint64 // counts text-affecting Layouts, so a cached label re-measures only when needed
	textEnv                                                        chartTextEnvKey
	textEnvValid                                                   bool
	gridLineTheme                                                  *theme.Theme
	gridLineThemeID                                                uint64
	yTickCache                                                     yAxisTickCache
	catLabels                                                      []string
	curves                                                         [][]chartCurvePaths
	curveSize                                                      ggui.Size
	curvesValid                                                    bool
	curvesTraced                                                   bool
	pieCDFPrefix                                                   []float64
	pieCDFIndex                                                    []int32
	pieCDFRev                                                      uint64
	radarPoints                                                    []ggui.Point
	scratchPath                                                    ggui.Path
	legendRowsBuf                                                  []chartContentRow
	legendWidthsBuf                                                []float64
}

type chartTextEnvKey struct {
	theme      *theme.Theme
	themeID    uint64
	font       *ggui.Font
	size       float64
	lineHeight float64
	weight     ggui.FontWeight
	tracking   float64
	italic     ggui.ItalicState
	fontGen    uint64
	scale      float64
	textScale  float64
	dir        ggui.TextDirection
	lang       string
}

type yAxisTickCache struct {
	lo, hi   float64
	count    int
	expanded bool
	valid    bool
	labels   []string
}

func newChartCore(kind Kind, data []Datum, config Config) *chartCore {
	cfg := append(Config(nil), config...)
	c := &chartCore{
		kind:               kind,
		config:             cfg,
		height:             240,
		radialTrack:        true,
		grid:               true,
		xAxis:              true,
		curve:              CurveNatural,
		inner:              0,
		outer:              .8,
		startAngle:         ggui.Deg(0),
		endAngle:           ggui.Deg(360),
		corner:             4,
		stroke:             2,
		opacity:            .4,
		separators:         true,
		tooltipCursor:      true,
		duration:           1500 * time.Millisecond,
		theme:              themeOrDefault(nil),
		active:             -1,
		selected:           -1,
		cacheRevision:      ^uint64(0),
		dataCacheRev:       ^uint64(0),
		sampleCacheRev:     ^uint64(0),
		pieCDFRev:          ^uint64(0),
		sampleCacheBuckets: -1,
	}
	c.inter.Role = ggui.RoleGroup
	c.inter.AutoKey()
	switch kind {
	case KindBar:
		c.duration = 400 * time.Millisecond
	case KindPie:
		c.delay = 400 * time.Millisecond
	case KindArea:
		c.stroke = 1
	case KindRadar:
		c.opacity = .6
	}
	c.setData(data)
	return c
}

// CartesianChartWidget renders area, bar, and line charts on x/y axes.
// Radial-only configuration methods (StartAngle, InnerRadius, Donut, etc.) are
// absent at compile time.
type CartesianChartWidget struct {
	widgetseal.Impl
	core *chartCore
}

// RadialChartWidget renders pie, donut, radar, and radial charts around a
// center. Cartesian-only configuration methods (XAxis, YAxis, Grid, Stack,
// Curve, Horizontal, etc.) are absent at compile time.
type RadialChartWidget struct {
	widgetseal.Impl
	core *chartCore
}

func (c *CartesianChartWidget) chartCore() *chartCore { return c.core }
func (c *RadialChartWidget) chartCore() *chartCore    { return c.core }

// Container creates a responsive chart of any kind, returning a
// *CartesianChartWidget for cartesian kinds and a *RadialChartWidget for polar
// kinds. Prefer the typed constructors (Area, Bar, Line, Pie, Donut, Radar,
// Radial) when configuring mode-specific setters.
func Container(kind Kind, data []Datum, config Config) Chart {
	if kind.polar() {
		return &RadialChartWidget{core: newChartCore(kind, data, config)}
	}
	return &CartesianChartWidget{core: newChartCore(kind, data, config)}
}

// Cartesian creates a cartesian chart (KindArea, KindBar, or KindLine).
// It panics if kind is a polar/radial chart kind.
func Cartesian(kind Kind, data []Datum, config Config) *CartesianChartWidget {
	if kind.polar() || kind > KindRadial {
		panic("chart.Cartesian: kind must be KindArea, KindBar, or KindLine")
	}
	return &CartesianChartWidget{core: newChartCore(kind, data, config)}
}

// Area creates an area chart.
func Area(data []Datum, config Config) *CartesianChartWidget {
	return Cartesian(KindArea, data, config)
}

// Bar creates a bar chart.
func Bar(data []Datum, config Config) *CartesianChartWidget {
	return Cartesian(KindBar, data, config)
}

// Line creates a line chart.
func Line(data []Datum, config Config) *CartesianChartWidget {
	return Cartesian(KindLine, data, config)
}

// Pie creates a pie chart with category colors enabled.
func Pie(data []Datum, config Config) *RadialChartWidget {
	return (&RadialChartWidget{core: newChartCore(KindPie, data, config)}).CategoryColors(true)
}

// Donut creates a donut chart (a pie chart with a 0.6 inner radius and category
// colors enabled).
func Donut(data []Datum, config Config) *RadialChartWidget {
	return Pie(data, config).InnerRadius(.6)
}

// Radar creates a radar chart.
func Radar(data []Datum, config Config) *RadialChartWidget {
	return &RadialChartWidget{core: newChartCore(KindRadar, data, config)}
}

// Radial creates a radial bar chart with a 0.25 inner radius and category
// colors enabled.
func Radial(data []Datum, config Config) *RadialChartWidget {
	return (&RadialChartWidget{core: newChartCore(KindRadial, data, config)}).InnerRadius(.25).CategoryColors(true)
}

// --- CartesianChartWidget shared fluent setters ---

// Key assigns this control an input identity. Configure it before mount.
func (c *CartesianChartWidget) Key(k any) *CartesianChartWidget {
	c.core.inter.SetKey(k)
	return c
}

// Name sets the accessible name.
func (c *CartesianChartWidget) Name(s string) *CartesianChartWidget {
	c.core.inter.SetName(s)
	return c
}

// BindName follows a non-nil accessible-name reader.
func (c *CartesianChartWidget) BindName(r ggui.Readable[string]) *CartesianChartWidget {
	c.core.inter.BindName(r)
	return c
}

// Data copies input, preventing caller mutation from corrupting geometry caches,
// and detaches any BindData source.
func (c *CartesianChartWidget) Data(data []Datum) *CartesianChartWidget {
	c.core.setData(data)
	return c
}

// BindData follows a non-nil reactive data source without rebuilding the chart
// widget or replaying its entrance animation. Panics if src is nil or typed-nil.
func (c *CartesianChartWidget) BindData(src ggui.Source[[]Datum]) *CartesianChartWidget {
	c.core.bindData(src)
	return c
}

func (c *CartesianChartWidget) Height(v float64) *CartesianChartWidget {
	c.core.setHeight(v)
	return c
}
func (c *CartesianChartWidget) Legend(v bool) *CartesianChartWidget {
	c.core.setLegend(v)
	return c
}
func (c *CartesianChartWidget) Dots(v bool) *CartesianChartWidget {
	c.core.setDots(v)
	return c
}
func (c *CartesianChartWidget) Labels(v bool) *CartesianChartWidget {
	c.core.setLabels(v)
	return c
}
func (c *CartesianChartWidget) CategoryColors(v bool) *CartesianChartWidget {
	c.core.setCategoryColors(v)
	return c
}
func (c *CartesianChartWidget) CornerRadius(v float64) *CartesianChartWidget {
	c.core.setCornerRadius(v)
	return c
}
func (c *CartesianChartWidget) StrokeWidth(v float64) *CartesianChartWidget {
	c.core.setStrokeWidth(v)
	return c
}
func (c *CartesianChartWidget) FillOpacity(v float64) *CartesianChartWidget {
	c.core.setFillOpacity(v)
	return c
}
func (c *CartesianChartWidget) Domain(lo, hi float64) *CartesianChartWidget {
	c.core.setDomain(lo, hi)
	return c
}
func (c *CartesianChartWidget) Tooltip(v TooltipOptions) *CartesianChartWidget {
	c.core.setTooltip(v)
	return c
}
func (c *CartesianChartWidget) TickFormatter(fn func(string) string) *CartesianChartWidget {
	c.core.tickFormat = fn
	return c
}
func (c *CartesianChartWidget) LabelFormatter(fn func(PointContext) string) *CartesianChartWidget {
	c.core.labelFormat = fn
	c.core.labels = true
	return c
}
func (c *CartesianChartWidget) DotPainter(fn func(*ggui.Canvas, PointContext)) *CartesianChartWidget {
	c.core.dotPaint = fn
	c.core.dots = true
	return c
}
func (c *CartesianChartWidget) LabelPainter(fn func(*ggui.Canvas, PointContext)) *CartesianChartWidget {
	c.core.labelPaint = fn
	c.core.labels = true
	return c
}
func (c *CartesianChartWidget) OnSelect(fn func(int, Datum)) *CartesianChartWidget {
	c.core.onSelect = fn
	return c
}

// ActiveIndex selects a persistent shape, independent of transient hover.
func (c *CartesianChartWidget) ActiveIndex(index int) *CartesianChartWidget {
	c.core.setActiveIndex(index)
	return c
}
func (c *CartesianChartWidget) DefaultTooltipIndex(i int) *CartesianChartWidget {
	c.core.setDefaultTooltipIndex(i)
	return c
}
func (c *CartesianChartWidget) Animation(d time.Duration) *CartesianChartWidget {
	c.core.setAnimation(d)
	return c
}

// AnimationDelay overrides the entrance delay (400ms for pies, zero otherwise).
func (c *CartesianChartWidget) AnimationDelay(d time.Duration) *CartesianChartWidget {
	c.core.setAnimationDelay(d)
	return c
}

// --- CartesianChartWidget cartesian-only setters ---

func (c *CartesianChartWidget) Curve(v Curve) *CartesianChartWidget {
	c.core.setCurve(v)
	return c
}
func (c *CartesianChartWidget) Stack(v Stack) *CartesianChartWidget {
	c.core.setStack(v)
	return c
}

// Stacked toggles series stacking (StackStacked when true, StackUnstacked when false).
func (c *CartesianChartWidget) Stacked(v bool) *CartesianChartWidget {
	if v {
		c.core.setStack(StackStacked)
	} else {
		c.core.setStack(StackUnstacked)
	}
	return c
}
func (c *CartesianChartWidget) Horizontal(v bool) *CartesianChartWidget {
	c.core.setHorizontal(v)
	return c
}
func (c *CartesianChartWidget) Grid(v bool) *CartesianChartWidget {
	c.core.setGrid(v)
	return c
}
func (c *CartesianChartWidget) Axes(x, y bool) *CartesianChartWidget {
	c.core.setAxes(x, y)
	return c
}
func (c *CartesianChartWidget) XAxis(v bool) *CartesianChartWidget {
	c.core.setXAxis(v)
	return c
}
func (c *CartesianChartWidget) YAxis(v bool) *CartesianChartWidget {
	c.core.setYAxis(v)
	return c
}
func (c *CartesianChartWidget) Gradient(v bool) *CartesianChartWidget {
	c.core.setGradient(v)
	return c
}
func (c *CartesianChartWidget) TooltipCursor(v bool) *CartesianChartWidget {
	c.core.setTooltipCursor(v)
	return c
}

// --- CartesianChartWidget Widget & interaction forwarding ---

func (c *CartesianChartWidget) Replay() { c.core.Replay() }
func (c *CartesianChartWidget) Layout(cs ggui.Constraints, env ggui.Env) ggui.Size {
	return c.core.Layout(cs, env)
}
func (c *CartesianChartWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	if c.core != nil {
		dst.Paint(c.core, r)
	}
}
func (c *CartesianChartWidget) Semantics() (ggui.Role, string)    { return c.core.Semantics() }
func (c *CartesianChartWidget) Describe() ggui.SemanticsNode      { return c.core.Describe() }
func (c *CartesianChartWidget) Act(a ggui.SemanticsAction) bool   { return c.core.Act(a) }
func (c *CartesianChartWidget) ConsumesKey(ev ggui.KeyEvent) bool { return c.core.ConsumesKey(ev) }
func (c *CartesianChartWidget) HandleKey(ev ggui.KeyEvent)        { c.core.HandleKey(ev) }
func (c *CartesianChartWidget) HandlePointer(ev ggui.PointerEvent) bool {
	return c.core.HandlePointer(ev)
}
func (c *CartesianChartWidget) HitID() any       { return c.core.HitID() }
func (c *CartesianChartWidget) HasName() bool    { return c.core.inter.HasName() }
func (c *CartesianChartWidget) SetName(s string) { c.core.inter.SetName(s) }

// --- RadialChartWidget shared fluent setters ---

// Key assigns this control an input identity. Configure it before mount.
func (c *RadialChartWidget) Key(k any) *RadialChartWidget {
	c.core.inter.SetKey(k)
	return c
}

// Name sets the accessible name.
func (c *RadialChartWidget) Name(s string) *RadialChartWidget {
	c.core.inter.SetName(s)
	return c
}

// BindName follows a non-nil accessible-name reader.
func (c *RadialChartWidget) BindName(r ggui.Readable[string]) *RadialChartWidget {
	c.core.inter.BindName(r)
	return c
}

// Data copies input, preventing caller mutation from corrupting geometry caches,
// and detaches any BindData source.
func (c *RadialChartWidget) Data(data []Datum) *RadialChartWidget {
	c.core.setData(data)
	return c
}

// BindData follows a non-nil reactive data source without rebuilding the chart
// widget or replaying its entrance animation. Panics if src is nil or typed-nil.
func (c *RadialChartWidget) BindData(src ggui.Source[[]Datum]) *RadialChartWidget {
	c.core.bindData(src)
	return c
}

func (c *RadialChartWidget) Height(v float64) *RadialChartWidget {
	c.core.setHeight(v)
	return c
}
func (c *RadialChartWidget) Legend(v bool) *RadialChartWidget {
	c.core.setLegend(v)
	return c
}
func (c *RadialChartWidget) Dots(v bool) *RadialChartWidget {
	c.core.setDots(v)
	return c
}
func (c *RadialChartWidget) Labels(v bool) *RadialChartWidget {
	c.core.setLabels(v)
	return c
}
func (c *RadialChartWidget) CategoryColors(v bool) *RadialChartWidget {
	c.core.setCategoryColors(v)
	return c
}
func (c *RadialChartWidget) CornerRadius(v float64) *RadialChartWidget {
	c.core.setCornerRadius(v)
	return c
}
func (c *RadialChartWidget) StrokeWidth(v float64) *RadialChartWidget {
	c.core.setStrokeWidth(v)
	return c
}
func (c *RadialChartWidget) FillOpacity(v float64) *RadialChartWidget {
	c.core.setFillOpacity(v)
	return c
}
func (c *RadialChartWidget) Domain(lo, hi float64) *RadialChartWidget {
	c.core.setDomain(lo, hi)
	return c
}
func (c *RadialChartWidget) Tooltip(v TooltipOptions) *RadialChartWidget {
	c.core.setTooltip(v)
	return c
}
func (c *RadialChartWidget) TickFormatter(fn func(string) string) *RadialChartWidget {
	c.core.tickFormat = fn
	return c
}
func (c *RadialChartWidget) LabelFormatter(fn func(PointContext) string) *RadialChartWidget {
	c.core.labelFormat = fn
	c.core.labels = true
	return c
}
func (c *RadialChartWidget) DotPainter(fn func(*ggui.Canvas, PointContext)) *RadialChartWidget {
	c.core.dotPaint = fn
	c.core.dots = true
	return c
}
func (c *RadialChartWidget) LabelPainter(fn func(*ggui.Canvas, PointContext)) *RadialChartWidget {
	c.core.labelPaint = fn
	c.core.labels = true
	return c
}
func (c *RadialChartWidget) OnSelect(fn func(int, Datum)) *RadialChartWidget {
	c.core.onSelect = fn
	return c
}

// ActiveIndex selects a persistent shape, independent of transient hover.
func (c *RadialChartWidget) ActiveIndex(index int) *RadialChartWidget {
	c.core.setActiveIndex(index)
	return c
}
func (c *RadialChartWidget) DefaultTooltipIndex(i int) *RadialChartWidget {
	c.core.setDefaultTooltipIndex(i)
	return c
}
func (c *RadialChartWidget) Animation(d time.Duration) *RadialChartWidget {
	c.core.setAnimation(d)
	return c
}

// AnimationDelay overrides the entrance delay (400ms for pies, zero otherwise).
func (c *RadialChartWidget) AnimationDelay(d time.Duration) *RadialChartWidget {
	c.core.setAnimationDelay(d)
	return c
}

// --- RadialChartWidget radial-only setters ---

func (c *RadialChartWidget) InnerRadius(fraction float64) *RadialChartWidget {
	c.core.setInnerRadius(fraction)
	return c
}
func (c *RadialChartWidget) OuterRadius(fraction float64) *RadialChartWidget {
	c.core.setOuterRadius(fraction)
	return c
}

// Donut sets the inner hole radius fraction (0..0.95) for pie/donut charts.
func (c *RadialChartWidget) Donut(innerFraction float64) *RadialChartWidget {
	c.core.setInnerRadius(innerFraction)
	return c
}

// StartAngle sets the starting angle (counter-clockwise from three o'clock)
// while preserving the current sweep angle. Construct angles with ggui.Deg or
// ggui.Rad.
func (c *RadialChartWidget) StartAngle(a ggui.Angle) *RadialChartWidget {
	c.core.setStartAngle(a)
	return c
}

// EndAngle sets the ending angle relative to the current start angle (clamped
// to a full ±360° sweep). Construct angles with ggui.Deg or ggui.Rad.
func (c *RadialChartWidget) EndAngle(a ggui.Angle) *RadialChartWidget {
	c.core.setEndAngle(a)
	return c
}

// SweepAngle sets the sweep angle from the current start angle (clamped to
// ±360°). Construct angles with ggui.Deg or ggui.Rad.
func (c *RadialChartWidget) SweepAngle(a ggui.Angle) *RadialChartWidget {
	c.core.setSweepAngle(a)
	return c
}

// Angles sets both start and end angles (counter-clockwise from three o'clock).
// Construct angles with ggui.Deg or ggui.Rad.
func (c *RadialChartWidget) Angles(start, end ggui.Angle) *RadialChartWidget {
	c.core.setAngles(start, end)
	return c
}
func (c *RadialChartWidget) Separators(v bool) *RadialChartWidget {
	c.core.setSeparators(v)
	return c
}
func (c *RadialChartWidget) CenterText(value, label string) *RadialChartWidget {
	c.core.setCenterText(value, label)
	return c
}
func (c *RadialChartWidget) PolarGrid(v PolarGrid) *RadialChartWidget {
	c.core.setPolarGrid(v)
	return c
}

// RadialGrid toggles concentric grid rings on radial and radar charts.
func (c *RadialChartWidget) RadialGrid(v bool) *RadialChartWidget {
	c.core.setGrid(v)
	return c
}

// RadiusAxis toggles numeric ring labels along a radar chart's radius axis.
func (c *RadialChartWidget) RadiusAxis(v bool) *RadialChartWidget {
	c.core.setYAxis(v)
	return c
}

// RadialStacked toggles series stacking along each radial bar arc.
func (c *RadialChartWidget) RadialStacked(v bool) *RadialChartWidget {
	if v {
		c.core.setStack(StackStacked)
	} else {
		c.core.setStack(StackUnstacked)
	}
	return c
}

// TickPainter customizes polar category labels, including icons and multiple lines.
func (c *RadialChartWidget) TickPainter(fn func(*ggui.Canvas, PointContext)) *RadialChartWidget {
	c.core.tickPaint = fn
	return c
}

// ActiveRing draws an additional outer ring around a selected pie sector.
func (c *RadialChartWidget) ActiveRing(v bool) *RadialChartWidget {
	c.core.setActiveRing(v)
	return c
}

// RadialTrack toggles the muted full-circle track behind radial bars.
func (c *RadialChartWidget) RadialTrack(v bool) *RadialChartWidget {
	c.core.setRadialTrack(v)
	return c
}

// InsideLabels places pie labels inside sectors; otherwise labels sit outside.
func (c *RadialChartWidget) InsideLabels(v bool) *RadialChartWidget {
	c.core.setInsideLabels(v)
	return c
}

// --- RadialChartWidget Widget & interaction forwarding ---

func (c *RadialChartWidget) Replay() { c.core.Replay() }
func (c *RadialChartWidget) Layout(cs ggui.Constraints, env ggui.Env) ggui.Size {
	return c.core.Layout(cs, env)
}
func (c *RadialChartWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	if c.core != nil {
		dst.Paint(c.core, r)
	}
}
func (c *RadialChartWidget) Semantics() (ggui.Role, string)    { return c.core.Semantics() }
func (c *RadialChartWidget) Describe() ggui.SemanticsNode      { return c.core.Describe() }
func (c *RadialChartWidget) Act(a ggui.SemanticsAction) bool   { return c.core.Act(a) }
func (c *RadialChartWidget) ConsumesKey(ev ggui.KeyEvent) bool { return c.core.ConsumesKey(ev) }
func (c *RadialChartWidget) HandleKey(ev ggui.KeyEvent)        { c.core.HandleKey(ev) }
func (c *RadialChartWidget) HandlePointer(ev ggui.PointerEvent) bool {
	return c.core.HandlePointer(ev)
}
func (c *RadialChartWidget) HitID() any       { return c.core.HitID() }
func (c *RadialChartWidget) HasName() bool    { return c.core.inter.HasName() }
func (c *RadialChartWidget) SetName(s string) { c.core.inter.SetName(s) }

// --- chartCore internal helpers and setters ---

type chartDataSnapshot struct {
	mat *chartMatrix
	rev uint64
}

func (c *chartCore) resetTextCache() {
	c.textCache = nil
	c.textCachePrev = nil
}

func (c *chartCore) setData(data []Datum) {
	c.dataProp.Set(nil)
	c.dataDerived = nil
	c.dataSnapRev = 0
	c.mat = packMatrix(data, c.config)
	c.revision++
	c.started = time.Time{}
	c.active = -1
	c.selected = -1
	c.resetTextCache()
	c.props.Changed()
}

func (c *chartCore) bindData(src ggui.Source[[]Datum]) {
	property.Require(src, "BindData")
	if property.Bind(&c.props, &c.dataProp, src, "BindData") {
		lastMat := c.mat
		var lastRev uint64
		cfg := c.config
		c.dataSnapRev = 0
		c.dataDerived = reactive.Derived(func() chartDataSnapshot {
			raw := reactive.Get(src)
			if matrixEqual(lastMat, raw, cfg) {
				return chartDataSnapshot{mat: lastMat, rev: lastRev}
			}
			lastMat = packMatrix(raw, cfg)
			lastRev++
			return chartDataSnapshot{mat: lastMat, rev: lastRev}
		})
		c.applySnapshot(reactive.Peek(c.dataDerived))
	}
}

func (c *chartCore) applySnapshot(snap chartDataSnapshot) {
	if snap.rev == c.dataSnapRev {
		return
	}
	c.dataSnapRev = snap.rev
	c.mat = snap.mat
	c.revision++
	c.resetTextCache()
	n := c.dataLen()
	if c.active >= n {
		c.active = -1
	}
	if c.selected >= n {
		c.selected = -1
	}
}

func (c *chartCore) syncBoundData() {
	if c.dataDerived != nil {
		c.applySnapshot(reactive.Get(c.dataDerived))
	} else if c.dataProp.Bound() {
		raw := c.dataProp.Get()
		if !matrixEqual(c.mat, raw, c.config) {
			c.mat = packMatrix(raw, c.config)
			c.revision++
			c.resetTextCache()
			n := c.dataLen()
			if c.active >= n {
				c.active = -1
			}
			if c.selected >= n {
				c.selected = -1
			}
		}
	}
}

func (c *chartCore) setHeight(v float64) {
	defer property.Watch(&c.props, &c.height)()
	defer property.Watch(&c.props, &c.heightSet)()
	c.height = max(0, v)
	c.heightSet = true
}
func (c *chartCore) setCurve(v Curve) {
	defer property.Watch(&c.props, &c.curve)()
	c.curve = v
	c.revision++
}
func (c *chartCore) setStack(v Stack) {
	defer property.Watch(&c.props, &c.stack)()
	c.stack = v
	c.revision++
}
func (c *chartCore) setHorizontal(v bool) {
	defer property.Watch(&c.props, &c.horizontal)()
	c.horizontal = v
	c.revision++
}
func (c *chartCore) setGrid(v bool) {
	defer property.Watch(&c.props, &c.grid)()
	c.grid = v
}
func (c *chartCore) setAxes(x, y bool) {
	defer property.Watch(&c.props, &c.xAxis)()
	defer property.Watch(&c.props, &c.yAxis)()
	c.xAxis = x
	c.yAxis = y
	c.revision++
}
func (c *chartCore) setXAxis(v bool) {
	defer property.Watch(&c.props, &c.xAxis)()
	c.xAxis = v
	c.revision++
}
func (c *chartCore) setYAxis(v bool) {
	defer property.Watch(&c.props, &c.yAxis)()
	c.yAxis = v
	c.revision++
}
func (c *chartCore) setLegend(v bool) {
	defer property.Watch(&c.props, &c.legend)()
	c.legend = v
	c.revision++
}
func (c *chartCore) setDots(v bool) {
	defer property.Watch(&c.props, &c.dots)()
	c.dots = v
}
func (c *chartCore) setLabels(v bool) {
	defer property.Watch(&c.props, &c.labels)()
	c.labels = v
}
func (c *chartCore) setGradient(v bool) {
	defer property.Watch(&c.props, &c.gradient)()
	c.gradient = v
}
func (c *chartCore) setCategoryColors(v bool) {
	defer property.Watch(&c.props, &c.categoryColors)()
	c.categoryColors = v
}
func (c *chartCore) setSeparators(v bool) {
	defer property.Watch(&c.props, &c.separators)()
	c.separators = v
}
func (c *chartCore) setInnerRadius(fraction float64) {
	defer property.Watch(&c.props, &c.inner)()
	c.inner = clamp(fraction, 0, .95)
}
func (c *chartCore) setOuterRadius(fraction float64) {
	defer property.Watch(&c.props, &c.outer)()
	c.outer = clamp(fraction, .05, 1)
}
func (c *chartCore) setAngles(start, end ggui.Angle) {
	defer property.Watch(&c.props, &c.endAngle)()
	defer property.Watch(&c.props, &c.startAngle)()
	s, e := start.Degrees(), end.Degrees()
	if finite(s) && finite(e) {
		c.startAngle = start
		c.endAngle = ggui.Deg(s + clamp(e-s, -360, 360))
	}
}
func (c *chartCore) setStartAngle(start ggui.Angle) {
	defer property.Watch(&c.props, &c.endAngle)()
	defer property.Watch(&c.props, &c.startAngle)()
	s := start.Degrees()
	if finite(s) {
		sweep := c.endAngle.Degrees() - c.startAngle.Degrees()
		c.startAngle = start
		c.endAngle = ggui.Deg(s + clamp(sweep, -360, 360))
	}
}
func (c *chartCore) setEndAngle(end ggui.Angle) {
	defer property.Watch(&c.props, &c.endAngle)()
	e := end.Degrees()
	if finite(e) {
		s := c.startAngle.Degrees()
		c.endAngle = ggui.Deg(s + clamp(e-s, -360, 360))
	}
}
func (c *chartCore) setSweepAngle(sweep ggui.Angle) {
	defer property.Watch(&c.props, &c.endAngle)()
	sw := sweep.Degrees()
	if finite(sw) {
		c.endAngle = ggui.Deg(c.startAngle.Degrees() + clamp(sw, -360, 360))
	}
}
func (c *chartCore) setCornerRadius(v float64) {
	defer property.Watch(&c.props, &c.corner)()
	c.corner = max(0, v)
}
func (c *chartCore) setStrokeWidth(v float64) {
	defer property.Watch(&c.props, &c.stroke)()
	c.stroke = max(0, v)
}
func (c *chartCore) setFillOpacity(v float64) {
	defer property.Watch(&c.props, &c.opacity)()
	c.opacity = clamp(v, 0, 1)
}
func (c *chartCore) setDomain(lo, hi float64) {
	defer property.Watch(&c.props, &c.domainMax)()
	defer property.Watch(&c.props, &c.domainMin)()
	defer property.Watch(&c.props, &c.domainSet)()
	c.domainSet = finite(lo) && finite(hi) && hi > lo
	c.domainMin = lo
	c.domainMax = hi
	c.revision++
}
func (c *chartCore) setCenterText(value, label string) {
	defer property.Watch(&c.props, &c.centerLabel)()
	defer property.Watch(&c.props, &c.centerValue)()
	c.centerValue = value
	c.centerLabel = label
}
func (c *chartCore) setPolarGrid(v PolarGrid) {
	defer property.Watch(&c.props, &c.polarGrid)()
	c.polarGrid = v
}
func (c *chartCore) setTooltip(v TooltipOptions) {
	c.clearCustomTooltip()
	defer property.Watch(&c.props, &c.tooltip)()
	c.tooltip = v
}
func (c *chartCore) setTooltipCursor(v bool) {
	defer property.Watch(&c.props, &c.tooltipCursor)()
	c.tooltipCursor = v
}
func (c *chartCore) setActiveIndex(index int) {
	defer property.Watch(&c.props, &c.selected)()
	c.selected = index
}
func (c *chartCore) setAnimation(d time.Duration) {
	defer property.Watch(&c.props, &c.duration)()
	c.duration = max(0, d)
}
func (c *chartCore) setAnimationDelay(d time.Duration) {
	defer property.Watch(&c.props, &c.delay)()
	c.delay = max(0, d)
}
func (c *chartCore) setActiveRing(v bool) {
	defer property.Watch(&c.props, &c.activeRing)()
	c.activeRing = v
}
func (c *chartCore) setRadialTrack(v bool) {
	defer property.Watch(&c.props, &c.radialTrack)()
	c.radialTrack = v
}
func (c *chartCore) setInsideLabels(v bool) {
	defer property.Watch(&c.props, &c.labelInside)()
	c.labelInside = v
}
func (c *chartCore) setDefaultTooltipIndex(i int) {
	defer property.Watch(&c.props, &c.active)()
	c.active = i
}

// Replay restarts the entrance without rebuilding or copying the data.
func (c *chartCore) Replay() {
	c.started = time.Time{}
	ggui.Invalidate(c.env)
}
func (c *chartCore) Layout(cs ggui.Constraints, env ggui.Env) ggui.Size {
	defer c.props.Layout().EndLayout()
	c.syncBoundData()
	c.env = env
	c.words = ui.StringsOf(env)
	c.theme = themeOf(env)
	c.reduced = env.ReducedMotion()
	themeID := c.theme.ID()
	if c.gridLine == nil || c.gridLineTheme != c.theme || c.gridLineThemeID != themeID {
		c.gridLineTheme = c.theme
		c.gridLineThemeID = themeID
		c.gridLine = fade(c.theme.Border, .5) // shadcn strokes the grid at border/50
	}
	c.syncTextEnv(env, c.theme, themeID)
	h := c.height
	if !c.heightSet && cs.MinH > 0 && cs.MaxH < ggui.Unbounded {
		h = cs.MaxH
	}
	return cs.Constrain(ggui.Sz(bounded(cs.MaxW, 400), h))
}

func (c *chartCore) syncTextEnv(env ggui.Env, th *theme.Theme, themeID uint64) {
	ts := env.Text()
	key := chartTextEnvKey{
		theme:      th,
		themeID:    themeID,
		font:       ts.Font,
		size:       ts.Size,
		lineHeight: ts.LineHeight,
		weight:     ts.Weight,
		tracking:   ts.Tracking,
		italic:     ts.Italic,
		fontGen:    ggui.InternalFontGeneration(widgetseal.Token{}),
		scale:      ggui.CurrentScale(),
		textScale:  env.TextScale(),
		dir:        env.Direction(),
		lang:       env.Language(),
	}
	if !c.textEnvValid || c.textEnv != key {
		c.textEnv = key
		c.textEnvValid = true
		c.textLayout++ // cached labels re-measure under env as they are next used
	}
}
func finite(v float64) bool               { return !math.IsNaN(v) && !math.IsInf(v, 0) }
func (c *chartCore) dataLen() int         { return c.mat.len() }
func (c *chartCore) labelAt(i int) string { return c.mat.labelAt(i) }
func (c *chartCore) iconAt(i int) icons.Role {
	return c.mat.iconAt(i)
}
func (c *chartCore) datumAt(i int) Datum { return c.mat.datumAt(i, c.config) }
func (c *chartCore) value(i, j int) (float64, bool) {
	return c.mat.value(i, j)
}
func (c *chartCore) themeOrDefault() *theme.Theme {
	return themeOrDefault(c.theme)
}
func (c *chartCore) seriesColor(j int) color.Color {
	s := c.config[j]
	if s.ThemeColor != nil {
		if col := s.ThemeColor(c.themeOrDefault()); col != nil {
			return col
		}
	}
	index := j
	if s.UseColorIndex || s.ColorIndex != 0 {
		index = s.ColorIndex
	}
	return controlkit.ColorOr(s.Color, c.chartToken(index))
}

// chartToken picks the 0-based i'th palette token, wrapping cleanly for any
// index (including negative values), and falls back to Primary when unset.
func (c *chartCore) chartToken(i int) color.Color {
	t := c.themeOrDefault()
	n := len(t.Chart)
	idx := ((i % n) + n) % n
	return controlkit.ColorOr(t.Chart[idx], t.Primary)
}
func (c *chartCore) pointColor(i, j int) color.Color {
	if ov, ok := c.mat.overrideAt(i); ok {
		if ov.color != nil {
			return ov.color
		}
		if ov.useColorIndex || ov.colorIndex != 0 {
			return c.chartToken(ov.colorIndex)
		}
	}
	if c.categoryColors {
		return c.chartToken(i)
	}
	return c.seriesColor(j)
}
func (c *chartCore) seriesOpacity(j int) float64 {
	if c.config[j].FillOpacity != nil {
		return clamp(*c.config[j].FillOpacity, 0, 1)
	}
	return c.opacity
}
func (c *chartCore) formatValue(i, j int, v float64) string {
	if c.tooltip.FormatValue != nil {
		return c.tooltip.FormatValue(v, c.config[j], c.datumAt(i))
	}
	return chartNumber(v)
}
func seriesLabel(s Series) string {
	if s.Label != "" {
		return s.Label
	}
	return s.Key
}
func (c *chartCore) HitID() any { return c.inter.HitID() }

func (c *chartCore) Adopt(prev any) {
	if p, ok := prev.(*chartCore); ok {
		c.inter.Adopt(&p.inter)
		return
	}
	c.inter.Adopt(prev)
}

func (c *chartCore) name() string {
	return pick(c.inter.SemanticName() != "", c.inter.SemanticName(), c.words.OrDefault().ChartName)
}

// Semantics implements ggui.Semantic, including the built-in fallback name.
func (c *chartCore) Semantics() (ggui.Role, string) { return c.inter.Role, c.name() }

func (c *chartCore) Describe() ggui.SemanticsNode {
	i := c.active
	if i < 0 {
		i = c.selected
	}
	n := c.dataLen()
	var val string
	if i >= 0 && i < n {
		var b strings.Builder
		b.WriteString(c.tooltipLabel(i))
		for j, s := range c.config {
			if v, ok := c.value(i, j); ok {
				b.WriteString(", ")
				b.WriteString(seriesLabel(s))
				b.WriteString(": ")
				b.WriteString(c.formatValue(i, j, v))
			}
		}
		val = b.String()
	}
	return ggui.SemanticsNode{Role: ggui.RoleGroup, Name: c.name(), Value: val, Description: c.words.OrDefault().ChartHelp, Min: 0, Max: float64(max(0, n-1)), Now: float64(max(0, i)), Actions: ggui.ActionFocus | ggui.ActionIncrement | ggui.ActionDecrement | ggui.ActionSetValue}
}

// Act lets assistive technologies explore chart categories without a pointer.
func (c *chartCore) Act(a ggui.SemanticsAction) bool {
	n := c.dataLen()
	if n == 0 {
		return false
	}
	switch a.Kind {
	case ggui.ActionIncrement:
		c.active = controlkit.StepIndex(c.active, 1, n, nil)
	case ggui.ActionDecrement:
		c.active = controlkit.StepIndex(c.active, -1, n, nil)
	case ggui.ActionSetValue:
		if !finite(a.Num) {
			return false
		}
		c.active = int(clamp(a.Num, 0, float64(n-1)))
	default:
		return false
	}
	return true
}
func (c *chartCore) ConsumesKey(ev ggui.KeyEvent) bool {
	switch ev.Key {
	case ggui.KeyArrowLeft, ggui.KeyArrowRight, ggui.KeyArrowUp, ggui.KeyArrowDown, ggui.KeyHome, ggui.KeyEnd, ggui.KeyEscape, ggui.KeyEnter:
		return ev.Kind == ggui.KeyPress
	}
	return false
}
func (c *chartCore) HandleKey(ev ggui.KeyEvent) {
	c.inter.Keyboard(ev, nil)
	n := c.dataLen()
	if ev.Kind != ggui.KeyPress || n == 0 {
		return
	}
	switch ev.Key {
	case ggui.KeyArrowLeft, ggui.KeyArrowDown:
		c.active = controlkit.StepIndex(c.active, -1, n, nil)
	case ggui.KeyArrowRight, ggui.KeyArrowUp:
		c.active = controlkit.StepIndex(c.active, 1, n, nil)
	case ggui.KeyHome:
		c.active = 0
	case ggui.KeyEnd:
		c.active = n - 1
	case ggui.KeyEscape:
		c.active = -1
	case ggui.KeyEnter:
		c.selectActive()
	}
}
func (c *chartCore) selectActive() {
	if c.active >= 0 && c.active < c.dataLen() {
		c.selected = c.active
		if c.onSelect != nil {
			c.onSelect(c.active, c.datumAt(c.active))
		}
	}
}
func (c *chartCore) HandlePointer(ev ggui.PointerEvent) bool {
	if ev.Kind == ggui.PointerScroll {
		return false
	}
	hovered, active := c.inter.Hovered, c.active
	c.inter.Pointer(ev, nil)
	switch ev.Kind {
	case ggui.PointerEnter, ggui.PointerMove, ggui.PointerDown:
		if c.pointer.Moved(ev.Pos) || ev.Kind == ggui.PointerDown {
			index := c.hitIndex(ev.Pos)
			if index >= 0 || !c.inter.Focused {
				c.active = index
			}
		}
	case ggui.PointerExit:
		if !c.inter.Focused {
			c.active = -1
		}
	case ggui.PointerTap:
		if ev.Button != ggui.MouseButtonLeft {
			return false
		}
		c.active = c.hitIndex(ev.Pos)
		c.selectActive()
	}
	if ev.Kind == ggui.PointerMove && hovered && c.active == active {
		// A tooltip following the pointer is painted again as a reader of
		// it; the chart is otherwise the same for a move that hovers what
		// it hovered.
		ggui.NoRepaint()
	}
	return true
}
func (c *chartCore) progress() float64 {
	if c.reduced || c.duration <= 0 {
		return 1
	}
	now := ggui.FrameTime()
	if c.started.IsZero() {
		c.started = now
	}
	elapsed := now.Sub(c.started)
	if elapsed < c.delay {
		ggui.WakeAt(c.started.Add(c.delay))
		return 0
	}
	t := clamp(float64(elapsed-c.delay)/float64(c.duration), 0, 1)
	if t < 1 {
		ggui.Now() // still entering, so ask for the next frame
	}
	if t == 0 || t == 1 {
		return t
	}
	// Recharts' ease timing: cubic-bezier(.25,.1,.25,1).
	lo, hi := 0., 1.
	for range 12 {
		u := (lo + hi) / 2
		x := 3*(1-u)*(1-u)*u*.25 + 3*(1-u)*u*u*.25 + u*u*u
		if x < t {
			lo = u
		} else {
			hi = u
		}
	}
	u := (lo + hi) / 2
	return 3*(1-u)*(1-u)*u*.1 + 3*(1-u)*u*u + u*u*u
}
