package wifi_test

import (
	"errors"
	"net"
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	wifiservice "github.com/ArtConion/task-6/internal/wifi"
)

const interfacesMethod = "Interfaces"

var errInterfaces = errors.New("interfaces failed")

type mockWiFiHandle struct {
	mock.Mock
}

func (handle *mockWiFiHandle) Interfaces() ([]*wifi.Interface, error) {
	args := handle.Called()

	interfaces, _ := args.Get(0).([]*wifi.Interface)

	err, _ := args.Get(1).(error)

	return interfaces, err
}

func newInterfaces() []*wifi.Interface {
	return []*wifi.Interface{
		{
			Name:         "wlan0",
			HardwareAddr: net.HardwareAddr{0x00, 0x11, 0x22, 0x33, 0x44, 0x55},
		},
		{
			Name:         "wlan1",
			HardwareAddr: net.HardwareAddr{0x66, 0x77, 0x88, 0x99, 0xaa, 0xbb},
		},
	}
}

func TestGetAddressesSuccess(t *testing.T) {
	t.Parallel()

	interfaces := newInterfaces()

	handle := new(mockWiFiHandle)
	handle.On(interfacesMethod).Return(interfaces, nil)

	addrs, err := wifiservice.New(handle).GetAddresses()

	require.NoError(t, err)
	require.Equal(t, []net.HardwareAddr{
		interfaces[0].HardwareAddr,
		interfaces[1].HardwareAddr,
	}, addrs)
	handle.AssertExpectations(t)
}

func TestGetAddressesError(t *testing.T) {
	t.Parallel()

	handle := new(mockWiFiHandle)
	handle.On(interfacesMethod).Return(nil, errInterfaces)

	addrs, err := wifiservice.New(handle).GetAddresses()

	require.ErrorContains(t, err, "getting interfaces")
	require.Nil(t, addrs)
	handle.AssertExpectations(t)
}

func TestGetNamesSuccess(t *testing.T) {
	t.Parallel()

	handle := new(mockWiFiHandle)
	handle.On(interfacesMethod).Return(newInterfaces(), nil)

	names, err := wifiservice.New(handle).GetNames()

	require.NoError(t, err)
	require.Equal(t, []string{"wlan0", "wlan1"}, names)
	handle.AssertExpectations(t)
}

func TestGetNamesError(t *testing.T) {
	t.Parallel()

	handle := new(mockWiFiHandle)
	handle.On(interfacesMethod).Return(nil, errInterfaces)

	names, err := wifiservice.New(handle).GetNames()

	require.ErrorContains(t, err, "getting interfaces")
	require.Nil(t, names)
	handle.AssertExpectations(t)
}
