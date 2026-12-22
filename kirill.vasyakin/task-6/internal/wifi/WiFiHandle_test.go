package wifi_test

import (
	"github.com/mdlayher/wifi"
	mock "github.com/stretchr/testify/mock"
)

type MockWiFiHandle struct {
	mock.Mock
}

type MockWiFiHandle_Expecter struct {
	mock *mock.Mock
}

func (_m *MockWiFiHandle) EXPECT() *MockWiFiHandle_Expecter {
	return &MockWiFiHandle_Expecter{mock: &_m.Mock}
}

func (_m *MockWiFiHandle) Interfaces() ([]*wifi.Interface, error) {
	ret := _m.Called()

	if len(ret) == 0 {
		panic("no return value specified for Interfaces")
	}

	var r0 []*wifi.Interface
	var r1 error
	if rf, ok := ret.Get(0).(func() ([]*wifi.Interface, error)); ok {
		return rf()
	}
	if rf, ok := ret.Get(0).(func() []*wifi.Interface); ok {
		r0 = rf()
	} else {
		if ret.Get(0) != nil {
			r0 = ret.Get(0).([]*wifi.Interface)
		}
	}

	if rf, ok := ret.Get(1).(func() error); ok {
		r1 = rf()
	} else {
		r1 = ret.Error(1)
	}

	return r0, r1
}

type MockWiFiHandle_Interfaces_Call struct {
	*mock.Call
}

func (_e *MockWiFiHandle_Expecter) Interfaces() *MockWiFiHandle_Interfaces_Call {
	return &MockWiFiHandle_Interfaces_Call{Call: _e.mock.On("Interfaces")}
}

func (_c *MockWiFiHandle_Interfaces_Call) Run(run func()) *MockWiFiHandle_Interfaces_Call {
	_c.Call.Run(func(args mock.Arguments) {
		run()
	})
	return _c
}

func (_c *MockWiFiHandle_Interfaces_Call) Return(_a0 []*wifi.Interface, _a1 error) *MockWiFiHandle_Interfaces_Call {
	_c.Call.Return(_a0, _a1)
	return _c
}

func (_c *MockWiFiHandle_Interfaces_Call) RunAndReturn(run func() ([]*wifi.Interface, error)) *MockWiFiHandle_Interfaces_Call {
	_c.Call.Return(run)
	return _c
}

func NewMockWiFiHandle(t interface {
	mock.TestingT
	Cleanup(func())
}) *MockWiFiHandle {
	mock := &MockWiFiHandle{}
	mock.Mock.Test(t)

	t.Cleanup(func() { mock.AssertExpectations(t) })

	return mock
}
