package wifi_test

import (
	"errors"
	"net"
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"

	myWifi "github.com/ahahhaha67/lets-go-programming-v2026-autumn-spbstu-51001/ivan.krivoshapov/task-6/internal/wifi"
)

var errInterfaces = errors.New("cannot list interfaces")

func TestWiFiService(t *testing.T) {
	t.Parallel()

	first, err := net.ParseMAC("aa:bb:cc:dd:ee:ff")
	require.NoError(t, err)

	second, err := net.ParseMAC("00:11:22:33:44:55")
	require.NoError(t, err)

	tests := []struct {
		name       string
		interfaces []*wifi.Interface
		addresses  []net.HardwareAddr
		names      []string
		err        error
	}{
		{
			name: "ordered_with_duplicates",
			interfaces: []*wifi.Interface{
				{Name: "wlan1", HardwareAddr: first},
				{Name: "wlan0", HardwareAddr: second},
				{Name: "wlan0", HardwareAddr: second},
			},
			addresses: []net.HardwareAddr{first, second, second},
			names:     []string{"wlan1", "wlan0", "wlan0"},
		},
		{
			name:       "missing_fields",
			interfaces: []*wifi.Interface{{}},
			addresses:  []net.HardwareAddr{nil},
			names:      []string{""},
		},
		{
			name:      "empty",
			addresses: []net.HardwareAddr{},
			names:     []string{},
		},
		{
			name: "interfaces_error",
			err:  errInterfaces,
		},
	}

	for _, test := range tests {
		t.Run("GetAddresses/"+test.name, func(t *testing.T) {
			t.Parallel()

			service := newService(t, test.interfaces, test.err)
			addresses, err := service.GetAddresses()

			if test.err != nil {
				require.ErrorIs(t, err, test.err)
				require.Nil(t, addresses)

				return
			}

			require.NoError(t, err)
			require.Equal(t, test.addresses, addresses)
		})

		t.Run("GetNames/"+test.name, func(t *testing.T) {
			t.Parallel()

			service := newService(t, test.interfaces, test.err)
			names, err := service.GetNames()

			if test.err != nil {
				require.ErrorIs(t, err, test.err)
				require.Nil(t, names)

				return
			}

			require.NoError(t, err)
			require.Equal(t, test.names, names)
		})
	}
}

func newService(t *testing.T, interfaces []*wifi.Interface, err error) myWifi.WiFiService {
	t.Helper()

	mockWiFi := NewWiFiHandle(t)
	mockWiFi.On("Interfaces").Return(interfaces, err).Once()

	return myWifi.New(mockWiFi)
}
