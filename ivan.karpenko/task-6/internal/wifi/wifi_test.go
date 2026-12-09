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
	handle := NewWiFiHandle(t)
	handle.On("Interfaces").Return(interfaces, nil).Twice()
	service := servicewifi.New(handle)

	names, err := service.GetNames()
	require.NoError(t, err)
	require.Equal(t, []string{"wlan0", "wlan1"}, names)

	addresses, err := service.GetAddresses()
	require.NoError(t, err)
	require.Equal(t, []net.HardwareAddr{first, second}, addresses)
}

func TestWiFiEmptyInterfaces(t *testing.T) {
	t.Parallel()

	handle := NewWiFiHandle(t)
	handle.On("Interfaces").Return(nil, nil).Twice()
	service := servicewifi.New(handle)

	names, err := service.GetNames()
	require.NoError(t, err)
	require.Equal(t, []string{}, names)

	addresses, err := service.GetAddresses()
	require.NoError(t, err)
	require.Equal(t, []net.HardwareAddr{}, addresses)
}

func TestWiFiInterfacesError(t *testing.T) {
	t.Parallel()

	wantErr := fs.ErrPermission
	handle := NewWiFiHandle(t)
	handle.On("Interfaces").Return(nil, wantErr).Twice()
	service := servicewifi.New(handle)

	names, err := service.GetNames()
	require.ErrorIs(t, err, wantErr)
	require.Nil(t, names)

	addresses, err := service.GetAddresses()
	require.ErrorIs(t, err, wantErr)
	require.Nil(t, addresses)
}
