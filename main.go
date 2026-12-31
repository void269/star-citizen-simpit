package main

import (
	"fmt"

	"github.com/void269/star-citizen-simpit/internal/freejoy"
)

func main() {
	fmt.Println("Star Citizen Simpit")
	fmt.Println("Discovering Freejoy device...")

	devicePath, err := freejoy.DiscoverDevice()
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	connection, err := freejoy.OpenDevice(devicePath)
	if err != nil {
		fmt.Println("Error:", err)
		return
	} else {
		fmt.Println("Freejoy device connected successfully!")
	}

	report := freejoy.BuildLEDReport(0x00000008)
	err = freejoy.SendLEDReport(connection, report[:])
	if err != nil {
		fmt.Println("Error sending LED report:", err)
	} else {
		fmt.Println("LED report sent successfully!")
	}

	err = freejoy.CloseDevice(connection)
	if err != nil {
		fmt.Println("Error:", err)
		return
	} else {
		fmt.Println("Freejoy device disconnected successfully!")
	}

}
