package wifi_test

import (
	"io/fs"
	"net"
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"

	servicewifi "github.com/restorte/task-6/internal/wifi"
)

func TestWiFiListsInterfaces(t *testing.T) {
	t.Parallel()

	first := net.HardwareAddr{0x02, 0, 0, 0, 0, 1}
	second := net.HardwareAddr{0x02, 0, 0, 0, 0, 2}
	interfaces := []*wifi.Interface{
		{Name: "wlan0", HardwareAddr: first},
		{Name: "wlan1", HardwareAddr: second},
	}

	namesHandle := NewWiFiHandle(t)
	namesHandle.On("Interfaces").Return(interfaces, nil).Once()

	names, err := servicewifi.New(namesHandle).GetNames()
	require.NoError(t, err)
	require.Equal(t, []string{"wlan0", "wlan1"}, names)

	addressesHandle := NewWiFiHandle(t)
	addressesHandle.On("Interfaces").Return(interfaces, nil).Once()

	addresses, err := servicewifi.New(addressesHandle).GetAddresses()
	require.NoError(t, err)
	require.Equal(t, []net.HardwareAddr{first, second}, addresses)
}

func TestWiFiEmptyInterfaces(t *testing.T) {
	t.Parallel()

	namesHandle := NewWiFiHandle(t)
	namesHandle.On("Interfaces").Return(nil, nil).Once()

	names, err := servicewifi.New(namesHandle).GetNames()
	require.NoError(t, err)
	require.Equal(t, []string{}, names)

	addressesHandle := NewWiFiHandle(t)
	addressesHandle.On("Interfaces").Return(nil, nil).Once()

	addresses, err := servicewifi.New(addressesHandle).GetAddresses()
	require.NoError(t, err)
	require.Equal(t, []net.HardwareAddr{}, addresses)
}

func TestWiFiInterfacesError(t *testing.T) {
	t.Parallel()

	wantErr := fs.ErrPermission

	namesHandle := NewWiFiHandle(t)
	namesHandle.On("Interfaces").Return(nil, wantErr).Once()

	names, err := servicewifi.New(namesHandle).GetNames()
	require.ErrorIs(t, err, wantErr)
	require.Nil(t, names)

	addressesHandle := NewWiFiHandle(t)
	addressesHandle.On("Interfaces").Return(nil, wantErr).Once()

	addresses, err := servicewifi.New(addressesHandle).GetAddresses()
	require.ErrorIs(t, err, wantErr)
	require.Nil(t, addresses)
}
