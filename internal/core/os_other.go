//go:build !darwin

package core

func productVersion() string { return "" } // only DetectOS's darwin case calls it
