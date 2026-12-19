package wifi_test

import (
	"errors"
	"net"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/SmirnovaMarya/task-6/internal/wifi"
	mdwifi "github.com/mdlayher/wifi"
)

var errSource = errors.New("interfaces unavailable")

type mockWiFi struct {
	interfaces []*mdwifi.Interface
	err        error
	calls      int
}

func (mock *mockWiFi) Interfaces() ([]*mdwifi.Interface, error) {
	mock.calls++

	return mock.interfaces, mock.err
}

func newMock(interfaces []*mdwifi.Interface, err error) *mockWiFi {
	return &mockWiFi{
		interfaces: interfaces,
		err:        err,
	}
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	first, err := net.ParseMAC("00:11:22:33:44:55")
	require.NoError(t, err)

	second, err := net.ParseMAC("aa:bb:cc:dd:ee:ff")
	require.NoError(t, err)

	mock := newMock([]*mdwifi.Interface{
		{HardwareAddr: first},
		{HardwareAddr: second},
	}, nil)

	addresses, err := wifi.New(mock).GetAddresses()

	require.NoError(t, err)
	require.Equal(t, []net.HardwareAddr{first, second}, addresses)
	require.Equal(t, 1, mock.calls)
}

func TestGetAddressesEmpty(t *testing.T) {
	t.Parallel()

	mock := newMock(nil, nil)

	addresses, err := wifi.New(mock).GetAddresses()

	require.NoError(t, err)
	require.Empty(t, addresses)
	require.Equal(t, 1, mock.calls)
}

func TestGetAddressesInterfacesError(t *testing.T) {
	t.Parallel()

	mock := newMock(nil, errSource)

	addresses, err := wifi.New(mock).GetAddresses()

	require.ErrorIs(t, err, errSource)
	require.Nil(t, addresses)
	require.Equal(t, 1, mock.calls)
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	mock := newMock([]*mdwifi.Interface{
		{Name: "wlan0"},
		{Name: "wlan1"},
	}, nil)

	names, err := wifi.New(mock).GetNames()

	require.NoError(t, err)
	require.Equal(t, []string{"wlan0", "wlan1"}, names)
	require.Equal(t, 1, mock.calls)
}

func TestGetNamesEmpty(t *testing.T) {
	t.Parallel()

	mock := newMock(nil, nil)

	names, err := wifi.New(mock).GetNames()

	require.NoError(t, err)
	require.Empty(t, names)
	require.Equal(t, 1, mock.calls)
}

func TestGetNamesInterfacesError(t *testing.T) {
	t.Parallel()

	mock := newMock(nil, errSource)

	names, err := wifi.New(mock).GetNames()

	require.ErrorIs(t, err, errSource)
	require.Nil(t, names)
	require.Equal(t, 1, mock.calls)
}
