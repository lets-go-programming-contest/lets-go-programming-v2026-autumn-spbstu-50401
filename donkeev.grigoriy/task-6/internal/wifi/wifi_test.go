package wifi_test

import (
	"errors"
	"net"
	"testing"

	wifiservice "github.com/grisha-git/task-6/internal/wifi"
	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
)

var errConnectionFailed = errors.New("connection failed")

func TestNew(t *testing.T) {
	t.Parallel()

	mockWiFi := NewMockWiFiHandle(t)
	service := wifiservice.New(mockWiFi)

	require.Same(t, mockWiFi, service.WiFi)
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		interfaces  []*wifi.Interface
		expected    []string
		expectedErr error
	}{
		{
			name: "MultipleInterfaces",
			interfaces: []*wifi.Interface{
				{Name: "wlan0"},
				{Name: "wlan1"},
			},
			expected: []string{"wlan0", "wlan1"},
		},
		{
			name:       "EmptyInterfaces",
			interfaces: []*wifi.Interface{},
			expected:   []string{},
		},
		{
			name:        "Error",
			expectedErr: errConnectionFailed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mockWiFi := NewMockWiFiHandle(t)

			mockWiFi.EXPECT().
				Interfaces().
				Return(tt.interfaces, tt.expectedErr).
				Once()

			service := wifiservice.New(mockWiFi)

			result, err := service.GetNames()

			if tt.expectedErr != nil {
				require.ErrorIs(t, err, tt.expectedErr)
				require.EqualError(t, err,
					"getting interfaces: "+tt.expectedErr.Error())
			} else {
				require.NoError(t, err)
			}

			require.Equal(t, tt.expected, result)
		})
	}
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	mac1 := net.HardwareAddr{0xAA, 0xBB, 0xCC, 0xDD, 0xEE, 0x01}
	mac2 := net.HardwareAddr{0xAA, 0xBB, 0xCC, 0xDD, 0xEE, 0x02}

	tests := []struct {
		name        string
		interfaces  []*wifi.Interface
		expected    []net.HardwareAddr
		expectedErr error
	}{
		{
			name: "MultipleInterfaces",
			interfaces: []*wifi.Interface{
				{HardwareAddr: mac1},
				{HardwareAddr: mac2},
			},
			expected: []net.HardwareAddr{mac1, mac2},
		},
		{
			name:       "EmptyInterfaces",
			interfaces: []*wifi.Interface{},
			expected:   []net.HardwareAddr{},
		},
		{
			name:        "Error",
			expectedErr: errConnectionFailed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mockWiFi := NewMockWiFiHandle(t)

			mockWiFi.EXPECT().
				Interfaces().
				Return(tt.interfaces, tt.expectedErr).
				Once()

			service := wifiservice.New(mockWiFi)

			result, err := service.GetAddresses()

			if tt.expectedErr != nil {
				require.ErrorIs(t, err, tt.expectedErr)
				require.EqualError(t, err,
					"getting interfaces: "+tt.expectedErr.Error())
			} else {
				require.NoError(t, err)
			}

			require.Equal(t, tt.expected, result)
		})
	}
}
