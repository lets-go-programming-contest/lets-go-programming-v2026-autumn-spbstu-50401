package wifi_test

import (
	"errors"
	"fmt"
	"net"
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"

	myWifi "github.com/lulliloo-ui/task-6/internal/wifi"
)

//nolint:gochecknoglobals // static test error
var errExpected = errors.New("ExpectedError")

type rowTestSysInfo struct {
	addrs       []string
	errExpected error
}

//nolint:gochecknoglobals // test table for table-driven tests
var testTable = []rowTestSysInfo{
	{
		addrs: []string{"00:11:22:33:44:55", "aa:bb:cc:dd:ee:ff"},
	},
	{
		errExpected: errExpected,
	},
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	for i, row := range testTable {
		t.Run("", func(t *testing.T) {
			t.Parallel()

			mockWifi := NewWiFiHandle(t)
			wifiService := myWifi.New(mockWifi)

			mockWifi.On("Interfaces").Return(mockIfaces(row.addrs), row.errExpected)

			actualAddrs, err := wifiService.GetAddresses()

			if row.errExpected != nil {
				require.ErrorIs(t, err, row.errExpected, "row: %d", i)

				return
			}

			require.NoError(t, err, "row: %d", i)
			require.Equal(t, parseMACs(row.addrs), actualAddrs, "row: %d", i)
		})
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	for i, row := range testTable {
		t.Run("", func(t *testing.T) {
			t.Parallel()

			mockWifi := NewWiFiHandle(t)
			wifiService := myWifi.New(mockWifi)

			mockWifi.On("Interfaces").Return(mockIfaces(row.addrs), row.errExpected)

			actualNames, err := wifiService.GetNames()

			if row.errExpected != nil {
				require.ErrorIs(t, err, row.errExpected, "row: %d", i)

				return
			}

			require.NoError(t, err, "row: %d", i)
			require.Equal(t, expectedNames(row.addrs), actualNames, "row: %d", i)
		})
	}
}

func mockIfaces(addrs []string) []*wifi.Interface {
	interfaces := make([]*wifi.Interface, 0, len(addrs))

	for i, addrStr := range addrs {
		hwAddr := parseMAC(addrStr)
		if hwAddr == nil {
			continue
		}

		iface := &wifi.Interface{
			Index:        i + 1,
			Name:         fmt.Sprintf("eth%d", i+1),
			HardwareAddr: hwAddr,
			PHY:          1,
			Device:       1,
			Type:         wifi.InterfaceTypeAPVLAN,
			Frequency:    0,
		}

		interfaces = append(interfaces, iface)
	}

	return interfaces
}

func parseMACs(macStr []string) []net.HardwareAddr {
	addrs := make([]net.HardwareAddr, 0, len(macStr))

	for _, addr := range macStr {
		addrs = append(addrs, parseMAC(addr))
	}

	return addrs
}

func parseMAC(macStr string) net.HardwareAddr {
	hwAddr, err := net.ParseMAC(macStr)
	if err != nil {
		return nil
	}

	return hwAddr
}

func expectedNames(addrs []string) []string {
	names := make([]string, 0, len(addrs))

	for i := range addrs {
		names = append(names, fmt.Sprintf("eth%d", i+1))
	}

	return names
}
