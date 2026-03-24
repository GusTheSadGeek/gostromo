package state

import (
	"sync"

	"github.com/GusTheSadGeek/gostromo/inputdevice"
)

var shift = 0
var savedShift = -1
var shiftMutex sync.Mutex

func SetShiftState(n int) {
	shiftMutex.Lock()
	defer shiftMutex.Unlock()

	shift = n
	updateLeds(shift)
}

func GetShiftState() int {
	shiftMutex.Lock()
	defer shiftMutex.Unlock()

	return shift
}

func SaveShiftState() {
	shiftMutex.Lock()
	defer shiftMutex.Unlock()

	savedShift = shift
}

func IncShiftState() {
	shiftMutex.Lock()
	defer shiftMutex.Unlock()

	shift += 1
	if shift > 3 {
		shift = 0
	}
	updateLeds(shift)
}

func DecShiftState() {
	shiftMutex.Lock()
	defer shiftMutex.Unlock()

	shift -= 1
	if shift < 0 {
		shift = 3
	}
	updateLeds(shift)
}

func RevertShiftState() {
	shiftMutex.Lock()
	defer shiftMutex.Unlock()

	shift = savedShift
	savedShift = -1
	if shift == -1 {
		shift = 0
	}
	updateLeds(shift)
}

func updateLeds(x int) {
	switch x {
	case 0:
		inputdevice.ClearLEDS(255)
	case 1:
		inputdevice.RedLED(1)
		inputdevice.GreenLED(0)
		inputdevice.BlueLED(0)
	case 2:
		inputdevice.RedLED(0)
		inputdevice.GreenLED(1)
		inputdevice.BlueLED(0)
	case 3:
		inputdevice.RedLED(0)
		inputdevice.GreenLED(0)
		inputdevice.BlueLED(1)
	}
}
