package inputoutput

type JoypadState struct {
	ColumnSelect byte
	Rows         [2]byte
}

func (k *KeyHandler) Snapshot() JoypadState {
	return JoypadState{
		ColumnSelect: k.colSelect,
		Rows:         k.rows,
	}
}

func (k *KeyHandler) Restore(state JoypadState) {
	k.colSelect = state.ColumnSelect
	k.rows = state.Rows
}

// ReleaseAll releases host buttons without changing the game's selected column.
func (k *KeyHandler) ReleaseAll() {
	k.rows = [2]byte{0x0F, 0x0F}
}
