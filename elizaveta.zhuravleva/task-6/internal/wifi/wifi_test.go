package wifi_test

import (
	"errors"
	"net"
	"task-6/internal/wifi"
	"testing"

	wifilib "github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
)

var errInterfaces = errors.New("interfaces unavailable")

func TestWiFiServiceInterfaces(t *testing.T) {
	t.Parallel()

	firstAddr := net.HardwareAddr{0x02, 0x00, 0x00, 0x00, 0x00, 0x01}
	secondAddr := net.HardwareAddr{0x02, 0x00, 0x00, 0x00, 0x00, 0x02}
	cases := []struct {
		name       string
		interfaces []*wifilib.Interface
		wantAddrs  []net.HardwareAddr
		wantNames  []string
	}{
		{
			name: "two_interfaces",
			interfaces: []*wifilib.Interface{
				{Name: "wlan0", HardwareAddr: firstAddr},
				{Name: "wlan1", HardwareAddr: secondAddr},
			},
			wantAddrs: []net.HardwareAddr{firstAddr, secondAddr},
			wantNames: []string{"wlan0", "wlan1"},
		},
		{
			name:      "empty_result",
			wantAddrs: []net.HardwareAddr{},
			wantNames: []string{},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			handle := NewMockWiFiHandle(t)
			handle.On("Interfaces").Return(tc.interfaces, nil).Twice()
			service := wifi.New(handle)

			addrs, err := service.GetAddresses()
			require.NoError(t, err)
			require.Equal(t, tc.wantAddrs, addrs)

			names, err := service.GetNames()
			require.NoError(t, err)
			require.Equal(t, tc.wantNames, names)
		})
	}
}

func TestWiFiServiceInterfacesError(t *testing.T) {
	t.Parallel()

	handle := NewMockWiFiHandle(t)
	handle.On("Interfaces").Return(nil, errInterfaces).Twice()
	service := wifi.New(handle)

	addrs, err := service.GetAddresses()
	require.ErrorIs(t, err, errInterfaces)
	require.Nil(t, addrs)

	names, err := service.GetNames()
	require.ErrorIs(t, err, errInterfaces)
	require.Nil(t, names)
}
