package wifi_test

import (
	"errors"
	"net"
	"reflect"
	"testing"

	"github.com/RBorisov6/task-6/internal/wifi"
	mdwifi "github.com/mdlayher/wifi"
)

func TestGetAddresses(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		interfaces []*mdwifi.Interface
		want       []net.HardwareAddr
		wantErr    error
	}{
		{
			name: "addresses in interface order",
			interfaces: []*mdwifi.Interface{
				{HardwareAddr: net.HardwareAddr{0x02, 0, 0, 0, 0, 0x02}},
				{HardwareAddr: net.HardwareAddr{0x02, 0, 0, 0, 0, 0x01}},
			},
			want: []net.HardwareAddr{
				{0x02, 0, 0, 0, 0, 0x02},
				{0x02, 0, 0, 0, 0, 0x01},
			},
		},
		{
			name: "no interfaces",
			want: []net.HardwareAddr{},
		},
		{
			name:    "interfaces error",
			wantErr: errInterfaces,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			mock := &wifiHandleMock{
				interfaces: test.interfaces,
				err:        test.wantErr,
			}

			addresses, err := wifi.New(mock).GetAddresses()
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("GetAddresses error = %v, want %v", err, test.wantErr)
			}

			if !reflect.DeepEqual(addresses, test.want) {
				t.Errorf("GetAddresses addresses = %#v, want %#v", addresses, test.want)
			}

			if mock.calls != 1 {
				t.Errorf("Interfaces calls = %d, want 1", mock.calls)
			}
		})
	}
}
