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
		fmt.Printf("Interface: %d, Path: %s\n", info.InterfaceNbr, info.Path)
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

func SendLEDReport(connection *hid.Device, report []byte) error {
	fmt.Printf("Sending HID report: % X\n", report)
	bytesWritten, err := connection.Write(report)
	if err != nil {
		return err
	}
	if bytesWritten != len(report) {
		return fmt.Errorf("Expected to write %d bytes, but wrote %d", len(report), bytesWritten)
	}
	return nil
}

func SendLEDState(state uint32, connection *hid.Device) error {
	report := BuildLEDReport(state)
	return SendLEDReport(connection, report[:])
}
