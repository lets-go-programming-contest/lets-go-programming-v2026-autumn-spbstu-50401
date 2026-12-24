package wifi_test

import (
	"net"
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"

	wifiservice "github.com/RapidMindd/lets-go-programming-v2026-autumn-spbstu-50401/tarasenko.yaroslav/task-6/internal/wifi"
)

func TestGetNames(t *testing.T) {
	t.Parallel()

	handle := NewWiFiHandle(t)
	handle.On("Interfaces").Return([]*wifi.Interface{
		{Name: "wlan0"},
		{Name: "wlan2"},
	}, nil).Once()

	names, err := wifiservice.New(handle).GetNames()
	require.NoError(t, err)
	require.Equal(t, []string{"wlan0", "wlan2"}, names)
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	first := net.HardwareAddr{0x02, 0x10, 0x20, 0x30, 0x40, 0x50}
	second := net.HardwareAddr{0x02, 0x11, 0x22, 0x33, 0x44, 0x55}
	handle := NewWiFiHandle(t)

	handle.On("Interfaces").Return([]*wifi.Interface{
		{HardwareAddr: first},
		{HardwareAddr: second},
	}, nil).Once()

	addresses, err := wifiservice.New(handle).GetAddresses()
	require.NoError(t, err)
	require.Equal(t, []net.HardwareAddr{first, second}, addresses)
}

func TestEmptyInterfaces(t *testing.T) {
	t.Parallel()

	handle := NewWiFiHandle(t)
	handle.On("Interfaces").Return([]*wifi.Interface{}, nil).Twice()
	service := wifiservice.New(handle)

	names, err := service.GetNames()
	require.NoError(t, err)
	require.Empty(t, names)

	addresses, err := service.GetAddresses()
	require.NoError(t, err)
	require.Empty(t, addresses)
}
