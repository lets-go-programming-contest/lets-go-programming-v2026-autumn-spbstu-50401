package wifi_test

import (
	"errors"
	"net"
	"reflect"
	"testing"

	service "github.com/StKondrat/task-6/internal/wifi"
	"github.com/mdlayher/wifi"
)

var errInterfacesUnavailable = errors.New("interfaces unavailable")

type mockWiFi struct {
	interfaces []*wifi.Interface
	err        error
}

func (mock mockWiFi) Interfaces() ([]*wifi.Interface, error) {
	return mock.interfaces, mock.err
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	first := net.HardwareAddr{0x02, 0x00, 0x00, 0x00, 0x00, 0x01}
	second := net.HardwareAddr{0x02, 0x00, 0x00, 0x00, 0x00, 0x02}
	client := service.New(mockWiFi{
		interfaces: []*wifi.Interface{{HardwareAddr: first}, {HardwareAddr: second}},
		err:        nil,
	})

	got, err := client.GetAddresses()
	want := []net.HardwareAddr{first, second}

	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("GetAddresses() = (%v, %v), want (%v, nil)", got, err, want)
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	client := service.New(mockWiFi{
		interfaces: []*wifi.Interface{{Name: "wlan0"}, {Name: "wlan1"}},
		err:        nil,
	})

	got, err := client.GetNames()
	want := []string{"wlan0", "wlan1"}

	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("GetNames() = (%v, %v), want (%v, nil)", got, err, want)
	}
}

func TestWiFiServiceInterfaceError(t *testing.T) {
	t.Parallel()

	client := service.New(mockWiFi{interfaces: nil, err: errInterfacesUnavailable})

	addrs, err := client.GetAddresses()
	if addrs != nil || !errors.Is(err, errInterfacesUnavailable) {
		t.Errorf("GetAddresses() = (%v, %v), want (nil, wrapped %v)", addrs, err, errInterfacesUnavailable)
	}

	names, err := client.GetNames()
	if names != nil || !errors.Is(err, errInterfacesUnavailable) {
		t.Errorf("GetNames() = (%v, %v), want (nil, wrapped %v)", names, err, errInterfacesUnavailable)
	}
}
