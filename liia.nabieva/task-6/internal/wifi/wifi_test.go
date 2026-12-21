package wifi_test

import (
	"errors"
	"net"
	"testing"

	wifilib "github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"

	"github.com/kirilich/task-6/internal/wifi"
)

func TestGetAddresses(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		handle := NewWiFiHandle(t)
		first := net.HardwareAddr{0x02, 0x00, 0x00, 0x00, 0x00, 0x01}
		second := net.HardwareAddr{0x02, 0x00, 0x00, 0x00, 0x00, 0x02}

		handle.On("Interfaces").Return([]*wifilib.Interface{
			{Name: "wlan0", HardwareAddr: first},
			{Name: "wlan1", HardwareAddr: second},
		}, nil).Once()

		addresses, err := wifi.New(handle).GetAddresses()
		require.NoError(t, err)
		require.Equal(t, []net.HardwareAddr{first, second}, addresses)
	})

	t.Run("interfaces error", func(t *testing.T) {
		handle := NewWiFiHandle(t)
		interfacesErr := errors.New("interfaces unavailable")
		handle.On("Interfaces").Return(nil, interfacesErr).Once()

		addresses, err := wifi.New(handle).GetAddresses()
		require.ErrorIs(t, err, interfacesErr)
		require.ErrorContains(t, err, "getting interfaces:")
		require.Nil(t, addresses)
	})
}

func TestGetNames(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		handle := NewWiFiHandle(t)
		handle.On("Interfaces").Return([]*wifilib.Interface{
			{Name: "wlan0"},
			{Name: "wlan1"},
		}, nil).Once()

		names, err := wifi.New(handle).GetNames()
		require.NoError(t, err)
		require.Equal(t, []string{"wlan0", "wlan1"}, names)
	})

	t.Run("interfaces error", func(t *testing.T) {
		handle := NewWiFiHandle(t)
		interfacesErr := errors.New("interfaces unavailable")
		handle.On("Interfaces").Return(nil, interfacesErr).Once()

		names, err := wifi.New(handle).GetNames()
		require.ErrorIs(t, err, interfacesErr)
		require.ErrorContains(t, err, "getting interfaces:")
		require.Nil(t, names)
	})
}
