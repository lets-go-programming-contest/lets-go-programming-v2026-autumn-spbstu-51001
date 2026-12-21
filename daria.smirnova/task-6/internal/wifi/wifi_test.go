package wifi_test

import (
	"net"
	"os"
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"

	service "github.com/dassrm/task-6/internal/wifi"
)

//go:generate mockery --name WiFiHandle --testonly --quiet --outpkg wifi_test --output .

func TestWiFiService(t *testing.T) {
	t.Parallel()

	first := net.HardwareAddr{2, 0, 0, 0, 0, 1}
	second := net.HardwareAddr{2, 0, 0, 0, 0, 2}

	tests := []struct {
		name       string
		interfaces []*wifi.Interface
		names      []string
		addresses  []net.HardwareAddr
		err        error
	}{
		{
			name: "preserve interface order",
			interfaces: []*wifi.Interface{
				{Name: "wlan1", HardwareAddr: second},
				{Name: "wlan0", HardwareAddr: first},
			},
			names:     []string{"wlan1", "wlan0"},
			addresses: []net.HardwareAddr{second, first},
		},
		{
			name:      "no interfaces",
			names:     []string{},
			addresses: []net.HardwareAddr{},
		},
		{
			name:       "keep missing address",
			interfaces: []*wifi.Interface{{Name: "wlan0"}},
			names:      []string{"wlan0"},
			addresses:  []net.HardwareAddr{nil},
		},
		{
			name:       "ignore partial results on error",
			interfaces: []*wifi.Interface{{Name: "wlan0", HardwareAddr: first}},
			err:        os.ErrPermission,
		},
	}

	for _, tt := range tests {
		t.Run("GetNames/"+tt.name, func(t *testing.T) {
			t.Parallel()

			handle := NewWiFiHandle(t)

			handle.On("Interfaces").Return(tt.interfaces, tt.err).Once()

			names, err := service.New(handle).GetNames()

			require.ErrorIs(t, err, tt.err)
			require.Equal(t, tt.names, names)
		})

		t.Run("GetAddresses/"+tt.name, func(t *testing.T) {
			t.Parallel()

			handle := NewWiFiHandle(t)

			handle.On("Interfaces").Return(tt.interfaces, tt.err).Once()

			addresses, err := service.New(handle).GetAddresses()

			require.ErrorIs(t, err, tt.err)
			require.Equal(t, tt.addresses, addresses)
		})
	}
}
