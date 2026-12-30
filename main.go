package main

import (
	"fmt"

	"github.com/void269/star-citizen-simpit/internal/freejoy"
)

func main() {
	fmt.Println("Star Citizen Simpit")
	fmt.Println("Discovering Freejoy device...")
	devicePath, err := freejoy.DiscoverDevice()
	fmt.Printf(devicePath)
	fmt.Println("Initializing application...")
}
