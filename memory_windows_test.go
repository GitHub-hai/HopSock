//go:build windows

package main

import (
	"slices"
	"testing"
)

func TestCollectDescendantPIDs(t *testing.T) {
	parentByPID := map[uint32]uint32{
		0:   0,
		4:   0,
		100: 4,   // root HopSock PID
		200: 100, // child msedgewebview2.exe
		201: 100, // child msedgewebview2.exe
		300: 200, // grandchild renderer
		301: 201, // grandchild network service
		999: 4,   // unrelated process
		888: 999, // unrelated child
		// cycle guard
		700: 701,
		701: 700,
	}

	got := collectDescendantPIDs(100, parentByPID)
	slices.Sort(got)
	want := []uint32{200, 201, 300, 301}
	if !slices.Equal(got, want) {
		t.Fatalf("collectDescendantPIDs mismatch: got %v, want %v", got, want)
	}
}
