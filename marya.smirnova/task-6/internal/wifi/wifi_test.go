package wifi_test

import (
	"errors"
	"net"
	"reflect"
	"testing"

	"github.com/SmirnovaMarya/task-6/internal/wifi"
	mdwifi "github.com/mdlayher/wifi"
)

type mockWiFi struct {
	interfaces []*mdwifi.Interface
	err        error
	calls      int
}

func (mock *mockWiFi) Interfaces() ([]*mdwifi.Interface, error) {
	mock.calls++
	return mock.interfaces, mock.err
}

func TestGetAddresses(t *testing.T) {
	first, err := net.ParseMAC("00:11:22:33:44:55")
	if err != nil {
		t.Fatal(err)
	}
	second, err := net.ParseMAC("aa:bb:cc:dd:ee:ff")
	if err != nil {
		t.Fatal(err)
	}
	sourceErr := errors.New("interfaces unavailable")

	testCases := []struct {
		name       string
		interfaces []*mdwifi.Interface
		err        error
		want       []net.HardwareAddr
		wantErr    error
	}{
		{
			name: "returns addresses",
			interfaces: []*mdwifi.Interface{
				{HardwareAddr: first},
				{HardwareAddr: second},
			},
			want: []net.HardwareAddr{first, second},
		},
		{
			name: "returns no addresses",
			want: []net.HardwareAddr{},
		},
		{
			name:    "interfaces error",
			err:     sourceErr,
			wantErr: sourceErr,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mock := &mockWiFi{interfaces: tc.interfaces, err: tc.err}
			got, gotErr := wifi.New(mock).GetAddresses()
			assertResult(t, got, gotErr, tc.want, tc.wantErr)
			if mock.calls != 1 {
				t.Errorf("expected Interfaces to be called once, got %d calls", mock.calls)
			}
		})
	}
}

func TestGetNames(t *testing.T) {
	sourceErr := errors.New("interfaces unavailable")

	testCases := []struct {
		name       string
		interfaces []*mdwifi.Interface
		err        error
		want       []string
		wantErr    error
	}{
		{
			name: "returns names",
			interfaces: []*mdwifi.Interface{
				{Name: "wlan0"},
				{Name: "wlan1"},
			},
			want: []string{"wlan0", "wlan1"},
		},
		{
			name: "returns no names",
			want: []string{},
		},
		{
			name:    "interfaces error",
			err:     sourceErr,
			wantErr: sourceErr,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mock := &mockWiFi{interfaces: tc.interfaces, err: tc.err}
			got, gotErr := wifi.New(mock).GetNames()
			assertResult(t, got, gotErr, tc.want, tc.wantErr)
			if mock.calls != 1 {
				t.Errorf("expected Interfaces to be called once, got %d calls", mock.calls)
			}
		})
	}
}

func assertResult[T any](t *testing.T, got T, gotErr error, want T, wantErr error) {
	t.Helper()
	if wantErr == nil {
		if gotErr != nil {
			t.Fatalf("unexpected error: %v", gotErr)
		}
	} else if !errors.Is(gotErr, wantErr) {
		t.Fatalf("expected error %v, got %v", wantErr, gotErr)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("expected %#v, got %#v", want, got)
	}
}
