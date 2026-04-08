package key

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/GusTheSadGeek/gostromo/config"
	"github.com/GusTheSadGeek/gostromo/inputdevice"
	"github.com/GusTheSadGeek/gostromo/state"
	"github.com/GusTheSadGeek/gostromo/virtualkeyboard"
	"github.com/grafov/evdev"
	log "github.com/sirupsen/logrus"
)

var LoopCount int
var LCMutex sync.Mutex

type Handler struct {
	Ch         chan *evdev.InputEvent
	stop       chan bool
	abort      chan bool
	thisKey    uint16
	macro      *config.KeyMacro
	redmacro   *config.KeyMacro
	greenmacro *config.KeyMacro
	bluemacro  *config.KeyMacro
	index      int
	currentKey map[string]bool
	timer      *time.Timer
	shift      int
	// latched    bool
	// latchFlag  bool
	shiftKeyOps   []KeyOps
	currentOpList *KeyOps
}

type KeyOps struct {
	latched   bool
	latchFlag bool
	opList    []Op
}

const (
	Up                 = 1
	Down               = 2
	Delay              = 3
	NoLoop             = 4
	LedOn              = 5
	LedOff             = 6
	ReloadConfig       = 7
	InitKeyCfg         = 8
	SetShift           = 9
	SaveShift          = 10
	SetCurrentKey      = 11
	ClearCurrentKey    = 12
	ClearAllCurrentKey = 13
	IncShift           = 14
	DecShift           = 15
	Press              = 16
	FlashLeds          = 17
)

type Op struct {
	Op  int
	Val int
	S   string
}

func NewKey(n uint16, macroCfg *config.KeyMacro) *Handler {
	h := Handler{
		Ch:          make(chan *evdev.InputEvent, 10),
		stop:        make(chan bool, 3),
		abort:       make(chan bool, 3),
		thisKey:     n,
		macro:       macroCfg,
		index:       0,
		currentKey:  make(map[string]bool),
		shift:       0,
		shiftKeyOps: make([]KeyOps, 4),
	}

	h.shiftKeyOps[0].opList = make([]Op, 0)
	h.shiftKeyOps[1].opList = make([]Op, 0)
	h.shiftKeyOps[2].opList = make([]Op, 0)
	h.shiftKeyOps[3].opList = make([]Op, 0)

	h.sequenceOps(0, macroCfg)

	h.currentOpList = &(h.shiftKeyOps[0])

	return &h
}

func (h *Handler) AddRed(red *config.KeyMacro) {
	h.redmacro = red
	h.sequenceOps(1, red)
}
func (h *Handler) AddGreen(green *config.KeyMacro) {
	h.greenmacro = green
	h.sequenceOps(2, green)
}
func (h *Handler) AddBlue(blue *config.KeyMacro) {
	h.bluemacro = blue
	h.sequenceOps(3, blue)
	h.bluemacro = blue
}

func (h *Handler) sequenceOps(shift int, macro *config.KeyMacro) {
	c := config.GetConfig("")

	h.shiftKeyOps[shift].latchFlag = macro.Toggle
	h.shiftKeyOps[shift].latched = false

	if macro.Duration == 0 {
		macro.Duration = c.DefaultDuration
	}
	if macro.Delay == 0 {
		macro.Delay = c.DefaultDelay
	}
	if macro.LoopDelay == 0 {
		macro.LoopDelay = c.DefaultLoopDelay
	}

	if log.GetLevel() >= log.InfoLevel {
		fmt.Printf("Key [%s] ld:%d ", LookUp0[h.thisKey], c.DefaultLoopDelay)
	}

	for i, v := range macro.Keys {
		if v.Duration == 0 {
			macro.Keys[i].Duration = macro.Duration
		}
		if macro.Keys[i].Delay == 0 {
			macro.Keys[i].Delay = macro.Delay
		}
	}

	for _, v := range macro.Keys {
		if log.GetLevel() >= log.InfoLevel {
			fmt.Printf("%s[%d]%d ", v.Key, v.Duration, v.Delay)
		}
		h.addCommands(shift, v)
	}
	if macro.Loop {
		h.addOp(shift, Delay, macro.LoopDelay, "")
	} else {
		h.addOp(shift, NoLoop, 0, "")
	}
	if log.GetLevel() >= log.InfoLevel {

		fmt.Printf("\n")
	}
}

func (h *Handler) Stop() {
	log.Debugf("Stop Called [%s]", LookUp0[h.thisKey])
	h.stop <- true
}
func (h *Handler) Abort() {
	log.Debugf("Abort Called [%s]", LookUp0[h.thisKey])
	h.abort <- true
}

func (h *Handler) clearStopChan() {
	for len(h.stop) > 0 {
		<-h.stop
	}
}

