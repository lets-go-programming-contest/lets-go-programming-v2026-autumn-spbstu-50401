package wifi

import (
	"fmt"
	"net"

	"github.com/mdlayher/wifi"
)

type WiFi interface {
	Interfaces() ([]*wifi.Interface, error)
}

type WiFiService struct {
	WiFi WiFi
}

func New(device WiFi) WiFiService {
	return WiFiService{WiFi: device}
}

func (service WiFiService) GetAddresses() ([]net.HardwareAddr, error) {
	interfaces, err := service.WiFi.Interfaces()
	if err != nil {
		return nil, fmt.Errorf("list interfaces: %w", err)
	}

	if len(interfaces) == 0 {
		return nil, nil
	}

	addresses := make([]net.HardwareAddr, 0, len(interfaces))

	for _, device := range interfaces {
		addresses = append(addresses, device.HardwareAddr)
	}

	return addresses, nil
}

func (service WiFiService) GetNames() ([]string, error) {
	interfaces, err := service.WiFi.Interfaces()
	if err != nil {
		return nil, fmt.Errorf("list interfaces: %w", err)
	}

	if len(interfaces) == 0 {
		return nil, nil
	}

	names := make([]string, 0, len(interfaces))

	for _, device := range interfaces {
		names = append(names, device.Name)
	}

	return names, nil
}
