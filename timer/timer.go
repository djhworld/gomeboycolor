package timer

import (
	"fmt"
	"log"

	"github.com/djhworld/gomeboycolor/components"
	"github.com/djhworld/gomeboycolor/constants"
	"github.com/djhworld/gomeboycolor/types"
)

const (
	DIV_REGISTER  types.Word = 0xFF04
	TIMA_REGISTER            = 0xFF05
	TMA_REGISTER             = 0xFF06
	TAC_REGISTER             = 0xFF07
)

const (
	NAME = "TIMER"
)

type Frequency struct {
	name   string
	cycles int
}

var frequencies []*Frequency = []*Frequency{
	&Frequency{name: "4096hz", cycles: 256},
	&Frequency{name: "262144hz", cycles: 4},
	&Frequency{name: "65536hz", cycles: 16},
	&Frequency{name: "16384hz", cycles: 64},
}

type Counter struct {
	Name           string
	ClockFrequency *Frequency
	ClockCounter   int
	Value          byte
}

func NewCounter(name string, initialFreq *Frequency) *Counter {
	var counter *Counter = new(Counter)
	counter.Reset()
	counter.Name = name
	counter.setFrequency(initialFreq)
	return counter
}

func (c *Counter) String() string {
	return fmt.Sprint(c.Name+":", " Frequency: ", c.ClockFrequency.name, " (", c.ClockFrequency.cycles, " cycles) ", "| Current Counter: ", c.ClockCounter, " | Value: ", c.Value)
}

func (c *Counter) Reset() {
	//default to 4096
	c.setFrequency(frequencies[0])
	c.Value = 0
}

func (c *Counter) setFrequency(freq *Frequency) {
	c.ClockFrequency = freq
	c.ClockCounter = freq.cycles
}

// returns true when overflowed
func (c *Counter) Step(cycles int) bool {
	c.ClockCounter -= cycles

	for c.ClockCounter <= 0 {
		c.Value++
		c.ClockCounter += c.ClockFrequency.cycles
		if c.Value == 0x00 {
			return true
		}
	}

	return false
}

type Timer struct {
	divCounter *Counter
	tima       byte

	tacRegister   byte
	tmaRegister   byte
	irqHandler    components.IRQHandler
	reloadPending bool
	reloaded      bool
}

func NewTimer() *Timer {
	var t *Timer = new(Timer)
	t.divCounter = NewCounter("DIV", frequencies[3])
	return t
}

func (timer *Timer) Name() string {
	return NAME
}

func (timer *Timer) Step(cycles int) {
	if cycles > 0 && timer.tacRegister&0x04 == 0 && !timer.reloadPending {
		// With TIMA idle, advance DIV directly, including any byte wrap.
		timer.reloaded = false
		div := timer.divCounter
		if cycles < div.ClockCounter {
			div.ClockCounter -= cycles
		} else {
			period := div.ClockFrequency.cycles
			elapsed := cycles - div.ClockCounter
			div.Value += byte(1 + elapsed/period)
			div.ClockCounter = period - elapsed%period
		}
		return
	}

	for range cycles {
		timer.reloaded = timer.reloadPending
		if timer.reloadPending {
			timer.reloadPending = false
			timer.tima = timer.tmaRegister
			timer.irqHandler.RequestInterrupt(constants.TIMER_OVERFLOW_IRQ)
		}
		previousSignal := timer.timaSignal()
		timer.divCounter.Step(1)
		timer.checkTIMAEdge(previousSignal)
	}
}

func (timer *Timer) timaSignal() bool {
	if timer.tacRegister&0x04 == 0 {
		return false
	}
	divPeriod := timer.divCounter.ClockFrequency.cycles
	systemCounter := int(timer.divCounter.Value)*divPeriod + divPeriod - timer.divCounter.ClockCounter
	timerPeriod := frequencies[timer.tacRegister&0x03].cycles
	return systemCounter&(timerPeriod/2) != 0
}

func (timer *Timer) checkTIMAEdge(previousSignal bool) {
	if previousSignal && !timer.timaSignal() {
		timer.tima++
		timer.reloadPending = timer.tima == 0
	}
}

func (timer *Timer) Read(Address types.Word) byte {
	switch Address {
	case DIV_REGISTER:
		return timer.divCounter.Value
	case TIMA_REGISTER:
		return timer.tima
	case TMA_REGISTER:
		return timer.tmaRegister
	case TAC_REGISTER:
		return timer.tacRegister
	default:
		panic(fmt.Sprintln("Timer module is not set up to handle address", Address))
	}
}

func (timer *Timer) Write(address types.Word, value byte) {
	switch address {
	case DIV_REGISTER:
		previousSignal := timer.timaSignal()
		timer.divCounter.Value = 0
		timer.divCounter.ClockCounter = timer.divCounter.ClockFrequency.cycles
		timer.checkTIMAEdge(previousSignal)
	case TIMA_REGISTER:
		if !timer.reloaded {
			timer.tima = value
			timer.reloadPending = false
		}
	case TMA_REGISTER:
		timer.tmaRegister = value
		if timer.reloaded {
			timer.tima = value
		}
	case TAC_REGISTER:
		timer.tacRegister = value
	default:
		panic(fmt.Sprintln("Timer module is not set up to handle address", address))
	}
}

func (timer *Timer) LinkIRQHandler(m components.IRQHandler) {
	timer.irqHandler = m
	log.Println(timer.Name() + ": Linked IRQ Handler to Timer")
}

func (timer *Timer) Reset() {
	handler := timer.irqHandler
	*timer = *NewTimer()
	timer.irqHandler = handler
}
