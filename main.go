package main

import (
	"fmt"

	"github.com/void269/star-citizen-simpit/internal/freejoy"
)

func main() {
	fmt.Println("Star Citizen Simpit")
	fmt.Println("Discovering Freejoy device...")

	//discover the Freejoy device
	devicePath, err := freejoy.DiscoverDevice()
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	//open the connection
	connection, err := freejoy.OpenDevice(devicePath)
	if err != nil {
		fmt.Println("Error:", err)
		return
	} else {
		fmt.Println("Freejoy device connected successfully!")
	}

	//send LED report
	/*for i := 0; i < freejoy.MaxLEDs; i++ {
		fmt.Printf("LED bit %d: 0x%08X\n", i, uint32(1)<<i)
		report := freejoy.BuildLEDReport(uint32(1) << i)
		err = freejoy.SendLEDReport(connection, report[:])
		if err != nil {
			fmt.Println("Error sending LED report:", err)
		} else {
			fmt.Println("LED report sent successfully!")
		}
		fmt.Println("Press Enter to advance to the next LED...")
		fmt.Scanln()
	}
	*/
	//send LED report for all LEDs on
	state := freejoy.LEDNAV | freejoy.LEDSCM | freejoy.LEDShipPwr | freejoy.LEDEngPwr | freejoy.LEDShldPwr | freejoy.LEDWepPwr
	state = state &^ freejoy.LEDWepPwr
	report := freejoy.BuildLEDReport(state)
	err = freejoy.SendLEDReport(connection, report[:])
	//close the connection
	err = freejoy.CloseDevice(connection)
	if err != nil {
		fmt.Println("Error:", err)
		return
	} else {
		fmt.Println("Freejoy device disconnected successfully!")
	}

}
