package wifi_test

import (
	"errors"
	"net"
	"testing"

	wifiservice "github.com/hlzvadik/task-6/internal/wifi"
	wifilib "github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
)

var errWiFi = errors.New("wifi error")

type mockWiFi struct {
	interfaces []*wifilib.Interface
	err        error
}

func (m mockWiFi) Interfaces() ([]*wifilib.Interface, error) {
	return m.interfaces, m.err
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		interfaces []*wifilib.Interface
		err        error
		want       []net.HardwareAddr
	}{
		{
			name: "success",
			interfaces: []*wifilib.Interface{
				{HardwareAddr: net.HardwareAddr{0x00, 0x11, 0x22, 0x33, 0x44, 0x55}},
				{HardwareAddr: net.HardwareAddr{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff}},
			},
			want: []net.HardwareAddr{
				{0x00, 0x11, 0x22, 0x33, 0x44, 0x55},
				{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff},
			},
		},
		{
			name: "empty interfaces",
			want: []net.HardwareAddr{},
		},
		{
			name: "interfaces error",
			err:  errWiFi,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			service := wifiservice.New(mockWiFi{
				interfaces: tt.interfaces,
				err:        tt.err,
			})

			got, err := service.GetAddresses()

			if tt.err != nil {
				require.ErrorIs(t, err, tt.err)
				require.Nil(t, got)

				return
			}

			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		interfaces []*wifilib.Interface
		err        error
		want       []string
	}{
		{
			name: "success",
			interfaces: []*wifilib.Interface{
				{Name: "wlan0"},
				{Name: "wlan1"},
			},
			want: []string{"wlan0", "wlan1"},
		},
		{
			name: "empty interfaces",
			want: []string{},
		},
		{
			name: "interfaces error",
			err:  errWiFi,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			service := wifiservice.New(mockWiFi{
				interfaces: tt.interfaces,
				err:        tt.err,
			})

			got, err := service.GetNames()

			if tt.err != nil {
				require.ErrorIs(t, err, tt.err)
				require.Nil(t, got)

				return
			}

			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}
