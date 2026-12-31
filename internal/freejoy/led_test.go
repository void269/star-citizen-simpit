package freejoy

import "testing"

func TestSetLEDState(test *testing.T) {
	type testCase struct {
		name     string
		state    uint32
		mask     uint32
		enabled  bool
		expected uint32
	}

	testCases := []testCase{
		{
			name:     "Enable",
			state:    0,
			mask:     LEDShipPwr,
			enabled:  true,
			expected: LEDShipPwr,
		},
		{
			name:     "Disable",
			state:    LEDShipPwr | LEDEngPwr,
			mask:     LEDShipPwr,
			enabled:  false,
			expected: LEDEngPwr,
		},
		{
			name:     "AlreadyEnabled",
			state:    LEDShipPwr,
			mask:     LEDShipPwr,
			enabled:  true,
			expected: LEDShipPwr,
		},
		{
			name:     "AlreadyDisabled",
			state:    LEDEngPwr,
			mask:     LEDShipPwr,
			enabled:  false,
			expected: LEDEngPwr,
		},
	}

	for _, tc := range testCases {
		test.Run(tc.name, func(t *testing.T) {
			result := SetLEDState(tc.state, tc.mask, tc.enabled)
			if result != tc.expected {
				t.Errorf("Test case '%s': Expected state to be 0x%02X but received 0x%02X", tc.name, tc.expected, result)
			}
		})

	}
}
