package wifi_test

import (
	"errors"
	"fmt"
	"net"
	"testing"

	myWifi "github.com/CWSHBR/task-6/internal/wifi"
	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
)

//go:generate mockery --all --testonly --quiet --outpkg wifi_test --output .

var errInterfaces = errors.New("interfaces failed")

type testCase struct {
	name        string
	ifaces      []*wifi.Interface
	errExpected error
}

func testCases(t *testing.T) []testCase {
	t.Helper()

	return []testCase{
		{
			name:        "several interfaces",
			ifaces:      mockIfaces(t, "00:11:22:33:44:55", "aa:bb:cc:dd:ee:ff"),
			errExpected: nil,
		},
		{
			name:        "single interface",
			ifaces:      mockIfaces(t, "de:ad:be:ef:00:01"),
			errExpected: nil,
		},
		{
			name:        "no interfaces",
			ifaces:      []*wifi.Interface{},
			errExpected: nil,
		},
		{
			name:        "interfaces error",
			ifaces:      nil,
			errExpected: errInterfaces,
		},
	}
}

func TestNew(t *testing.T) {
	t.Parallel()

	mockWifi := NewWiFiHandle(t)
	service := myWifi.New(mockWifi)

	require.Equal(t, mockWifi, service.WiFi)
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	for _, row := range testCases(t) {
		t.Run(row.name, func(t *testing.T) {
			t.Parallel()

			mockWifi := NewWiFiHandle(t)
			mockWifi.On("Interfaces").Return(row.ifaces, row.errExpected).Once()

			service := myWifi.New(mockWifi)

			actual, err := service.GetAddresses()

			if row.errExpected != nil {
				require.ErrorIs(t, err, row.errExpected)
				require.ErrorContains(t, err, "getting interfaces")
				require.Nil(t, actual)

				return
			}

			require.NoError(t, err)
			require.Equal(t, expectedAddrs(row.ifaces), actual)
		})
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	for _, row := range testCases(t) {
		t.Run(row.name, func(t *testing.T) {
			t.Parallel()

			mockWifi := NewWiFiHandle(t)
			mockWifi.On("Interfaces").Return(row.ifaces, row.errExpected).Once()

			service := myWifi.New(mockWifi)

			actual, err := service.GetNames()

			if row.errExpected != nil {
				require.ErrorIs(t, err, row.errExpected)
				require.ErrorContains(t, err, "getting interfaces")
				require.Nil(t, actual)

				return
			}

			require.NoError(t, err)
			require.Equal(t, expectedNames(row.ifaces), actual)
		})
	}
}

func mockIfaces(t *testing.T, addrs ...string) []*wifi.Interface {
	t.Helper()

	interfaces := make([]*wifi.Interface, 0, len(addrs))

	for idx, addr := range addrs {
		hwAddr, err := net.ParseMAC(addr)
		require.NoError(t, err)

		interfaces = append(interfaces, &wifi.Interface{
			Index:        idx + 1,
			Name:         fmt.Sprintf("wlan%d", idx),
			HardwareAddr: hwAddr,
			PHY:          1,
			Device:       1,
			Type:         wifi.InterfaceTypeStation,
			Frequency:    0,
		})
	}

	return interfaces
}

func expectedAddrs(ifaces []*wifi.Interface) []net.HardwareAddr {
	addrs := make([]net.HardwareAddr, 0, len(ifaces))

	for _, iface := range ifaces {
		addrs = append(addrs, iface.HardwareAddr)
	}

	return addrs
}

func expectedNames(ifaces []*wifi.Interface) []string {
	names := make([]string, 0, len(ifaces))

	for _, iface := range ifaces {
		names = append(names, iface.Name)
	}

	return names
}
