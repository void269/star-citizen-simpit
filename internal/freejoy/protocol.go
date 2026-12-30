package freejoy

import "encoding/binary"

const (
	VendorID               = 0x0483
	ProductID              = 0x5757
	InterfaceNumber        = 1
	ReportIDLEDHostControl = 0x06
	ReportSize             = 64
	MaxLEDs                = 24
)

func BuildLEDReport(state uint32) [ReportSize]byte {
	var report [ReportSize]byte

	report[0] = ReportIDLEDHostControl

	binary.LittleEndian.PutUint32(report[1:5], state)

	return report
}
