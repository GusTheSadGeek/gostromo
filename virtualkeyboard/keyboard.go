package virtualkeyboard

import (
	"fmt"

	"github.com/GusTheSadGeek/gostromo/state"
	"github.com/grafov/evdev"
	"github.com/sashko/go-uinput"
	log "github.com/sirupsen/logrus"
)

type KeyEvent struct {
	Key uint16
	Op  int
}

var keyChan = make(chan *KeyEvent, 100)
var stpChan = make(chan bool, 1)
var keyboard uinput.Keyboard

var lookup = map[string]uint16{
	"A": uinput.KeyA,
	"B": uinput.KeyB,
	"C": uinput.KeyC,
	"D": uinput.KeyD,
	"E": uinput.KeyE,
	"F": uinput.KeyF,
	"G": uinput.KeyG,
	"H": uinput.KeyH,
	"I": uinput.KeyI,
	"J": uinput.KeyJ,
	"K": uinput.KeyK,
	"L": uinput.KeyL,
	"M": uinput.KeyM,
	"N": uinput.KeyN,
	"O": uinput.KeyO,
	"P": uinput.KeyP,
	"Q": uinput.KeyQ,
	"R": uinput.KeyR,
	"S": uinput.KeyS,
	"T": uinput.KeyT,
	"U": uinput.KeyU,
	"V": uinput.KeyV,
	"W": uinput.KeyW,
	"X": uinput.KeyX,
	"Y": uinput.KeyY,
	"Z": uinput.KeyZ,

	"0": uinput.Key0,
	"1": uinput.Key1,
	"2": uinput.Key2,
	"3": uinput.Key3,
	"4": uinput.Key4,
	"5": uinput.Key5,
	"6": uinput.Key6,
	"7": uinput.Key7,
	"8": uinput.Key8,
	"9": uinput.Key9,

	"=": uinput.KeyEqual,

	"Shift":      uinput.KeyLeftShift,
	"LeftShift":  uinput.KeyLeftShift,
	"RightShift": uinput.KeyRightShift,

	"LeftCtrl":  uinput.KeyLeftCtrl,
	"RightCtrl": uinput.KeyRightCtrl,

	"LeftAlt":  uinput.KeyLeftAlt,
	"RightAlt": uinput.KeyRightAlt,

	" ":     uinput.KeySpace,
	"space": uinput.KeySpace,
	"Space": uinput.KeySpace,

	"F1":  uinput.KeyF1,
	"F2":  uinput.KeyF2,
	"F3":  uinput.KeyF3,
	"F4":  uinput.KeyF4,
	"F5":  uinput.KeyF5,
	"F6":  uinput.KeyF6,
	"F7":  uinput.KeyF7,
	"F8":  uinput.KeyF8,
	"F9":  uinput.KeyF9,
	"F10": uinput.KeyF10,
	"F11": uinput.KeyF11,
	"F12": uinput.KeyF12,

	"Enter": uinput.KeyEnter,
	"Esc":   uinput.KeyEsc,

	"Tab": uinput.KeyTab,

	"Backslash": uinput.KeyBackslash,

	"-":             uinput.KeyMinus,
	"BackSpace":     uinput.KeyBackspace,
	"[":             uinput.KeyLeftBrace,
	"]":             uinput.KeyRightBrace,
	";":             uinput.KeySemicolon,
	"'":             uinput.KeyApostrophe,
	"~":             uinput.KeyGrave,
	",":             uinput.KeyComma,
	".":             uinput.KeyDot,
	"/":             uinput.KeySlash,
	"KeyKpAsterisk": uinput.KeyKpAsterisk,
	"KeyCapsLock":   uinput.KeyCapsLock,
	"KeyNumLock":    uinput.KeyNumLock,
	"KeyScrollLock": uinput.KeyScrollLock,
	"KeyKp7":        uinput.KeyKp7,
	"KeyKp8":        uinput.KeyKp8,
	"KeyKp9":        uinput.KeyKp9,
	"KeyKpMinus":    uinput.KeyKpMinus,
	"KeyKp4":        uinput.KeyKp4,
	"KeyKp5":        uinput.KeyKp5,
	"KeyKp6sc":      uinput.KeyKp6,
	"KeyKpPlus":     uinput.KeyKpPlus,
	"KeyKp1":        uinput.KeyKp1,
	"KeyKp2":        uinput.KeyKp2,
	"KeyKp3":        uinput.KeyKp3,
	"KeyKp0":        uinput.KeyKp0,
	"KeyKpDot":      uinput.KeyKpDot,

	"KeyHome":        uinput.KeyHome,
	"KeyUp":          uinput.KeyUp,
	"KeyPageUp":      uinput.KeyPageUp,
	"KeyLeft":        uinput.KeyLeft,
	"KeyRight":       uinput.KeyRight,
	"KeyEnd":         uinput.KeyEnd,
	"KeyDown":        uinput.KeyDown,
	"KeyPageDown":    uinput.KeyPageDown,
	"KeyInsert":      uinput.KeyInsert,
	"KeyDelete":      uinput.KeyDelete,
	"KeyMacro":       uinput.KeyMacro,
	"KeyMute":        uinput.KeyMute,
	"KeyVolumeDown":  uinput.KeyVolumeDown,
	"KeyVolumeUp":    uinput.KeyVolumeUp,
	"KeyKpEqual":     uinput.KeyKpEqual,
	"KeyKpPlusMinus": uinput.KeyKpPlusMinus,
	"KeyPause":       uinput.KeyPause,

	"KeyKpComma":   uinput.KeyKpComma,
	"KeyLeftMeta":  uinput.KeyLeftMeta,
	"KeyRightMeta": uinput.KeyRightMeta,
}

func Start() error {
	var err error

	keyboard, err = uinput.CreateKeyboard()
	if err != nil {
		return err
	}

	go VirtKeyboard()

	return err
}

func Stop() {
	stpChan <- true
}

func SendKeyPress(key string) {
	v, ok := lookup[key]
	if ok {
		q := KeyEvent{
			Key: v,
			Op:  2,
		}
		keyChan <- &q
		if state.GetDebug() {
			fmt.Printf("%s,", key)
		}

	}
}

func SendKeyDown(key string) {
	v, ok := lookup[key]
	if ok {
		q := KeyEvent{
			Key: v,
			Op:  1,
		}
		keyChan <- &q
		if state.GetDebug() {
			fmt.Printf("%s", key)
		}
	}
}

func SendKeyUp(key string) {
	v, ok := lookup[key]
	if ok {
		q := KeyEvent{
			Key: v,
			Op:  0,
		}
		keyChan <- &q
		if state.GetDebug() {
			fmt.Printf(",")
		}
	}
}

func PassThrough(event *evdev.InputEvent) {
	q := KeyEvent{
		Key: event.Code,
		Op:  int(event.Value),
	}
	keyChan <- &q
	if state.GetDebug() {
		fmt.Printf(",")
	}
}

func doKeyDown(key uint16) {
	log.Debugf("Vk Down %d", key)
	keyboard.KeyDown(key)
}

func doKeyUp(key uint16) {
	log.Debugf("Vk Up %d", key)
	keyboard.KeyUp(key)
}

func doKeyPress(key uint16) {
	log.Debugf("Vk Press %d", key)
	keyboard.KeyPress(key)
}

func VirtKeyboard() {
	for {
		select {
		case key := <-keyChan:
			switch key.Op {
			case 0:
				doKeyUp(key.Key)
			case 1:
				doKeyDown(key.Key)
			case 2:
				doKeyPress(key.Key)
			}

		case <-stpChan:
			return
		}

	}

}
