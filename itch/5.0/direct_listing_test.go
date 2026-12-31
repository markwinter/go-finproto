package itch

import (
	"bufio"
	"bytes"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/quagmt/udecimal"
)

func TestDirectListing(t *testing.T) {
	// Nasdaq TotalView-ITCH 5.0, section 1.8. Price fields have four
	// implied decimal places. The lower collar starts with a literal 0x20.
	wire := []byte{
		'O', 1, 2, 3, 4, 0x20, 1, 2, 3, 4, 5,
		'T', 'E', 'S', 'T', ' ', ' ', ' ', ' ', 'Y',
		0x17, 0xd7, 0x84, 0x00,
		0x35, 0xa4, 0xe9, 0x00,
		0x23, 0xc3, 0x4a, 0xce,
		0, 0, 0x20, 0, 1, 2, 3, 4,
		0x20, 0x2f, 0xc3, 0x53,
		0x27, 0x56, 0xd2, 0x49,
	}
	want := DirectListing{
		StockLocate:           0x0102,
		TrackingNumber:        0x0304,
		Timestamp:             0x200102030405,
		Stock:                 "TEST",
		OpenEligibilityStatus: OPEN_ELIGIBLE,
		MinimumAllowablePrice: udecimal.MustParse("40000"),
		MaximumAllowablePrice: udecimal.MustParse("90000"),
		NearExecutionPrice:    udecimal.MustParse("60000.1230"),
		NearExecutionTime:     0x200001020304,
		LowerPriceRangeCollar: udecimal.MustParse("54000.1107"),
		UpperPriceRangeCollar: udecimal.MustParse("66000.1353"),
	}
	checkMessage(t, ParseDirectListing, wire, want)

	wire[19] = 'N'
	want.OpenEligibilityStatus = OPEN_NOT_ELIGIBLE
	checkMessage(t, ParseDirectListing, wire, want)

	// A following message must still start at the right byte.
	status := MwcbStatus{BreachedLevel: '1'}
	reader := bufio.NewReader(bytes.NewReader(append(wire, status.Bytes()...)))
	messages, err := ParseReader(reader, Configuration{})
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff([]ItchMessage{want, status}, messages); diff != "" {
		t.Errorf("ParseReader (-want +got):\n%s", diff)
	}
}
