package wifi_test

import (
	"net"
	"testing"

	"github.com/Degr3e/task-6/internal/wifi"
	mdwifi "github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
)

func newTestService(t *testing.T, interfaces []*mdwifi.Interface, err error) wifi.WiFiService {
	t.Helper()

	handle := NewMockWiFiHandle(t)
	handle.On("Interfaces").Return(interfaces, err).Once()

	return wifi.New(handle)
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	t.Run("returns addresses in order", func(t *testing.T) {
		t.Parallel()

		first := net.HardwareAddr{0x02, 0, 0, 0, 0, 1}
		second := net.HardwareAddr{0x02, 0, 0, 0, 0, 2}
		interfaces := []*mdwifi.Interface{
			{HardwareAddr: first},
			{HardwareAddr: second},
		}

		service := newTestService(t, interfaces, nil)
		addresses, err := service.GetAddresses()
		require.NoError(t, err)
		require.Equal(t, []net.HardwareAddr{first, second}, addresses)
	})

	t.Run("no interfaces", func(t *testing.T) {
		t.Parallel()

		service := newTestService(t, nil, nil)
		addresses, err := service.GetAddresses()
		require.NoError(t, err)
		require.Equal(t, []net.HardwareAddr{}, addresses)
	})

	t.Run("interface error", func(t *testing.T) {
		t.Parallel()

		service := newTestService(t, nil, net.ErrClosed)
		addresses, err := service.GetAddresses()
		require.ErrorIs(t, err, net.ErrClosed)
		require.ErrorContains(t, err, "getting interfaces:")
		require.Nil(t, addresses)
	})
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	t.Run("returns names in order", func(t *testing.T) {
		t.Parallel()

		interfaces := []*mdwifi.Interface{
			{Name: "wlan1"},
			{Name: "wlan0"},
		}

		service := newTestService(t, interfaces, nil)
		names, err := service.GetNames()
		require.NoError(t, err)
		require.Equal(t, []string{"wlan1", "wlan0"}, names)
	})

	t.Run("no interfaces", func(t *testing.T) {
		t.Parallel()

		service := newTestService(t, nil, nil)
		names, err := service.GetNames()
		require.NoError(t, err)
		require.Equal(t, []string{}, names)
	})

	t.Run("interface error", func(t *testing.T) {
		t.Parallel()

		service := newTestService(t, nil, net.ErrClosed)
		names, err := service.GetNames()
		require.ErrorIs(t, err, net.ErrClosed)
		require.ErrorContains(t, err, "getting interfaces:")
		require.Nil(t, names)
	})
}
