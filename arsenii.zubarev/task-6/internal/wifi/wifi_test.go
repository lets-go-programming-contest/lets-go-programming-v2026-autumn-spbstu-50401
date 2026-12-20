package wifi_test

import (
	"errors"
	"net"
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
	myWifi "github.com/z1u1b/task-6/internal/wifi"
)

func TestGetAddresses(t *testing.T) {
	mockWifi := NewWiFiHandle(t)
	wifiService := myWifi.New(mockWifi)

	expectedAddrs := []net.HardwareAddr{
		{0x00, 0x11, 0x22, 0x33, 0x44, 0x55},
		{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff},
	}

	var interfaces []*wifi.Interface
	for _, addr := range expectedAddrs {
		interfaces = append(interfaces, &wifi.Interface{HardwareAddr: addr})
	}

	mockWifi.On("Interfaces").Return(interfaces, nil).Once()

	addrs, err := wifiService.GetAddresses()
	require.NoError(t, err)
	require.Equal(t, expectedAddrs, addrs)
}

func TestGetAddressesError(t *testing.T) {
	mockWifi := NewWiFiHandle(t)
	wifiService := myWifi.New(mockWifi)
	expectedErr := errors.New("Interfaces error")
	mockWifi.On("Interfaces").Return(nil, expectedErr).Once()

	addrs, err := wifiService.GetAddresses()
	require.ErrorIs(t, err, expectedErr)
	require.Nil(t, addrs)
}

func TestGetNames(t *testing.T) {
	mockWifi := NewWiFiHandle(t)
	wifiService := myWifi.New(mockWifi)
	expectedNames := []string{"wlan0", "wlan1"}

	var interfaces []*wifi.Interface
	for _, name := range expectedNames {
		interfaces = append(interfaces, &wifi.Interface{Name: name})
	}

	mockWifi.On("Interfaces").Return(interfaces, nil).Once()

	names, err := wifiService.GetNames()
	require.NoError(t, err)
	require.Equal(t, expectedNames, names)
}

func TestGetNamesError(t *testing.T) {
	mockWifi := NewWiFiHandle(t)
	wifiService := myWifi.New(mockWifi)
	expectedErr := errors.New("Interfaces error")
	mockWifi.On("Interfaces").Return(nil, expectedErr).Once()

	names, err := wifiService.GetNames()
	require.ErrorIs(t, err, expectedErr)
	require.Nil(t, names)
}
