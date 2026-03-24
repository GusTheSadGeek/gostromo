package state

import (
	"sync"
	"time"
)

var stopLatch bool
var latchMutex sync.Mutex
var running int

func StartLatchRunning() {
	latchMutex.Lock()
	defer latchMutex.Unlock()

	running += 1
	if running > 1 {
		return
	}
	stopLatch = false
	go loop()
}

func StopLatchRunning() {
	latchMutex.Lock()
	defer latchMutex.Unlock()

	if running == 0 {
		return
	}
	running -= 1
	if running != 0 {
		return
	}
	stopLatch = true
}

func loop() {
	i := 1
	for {
		latchMutex.Lock()
		stop := stopLatch
		latchMutex.Unlock()
		if stop {
			break
		}

		updateLeds(i)
		i += 1
		if i > 3 {
			i = 1
		}
		time.Sleep(time.Millisecond * 100)
	}
	updateLeds(shift)
}
