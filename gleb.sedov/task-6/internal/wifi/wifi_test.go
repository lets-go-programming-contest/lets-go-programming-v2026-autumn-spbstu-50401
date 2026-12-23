package wifi_test

import (
	"errors"
	"net"
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	wifiService "task-6/internal/wifi"
)

var errWiFiUnavailable = errors.New("wifi unavailable")

func TestWiFiServiceGetAddresses(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		interfaces []*wifi.Interface
		callError  error
		want       []net.HardwareAddr
	}{
		{
			name: "multiple interfaces",
			interfaces: []*wifi.Interface{
				{
					Name:         "wlan0",
					HardwareAddr: net.HardwareAddr{0x00, 0x11, 0x22, 0x33, 0x44, 0x55},
				},
				{
					Name:         "wlan1",
					HardwareAddr: net.HardwareAddr{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff},
				},
			},
			want: []net.HardwareAddr{
				{0x00, 0x11, 0x22, 0x33, 0x44, 0x55},
				{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff},
			},
		},
		{
			name:       "empty interfaces",
			interfaces: []*wifi.Interface{},
			want:       []net.HardwareAddr{},
		},
		{
			name:      "interfaces error",
			callError: errWiFiUnavailable,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			mockWiFi := NewMockWiFiHandle(t)

			mockWiFi.On("Interfaces").
				Return(test.interfaces, test.callError).
				Once()

			service := wifiService.New(mockWiFi)

			got, err := service.GetAddresses()

			if test.callError != nil {
				require.Error(t, err)
				require.ErrorIs(t, err, test.callError)
				assert.Contains(t, err.Error(), "getting interfaces")

				return
			}

			require.NoError(t, err)
			assert.Equal(t, test.want, got)
		})
	}
}

func TestWiFiServiceGetNames(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		interfaces []*wifi.Interface
		callError  error
		want       []string
	}{
		{
			name: "multiple interfaces",
			interfaces: []*wifi.Interface{
				{Name: "wlan0"},
				{Name: "wlan1"},
				{Name: "eth0"},
			},
			want: []string{"wlan0", "wlan1", "eth0"},
		},
		{
			name:       "empty interfaces",
			interfaces: []*wifi.Interface{},
			want:       []string{},
		},
		{
			name:      "interfaces error",
			callError: errWiFiUnavailable,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			mockWiFi := NewMockWiFiHandle(t)

			mockWiFi.On("Interfaces").
				Return(test.interfaces, test.callError).
				Once()

			service := wifiService.New(mockWiFi)

			got, err := service.GetNames()

			if test.callError != nil {
				require.Error(t, err)
				require.ErrorIs(t, err, test.callError)
				assert.Contains(t, err.Error(), "getting interfaces")

				return
			}

			require.NoError(t, err)
			assert.Equal(t, test.want, got)
		})
	}
}
