package wifi_test

import (
	"errors"
	"net"
	"testing"

	wifiService "github.com/electricbayan/task-6/internal/wifi"
	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
)


var errTest = errors.New("test error")

func testOneInterface() []*wifi.Interface {
	var (
		MAC  = net.HardwareAddr{0x55, 0x33, 0xa4, 0xb7, 0xa3, 0xf3}
	)
	return []*wifi.Interface{
		{Name: "wlan0", HardwareAddr: MAC},
	}
}

func testFewInterfaces() []*wifi.Interface {
	var (
		MAC  = net.HardwareAddr{0x55, 0x33, 0xa4, 0xb7, 0xa3, 0xf3}
		MAC2 = net.HardwareAddr{0xaa, 0x11, 0xbb, 0x22, 0xcc, 0x33}
	)

	return []*wifi.Interface{
		{Name: "wlan0", HardwareAddr: MAC},
		{Name: "wlan1", HardwareAddr: MAC2},
	}
}

func TestGetAddress(t *testing.T) {
	t.Parallel()
	
	var (
		MAC  = net.HardwareAddr{0x55, 0x33, 0xa4, 0xb7, 0xa3, 0xf3}
		MAC2 = net.HardwareAddr{0xaa, 0x11, 0xbb, 0x22, 0xcc, 0x33}
	)
	tests := []struct {
		name       string
		interfaces []*wifi.Interface
		want       []net.HardwareAddr
		err        error
	}{{
		name:       "one interface",
		interfaces: testOneInterface(),
		want:       []net.HardwareAddr{MAC},
	}, {
		name:       "few interfaces",
		interfaces: testFewInterfaces(),
		want:       []net.HardwareAddr{MAC, MAC2},
	}, {
		name: "no interfaces",
		want: []net.HardwareAddr{},
	}, {
		name: "interfaces err",
		err:  errTest,
	}}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			handle := NewMockWiFiHandle(t)
			handle.EXPECT().Interfaces().Return(test.interfaces, test.err).Once()

			got, err := wifiService.New(handle).GetAddresses()

			if test.err != nil {
				require.ErrorIs(t, err, test.err)
				require.ErrorContains(t, err, "getting interfaces")

				return
			}

			require.NoError(t, err)
			require.Equal(t, test.want, got)
		})
	}
}

func TestGetNames(t *testing.T) {
	t.Parallel()
	
	tests := []struct {
		name       string
		interfaces []*wifi.Interface
		err        error
		want       []string
	}{{
		name:       "one interface",
		interfaces: testOneInterface(),
		want:       []string{"wlan0"},
	}, {
		name:       "few interfaces",
		interfaces: testFewInterfaces(),
		want:       []string{"wlan0", "wlan1"},
	}, {
		name: "interface err",
		err:  errTest,
	}, {
		name: "no interfaces",
		want: []string{},
	}}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			handle := NewMockWiFiHandle(t)
			handle.EXPECT().Interfaces().Return(test.interfaces, test.err).Once()

			got, err := wifiService.New(handle).GetNames()

			if test.err != nil {
				require.ErrorIs(t, err, test.err)
				require.ErrorContains(t, err, "getting interfaces")
			
				return
			}

			require.NoError(t, err)
			require.Equal(t, test.want, got)
		})
	}
}
