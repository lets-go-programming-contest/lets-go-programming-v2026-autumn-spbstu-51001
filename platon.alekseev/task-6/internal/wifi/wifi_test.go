package wifi_test

import (
	"errors"
	"net"
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"

	service "github.com/swagainator/task-6/internal/wifi"
)

//go:generate mockery --all --testonly --quiet --outpkg wifi_test --output .

var errInterfaces = errors.New("interfaces unavailable")

func TestNew(t *testing.T) {
	t.Parallel()

	handle := NewWiFiHandle(t)
	require.Same(t, handle, service.New(handle).WiFi)
}

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	ifaces := mockIfaces(t)
	want := []net.HardwareAddr{ifaces[0].HardwareAddr, ifaces[1].HardwareAddr}

	checkInterfaces(t, service.WiFiService.GetAddresses, ifaces, want)
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	checkInterfaces(t, service.WiFiService.GetNames, mockIfaces(t), []string{"wlan0", "wlp2s0"})
}

func mockIfaces(t *testing.T) []*wifi.Interface {
	t.Helper()

	firstMAC, err := net.ParseMAC("02:00:00:00:00:01")
	require.NoError(t, err)

	secondMAC, err := net.ParseMAC("02:00:00:00:00:02")
	require.NoError(t, err)

	return []*wifi.Interface{
		{Name: "wlan0", HardwareAddr: firstMAC},
		{Name: "wlp2s0", HardwareAddr: secondMAC},
	}
}

func checkInterfaces[T any](
	t *testing.T,
	get func(service.WiFiService) ([]T, error),
	ifaces []*wifi.Interface,
	want []T,
) {
	t.Helper()

	tests := []struct {
		name   string
		ifaces []*wifi.Interface
		want   []T
		err    error
	}{
		{name: "returns values in interface order", ifaces: ifaces, want: want},
		{name: "empty interface slice", ifaces: []*wifi.Interface{}},
		{name: "nil interface slice"},
		{name: "interfaces failure", err: errInterfaces},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			handle := NewWiFiHandle(t)
			handle.On("Interfaces").Return(tc.ifaces, tc.err).Once()

			got, err := get(service.New(handle))
			if tc.err != nil {
				require.Nil(t, got)
				require.ErrorIs(t, err, tc.err)
				require.ErrorContains(t, err, "getting interfaces")

				return
			}

			require.NoError(t, err)

			if tc.want == nil {
				require.NotNil(t, got)
				require.Empty(t, got)

				return
			}

			require.Equal(t, tc.want, got)
		})
	}
}
