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
	var sendReport, shouldExit bool
	for {
		var command string
		_, err := fmt.Scanln(&command)
		if err != nil {
			fmt.Println("Error reading input command:", err)
			return
		}
		state, sendReport, shouldExit = processCommand(state, command) // Process the command and get the updated state, whether to send report, and whether to exit
		if shouldExit {
			fmt.Println("Exiting...")
			return
		}
		if !sendReport {
			fmt.Println("No report to send for command:", command)
			continue
		}

		err = freejoy.SendLEDState(state, connection)
		if err != nil {
			fmt.Println("Error sending LED report:", err)
			return
		}
	}
}

func processCommand(state uint32, command string) (uint32, bool, bool) { // Returns updated state, whether to send report, and whether to exit
	switch command {
	case "nav":
		return freejoy.SetLEDState(state, freejoy.LEDNAV, true), true, false // Enable NAV LED
	case "scm":
		return freejoy.SetLEDState(state, freejoy.LEDSCM, true), true, false // Enable SCM LED
	case "power":
		return freejoy.SetLEDState(state, freejoy.LEDShipPwr, true), true, false // Enable Ship Power LED
	case "off":
		return 0, true, false // Turn off all LEDs
	case "exit":
		return state, false, true // Exit command
	default:
		return state, false, false // No change to state and no report to send
	}
}
