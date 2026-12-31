package freejoy

import "testing"

func TestSetLEDStateEnable(test *testing.T) {
	state := uint32(0x00)
	mask := LEDShipPwr
	result := SetLEDState(state, mask, true)
	if result != mask {
		test.Errorf("Expected state to be 0x%02X but received 0x%02X", mask, result)
	}
}

func TestSetLEDStateDisable(test *testing.T) {
	state := LEDShipPwr | LEDEngPwr
	mask := LEDShipPwr
	result := SetLEDState(state, mask, false)
	if result != LEDEngPwr {
		test.Errorf("Expected state to be 0x%02X but received 0x%02X", LEDEngPwr, result)
	}
}

func TestSetLEDStateAlreadyEnabled(test *testing.T) {
	state := LEDShipPwr
	mask := LEDShipPwr
	result := SetLEDState(state, mask, true)
	if result != mask {
		test.Errorf("Expected state to be 0x%02X but received 0x%02X", mask, result)
	}
}

func TestSetLEDStateAlreadyDisabled(test *testing.T) {
	state := LEDEngPwr
	mask := LEDShipPwr
	result := SetLEDState(state, mask, false)
	if result != state {
		test.Errorf("Expected state to be 0x%02X but received 0x%02X", state, result)
	}
}
