package wifi_test

import (
	"errors"
	"fmt"
	"net"
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"

	myWifi "github.com/uncharted-bread/task-6/internal/wifi"
)

//go:generate mockery --all --testonly --quiet --outpkg wifi_test --output .

var errInterfaces = errors.New("interfaces error")

type rowTestSysInfo struct {
	name        string
	addrs       []string
	names       []string
	errExpected error
}

func testTable() []rowTestSysInfo {
	return []rowTestSysInfo{
		{
			name:  "two interfaces",
			addrs: []string{"00:11:22:33:44:55", "aa:bb:cc:dd:ee:ff"},
			names: []string{"eth1", "eth2"},
		},
		{
			name:  "no interfaces",
			addrs: []string{},
			names: []string{},
		},
		{
			name:        "interfaces error",
			addrs:       nil,
			errExpected: errInterfaces,
		},
	}
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	for _, row := range testTable() {
		t.Run(row.name, func(t *testing.T) {
			t.Parallel()

			mockWifi := NewWiFiHandle(t)
			wifiService := myWifi.New(mockWifi)

			mockWifi.On("Interfaces").Return(mockIfaces(row.addrs), row.errExpected)

			actualAddrs, err := wifiService.GetAddresses()

			if row.errExpected != nil {
				require.ErrorIs(t, err, row.errExpected)
				require.Nil(t, actualAddrs)

				return
			}

			require.NoError(t, err)
			require.Equal(t, parseMACs(row.addrs), actualAddrs)
		})
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	for _, row := range testTable() {
		t.Run(row.name, func(t *testing.T) {
			t.Parallel()

			mockWifi := NewWiFiHandle(t)
			wifiService := myWifi.New(mockWifi)

			mockWifi.On("Interfaces").Return(mockIfaces(row.addrs), row.errExpected)

			actualNames, err := wifiService.GetNames()

			if row.errExpected != nil {
				require.ErrorIs(t, err, row.errExpected)
				require.Nil(t, actualNames)

				return
			}

			require.NoError(t, err)
			require.Equal(t, row.names, actualNames)
		})
	}
}

func mockIfaces(addrs []string) []*wifi.Interface {
	interfaces := make([]*wifi.Interface, 0, len(addrs))

	for i, addrStr := range addrs {
		hwAddr := parseMAC(addrStr)
		if hwAddr == nil {
			continue
		}

		iface := &wifi.Interface{
			Index:        i + 1,
			Name:         fmt.Sprintf("eth%d", i+1),
			HardwareAddr: hwAddr,
			PHY:          1,
			Device:       1,
			Type:         wifi.InterfaceTypeAPVLAN,
			Frequency:    0,
		}
		interfaces = append(interfaces, iface)
	}

	return interfaces
}

func parseMACs(macStr []string) []net.HardwareAddr {
	addrs := make([]net.HardwareAddr, 0, len(macStr))

	for _, addr := range macStr {
		addrs = append(addrs, parseMAC(addr))
	}

	return addrs
}

func parseMAC(macStr string) net.HardwareAddr {
	hwAddr, err := net.ParseMAC(macStr)
	if err != nil {
		return nil
	}

	return hwAddr
}
