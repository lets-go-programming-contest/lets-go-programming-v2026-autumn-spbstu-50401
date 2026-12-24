package wifi_test

import (
	"errors"
	"net"
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"

	myWifi "github.com/aaaa24/task-6/internal/wifi"
)

//go:generate mockery --name WiFiHandle --testonly --quiet --outpkg wifi_test --output .

var errInterfaces = errors.New("interfaces unavailable")

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	first := net.HardwareAddr{2, 0, 0, 0, 0, 1}
	second := net.HardwareAddr{2, 0, 0, 0, 0, 2}

	testCases := []struct {
		name        string
		interfaces  []*wifi.Interface
		expected    []net.HardwareAddr
		expectedErr error
	}{
		{
			name:       "two interfaces",
			interfaces: []*wifi.Interface{{HardwareAddr: first}, {HardwareAddr: second}},
			expected:   []net.HardwareAddr{first, second},
		},
		{name: "no interfaces", expected: []net.HardwareAddr{}},
		{name: "interfaces error", expectedErr: errInterfaces},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			handle := NewWiFiHandle(t)
			handle.On("Interfaces").Return(tc.interfaces, tc.expectedErr).Once()

			result, err := myWifi.New(handle).GetAddresses()
			require.ErrorIs(t, err, tc.expectedErr)
			require.Equal(t, tc.expected, result)
		})
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		interfaces  []*wifi.Interface
		expected    []string
		expectedErr error
	}{
		{
			name:       "two interfaces",
			interfaces: []*wifi.Interface{{Name: "wlan0"}, {Name: "wlan1"}},
			expected:   []string{"wlan0", "wlan1"},
		},
		{name: "no interfaces", expected: []string{}},
		{name: "interfaces error", expectedErr: errInterfaces},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			handle := NewWiFiHandle(t)
			handle.On("Interfaces").Return(tc.interfaces, tc.expectedErr).Once()

			result, err := myWifi.New(handle).GetNames()
			require.ErrorIs(t, err, tc.expectedErr)
			require.Equal(t, tc.expected, result)
		})
	}
}
