package chart

import (
	"image/color"
	"math"

	"github.com/ironpark/ggui/property"
	"github.com/ironpark/ggui/ui/icons"
)

type datumOverride struct {
	color         color.Color
	icon          icons.Role
	colorIndex    int
	useColorIndex bool
}

// chartMatrix stores chart data in a flat, pointer-free series-major SoA layout
// (values[j*n+i] + packed validBits) with sparse overrides for optional per-datum
// appearance and cached per-series positive totals.
//
// In the common case (finite values for configured series, no per-datum overrides),
// ingest allocates only 3-4 flat buffers instead of N map[string]float64 objects,
// and hot-path lookups require a single slice index + bit test with zero map hashing.
type chartMatrix struct {
	n         int
	nSeries   int
	values    []float64 // len == nSeries * n, series-major: values[j*n + i] (pointer-free)
	validBits []uint64  // bit (j*n + i) == 1 iff key is present and finite (pointer-free)
	posTotals []float64 // len == nSeries: cached sum of finite positive values per series

	labels    []string                   // nil when all datum labels are ""
	overrides map[int]datumOverride      // nil when no datum overrides Color/Icon/ColorIndex
	extra     map[int]map[string]float64 // nil when all keys are finite & present in config
}

func configHasDupKeys(config Config) bool {
	for j := range config {
		kj := config[j].Key
		for k := j + 1; k < len(config); k++ {
			if config[k].Key == kj {
				return true
			}
		}
	}
	return false
}

func firstSeriesKey(config Config, j int, key string) bool {
	for k := range j {
		if config[k].Key == key {
			return false
		}
	}
	return true
}

func packMatrix(data []Datum, config Config) *chartMatrix {
	n := len(data)
	nSeries := len(config)
	m := &chartMatrix{
		n:       n,
		nSeries: nSeries,
	}
	if n == 0 {
		return m
	}
	totalCells := nSeries * n
	if totalCells > 0 {
		m.values = make([]float64, totalCells)
		m.validBits = make([]uint64, (totalCells+63)>>6)
		m.posTotals = make([]float64, nSeries)
	}
	hasDupKeys := configHasDupKeys(config)

	for i := range n {
		d := data[i]
		if d.Label != "" {
			if m.labels == nil {
				m.labels = make([]string, n)
			}
			m.labels[i] = d.Label
		}
		if d.Color != nil || d.Icon != "" || d.ColorIndex != 0 || d.UseColorIndex {
			if m.overrides == nil {
				m.overrides = make(map[int]datumOverride)
			}
			m.overrides[i] = datumOverride{
				color:         d.Color,
				icon:          d.Icon,
				colorIndex:    d.ColorIndex,
				useColorIndex: d.UseColorIndex,
			}
		}
		vals := d.Values
		if len(vals) == 0 {
			continue
		}
		matched := 0
		for j := range nSeries {
			key := config[j].Key
			v, ok := vals[key]
			if !ok {
				continue
			}
			matched++
			if finite(v) {
				idx := j*n + i
				m.values[idx] = v
				m.validBits[idx>>6] |= 1 << (uint(idx) & 63)
				if v > 0 {
					m.posTotals[j] += v
				}
			} else {
				if m.extra == nil {
					m.extra = make(map[int]map[string]float64)
				}
				em := m.extra[i]
				if em == nil {
					em = make(map[string]float64, 1)
					m.extra[i] = em
				}
				em[key] = v
			}
		}
		if hasDupKeys || matched != len(vals) {
			for k, v := range vals {
				inCfg := false
				for j := range nSeries {
					if config[j].Key == k {
						inCfg = true
						break
					}
				}
				if !inCfg {
					if m.extra == nil {
						m.extra = make(map[int]map[string]float64)
					}
					em := m.extra[i]
					if em == nil {
						em = make(map[string]float64, 1)
						m.extra[i] = em
					}
					em[k] = v
				}
			}
		}
	}
	return m
}

func (m *chartMatrix) len() int {
	if m == nil {
		return 0
	}
	return m.n
}

