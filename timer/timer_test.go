package timer

import "testing"

type timerInterrupts struct {
	count int
}

func (i *timerInterrupts) RequestInterrupt(byte) {
	i.count++
}

func TestDisabledTimerAdvanceWrapsDIV(t *testing.T) {
	timer := NewTimer()
	timer.Restore(State{DIV: 0xFF, DIVCyclesRemaining: 3})
	timer.Step(3 + 2*64 + 5)
	got := timer.Snapshot()
	if got.DIV != 2 || got.DIVCyclesRemaining != 59 || got.TIMA != 0 {
		t.Fatalf("unexpected timer state after DIV wrap: %+v", got)
	}
}

func TestDisabledTimerFinishesPendingReload(t *testing.T) {
	timer := NewTimer()
	interrupts := &timerInterrupts{}
	timer.LinkIRQHandler(interrupts)
	timer.Write(TAC_REGISTER, 0x05)
	timer.Write(TIMA_REGISTER, 0xFF)
	timer.Write(TMA_REGISTER, 0x42)
	timer.Step(4)
	timer.Write(TAC_REGISTER, 0)
	timer.Step(1)
	timer.Write(TIMA_REGISTER, 0x99)
	if got := timer.Read(TIMA_REGISTER); got != 0x42 || interrupts.count != 1 {
		t.Fatalf("after reload, TIMA = %#x and interrupts = %d", got, interrupts.count)
	}
	timer.Step(1)
	timer.Write(TIMA_REGISTER, 0x99)
	if got := timer.Read(TIMA_REGISTER); got != 0x99 {
		t.Fatalf("TIMA write after reload = %#x, want 0x99", got)
	}
}
