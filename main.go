package main

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/GusTheSadGeek/gostromo/config"
	"github.com/GusTheSadGeek/gostromo/inputdevice"
	"github.com/GusTheSadGeek/gostromo/key"
	"github.com/GusTheSadGeek/gostromo/state"
	"github.com/GusTheSadGeek/gostromo/virtualkeyboard"
	"github.com/grafov/evdev"

	log "github.com/sirupsen/logrus"
)

var debug bool

func main() {
	//	var err error
	log.SetFormatter(&log.TextFormatter{
		DisableColors:   true,
		TimestampFormat: "15:04:05.000",
	})

	log.SetLevel(log.WarnLevel)

	if len(os.Args) < 2 {
		fmt.Printf("Too few params\n")
		os.Exit(1)
	}
	configPath := os.Args[1]
	if _, err := os.Stat(configPath); errors.Is(err, os.ErrNotExist) {
		fmt.Printf("Cannot open %s : %v", configPath, err)
		os.Exit(1)
	}

	if len(os.Args) > 2 {
		a := os.Args[2]
		if strings.Contains(a, "D") { // print out the generated key presses
			debug = true
		}
		if strings.Contains(a, "d") {
			log.SetLevel(log.DebugLevel)
		}
		if strings.Contains(a, "i") {
			log.SetLevel(log.InfoLevel)
		}

		if strings.Contains(a, "C") { // Dump Config and Exit
			config.GetConfig(configPath)
			config.Dump()
			os.Exit(0)
		}
	}
	state.SetDebug(debug)

	key.InitKeys(configPath)

	inputChan := make(chan *evdev.InputEvent, 100)

	cfg := config.GetConfig(configPath)

	go inputdevice.FindAllRelaventDevices(cfg.VendorCode, cfg.ProductCode, []string{"EV_KEY"}, inputChan)

	// // One device does keys
	// go inputdevice.WatchDevice(cfg.VendorCode, cfg.ProductCode, []string{"EV_KEY"}, inputChan)
	// // One device does LEDs and Wheel
	// go inputdevice.WatchDevice(cfg.VendorCode, cfg.ProductCode, []string{"EV_LED", "EV_REL"}, inputChan)

	// This is the virtual device all the generated keys will be sent from
	virtualkeyboard.Start()

	// Flash the LEDS
	inputdevice.Flash(7, 100, 5)

	for {
		a := <-inputChan
		k, ok := key.Keys[a.Code]
		if ok {
			k.KeyEvent(a)
		} else {
			if cfg.PassThroughDefault {
				fmt.Printf("%v\n", a)
				virtualkeyboard.PassThrough(a)
			} else {
				fmt.Printf("Un handled key %s\n", a)
			}
		}
	}
}
