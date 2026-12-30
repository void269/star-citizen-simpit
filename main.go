package main

import (
	"fmt"

	"github.com/void269/star-citizen-simpit/internal/freejoy"
)

func main() {
	fmt.Println("Star Citizen Simpit")
	fmt.Println("Discovering Freejoy device...")
	devicePath, err := freejoy.DiscoverDevice()
	fmt.Println(devicePath)
	fmt.Println(err)
	fmt.Println("Initializing application...")
}
