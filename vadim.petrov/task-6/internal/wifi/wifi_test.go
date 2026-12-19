package wifi_test

import (
	"errors"
	"net"
	"testing"

	mdwifi "github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
	"github.com/vadimptrrrr/task-6/internal/wifi"
)

var errInterfacesFailed = errors.New("interfaces failed")

type ifaceSpec struct {
	name string
	mac  string
}

func TestWiFiService_GetAddresses(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name          string
		specs         []ifaceSpec
		interfacesErr error
		expectedAddrs []net.HardwareAddr
		expectedErr   error
	}{
		{
			name: "success multiple interfaces",
			specs: []ifaceSpec{
				{name: "wlan0", mac: "00:11:22:33:44:55"},
				{name: "wlan1", mac: "aa:bb:cc:dd:ee:ff"},
			},
			expectedAddrs: []net.HardwareAddr{
				mustParseMAC(t, "00:11:22:33:44:55"),
				mustParseMAC(t, "aa:bb:cc:dd:ee:ff"),
			},
		},
		{
			name:          "success empty interfaces",
			specs:         nil,
			expectedAddrs: []net.HardwareAddr{},
		},
		{
			name:          "interfaces error",
			specs:         nil,
			interfacesErr: errInterfacesFailed,
			expectedErr:   errInterfacesFailed,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			mockHandle := NewWiFiHandle(t)
			mockHandle.On("Interfaces").Return(buildInterfaces(t, testCase.specs), testCase.interfacesErr)

			service := wifi.New(mockHandle)
			actualAddrs, err := service.GetAddresses()

			if testCase.expectedErr != nil {
				require.ErrorIs(t, err, testCase.expectedErr)
				require.ErrorContains(t, err, "getting interfaces")
				require.Nil(t, actualAddrs)

				return
			}

			require.NoError(t, err)
			require.Equal(t, testCase.expectedAddrs, actualAddrs)
		})
	}
}

func TestWiFiService_GetNames(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name          string
		specs         []ifaceSpec
		interfacesErr error
		expectedNames []string
		expectedErr   error
	}{
		{
			name: "success multiple interfaces",
			specs: []ifaceSpec{
				{name: "wlan0", mac: "00:11:22:33:44:55"},
				{name: "wlan1", mac: "aa:bb:cc:dd:ee:ff"},
			},
			expectedNames: []string{"wlan0", "wlan1"},
		},
		{
			name:          "success empty interfaces",
			specs:         nil,
			expectedNames: []string{},
		},
		{
			name:          "interfaces error",
			specs:         nil,
			interfacesErr: errInterfacesFailed,
			expectedErr:   errInterfacesFailed,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			mockHandle := NewWiFiHandle(t)
			mockHandle.On("Interfaces").Return(buildInterfaces(t, testCase.specs), testCase.interfacesErr)

			service := wifi.New(mockHandle)
			actualNames, err := service.GetNames()

			if testCase.expectedErr != nil {
				require.ErrorIs(t, err, testCase.expectedErr)
				require.ErrorContains(t, err, "getting interfaces")
				require.Nil(t, actualNames)

				return
			}

			require.NoError(t, err)
			require.Equal(t, testCase.expectedNames, actualNames)
		})
	}
}

func buildInterfaces(t *testing.T, specs []ifaceSpec) []*mdwifi.Interface {
	t.Helper()

	ifaces := make([]*mdwifi.Interface, 0, len(specs))

	for _, spec := range specs {
		ifaces = append(ifaces, &mdwifi.Interface{
			Name:         spec.name,
			HardwareAddr: mustParseMAC(t, spec.mac),
		})
	}

	return ifaces
}

func mustParseMAC(t *testing.T, rawAddr string) net.HardwareAddr {
	t.Helper()

	parsedAddr, err := net.ParseMAC(rawAddr)
	require.NoError(t, err)

	return parsedAddr
}
