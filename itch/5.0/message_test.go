package itch

import (
	"bytes"
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// Check each direction against independent ITCH 5.0 fixtures so matching
// mistakes in a parser and its encoder cannot cancel each other out.
func checkMessage[T ItchMessage](t *testing.T, parse func([]byte) (T, error), wire []byte, want T) {
	t.Helper()
	if got := want.Type(); got != wire[0] {
		t.Errorf("Type() = %q, want %q", got, wire[0])
	}
	if got := getMessageSize(wire[0]); got != len(wire) {
		t.Errorf("message size = %d, want %d", got, len(wire))
	}
	if got := want.Bytes(); !bytes.Equal(got, wire) {
		t.Errorf("Bytes() = % x, want % x", got, wire)
	}

	got, err := parse(bytes.Clone(wire))
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("parse (-want +got):\n%s", diff)
	}
	msg, err := Parse(bytes.Clone(wire))
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(want, msg); diff != "" {
		t.Errorf("Parse (-want +got):\n%s", diff)
	}

	for _, data := range [][]byte{wire[:len(wire)-1], append(bytes.Clone(wire), 0)} {
		var sizeErr ErrInvalidPacketSize
		if _, err := parse(data); !errors.As(err, &sizeErr) {
			t.Errorf("length %d: got %v, want ErrInvalidPacketSize", len(data), err)
		}
	}
}

func TestMwcbStatus(t *testing.T) {
	checkMessage(t, ParseMwcbStatus, []byte{
		'W', 0, 0, 0x12, 0x34, 1, 2, 3, 4, 5, 6, '2',
	}, MwcbStatus{
		TrackingNumber: 0x1234,
		Timestamp:      0x010203040506,
		BreachedLevel:  '2',
	})
}

func TestOperationalHalt(t *testing.T) {
	checkMessage(t, ParseOperationalHalt, []byte{
		'h', 1, 2, 3, 4, 5, 6, 7, 8, 9, 10,
		'T', 'E', 'S', 'T', ' ', ' ', ' ', ' ', 'Q', 'T',
	}, OperationalHalt{
		StockLocate:    0x0102,
		TrackingNumber: 0x0304,
		Timestamp:      0x05060708090a,
		Stock:          "TEST",
		MarketCode:     MARKET_CODE_NASDAQ,
		HaltAction:     HALT_ACTION_LIFTED,
	})
}

func TestRpii(t *testing.T) {
	checkMessage(t, ParseRpii, []byte{
		'N', 1, 2, 3, 4, 5, 6, 7, 8, 9, 10,
		'A', 'B', 'C', ' ', ' ', ' ', ' ', ' ', 'A',
	}, Rpii{
		StockLocate:    0x0102,
		TrackingNumber: 0x0304,
		Timestamp:      0x05060708090a,
		Stock:          "ABC",
		InterestFlag:   RPI_INTEREST_BOTH,
	})
}

func TestTradeBroken(t *testing.T) {
	checkMessage(t, ParseTradeBroken, []byte{
		'B', 1, 2, 3, 4, 5, 6, 7, 8, 9, 10,
		0xfe, 0xdc, 0xba, 0x98, 0x76, 0x54, 0x32, 0x10,
	}, TradeBroken{
		StockLocate:    0x0102,
		TrackingNumber: 0x0304,
		Timestamp:      0x05060708090a,
		MatchNumber:    0xfedcba9876543210,
	})
}
