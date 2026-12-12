//go:build !js

package wdfx

import "github.com/ironpark/ggfx/host"

func canvasTarget(any) host.SurfaceTarget { return nil }
