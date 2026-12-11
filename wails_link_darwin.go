//go:build darwin && cgo

package main

// // Wails v2.13 uses UTType in its native file dialogs.
// #cgo LDFLAGS: -framework UniformTypeIdentifiers
import "C"
