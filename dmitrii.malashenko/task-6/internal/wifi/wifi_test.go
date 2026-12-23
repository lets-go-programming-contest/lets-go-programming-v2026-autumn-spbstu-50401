package wifi_test

import (
	"errors"
	"net"
	"os"
	"reflect"
	"testing"

	"github.com/mdlayher/wifi"

	service "github.com/dmitrii-malashenko/task-6/internal/wifi"
)

type mockWiFi struct {
	interfaces []*wifi.Interface
	err        error
	calls      int
}

func (m *mockWiFi) Interfaces() ([]*wifi.Interface, error) {
	m.calls++

	return m.interfaces, m.err
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	testInterfaces(t, service.WiFiService.GetAddresses, []net.HardwareAddr{
		{0x02, 0, 0, 0, 0, 2},
		{0x02, 0, 0, 0, 0, 1},
	})
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	testInterfaces(t, service.WiFiService.GetNames, []string{"wlan1", "wlan0"})
}

func testInterfaces[T any](t *testing.T, get func(service.WiFiService) ([]T, error), want []T) {
	t.Helper()

	interfaces := []*wifi.Interface{
		{Name: "wlan1", HardwareAddr: net.HardwareAddr{0x02, 0, 0, 0, 0, 2}},
		{Name: "wlan0", HardwareAddr: net.HardwareAddr{0x02, 0, 0, 0, 0, 1}},
	}
	cases := []struct {
		name       string
		interfaces []*wifi.Interface
		err        error
		want       []T
	}{
		{name: "preserves interface order", interfaces: interfaces, want: want},
		{name: "no interfaces", want: []T{}},
		{name: "interface error", interfaces: interfaces, err: os.ErrPermission},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			mock := &mockWiFi{interfaces: tc.interfaces, err: tc.err}
			got, err := get(service.New(mock))

			if mock.calls != 1 {
				t.Errorf("Interfaces called %d times, want 1", mock.calls)
			}

			if !errors.Is(err, tc.err) {
				t.Errorf("got error %v, want %v", err, tc.err)
			}

			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got %#v, want %#v", got, tc.want)
			}
		})
	}
}
