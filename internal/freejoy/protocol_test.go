package freejoy

import "testing"

func TestBuildLEDReport(test *testing.T) {
	var state uint32 = 8
	report := BuildLEDReport(state)

	if report[0] != 0x06 {
		test.Errorf("Byte %d: Expected Report ID 0x06 but received 0x%02X", 0, report[0])
	}

	if report[1] != 0x08 {
		test.Errorf("Byte %d: Expected LED State ID 0x08 but received 0x%02X", 1, report[1])
	}

	for i := 2; i < len(report); i++ {
		if report[i] != 0x00 {
			test.Errorf("Byte %d: Expected ID 0x00 but received 0x%02X", i, report[i])
		}
	}
}

func TestBuildLEDReportLittleEndian(test *testing.T) {
	var state uint32 = 0x00123456
	report := BuildLEDReport(state)
	if report[1] != 0x56 {
		test.Errorf("Byte %d: Expected LED State ID 0x56 but received 0x%02X", 1, report[1])
	}
}
