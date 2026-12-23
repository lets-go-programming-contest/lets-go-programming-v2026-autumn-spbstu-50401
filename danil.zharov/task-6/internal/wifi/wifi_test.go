package wifi_test

import (
	"errors"
	"net"
	"testing"

	myWifi "github.com/AxellorWave/task-6/internal/wifi"
	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
)

const interfacesMethod = "Interfaces"

var errInterfaces = errors.New("interfaces failed")

type wifiTestCase struct {
	name        string
	interfaces  []*wifi.Interface
	interfErr   error
	expectError bool
}

func wifiTestCases(t *testing.T) []wifiTestCase {
	t.Helper()

	return []wifiTestCase{
		{
			name: "several interfaces",
			interfaces: []*wifi.Interface{
				newInterface(t, 1, "wlan0", "00:11:22:33:44:55"),
				newInterface(t, 2, "wlan1", "aa:bb:cc:dd:ee:ff"),
			},
		},
		{
			name:       "no interfaces",
			interfaces: []*wifi.Interface{},
		},
		{
			name:        "interfaces error",
			interfErr:   errInterfaces,
			expectError: true,
		},
	}
}

func newInterface(t *testing.T, index int, name, mac string) *wifi.Interface {
	t.Helper()

	hardwareAddr, err := net.ParseMAC(mac)
	require.NoError(t, err)

	return &wifi.Interface{
		Index:        index,
		Name:         name,
		HardwareAddr: hardwareAddr,
		PHY:          index,
		Device:       index,
		Type:         wifi.InterfaceTypeStation,
		Frequency:    0,
	}
}

func newService(t *testing.T, testCase wifiTestCase) myWifi.WiFiService {
	t.Helper()

	mockWifi := NewWiFiHandle(t)
	mockWifi.On(interfacesMethod).Return(testCase.interfaces, testCase.interfErr).Once()

	return myWifi.New(mockWifi)
}

func TestNew(t *testing.T) {
	t.Parallel()

	mockWifi := NewWiFiHandle(t)
	service := myWifi.New(mockWifi)

	require.Equal(t, mockWifi, service.WiFi)
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	for _, testCase := range wifiTestCases(t) {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			addrs, err := newService(t, testCase).GetAddresses()

			if testCase.expectError {
				require.ErrorIs(t, err, testCase.interfErr)
				require.ErrorContains(t, err, "getting interfaces")
				require.Nil(t, addrs)

				return
			}

			require.NoError(t, err)
			require.Len(t, addrs, len(testCase.interfaces))

			for i, iface := range testCase.interfaces {
				require.Equal(t, iface.HardwareAddr, addrs[i])
			}
		})
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	for _, testCase := range wifiTestCases(t) {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			names, err := newService(t, testCase).GetNames()

			if testCase.expectError {
				require.ErrorIs(t, err, testCase.interfErr)
				require.ErrorContains(t, err, "getting interfaces")
				require.Nil(t, names)

				return
			}

			require.NoError(t, err)
			require.Len(t, names, len(testCase.interfaces))

			for i, iface := range testCase.interfaces {
				require.Equal(t, iface.Name, names[i])
			}
		})
	}
}
