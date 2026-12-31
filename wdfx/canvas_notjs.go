//go:build !js

package wdfx

import "github.com/ggstaxx/ggfx/host"

func canvasTarget(any) host.SurfaceTarget { return nil }
