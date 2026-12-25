//go:build amd64

package pixelconv

const (
	nrgbaSIMDStep    = 4
	ycbcr42xSIMDStep = 8
	ycbcr444SIMDStep = 4
)

//go:noescape
func nrgbaRowSSE2(dst, src *byte, n int)

//go:noescape
func ycbcr42xRowSSE2(dst, y, cb, cr *byte, n int)

//go:noescape
func ycbcr444RowSSE2(dst, y, cb, cr *byte, n int)

func nrgbaRowSIMD(dst, src *byte, n int) {
	nrgbaRowSSE2(dst, src, n)
}

func ycbcr42xRowSIMD(dst, y, cb, cr *byte, n int) {
	ycbcr42xRowSSE2(dst, y, cb, cr, n)
}

func ycbcr444RowSIMD(dst, y, cb, cr *byte, n int) {
	ycbcr444RowSSE2(dst, y, cb, cr, n)
}
