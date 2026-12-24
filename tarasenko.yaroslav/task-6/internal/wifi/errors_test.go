package wifi_test

import (
	"io"
	"testing"

	"github.com/stretchr/testify/require"

	wifiservice "github.com/RapidMindd/lets-go-programming-v2026-autumn-spbstu-50401/tarasenko.yaroslav/task-6/internal/wifi"
)

func TestGetNamesOnInterfaceError(t *testing.T) {
	t.Parallel()

	handle := NewWiFiHandle(t)
	handle.On("Interfaces").Return(nil, io.ErrUnexpectedEOF).Once()

	names, err := wifiservice.New(handle).GetNames()
	require.ErrorIs(t, err, io.ErrUnexpectedEOF)
	require.Nil(t, names)
}

func TestGetAddressesOnInterfaceError(t *testing.T) {
	t.Parallel()

	handle := NewWiFiHandle(t)
	handle.On("Interfaces").Return(nil, io.ErrUnexpectedEOF).Once()

	addresses, err := wifiservice.New(handle).GetAddresses()
	require.ErrorIs(t, err, io.ErrUnexpectedEOF)
	require.Nil(t, addresses)
}
