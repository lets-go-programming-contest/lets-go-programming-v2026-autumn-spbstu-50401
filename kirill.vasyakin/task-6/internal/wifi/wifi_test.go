package wifi_test

import (
	"net"
	"os"
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"

	service "github.com/potomnazovy/task-6/internal/wifi"
)

func newService(t *testing.T, interfaces []*wifi.Interface, err error) service.WiFiService {
	t.Helper()

	handle := NewMockWiFiHandle(t)
	handle.EXPECT().Interfaces().Return(interfaces, err).Once()

	return service.New(handle)
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	client := newService(t, []*wifi.Interface{
		{Name: "wlan1"},
		{Name: "wlan0"},
	}, nil)

	names, err := client.GetNames()
	require.NoError(t, err)
	require.Equal(t, []string{"wlan1", "wlan0"}, names)
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	first := net.HardwareAddr{0x02, 0, 0, 0, 0, 1}
	second := net.HardwareAddr{0x02, 0, 0, 0, 0, 2}

	client := newService(t, []*wifi.Interface{
		{HardwareAddr: first},
		{HardwareAddr: second},
	}, nil)

	addresses, err := client.GetAddresses()
	require.NoError(t, err)
	require.Equal(t, []net.HardwareAddr{first, second}, addresses)
}

func TestNoInterfaces(t *testing.T) {
	t.Parallel()

	names, err := newService(t, nil, nil).GetNames()
	require.NoError(t, err)
	require.Empty(t, names)

	addresses, err := newService(t, nil, nil).GetAddresses()
	require.NoError(t, err)
	require.Empty(t, addresses)
}

func TestInterfacesError(t *testing.T) {
	t.Parallel()

	names, err := newService(t, nil, os.ErrPermission).GetNames()
	require.ErrorIs(t, err, os.ErrPermission)
	require.ErrorContains(t, err, "getting interfaces")
	require.Nil(t, names)

	addresses, err := newService(t, nil, os.ErrPermission).GetAddresses()
	require.ErrorIs(t, err, os.ErrPermission)
	require.ErrorContains(t, err, "getting interfaces")
	require.Nil(t, addresses)
}
