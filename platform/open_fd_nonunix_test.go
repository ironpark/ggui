//go:build !unix || js

package platform

func closeTestOOBFDs(oob []byte) {}
