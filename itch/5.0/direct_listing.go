package itch

import (
	"encoding/binary"
	"fmt"
	"strings"
	"time"

	"github.com/quagmt/udecimal"
)

type OpenEligibilityStatus uint8

const (
	OPEN_ELIGIBLE     OpenEligibilityStatus = 'Y'
	OPEN_NOT_ELIGIBLE OpenEligibilityStatus = 'N'
)

// DirectListing is the Direct Listing with Capital Raise price discovery
// message from section 1.8 of Nasdaq TotalView-ITCH 5.0.
type DirectListing struct {
	StockLocate           uint16
	TrackingNumber        uint16
	Timestamp             time.Duration
	Stock                 string
	OpenEligibilityStatus OpenEligibilityStatus
	MinimumAllowablePrice udecimal.Decimal
	MaximumAllowablePrice udecimal.Decimal
	NearExecutionPrice    udecimal.Decimal
	NearExecutionTime     time.Duration
	LowerPriceRangeCollar udecimal.Decimal
	UpperPriceRangeCollar udecimal.Decimal
}

func (d DirectListing) Type() uint8 {
	return MESSAGE_DIRECT_LISTING
}

func (d DirectListing) Bytes() []byte {
	data := make([]byte, directListingSize)
	data[0] = d.Type()
	binary.BigEndian.PutUint16(data[1:3], d.StockLocate)
	binary.BigEndian.PutUint64(data[3:11], uint64(d.Timestamp))
	binary.BigEndian.PutUint16(data[3:5], d.TrackingNumber)
	copy(data[11:19], fmt.Sprintf("%-8s", d.Stock))
	data[19] = byte(d.OpenEligibilityStatus)

	putPrice := func(offset int, price udecimal.Decimal) {
		value, _ := priceToBytes(price, 4)
		copy(data[offset:offset+4], value)
	}
	putPrice(20, d.MinimumAllowablePrice)
	putPrice(24, d.MaximumAllowablePrice)
	putPrice(28, d.NearExecutionPrice)
	binary.BigEndian.PutUint64(data[32:40], uint64(d.NearExecutionTime))
	putPrice(40, d.LowerPriceRangeCollar)
	putPrice(44, d.UpperPriceRangeCollar)
	return data
}

func ParseDirectListing(data []byte) (DirectListing, error) {
	if len(data) != directListingSize {
		return DirectListing{}, NewInvalidPacketSize(directListingSize, len(data))
	}

	price := func(offset int) udecimal.Decimal {
		value, _ := bytesToPrice(data[offset:offset+4], 4)
		return value
	}
	// The timestamp is six bytes. Mask off the tracking number without
	// modifying the caller's buffer.
	const timestampMask = (1 << 48) - 1
	return DirectListing{
		StockLocate:           binary.BigEndian.Uint16(data[1:3]),
		TrackingNumber:        binary.BigEndian.Uint16(data[3:5]),
		Timestamp:             time.Duration(binary.BigEndian.Uint64(data[3:11]) & timestampMask),
		Stock:                 strings.TrimRight(string(data[11:19]), " "),
		OpenEligibilityStatus: OpenEligibilityStatus(data[19]),
		MinimumAllowablePrice: price(20),
		MaximumAllowablePrice: price(24),
		NearExecutionPrice:    price(28),
		NearExecutionTime:     time.Duration(binary.BigEndian.Uint64(data[32:40])),
		LowerPriceRangeCollar: price(40),
		UpperPriceRangeCollar: price(44),
	}, nil
}
