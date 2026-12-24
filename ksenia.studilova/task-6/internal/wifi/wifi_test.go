package wifi_test

import (
	"errors"
	"net"
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"

	service "github.com/kstudilova/task-6/internal/wifi"
)

var errWifiUnavailable = errors.New("wifi unavailable")

func TestGetNames(t *testing.T) {
	t.Parallel()

	interfaces := []*wifi.Interface{
		{Name: "wlan0"},
		{Name: "wlan1"},
	}

	handle := NewWiFiHandle(t)
	handle.On("Interfaces").Return(interfaces, nil).Once()

	wifiService := service.New(handle)

	names, err := wifiService.GetNames()

	require.NoError(t, err)
	require.Equal(t, []string{"wlan0", "wlan1"}, names)
}

func TestGetNamesError(t *testing.T) {
	t.Parallel()

	expectedErr := errWifiUnavailable

	handle := NewWiFiHandle(t)
	handle.On("Interfaces").Return(nil, expectedErr).Once()

	wifiService := service.New(handle)

	names, err := wifiService.GetNames()

	require.ErrorIs(t, err, expectedErr)
	require.Nil(t, names)
}

func TestGetNamesEmpty(t *testing.T) {
	t.Parallel()

	handle := NewWiFiHandle(t)
	handle.On("Interfaces").Return([]*wifi.Interface{}, nil).Once()

	wifiService := service.New(handle)

	names, err := wifiService.GetNames()

	require.NoError(t, err)
	require.Empty(t, names)
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	first := net.HardwareAddr{0x00, 0x11, 0x22, 0x33, 0x44, 0x55}
	second := net.HardwareAddr{0x00, 0x11, 0x22, 0x33, 0x44, 0x66}

	interfaces := []*wifi.Interface{
		{HardwareAddr: first},
		{HardwareAddr: second},
	}

	handle := NewWiFiHandle(t)
	handle.On("Interfaces").Return(interfaces, nil).Once()

	wifiService := service.New(handle)

	addresses, err := wifiService.GetAddresses()

	require.NoError(t, err)
	require.Equal(t, []net.HardwareAddr{first, second}, addresses)
}

func TestGetAddressesError(t *testing.T) {
	t.Parallel()

	expectedErr := errWifiUnavailable

	handle := NewWiFiHandle(t)
	handle.On("Interfaces").Return(nil, expectedErr).Once()

	wifiService := service.New(handle)

	addresses, err := wifiService.GetAddresses()

	require.ErrorIs(t, err, expectedErr)
	require.Nil(t, addresses)
}

func TestGetAddressesEmpty(t *testing.T) {
	t.Parallel()

	handle := NewWiFiHandle(t)
	handle.On("Interfaces").Return([]*wifi.Interface{}, nil).Once()

	wifiService := service.New(handle)

	addresses, err := wifiService.GetAddresses()

	require.NoError(t, err)
	require.Empty(t, addresses)
}
