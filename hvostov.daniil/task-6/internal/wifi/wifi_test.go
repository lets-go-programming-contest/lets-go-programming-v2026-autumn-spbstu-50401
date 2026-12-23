package wifi_test

import (
	"errors"
	"net"
	"testing"

	"github.com/PodySIN/task-6/internal/wifi"
	mdwifi "github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
)

var errInterfaces = errors.New("interfaces error")

func mustParseMAC(t *testing.T, s string) net.HardwareAddr {
	t.Helper()

	addr, err := net.ParseMAC(s)
	require.NoError(t, err)

	return addr
}

func TestNew(t *testing.T) {
	t.Parallel()

	handle := wifi.NewMockWifiHandle(t)
	service := wifi.New(handle)
	require.Equal(t, handle, service.WiFi)
}

func TestWiFiService_GetAddresses(t *testing.T) {
	t.Parallel()

	addr1 := mustParseMAC(t, "00:11:22:33:44:55")
	addr2 := mustParseMAC(t, "aa:bb:cc:dd:ee:ff")

	tests := []struct {
		name       string
		interfaces []*mdwifi.Interface
		mockErr    error
		want       []net.HardwareAddr
		wantErr    string
	}{
		{
			name: "success with several interfaces",
			interfaces: []*mdwifi.Interface{
				{Name: "wlan0", HardwareAddr: addr1},
				{Name: "wlan1", HardwareAddr: addr2},
			},
			want: []net.HardwareAddr{addr1, addr2},
		},
		{
			name:       "success with empty interfaces",
			interfaces: []*mdwifi.Interface{},
			want:       []net.HardwareAddr{},
		},
		{
			name:    "interfaces error",
			mockErr: errInterfaces,
			wantErr: "getting interfaces: interfaces error",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			handle := wifi.NewMockWifiHandle(t)
			handle.On("Interfaces").Return(tc.interfaces, tc.mockErr).Once()

			got, err := wifi.New(handle).GetAddresses()

			if tc.wantErr != "" {
				require.EqualError(t, err, tc.wantErr)
				require.ErrorIs(t, err, errInterfaces)
				require.Nil(t, got)

				return
			}

			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}

func TestWiFiService_GetNames(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		interfaces []*mdwifi.Interface
		mockErr    error
		want       []string
		wantErr    string
	}{
		{
			name: "success with several interfaces",
			interfaces: []*mdwifi.Interface{
				{Name: "wlan0"},
				{Name: "wlan1"},
			},
			want: []string{"wlan0", "wlan1"},
		},
		{
			name:       "success with empty interfaces",
			interfaces: []*mdwifi.Interface{},
			want:       []string{},
		},
		{
			name:    "interfaces error",
			mockErr: errInterfaces,
			wantErr: "getting interfaces: interfaces error",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			handle := wifi.NewMockWifiHandle(t)
			handle.On("Interfaces").Return(tc.interfaces, tc.mockErr).Once()

			got, err := wifi.New(handle).GetNames()

			if tc.wantErr != "" {
				require.EqualError(t, err, tc.wantErr)
				require.ErrorIs(t, err, errInterfaces)
				require.Nil(t, got)

				return
			}

			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}
