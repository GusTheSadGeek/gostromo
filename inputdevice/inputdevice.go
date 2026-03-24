package inputdevice

import (
	"errors"
	"fmt"
	"strings"
	"syscall"
	"time"

	"github.com/grafov/evdev"
	log "github.com/sirupsen/logrus"
)

const (
	WheelForward  = 1001
	WheelBackward = 1000
)

// Listing accessible input devices.
func FindNostromoInputDevices() ([]*evdev.InputDevice, error) {
	NostromoDevices := make([]*evdev.InputDevice, 0)

	// This appears to open the devices to get info - but never closes
	devices, err := evdev.ListInputDevices()
	if err == nil {
		for _, dev := range devices {
			if strings.Contains(dev.Name, "Nostromo SpeedPad2") {
				NostromoDevices = append(NostromoDevices, dev)
				fmt.Printf("%s %s %s\n", dev.Fn, dev.Name, dev.Phys)
			}
			dev.File.Close()
		}
	}

	return NostromoDevices, err
}

var hint = false

func WatchDevice(Vendor uint16, Product uint16, Support []string, ch chan<- *evdev.InputEvent) error {
	for {

		devs, err := evdev.ListInputDevices()
		if err != nil {
			return err
		}

	DevLoop:
		for _, dev := range devs {
			if !(dev.Vendor == uint16(Vendor) && dev.Product == uint16(Product)) {
				continue DevLoop
			}
		SupportLoop:
			for _, s := range Support {
				cap, ok := dev.Capabilities[s]
				if !ok {
					continue DevLoop
				}
				for _, v := range cap {
					if len(v) > 0 {
						// There are some actual keys supported
						continue SupportLoop
					}
				}
				break SupportLoop
			}
			// Reach here and device supports all required
			fmt.Printf("Found %s device\n", Support[0])
			log.Infof("%s %s %s %v", dev.Fn, dev.Name, dev.Phys, Support)
			hint = false
			if Support[0] == "EV_LED" {
				SetLedDevice(dev)
			}
			dev.SetRepeatRate(0, 0)

			WatchInputKeyboard(dev, ch)

			break DevLoop
		}
		if !hint {
			fmt.Printf("Looking for device.. Is it connected ?. Do I have r/w access to it ? (try runnig with sudo)\n")
		}
		hint = true
		time.Sleep(2 * time.Second)
	}

}

// Same function used for wheel & keyboard
func WatchInputKeyboard(d *evdev.InputDevice, ch chan<- *evdev.InputEvent) {

	device, err := evdev.Open(d.Fn)
	if err != nil {
		log.Errorf("%v", err)
		return
	}

	err = device.Grab()
	if err != nil {
		device.Release()
		device.File.Close()
		log.Errorf("%v", err)
		return
	}

	for {
		e, err := device.ReadOne()
		if err != nil {
			log.Errorf("%v", err)
			if errors.Is(err, syscall.ENODEV) {
				break
			}
		}

		// Key
		if e.Type == evdev.EV_KEY {
			switch e.Value {
			case 0, 1: // 0 == KeyUp, 1 == KeyDown
				ch <- e
			default:
				log.Infof("%v", e)
				// ignore all the others Values for Keys
			}
		}

		// Wheel
		if e.Type == evdev.EV_REL {
			// Map code to what the wheel did
			switch e.Value {
			case -1:
				e.Code = WheelBackward // Wheel Backwards
				ch <- e
			case 1:
				e.Code = WheelForward // Wheel Forwards
				ch <- e
			default:
				// ignored
			}
		}

	}
	device.Release()
	device.File.Close()
}