func (h *Handler) KeyEvent(event *evdev.InputEvent) {
	LCMutex.Lock()
	log.Debugf("Loop count = %d", LoopCount)
	LCMutex.Unlock()

	h.shift = state.GetShiftState()
	h.currentOpList = &(h.shiftKeyOps[h.shift])
	switch event.Value {
	case 1, -1:
		// Key pressed down
		if h.currentOpList.latchFlag {
			h.currentOpList.latched = !h.currentOpList.latched
			log.Debugf("Latched = %v", h.currentOpList.latched)
			if h.currentOpList.latched {
				state.StartLatchRunning()
				h.clearStopChan()
				go h.loop2()
			}
		} else {
			h.clearStopChan()
			go h.loop2()
		}

	case 0:
		log.Debugf("Stop Sent [%s]", LookUp0[h.thisKey])
		h.stop <- true
	}
}

func (h *Handler) startTimer(n int) {
	log.Debugf("Timer %d", n)
	if n == 0 {
		h.timer = time.NewTimer(time.Duration(1) * time.Nanosecond)
	} else {
		h.timer = time.NewTimer(time.Duration(n) * time.Millisecond)
	}
	// go h.tickWait()
}

func (h *Handler) loop2() {
	LCMutex.Lock()
	LoopCount += 1
	LCMutex.Unlock()
	log.Debugf("Key [%s] loop start", LookUp0[h.thisKey])

	h.index = 0
	h.startTimer(0)

	for {
		select {
		case <-h.timer.C:
			delay := 0
			for delay == 0 {
				h.shift = state.GetShiftState()
				h.currentOpList = &(h.shiftKeyOps[h.shift])
				//				shiftState := state.GetShiftState()
				//				opList := h.opList[shiftState]
				if len(h.currentOpList.opList) == 0 {
					h.currentOpList = &h.shiftKeyOps[0]
				}
				delay = h.processOp(h.currentOpList.opList[h.index])
				h.index += 1
				if h.index >= len(h.currentOpList.opList) {
					h.index = 0
				}
			}
			if delay == -999 {
				goto Exit
			}
			// If delay < 0 then this means stop looping
			if delay > 0 {
				h.startTimer(delay)
			}

		case <-h.stop:
			if h.currentOpList.latchFlag {
				log.Debugf("Latch = %v ", h.currentOpList.latched)
				if h.currentOpList.latched {
					continue
				}
				state.StopLatchRunning()
			}
			h.abortCurrentMacro()
			h.timer.Stop()
			goto Exit

		case <-h.abort:
			if h.currentOpList.latchFlag {
				state.StopLatchRunning()
			}
			h.abortCurrentMacro()
			h.timer.Stop()
			goto Exit

		}
	}
Exit:
	LCMutex.Lock()
	LoopCount -= 1
	LCMutex.Unlock()
	log.Debugf("Key [%s] loop exit", LookUp0[h.thisKey])
}

func (h *Handler) abortCurrentMacro() {
	if len(h.currentKey) > 0 {
		for k := range h.currentKey {
			virtualkeyboard.SendKeyUp(k)
			if k == "ShiftRed" {
				state.RevertShiftState()
			}
		}
	}
	h.currentKey = make(map[string]bool)
	if state.GetDebug() {
		fmt.Printf("\n")
	}
}

var LookUp0 = map[uint16]string{
	15: "01",
	16: "02",
	17: "03",
	18: "04",
	19: "05",

	58: "06",
	30: "07",
	31: "08",
	32: "09",
	33: "10",

	42: "11",
	44: "12",
	45: "13",
	46: "14",

	56: "red",
	57: "thumb",

	274:  "wheel",
	1000: "wheelF",
	1001: "wheelB",

	103: "up",
	105: "left",
	106: "right",
	108: "down",
}

var LookUp1 = map[string]uint16{
	"01": 15,
	"02": 16,
	"03": 17,
	"04": 18,
	"05": 19,

	"06": 58,
	"07": 30,
	"08": 31,
	"09": 32,
	"10": 33,

	"11": 42,
	"12": 44,
	"13": 45,
	"14": 46,

	"red":   56,
	"thumb": 57,

	"wheel":  274,
	"wheelF": 1001,
	"wheelB": 1000,

	"up":    103,
	"left":  105,
	"right": 106,
	"down":  108,
}

var Keys = make(map[uint16]*Handler)

