package wifi_test

import (
	"errors"
	"net"
	"reflect"
	"testing"

	"github.com/mdlayher/wifi"
	service "github.com/qqiwi/task-6/internal/wifi"
)

var errDeviceUnavailable = errors.New("device unavailable")

type fakeWiFi struct {
	interfaces []*wifi.Interface
	err        error
	calls      int
}

func (fake *fakeWiFi) Interfaces() ([]*wifi.Interface, error) {
	fake.calls++

	return fake.interfaces, fake.err
}

func TestWiFiService(t *testing.T) {
	t.Parallel()

	mac, err := net.ParseMAC("00:11:22:33:44:55")
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name      string
		fake      fakeWiFi
		addresses []net.HardwareAddr
		names     []string
		wantError error
	}{
		{
			"one interface",
			fakeWiFi{interfaces: []*wifi.Interface{{Name: "wlan0", HardwareAddr: mac}}},
			[]net.HardwareAddr{mac},
			[]string{"wlan0"},
			nil,
		},
		{"empty", fakeWiFi{}, nil, nil, nil},
		{"error", fakeWiFi{err: errDeviceUnavailable}, nil, nil, errDeviceUnavailable},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			device := tc.fake
			app := service.New(&device)
			addresses, addressErr := app.GetAddresses()
			names, nameErr := app.GetNames()

			if !errors.Is(addressErr, tc.wantError) || !errors.Is(nameErr, tc.wantError) {
				t.Fatalf("errors = %v, %v", addressErr, nameErr)
			}

			if !reflect.DeepEqual(addresses, tc.addresses) {
				t.Fatalf("addresses = %v, want %v", addresses, tc.addresses)
			}

			if !reflect.DeepEqual(names, tc.names) {
				t.Fatalf("names = %v, want %v", names, tc.names)
			}

			if device.calls != 2 {
				t.Fatalf("Interfaces called %d times, want 2", device.calls)
			}
		})
	}
}
