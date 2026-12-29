package chart

import (
	"fmt"
	"image/color"
	"math"
	"strconv"

	"github.com/ironpark/ggui"
	"github.com/ironpark/ggui/internal/widgetseal"
	"github.com/ironpark/ggui/property"
	"github.com/ironpark/ggui/ui/theme"
)

// HeatmapRow describes one row of a 2D heatmap grid.
type HeatmapRow struct {
	Label  string
	Values []float64
	// Color sets the row's high-intensity hue. When nil, the row falls back
	// to Theme.Chart[rowIndex] (or Theme.Primary).
	Color color.Color
}

// HeatmapSelection describes a selected heatmap cell.
type HeatmapSelection struct {
	Row    int
	Col    int
	Series string
	Label  string
	Value  float64
}

type heatmapCellHit struct {
	row, col int
	val      float64
	series   string
	label    string
	rect     ggui.Rect
}

// HeatmapWidget renders a 2D matrix of numeric values as a rounded cell grid
// colored by intensity, with optional row/column labels, hover/selection, and
// accessibility semantics. Build one with Heatmap.
type HeatmapWidget struct {
	widgetseal.Impl
	props       property.Owner
	inter       ggui.Interactive
	disabled    property.Value[bool]
	rows        []HeatmapRow
	labels      []string
	name        string
	emptyText   string
	interactive bool
	onSelect    func(HeatmapSelection)
	sel         *[2]int
	selRow      int
	selCol      int
	height      float64

	env         ggui.Env
	theme       *theme.Theme
	font        *ggui.Font
	rect        ggui.Rect
	cells       []heatmapCellHit
	colBg       color.Color
	colSurface2 color.Color
	colBorder   color.Color
	colFg       color.Color
	colMuted    color.Color
	colAccent   color.Color
	rowTones    []color.Color
}

// Heatmap creates a 2D heatmap chart widget from rows and optional column labels.
func Heatmap(rows []HeatmapRow, labels []string) *HeatmapWidget {
	h := &HeatmapWidget{
		rows:      rows,
		labels:    labels,
		emptyText: "No data.",
		selRow:    -1,
		selCol:    -1,
		height:    160,
	}
	h.inter.Role = ggui.RoleGroup
	return h
}

// Key sets a stable widget identity key so selection/hover state persists across rebuilds.
func (h *HeatmapWidget) Key(k any) *HeatmapWidget { h.inter.SetKey(k); return h }

// HitID implements ggui.Identified.
func (h *HeatmapWidget) HitID() any { return h.inter.HitID() }

// Semantics implements ggui.Semantic.
func (h *HeatmapWidget) Semantics() (ggui.Role, string) { return h.inter.Semantics() }

// Disabled marks the heatmap inert and non-interactive.
func (h *HeatmapWidget) Disabled(on bool) *HeatmapWidget {
	property.Set(&h.props, &h.disabled, on)
	return h
}

// BindDisabled follows r for Disabled.
func (h *HeatmapWidget) BindDisabled(r ggui.Readable[bool]) *HeatmapWidget {
	property.Bind(&h.props, &h.disabled, r, "BindDisabled")
	return h
}

// Name sets the accessible group name.
func (h *HeatmapWidget) Name(s string) *HeatmapWidget { h.name = s; h.inter.SetName(s); return h }

// EmptyText sets the message shown when rows or columns are empty.
func (h *HeatmapWidget) EmptyText(s string) *HeatmapWidget { h.emptyText = s; return h }

// Height sets the fallback height used when laid out with unbounded MaxH.
func (h *HeatmapWidget) Height(px float64) *HeatmapWidget {
	if px > 0 {
		h.height = px
	}
	return h
}

// Selectable enables pointer selection on heatmap cells.
func (h *HeatmapWidget) Selectable(on bool) *HeatmapWidget { h.interactive = on; return h }

// Selected sets the initial selected (row, col) cell; pass negative indices for none.
func (h *HeatmapWidget) Selected(row, col int) *HeatmapWidget {
	h.selRow, h.selCol = row, col
	return h
}

// SelectionState binds selection persistence to an external [2]int pair so
// selection survives rebuilds.
func (h *HeatmapWidget) SelectionState(sel *[2]int) *HeatmapWidget {
	h.sel = sel
	if sel != nil {
		h.selRow, h.selCol = sel[0], sel[1]
	}
	return h
}

// OnSelect registers a callback invoked when an interactive cell is clicked.
func (h *HeatmapWidget) OnSelect(fn func(HeatmapSelection)) *HeatmapWidget {
	h.onSelect = fn
	if fn != nil {
		h.interactive = true
	}
	return h
}

// RowColors returns the resolved high-intensity colors for each row from the
// last Layout pass.
func (h *HeatmapWidget) RowColors() []color.Color { return h.rowTones }

