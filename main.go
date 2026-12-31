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
	defer func() {
		//close the connection
		err := freejoy.CloseDevice(connection)
		if err != nil {
			fmt.Println("Error unable to disconnect:", err)
		} else {
			fmt.Println("Freejoy device disconnected successfully!")
		}
	}()

	//send LED report
	state := freejoy.LEDNAV | freejoy.LEDSCM | freejoy.LEDShipPwr | freejoy.LEDEngPwr | freejoy.LEDShldPwr | freejoy.LEDWepPwr
	state = state &^ freejoy.LEDWepPwr
	err = freejoy.SendLEDState(connection, state)
	if err != nil {
		fmt.Println("Error sending LED state:", err)
	}
}
