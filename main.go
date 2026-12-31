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
	var state uint32
	for {
		var command string
		_, err := fmt.Scanln(&command)
		if err != nil {
			fmt.Println("Error reading input command:", err)
			return
		}
		switch command {
		case "nav":
			state = freejoy.SetLEDState(state, freejoy.LEDNAV, true) // Enable NAV LED
		case "scm":
			state = freejoy.SetLEDState(state, freejoy.LEDSCM, true) // Enable SCM LED
		case "power":
			state = freejoy.SetLEDState(state, freejoy.LEDShipPwr, true) // Enable Ship Power LED
		case "off":
			state = 0 // Turn off all LEDs
		case "exit":
			fmt.Println("Exiting...")
			return
		default:
			fmt.Println("Unknown command. Available commands: nav, scm, power, off, exit - Received:", command)
			continue
		}

		err = freejoy.SendLEDState(connection, state)
		if err != nil {
			fmt.Println("Error sending LED report:", err)
			return
		}
	}
}