func InitKeys(configPath string) {
	cfg := config.GetConfig(configPath)

	for _, j := range Keys {
		j.Abort()
	}
	time.Sleep(10 * time.Millisecond)

	for k, v := range cfg.KeyMakros {
		if strings.HasPrefix(k, "KEY_") {
			q := uint16(evdev.Ecode(k))
			Keys[q] = NewKey(q, &v)
		} else {
			q, ok := LookUp1[k]
			if ok {
				Keys[q] = NewKey(q, &v)
			} else {
				log.Warnf("Unexpected key macro [ '%s' ]", k)
			}
		}
	}
	for k, v := range cfg.RedMakros {
		q, ok := LookUp1[k]
		if ok {
			_, ok := Keys[q]
			if ok {
				Keys[q].AddRed(&v)
			} else {
				log.Warnf("no base for red key macro [ '%s' ]", k)
			}
		} else {
			log.Warnf("Unexpected red key macro [ '%s' ]", k)
		}
	}

	for k, v := range cfg.BlueMakros {
		q, ok := LookUp1[k]
		if ok {
			_, ok := Keys[q]
			if ok {
				Keys[q].AddBlue(&v)
			} else {
				log.Warnf("no base for blue key macro [ '%s' ]", k)
			}
		} else {
			log.Warnf("Unexpected blue key macro [ '%s' ]", k)
		}
	}

	for k, v := range cfg.GreenMakros {
		q, ok := LookUp1[k]
		if ok {
			_, ok := Keys[q]
			if ok {
				Keys[q].AddGreen(&v)
			} else {
				log.Warnf("no base for green key macro [ '%s' ]", k)
			}
		} else {
			log.Warnf("Unexpected green key macro [ '%s' ]", k)
		}
	}

}

func (h *Handler) addOp(shift int, thisOp int, val int, s string) {
	op := Op{
		Op:  thisOp,
		Val: val,
		S:   s,
	}
	h.shiftKeyOps[shift].opList = append(h.shiftKeyOps[shift].opList, op)
}

func (h *Handler) addCommands(shift int, k config.KeyOp) {

	switch k.Mod {
	case "ReloadConfig":
		h.addOp(shift, LedOn, 255, "")
		h.addOp(shift, ReloadConfig, 0, "")

	case "ShiftRed":
		h.addOp(shift, SaveShift, 0, "")
		h.addOp(shift, SetShift, 1, "")
		h.addOp(shift, SetCurrentKey, 0, "ShiftRed")

	case "ShiftGreen":
		h.addOp(shift, SetShift, 2, "")
	case "ShiftBlue":
		h.addOp(shift, SetShift, 3, "")

	case "NoShift":
		h.addOp(shift, SetShift, 0, "")
		h.addOp(shift, Delay, k.Delay, "")

	case "ShiftF":
		h.addOp(shift, IncShift, 0, "")

	case "ShiftB":
		h.addOp(shift, DecShift, 0, "")

	case "Delay":
		h.addOp(shift, Delay, k.Delay, "")

	case "Down":
		h.addOp(shift, Down, 0, k.Key)
		h.addOp(shift, SetCurrentKey, 0, k.Key)
		h.addOp(shift, Delay, k.Delay, "")

	case "Up":
		h.addOp(shift, Up, 0, k.Key)
		h.addOp(shift, ClearCurrentKey, 0, k.Key)
		h.addOp(shift, Delay, k.Delay, "")

	case "Press", "":
		if len(k.Extra) > 0 {
			// Shift/alt/sys/ctl etc
			for _, j := range k.Extra {
				h.addOp(shift, Down, 0, j)
				h.addOp(shift, SetCurrentKey, 0, j)
			}
		}

		h.addOp(shift, Down, 0, k.Key)
		h.addOp(shift, SetCurrentKey, 0, k.Key)
		h.addOp(shift, Delay, k.Duration, "")
		h.addOp(shift, ClearCurrentKey, 0, k.Key)
		h.addOp(shift, Up, 0, k.Key)

		if len(k.Extra) > 0 {
			for _, j := range k.Extra {
				h.addOp(shift, ClearCurrentKey, 0, j)
				h.addOp(shift, Up, 0, j)
			}
		}
		h.addOp(shift, Delay, k.Delay, "")
	}
}

func (h *Handler) processOp(op Op) int {
	delay := 0
	switch op.Op {
	case Press:
		log.Debugf("Press: %s", op.S)
		virtualkeyboard.SendKeyPress(op.S)

	case Up:
		log.Debugf("Up: %s", op.S)
		virtualkeyboard.SendKeyUp(op.S)

	case Down:
		log.Debugf("Down: %s", op.S)
		virtualkeyboard.SendKeyDown(op.S)

	case Delay:
		log.Debugf("Delay: %d", op.Val)
		delay = op.Val

	case NoLoop:
		delay = -99 // This stops the looping

	case LedOn:
		inputdevice.SetLEDS(uint8(op.Val))

	case LedOff:
		inputdevice.ClearLEDS(uint8(op.Val))

	case ReloadConfig:
		config.ReloadConfig()
		InitKeys("")
		inputdevice.Flash(7, 10, 10)
		state.SetShiftState(0)
		delay = -999

	case InitKeyCfg:
		InitKeys("")

	case SetShift:
		state.SetShiftState(op.Val)

	case SaveShift:
		state.SaveShiftState()

	case SetCurrentKey:
		h.currentKey[op.S] = true

	case ClearCurrentKey:
		delete(h.currentKey, op.S)

	case ClearAllCurrentKey:
		h.currentKey = make(map[string]bool)

	case IncShift:
		state.IncShiftState()
		delay = -999 // This exits the loop

	case DecShift:
		state.DecShiftState()
		delay = -999 // This exits the loop

	}
	return delay
}
