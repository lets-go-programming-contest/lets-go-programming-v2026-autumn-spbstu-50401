package wifi_test

import (
	"errors"
	"net"
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"

	mywifi "maria.ulanova/task-6/internal/wifi"
)

var errInterfaces = errors.New("interfaces unavailable")

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		interfaces []*wifi.Interface
		expected   []net.HardwareAddr
		wantError  bool
	}{
		{
			name: "two interfaces",
			interfaces: []*wifi.Interface{
				{
					Name: "wlan0",
					HardwareAddr: net.HardwareAddr{
						0x00, 0x11, 0x22, 0x33, 0x44, 0x55,
					},
				},
				{
					Name: "wlan1",
					HardwareAddr: net.HardwareAddr{
						0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff,
					},
				},
			},
			expected: []net.HardwareAddr{
				{0x00, 0x11, 0x22, 0x33, 0x44, 0x55},
				{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff},
			},
		},
		{
			name:       "empty interfaces",
			interfaces: []*wifi.Interface{},
			expected:   []net.HardwareAddr{},
		},
		{
			name:      "interfaces error",
			wantError: true,
		},
	}

	for _, testCase := range tests {
		testCase := testCase

		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			mockHandle := NewWiFiHandle(t)

			if testCase.wantError {
				mockHandle.On("Interfaces").
					Return(nil, errInterfaces).Once()
			} else {
				mockHandle.On("Interfaces").
					Return(testCase.interfaces, nil).Once()
			}

			service := mywifi.New(mockHandle)
			actual, err := service.GetAddresses()

			if testCase.wantError {
				require.ErrorIs(t, err, errInterfaces)
				require.Nil(t, actual)
			} else {
				require.NoError(t, err)
				require.Equal(t, testCase.expected, actual)
			}

			mockHandle.AssertExpectations(t)
		})
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		interfaces []*wifi.Interface
		expected   []string
		wantError  bool
	}{
		{
			name: "two interfaces",
			interfaces: []*wifi.Interface{
				{Name: "wlan0"},
				{Name: "wlan1"},
			},
			expected: []string{"wlan0", "wlan1"},
		},
		{
			name:       "empty interfaces",
			interfaces: []*wifi.Interface{},
			expected:   []string{},
		},
		{
			name:      "interfaces error",
			wantError: true,
		},
	}

	for _, testCase := range tests {
		testCase := testCase

		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			mockHandle := NewWiFiHandle(t)

			if testCase.wantError {
				mockHandle.On("Interfaces").
					Return(nil, errInterfaces).Once()
			} else {
				mockHandle.On("Interfaces").
					Return(testCase.interfaces, nil).Once()
			}

			service := mywifi.New(mockHandle)
			actual, err := service.GetNames()

			if testCase.wantError {
				require.ErrorIs(t, err, errInterfaces)
				require.Nil(t, actual)
			} else {
				require.NoError(t, err)
				require.Equal(t, testCase.expected, actual)
			}

			mockHandle.AssertExpectations(t)
		})
	}
}
