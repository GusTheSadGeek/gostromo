package inputdevice

import (
	"time"

	"github.com/GusTheSadGeek/gostromo/config"
	"github.com/grafov/evdev"
)

var ledDevice *evdev.InputDevice

func SetLedDevice(device *evdev.InputDevice) {
	ledDevice = device
}

func ClearLEDS(v uint8) {
	if (v & 1) > 0 {
		RedLED(0)
	}
	if (v & 2) > 0 {
		GreenLED(0)
	}
	if (v & 4) > 0 {
		BlueLED(0)
	}
}

func SetLEDS(v uint8) {
	if (v & 1) > 0 {
		RedLED(1)
	}
	if (v & 2) > 0 {
		GreenLED(1)
	}
	if (v & 4) > 0 {
		BlueLED(1)
	}
}

func RedLED(val int) {
	c := config.GetConfig("")
	l := uint16(evdev.Ecode(c.RedLed))
	setLED(l, val)
}
func BlueLED(val int) {
	c := config.GetConfig("")
	l := uint16(evdev.Ecode(c.RedLed))
	setLED(l, val)
}
func GreenLED(val int) {
	c := config.GetConfig("")
	l := uint16(evdev.Ecode(c.RedLed))
	setLED(l, val)
}

func Flash(val uint8, d int, count int) {
	for range count {
		SetLEDS(val)
		time.Sleep(time.Duration(d) * time.Millisecond)
		ClearLEDS(val)
		time.Sleep(time.Duration(d) * time.Millisecond)
	}
}

func setLED(led uint16, val int) error {
	if ledDevice == nil {
		return nil
	}

	device, err := evdev.Open(ledDevice.Fn)
	if err != nil {
		return err
	}
	defer device.File.Close()

	var v int32
	if val == 0 {
		v = 0
	} else {
		v = 1
	}
	e := evdev.InputEvent{
		Value: v,
		Code:  led,
		Type:  evdev.EV_LED,
	}
	err = device.WriteOne(&e)
	return err
}
