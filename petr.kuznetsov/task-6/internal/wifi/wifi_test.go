package wifi_test

import (
	"errors"
	"net"
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"

	myWifi "ru.dedalexeich/task-6/internal/wifi"
)

var errInterfaces = errors.New("getting interfaces failed")

type rowTestWiFi struct {
	names       []string
	addrs       []string
	errExpected error
}

func testTable() []rowTestWiFi {
	return []rowTestWiFi{
		{
			names: []string{"wlan0", "wlan1"},
			addrs: []string{"00:11:22:33:44:55", "aa:bb:cc:dd:ee:ff"},
		},
		{names: []string{}, addrs: []string{}},
		{errExpected: errInterfaces},
	}
}

func mockIfaces(row rowTestWiFi) []*wifi.Interface {
	interfaces := make([]*wifi.Interface, 0, len(row.addrs))

	for i, addr := range row.addrs {
		iface := &wifi.Interface{
			Name:         row.names[i],
			HardwareAddr: parseMAC(addr),
		}
		interfaces = append(interfaces, iface)
	}

	return interfaces
}

func parseMAC(addr string) net.HardwareAddr {
	hwAddr, err := net.ParseMAC(addr)
	if err != nil {
		return nil
	}

	return hwAddr
}

func parseMACs(addrs []string) []net.HardwareAddr {
	result := []net.HardwareAddr{}
	for _, addr := range addrs {
		result = append(result, parseMAC(addr))
	}

	return result
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	mockWifi := NewWiFiHandle(t)
	service := myWifi.New(mockWifi)

	for i, row := range testTable() {
		mockWifi.On("Interfaces").Unset()
		mockWifi.On("Interfaces").Return(mockIfaces(row), row.errExpected)

		actual, err := service.GetNames()
		if row.errExpected != nil {
			require.ErrorIs(t, err, row.errExpected, "row %d", i)
			require.Nil(t, actual, "row %d", i)

			continue
		}

		require.NoError(t, err, "row %d", i)
		require.Equal(t, row.names, actual, "row %d", i)
	}
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	mockWifi := NewWiFiHandle(t)
	service := myWifi.New(mockWifi)

	for i, row := range testTable() {
		mockWifi.On("Interfaces").Unset()
		mockWifi.On("Interfaces").Return(mockIfaces(row), row.errExpected)

		actual, err := service.GetAddresses()
		if row.errExpected != nil {
			require.ErrorIs(t, err, row.errExpected, "row %d", i)
			require.Nil(t, actual, "row %d", i)

			continue
		}

		require.NoError(t, err, "row %d", i)
		require.Equal(t, parseMACs(row.addrs), actual, "row %d", i)
	}
}
