//go:build !doticons

package gopher

// Without the local DOT ILLUST data (see tools/gendata), the icons are blank
// and only the project's own drawings appear. Build with -tags doticons after
// generating doticons_generated.go.

var dotIconRuns = [3]uint16{}

var dotIcons [illustrationCount]dotIcon

const haveDotIcons = false
