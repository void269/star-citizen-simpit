package freejoy

const (
	LEDNAV     uint32 = 1 << 0
	LEDSCM     uint32 = 1 << 1
	LEDShipPwr uint32 = 1 << 3
	LEDEngPwr  uint32 = 1 << 4
	LEDShldPwr uint32 = 1 << 5
	LEDWepPwr  uint32 = 1 << 6
)

func SetLEDState(currentState uint32, mask uint32, enabled bool) uint32 {
	if enabled {
		currentState |= mask
	} else {
		currentState &^= mask
	}
	return currentState
}