func (m *chartMatrix) value(i, j int) (float64, bool) {
	if m == nil || i < 0 || i >= m.n || j < 0 || j >= m.nSeries {
		return 0, false
	}
	idx := j*m.n + i
	if m.validBits[idx>>6]&(1<<(uint(idx)&63)) == 0 {
		return 0, false
	}
	return m.values[idx], true
}

func (m *chartMatrix) positiveTotal(j int) float64 {
	if m == nil || j < 0 || j >= len(m.posTotals) {
		return 0
	}
	return m.posTotals[j]
}

func (m *chartMatrix) labelAt(i int) string {
	if m == nil || m.labels == nil || i < 0 || i >= m.n {
		return ""
	}
	return m.labels[i]
}

func (m *chartMatrix) iconAt(i int) icons.Role {
	if m == nil || m.overrides == nil {
		return ""
	}
	return m.overrides[i].icon
}

func (m *chartMatrix) overrideAt(i int) (datumOverride, bool) {
	if m == nil || m.overrides == nil {
		return datumOverride{}, false
	}
	ov, ok := m.overrides[i]
	return ov, ok
}

// datumAt reconstructs a full Datum snapshot on demand for external callbacks
// (OnSelect, custom tooltips, FormatName, FormatValue, DotPainter, LabelPainter,
// LabelFormatter, TickPainter).
func (m *chartMatrix) datumAt(i int, config Config) Datum {
	if m == nil || i < 0 || i >= m.n {
		return Datum{}
	}
	var d Datum
	if m.labels != nil {
		d.Label = m.labels[i]
	}
	if m.overrides != nil {
		if ov, ok := m.overrides[i]; ok {
			d.Color = ov.color
			d.Icon = ov.icon
			d.ColorIndex = ov.colorIndex
			d.UseColorIndex = ov.useColorIndex
		}
	}
	var extra map[string]float64
	if m.extra != nil {
		extra = m.extra[i]
	}
	vals := make(map[string]float64, m.nSeries+len(extra))
	for j := range m.nSeries {
		idx := j*m.n + i
		if m.validBits[idx>>6]&(1<<(uint(idx)&63)) != 0 {
			vals[config[j].Key] = m.values[idx]
		}
	}
	for k, v := range extra {
		vals[k] = v
	}
	d.Values = vals
	return d
}

// matrixEqual reports whether raw represents the exact same dataset as m under config.
func matrixEqual(m *chartMatrix, raw []Datum, config Config) bool {
	if m == nil {
		return len(raw) == 0
	}
	if m.n != len(raw) || m.nSeries != len(config) {
		return false
	}
	n := m.n
	nSeries := m.nSeries
	hasDupKeys := configHasDupKeys(config)

	for i := range n {
		d := raw[i]
		var ml string
		if m.labels != nil {
			ml = m.labels[i]
		}
		if ml != d.Label {
			return false
		}
		var ov datumOverride
		if m.overrides != nil {
			ov = m.overrides[i]
		}
		if ov.colorIndex != d.ColorIndex || ov.useColorIndex != d.UseColorIndex || ov.icon != d.Icon {
			return false
		}
		if !property.Equal(ov.color, d.Color) {
			return false
		}
		var em map[string]float64
		if m.extra != nil {
			em = m.extra[i]
		}
		expectedKeys := len(em)
		for j := range nSeries {
			key := config[j].Key
			idx := j*n + i
			if m.validBits[idx>>6]&(1<<(uint(idx)&63)) != 0 {
				rv, ok := d.Values[key]
				if !ok || rv != m.values[idx] {
					return false
				}
				if !hasDupKeys || firstSeriesKey(config, j, key) {
					expectedKeys++
				}
			} else {
				if ev, inExtra := em[key]; inExtra {
					rv, ok := d.Values[key]
					if !ok {
						return false
					}
					if rv != ev && !(math.IsNaN(rv) && math.IsNaN(ev)) {
						return false
					}
				} else if _, ok := d.Values[key]; ok {
					return false
				}
			}
		}
		for k, ev := range em {
			rv, ok := d.Values[k]
			if !ok {
				return false
			}
			if rv != ev && !(math.IsNaN(rv) && math.IsNaN(ev)) {
				return false
			}
		}
		if len(d.Values) != expectedKeys {
			return false
		}
	}
	return true
}
