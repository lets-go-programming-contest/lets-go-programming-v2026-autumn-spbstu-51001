package wifi_test

import (
	"errors"
	"net"
	"testing"

	"github.com/mdlayher/wifi"
	myWifi "github.com/pollinnshh/task-6/internal/wifi"
	"github.com/stretchr/testify/require"
)

var errInterfaces = errors.New("interfaces failed")

type wifiCase struct {
	name       string
	interfaces []*wifi.Interface
	err        error
	wantAddrs  []net.HardwareAddr
	wantNames  []string
}

func newInterface(index int, name string, addr net.HardwareAddr) *wifi.Interface {
	return &wifi.Interface{
		Index:        index,
		Name:         name,
		HardwareAddr: addr,
		PHY:          1,
		Device:       1,
		Type:         wifi.InterfaceTypeStation,
		Frequency:    0,
	}
}

func wifiCases() []wifiCase {
	firstAddr := net.HardwareAddr{0x00, 0x11, 0x22, 0x33, 0x44, 0x55}
	secondAddr := net.HardwareAddr{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff}

	return []wifiCase{
		{
			name: "two interfaces",
			interfaces: []*wifi.Interface{
				newInterface(1, "wlan0", firstAddr),
				newInterface(2, "wlan1", secondAddr),
			},
			err:       nil,
			wantAddrs: []net.HardwareAddr{firstAddr, secondAddr},
			wantNames: []string{"wlan0", "wlan1"},
		},
		{
			name:       "no interfaces",
			interfaces: []*wifi.Interface{},
			err:        nil,
			wantAddrs:  []net.HardwareAddr{},
			wantNames:  []string{},
		},
		{
			name:       "interfaces error",
			interfaces: nil,
			err:        errInterfaces,
			wantAddrs:  nil,
			wantNames:  nil,
		},
	}
}

func TestWiFiService_GetAddresses(t *testing.T) {
	t.Parallel()

	for _, testCase := range wifiCases() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			handle := NewWiFiHandle(t)
			handle.On("Interfaces").Return(testCase.interfaces, testCase.err)

			addrs, err := myWifi.New(handle).GetAddresses()

			if testCase.err != nil {
				require.ErrorIs(t, err, testCase.err)
				require.ErrorContains(t, err, "getting interfaces")
				require.Nil(t, addrs)

				return
			}

			require.NoError(t, err)
			require.Equal(t, testCase.wantAddrs, addrs)
		})
	}
}

func TestWiFiService_GetNames(t *testing.T) {
	t.Parallel()

	for _, testCase := range wifiCases() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			handle := NewWiFiHandle(t)
			handle.On("Interfaces").Return(testCase.interfaces, testCase.err)

			names, err := myWifi.New(handle).GetNames()

			if testCase.err != nil {
				require.ErrorIs(t, err, testCase.err)
				require.ErrorContains(t, err, "getting interfaces")
				require.Nil(t, names)

				return
			}

			require.NoError(t, err)
			require.Equal(t, testCase.wantNames, names)
		})
	}
}
