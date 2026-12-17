package wifi_test

import (
	"fmt"
	"testing"

	wifilib "github.com/mdlayher/wifi"
	"github.com/stretchr/testify/mock"
)

type MockWiFiHandle struct {
	mock.Mock
}

func (handle *MockWiFiHandle) Interfaces() ([]*wifilib.Interface, error) {
	returns := handle.Called()
	if len(returns) == 0 {
		panic("no return value specified for Interfaces")
	}

	if callback, ok := returns.Get(0).(func() ([]*wifilib.Interface, error)); ok {
		return callback()
	}

	var interfaces []*wifilib.Interface

	switch value := returns.Get(0).(type) {
	case func() []*wifilib.Interface:
		interfaces = value()
	case []*wifilib.Interface:
		interfaces = value
	case nil:
	default:
		panic(fmt.Sprintf("unexpected Interfaces return type: %T", value))
	}

	var err error

	if callback, ok := returns.Get(1).(func() error); ok {
		err = callback()
	} else {
		err = returns.Error(1)
	}

	if err != nil {
		return interfaces, fmt.Errorf("mock Interfaces: %w", err)
	}

	return interfaces, nil
}

func NewMockWiFiHandle(t *testing.T) *MockWiFiHandle {
	t.Helper()

	handle := &MockWiFiHandle{}
	handle.Mock.Test(t)

	t.Cleanup(func() { handle.AssertExpectations(t) })

	return handle
}
