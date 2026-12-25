//go:build !arm64 && !amd64

package pixelconv

const (
	nrgbaSIMDStep    = 0
	ycbcr42xSIMDStep = 0
	ycbcr444SIMDStep = 0
)

func nrgbaRowSIMD(dst, src *byte, n int)          {}
func ycbcr42xRowSIMD(dst, y, cb, cr *byte, n int) {}
func ycbcr444RowSIMD(dst, y, cb, cr *byte, n int) {}
