//go:build arm64

package pixelconv

const (
	nrgbaSIMDStep    = 16
	ycbcr42xSIMDStep = 16
	ycbcr444SIMDStep = 8
)

//go:noescape
func nrgbaRowNEON(dst, src *byte, n int)

//go:noescape
func ycbcr42xRowNEON(dst, y, cb, cr *byte, n int)

//go:noescape
func ycbcr444RowNEON(dst, y, cb, cr *byte, n int)

func nrgbaRowSIMD(dst, src *byte, n int) {
	nrgbaRowNEON(dst, src, n)
}

func ycbcr42xRowSIMD(dst, y, cb, cr *byte, n int) {
	ycbcr42xRowNEON(dst, y, cb, cr, n)
}

func ycbcr444RowSIMD(dst, y, cb, cr *byte, n int) {
	ycbcr444RowNEON(dst, y, cb, cr, n)
}