// Layout implements ggui.Widget.
func (h *HeatmapWidget) Layout(c ggui.Constraints, env ggui.Env) ggui.Size {
	defer h.props.Layout().EndLayout()
	h.inter.SetInert(h.disabled.Get())
	h.inter.Sync()
	h.env = env
	h.theme = theme.From(env)
	h.font = env.ResolveText(ggui.TextStyle{Size: 11}).Font
	h.colBg = h.theme.Card
	h.colSurface2 = h.theme.Muted
	h.colBorder = h.theme.Border
	h.colFg = h.theme.Fg
	h.colMuted = h.theme.MutedFg
	h.colAccent = h.theme.Primary
	h.rowTones = h.rowTones[:0]
	for i, row := range h.rows {
		var col color.Color
		if row.Color != nil {
			col = ggui.ResolveColor(row.Color, env)
		}
		if col == nil && len(h.theme.Chart) > 0 {
			col = h.theme.Chart[i%len(h.theme.Chart)]
		}
		if col == nil {
			col = h.colAccent
		}
		h.rowTones = append(h.rowTones, col)
	}

	w := c.MaxW
	if math.IsInf(w, 1) || w <= 0 {
		w = 400
	}
	ht := c.MaxH
	if math.IsInf(ht, 1) || ht <= 0 {
		ht = h.height
	}
	return c.Constrain(ggui.Sz(w, ht))
}

// Describe implements ggui.SemanticDescriber.
func (h *HeatmapWidget) Describe() ggui.SemanticsNode {
	return ggui.SemanticsNode{
		Role:     ggui.RoleGroup,
		Name:     h.name,
		Disabled: h.inter.IsInert(),
		Actions:  ggui.ActionFocus,
	}
}

// HandleKey implements ggui.KeyHandler.
func (h *HeatmapWidget) HandleKey(ev ggui.KeyEvent) {
	h.inter.Keyboard(ev, nil)
}

// Adopt implements ggui.Adopter.
func (h *HeatmapWidget) Adopt(prev any) {
	h.inter.Adopt(prev)
	if q, ok := prev.(*HeatmapWidget); ok {
		h.rect = q.rect
		h.cells = q.cells
		if h.sel == nil {
			h.sel = q.sel
		}
		if h.sel != nil && h.sel[0] >= 0 && h.sel[1] >= 0 {
			h.selRow = h.sel[0]
			h.selCol = h.sel[1]
		} else if h.selRow < 0 && h.selCol < 0 {
			h.selRow = q.selRow
			h.selCol = q.selCol
		}
	}
}

