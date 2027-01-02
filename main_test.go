package main

import (
	"testing"

	"github.com/void269/star-citizen-simpit/internal/freejoy"
)

func TestProcessCommand(test *testing.T) {
	state := uint32(0) // Initial state with all LEDs off
	state, sendReport, shouldExit := processCommand(state, "nav")
	if state != (freejoy.LEDNAV | state) {
		test.Errorf("Expected state to be 0x%02X but received 0x%02X", freejoy.LEDNAV|state, state)
	}
	if !sendReport {
		test.Errorf("Expected sendReport to be true but received %t", sendReport)
	}
	if shouldExit {
		test.Errorf("Expected shouldExit to be false but received %t", shouldExit)
	}
}
