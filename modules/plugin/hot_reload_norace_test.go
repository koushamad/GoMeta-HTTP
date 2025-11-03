//go:build !race
// +build !race

package plugin

// raceEnabled is false when tests are compiled without race detector
const raceEnabled = false