// Paint implements ggui.Widget.
func (h *HeatmapWidget) Paint(dst *ggui.Canvas, r ggui.Rect) {
	h.rect = r
	h.cells = h.cells[:0]

	dst.DescribeNode(r, h, func(dst *ggui.Canvas) {
		cursor := ggui.CursorShapeDefault
		if h.interactive {
			cursor = ggui.CursorShapePointer
		}
		h.inter.Hit(dst, r, h, cursor)
		dst.FillRoundRect(r, 8, h.colBg)

		rows := len(h.rows)
		cols := len(h.labels)
		for _, row := range h.rows {
			cols = max(cols, len(row.Values))
		}
		if rows == 0 || cols == 0 {
			if h.emptyText != "" {
				leafRect := r
				if h.font != nil {
					tw := dst.TextWidth(h.emptyText, h.font, 12)
					lx := r.Origin.X + (r.Size.W-tw)/2
					ly := r.Origin.Y + r.Size.H/2 - 7
					dst.DrawText(h.emptyText, h.font, 12, ggui.Pt(lx, ly), h.colMuted)
					leafRect = ggui.Rct(ggui.Pt(lx, ly), ggui.Sz(tw, 16))
				}
				dst.Leaf(leafRect, ggui.SemanticsNode{Role: ggui.RoleText, Name: h.emptyText})
			}
			dst.StrokeRoundRect(r, 8, 1, h.colBorder)
			return
		}

		minVal, maxVal := math.Inf(1), math.Inf(-1)
		for _, row := range h.rows {
			for _, v := range row.Values {
				if math.IsNaN(v) || math.IsInf(v, 0) {
					continue
				}
				minVal = min(minVal, v)
				maxVal = max(maxVal, v)
			}
		}
		if math.IsInf(minVal, 1) || math.IsInf(maxVal, -1) {
			minVal, maxVal = 0, 1
		}
		span := maxVal - minVal
		if span <= 0 {
			span = 1
		}

		hasRowLabels := false
		for _, row := range h.rows {
			if row.Label != "" {
				hasRowLabels = true
				break
			}
		}
		hasColLabels := len(h.labels) > 0

		rowLabelW := 0.0
		if hasRowLabels {
			rowLabelW = min(76.0, r.Size.W*0.24)
		}
		colLabelH := 0.0
		if hasColLabels {
			colLabelH = 20.0
		}
		const pad = 8.0
		gridX := r.Origin.X + pad + rowLabelW
		gridY := r.Origin.Y + pad + colLabelH
		gridW := max(r.Size.W-pad*2-rowLabelW, 24)
		gridH := max(r.Size.H-pad*2-colLabelH, 24)
		cellGap := 3.0
		cellW := max((gridW-cellGap*float64(cols-1))/float64(cols), 6)
		cellH := max((gridH-cellGap*float64(rows-1))/float64(rows), 6)

		dst.ClipRoundRect(r, 8, func(dst *ggui.Canvas) {
			if hasColLabels && h.font != nil {
				for c := range cols {
					lbl := strconv.Itoa(c + 1)
					if c < len(h.labels) {
						lbl = h.labels[c]
					}
					cx := gridX + float64(c)*(cellW+cellGap)
					if cx+cellW <= r.Origin.X || cx >= r.Origin.X+r.Size.W {
						continue
					}
					fitted := dst.FitText(lbl, h.font, 10, cellW)
					tw := dst.TextWidth(fitted, h.font, 10)
					dst.DrawText(fitted, h.font, 10, ggui.Pt(cx+(cellW-tw)/2, r.Origin.Y+pad), h.colMuted)
				}
			}

			for rowIdx, row := range h.rows {
				ry := gridY + float64(rowIdx)*(cellH+cellGap)
				if ry+cellH <= r.Origin.Y || ry >= r.Origin.Y+r.Size.H {
					continue
				}
				if hasRowLabels && row.Label != "" && h.font != nil {
					fitted := dst.FitText(row.Label, h.font, 10.5, max(rowLabelW-6, 12))
					dst.DrawText(fitted, h.font, 10.5, ggui.Pt(r.Origin.X+pad, ry+(cellH-12)/2), h.colMuted)
				}
				rowTone := h.colAccent
				if rowIdx < len(h.rowTones) {
					rowTone = h.rowTones[rowIdx]
				}
				vals := row.Values
				for colIdx := range cols {
					cx := gridX + float64(colIdx)*(cellW+cellGap)
					rawRect := ggui.Rct(ggui.Pt(cx, ry), ggui.Sz(cellW, cellH))
					cellRect := rawRect.Intersect(r)
					if cellRect.Empty() {
						continue
					}
					cLabel := strconv.Itoa(colIdx + 1)
					if colIdx < len(h.labels) {
						cLabel = h.labels[colIdx]
					}
					if colIdx >= len(vals) || math.IsNaN(vals[colIdx]) || math.IsInf(vals[colIdx], 0) {
						dst.FillRoundRect(rawRect, 4, theme.Fade(h.colSurface2, 0.35))
						continue
					}
					val := vals[colIdx]
					norm := max(0, min(1, 0.18+0.82*((val-minVal)/span)))
					col := theme.Mix(h.colSurface2, rowTone, norm)
					dst.FillRoundRect(rawRect, 4, col)
					if rowIdx == h.selRow && colIdx == h.selCol {
						dst.StrokeRoundRect(rawRect, 4, 1.5, h.colFg)
					}
					if cellW >= 28 && cellH >= 18 && h.font != nil {
						txt := fmt.Sprintf("%.0f", val)
						if math.Abs(val-math.Round(val)) > 0.05 {
							txt = fmt.Sprintf("%.1f", val)
						}
						tw := dst.TextWidth(txt, h.font, 10)
						dst.DrawText(txt, h.font, 10, ggui.Pt(cx+(cellW-tw)/2, ry+(cellH-12)/2), h.colFg)
					}
					h.cells = append(h.cells, heatmapCellHit{
						row:    rowIdx,
						col:    colIdx,
						val:    val,
						series: row.Label,
						label:  cLabel,
						rect:   cellRect,
					})
					dst.Leaf(cellRect, ggui.SemanticsNode{
						Role:     ggui.RoleCell,
						Name:     fmt.Sprintf("%s %s: %g", row.Label, cLabel, val),
						Selected: rowIdx == h.selRow && colIdx == h.selCol,
						Disabled: h.inter.IsInert() || !h.interactive,
					})
				}
			}
		})
		dst.StrokeRoundRect(r, 8, 1, h.colBorder)
	})
}

// HandlePointer implements ggui.PointerHandler.
func (h *HeatmapWidget) HandlePointer(ev ggui.PointerEvent) bool {
	if h.inter.IsInert() || !h.interactive {
		return false
	}
	if !h.rect.Contains(ev.Pos) {
		if ev.Kind == ggui.PointerExit {
			return h.inter.Pointer(ev, nil)
		}
		return false
	}
	if ev.Kind == ggui.PointerUp && ev.Button == ggui.MouseButtonLeft {
		for _, cell := range h.cells {
			if cell.rect.Contains(ev.Pos) {
				h.selRow = cell.row
				h.selCol = cell.col
				if h.sel != nil {
					h.sel[0] = cell.row
					h.sel[1] = cell.col
				}
				if h.onSelect != nil {
					h.onSelect(HeatmapSelection{
						Row:    cell.row,
						Col:    cell.col,
						Series: cell.series,
						Label:  cell.label,
						Value:  cell.val,
					})
				}
				ggui.Invalidate(h.env)
				return true
			}
		}
	}
	return h.inter.Pointer(ev, nil)
}
