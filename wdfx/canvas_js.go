package wdfx

import (
	"syscall/js"

	"github.com/ironpark/ggfx/host"
)

func canvasTarget(canvas any) host.SurfaceTarget {
	if v, ok := canvas.(js.Value); ok {
		return host.Canvas(v)
	}
	return nil
}
