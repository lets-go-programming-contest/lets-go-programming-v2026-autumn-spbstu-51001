package wifi_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/RBorisov6/task-6/internal/wifi"
	mdwifi "github.com/mdlayher/wifi"
)

var errInterfaces = errors.New("reading interfaces failed")

type wifiHandleMock struct {
	interfaces []*mdwifi.Interface
	err        error
	calls      int
}

func (mock *wifiHandleMock) Interfaces() ([]*mdwifi.Interface, error) {
	mock.calls++

	return mock.interfaces, mock.err
}

func TestGetNames(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		interfaces []*mdwifi.Interface
		want       []string
		wantErr    error
	}{
		{
			name: "names in interface order",
			interfaces: []*mdwifi.Interface{
				{Name: "wlan1"},
				{Name: "wlan0"},
			},
			want: []string{"wlan1", "wlan0"},
		},
		{
			name: "no interfaces",
			want: []string{},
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

			names, err := wifi.New(mock).GetNames()
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("GetNames error = %v, want %v", err, test.wantErr)
			}

			if !reflect.DeepEqual(names, test.want) {
				t.Errorf("GetNames names = %#v, want %#v", names, test.want)
			}

			if mock.calls != 1 {
				t.Errorf("Interfaces calls = %d, want 1", mock.calls)
			}
		})
	}
}
