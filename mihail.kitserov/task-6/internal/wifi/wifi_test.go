package wifi

import (
	"errors"
	"net"
	"testing"

	wifilib "github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
)

func TestGetAddresses(t *testing.T) {
	t.Run("preserves interface order", func(t *testing.T) {
		handle := NewMockWiFiHandle(t)
		first, err := net.ParseMAC("02:00:00:00:00:01")
		require.NoError(t, err)
		second, err := net.ParseMAC("02:00:00:00:00:02")
		require.NoError(t, err)
		handle.On("Interfaces").Return([]*wifilib.Interface{
			{Name: "wifi0", HardwareAddr: first},
			{Name: "wifi1", HardwareAddr: second},
		}, nil).Once()

		addresses, err := New(handle).GetAddresses()

		require.NoError(t, err)
		require.Equal(t, []net.HardwareAddr{first, second}, addresses)
	})

	t.Run("no interfaces", func(t *testing.T) {
		handle := NewMockWiFiHandle(t)
		handle.On("Interfaces").Return(nil, nil).Once()

		addresses, err := New(handle).GetAddresses()

		require.NoError(t, err)
		require.Equal(t, []net.HardwareAddr{}, addresses)
	})

	t.Run("interface error", func(t *testing.T) {
		handle := NewMockWiFiHandle(t)
		failure := errors.New("interfaces unavailable")
		handle.On("Interfaces").Return(nil, failure).Once()

		addresses, err := New(handle).GetAddresses()

		require.Nil(t, addresses)
		require.ErrorIs(t, err, failure)
		require.ErrorContains(t, err, "getting interfaces:")
	})
}

func TestGetNames(t *testing.T) {
	t.Run("preserves interface order", func(t *testing.T) {
		handle := NewMockWiFiHandle(t)
		handle.On("Interfaces").Return([]*wifilib.Interface{
			{Name: "wifi0"},
			{Name: "wifi1"},
		}, nil).Once()

		names, err := New(handle).GetNames()

		require.NoError(t, err)
		require.Equal(t, []string{"wifi0", "wifi1"}, names)
	})

	t.Run("no interfaces", func(t *testing.T) {
		handle := NewMockWiFiHandle(t)
		handle.On("Interfaces").Return(nil, nil).Once()

		names, err := New(handle).GetNames()

		require.NoError(t, err)
		require.Equal(t, []string{}, names)
	})

	t.Run("interface error", func(t *testing.T) {
		handle := NewMockWiFiHandle(t)
		failure := errors.New("interfaces unavailable")
		handle.On("Interfaces").Return(nil, failure).Once()

		names, err := New(handle).GetNames()

		require.Nil(t, names)
		require.ErrorIs(t, err, failure)
		require.ErrorContains(t, err, "getting interfaces:")
	})
}
