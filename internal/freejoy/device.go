package freejoy

import (
	//"fmt"
	"fmt"

	"github.com/sstallion/go-hid"
)

// Discover the Freejoy HID device
func DiscoverDevice() (string, error) {
	devicePath := ""
	err := hid.Enumerate(VendorID, ProductID, func(info *hid.DeviceInfo) error {
		if info.InterfaceNbr == InterfaceNumber {
			devicePath = info.Path
		}

		return nil
	})

	if err != nil {
		return "", err
	}

	if devicePath == "" {
		return "", fmt.Errorf("FreeJoy HID device not found")
	}

	return devicePath, err
}

// Open the connection
func OpenDevice(devicePath string) (*hid.Device, error) {
	connection, err := hid.OpenPath(devicePath)
	return connection, err
}

//Send 64 byte LED report

// Close connection
func CloseDevice(connection *hid.Device) error {
	err := connection.Close()
	return err
}
