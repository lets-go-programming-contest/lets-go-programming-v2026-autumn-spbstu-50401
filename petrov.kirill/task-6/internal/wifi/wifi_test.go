package wifi_test

import (
	"errors"
	"net"
	"testing"

	fiwi "github.com/alphabo1/task-6/internal/wifi"
	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
)

var errr = errors.New("err")

type tst struct {
	nam string
	ifc []*wifi.Interface
	moc error
	exp []string
}

type tst1 struct {
	nam string
	ifc []*wifi.Interface
	moc error
	exp []net.HardwareAddr
}

func TestGA(t *testing.T) {
	t.Parallel()

	var lstTst1 []tst1
	lstTst1 = append(lstTst1, tst1{
		nam: "first",
		ifc: []*wifi.Interface{
			{HardwareAddr: net.HardwareAddr{0, 0, 0, 0, 0, 0}},
			{HardwareAddr: net.HardwareAddr{1, 2, 3, 3, 2, 1}},
			{HardwareAddr: net.HardwareAddr{1, 1, 1, 1, 1, 1}},
		},
		moc: nil,
		exp: []net.HardwareAddr{
			{0, 0, 0, 0, 0, 0},
			{1, 2, 3, 3, 2, 1},
			{1, 1, 1, 1, 1, 1},
		},
	})
	lstTst1 = append(lstTst1, tst1{
		nam: "second",
		ifc: []*wifi.Interface{},
		moc: nil,
		exp: []net.HardwareAddr{},
	})
	lstTst1 = append(lstTst1, tst1{
		nam: "third",
		ifc: nil,
		moc: errr,
		exp: nil,
	})

	for _, i := range lstTst1 {
		t.Run(i.nam, func(t *testing.T) {
			t.Parallel()
			moc := fiwi.NewMockWiFiHandle(t)
			moc.On("Interfaces").Return(i.ifc, i.moc).Once()
			ser := fiwi.New(moc)
			res, err := ser.GetAddresses()

			if i.moc != nil {
				require.ErrorIs(t, err, i.moc)
			} else {
				require.NoError(t, err)
			}

			require.Equal(t, i.exp, res)
		})
	}
}

func TestGN(t *testing.T) {
	t.Parallel()

	var lstTst []tst
	lstTst = append(lstTst, tst{
		nam: "empty",
		ifc: []*wifi.Interface{},
		moc: nil,
		exp: []string{},
	})
	lstTst = append(lstTst, tst{
		nam: "good",
		ifc: []*wifi.Interface{
			{Name: "wlan0"},
			{Name: "wlan1"},
		},
		moc: nil,
		exp: []string{"wlan0", "wlan1"},
	})
	lstTst = append(lstTst, tst{
		nam: "error",
		ifc: nil,
		moc: errr,
		exp: nil,
	})

	for _, i := range lstTst {
		t.Run(i.nam, func(t *testing.T) {
			t.Parallel()
			moc := fiwi.NewMockWiFiHandle(t)
			moc.On("Interfaces").Return(i.ifc, i.moc).Once()
			ser := fiwi.New(moc)
			res, err := ser.GetNames()

			if i.moc != nil {
				require.ErrorIs(t, err, i.moc)
			} else {
				require.NoError(t, err)
			}

			require.Equal(t, i.exp, res)
		})
	}
}
