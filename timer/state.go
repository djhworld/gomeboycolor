package timer

type State struct {
	DIV                byte
	DIVCyclesRemaining int
	TIMA               byte
	TAC                byte
	TMA                byte
	ReloadPending      bool
	Reloaded           bool
}

func (t *Timer) Snapshot() State {
	return State{
		DIV:                t.divCounter.Value,
		DIVCyclesRemaining: t.divCounter.ClockCounter,
		TIMA:               t.tima,
		TAC:                t.tacRegister,
		TMA:                t.tmaRegister,
		ReloadPending:      t.reloadPending,
		Reloaded:           t.reloaded,
	}
}

func (t *Timer) Restore(state State) {
	t.divCounter.Value = state.DIV
	t.divCounter.ClockCounter = state.DIVCyclesRemaining
	t.tima = state.TIMA
	t.tacRegister = state.TAC
	t.tmaRegister = state.TMA
	t.reloadPending = state.ReloadPending
	t.reloaded = state.Reloaded
}

func (s State) Valid() bool {
	return s.DIVCyclesRemaining > 0 && s.DIVCyclesRemaining <= frequencies[3].cycles
}
