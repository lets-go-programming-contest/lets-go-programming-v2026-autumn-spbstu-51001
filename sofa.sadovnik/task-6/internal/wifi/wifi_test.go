package wifi_test

import (
	"errors"
	"net"
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	wifiservice "github.com/sonnesso/task-6/internal/wifi"
)

//go:generate mockery --name WiFiHandle --dir . --output . --outpkg wifi_test --filename WiFiHandle_test.go

var errNoDevice = errors.New("no wifi device")

func sampleInterfaces(t *testing.T) []*wifi.Interface {
	t.Helper()

	first, err := net.ParseMAC("aa:bb:cc:dd:ee:01")
	require.NoError(t, err)

	second, err := net.ParseMAC("aa:bb:cc:dd:ee:02")
	require.NoError(t, err)

	return []*wifi.Interface{
		{Name: "wlan0", HardwareAddr: first},
		{Name: "wlan1", HardwareAddr: second},
	}
}

func TestNewStoresHandle(t *testing.T) {
	t.Parallel()

	handle := NewWiFiHandle(t)
	service := wifiservice.New(handle)

	assert.Same(t, handle, service.WiFi)
}

func TestGetAddressesReturnsHardwareAddresses(t *testing.T) {
	t.Parallel()

	interfaces := sampleInterfaces(t)
	handle := NewWiFiHandle(t)
	handle.On("Interfaces").Return(interfaces, nil).Once()

	addresses, err := wifiservice.New(handle).GetAddresses()

	require.NoError(t, err)
	assert.Equal(t, []net.HardwareAddr{interfaces[0].HardwareAddr, interfaces[1].HardwareAddr}, addresses)
}

func TestGetAddressesEmptyList(t *testing.T) {
	t.Parallel()

	handle := NewWiFiHandle(t)
	handle.On("Interfaces").Return([]*wifi.Interface{}, nil).Once()

	addresses, err := wifiservice.New(handle).GetAddresses()

	require.NoError(t, err)
	assert.Empty(t, addresses)
}

func TestGetAddressesWrapsError(t *testing.T) {
	t.Parallel()

	handle := NewWiFiHandle(t)
	handle.On("Interfaces").Return(nil, errNoDevice).Once()

	addresses, err := wifiservice.New(handle).GetAddresses()

	require.ErrorIs(t, err, errNoDevice)
	assert.Contains(t, err.Error(), "getting interfaces")
	assert.Nil(t, addresses)
}

func TestGetNamesReturnsInterfaceNames(t *testing.T) {
	t.Parallel()

	handle := NewWiFiHandle(t)
	handle.On("Interfaces").Return(sampleInterfaces(t), nil).Once()

	names, err := wifiservice.New(handle).GetNames()

	require.NoError(t, err)
	assert.Equal(t, []string{"wlan0", "wlan1"}, names)
}

func TestGetNamesEmptyList(t *testing.T) {
	t.Parallel()

	handle := NewWiFiHandle(t)
	handle.On("Interfaces").Return([]*wifi.Interface{}, nil).Once()

	names, err := wifiservice.New(handle).GetNames()

	require.NoError(t, err)
	assert.Empty(t, names)
}

func TestGetNamesWrapsError(t *testing.T) {
	t.Parallel()

	handle := NewWiFiHandle(t)
	handle.On("Interfaces").Return(nil, errNoDevice).Once()

	names, err := wifiservice.New(handle).GetNames()

	require.ErrorIs(t, err, errNoDevice)
	assert.Contains(t, err.Error(), "getting interfaces")
	assert.Nil(t, names)
}
