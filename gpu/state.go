package gpu

import "github.com/djhworld/gomeboycolor/types"

type State struct {
	Screen                types.Screen
	ScreenDots            [144][160]int
	BackgroundPriority    [144][160]bool
	VRAM                  [2][8192]byte
	OAM                   [160]byte
	VBlankInterruptThrown bool
	LCDInterruptThrown    bool
	Mode                  byte
	Clock                 int
	LY                    int
	LCDC                  byte
	LYC                   byte
	STAT                  byte
	ScrollY               byte
	ScrollX               byte
	WindowX               byte
	WindowY               byte
	BGP                   byte
	OBP0                  byte
	OBP1                  byte
	VRAMBank              byte
	ColorHardware         bool
	BGPalette             Palette
	ObjectPalettes        [2]Palette
	CGBBackgroundPalettes [8]CGBPalette
	CGBObjectPalettes     [8]CGBPalette
	CGBBGWriteSpec        CGBPaletteSpecRegister
	CGBBGWriteData        byte
	CGBObjectWriteSpec    CGBPaletteSpecRegister
	CGBObjectWriteData    byte
	Sprites8x8            [40]spriteState
	Sprites8x16           [40]spriteState
}

type spriteState struct {
	Attributes      SpriteAttributes
	Tiles           [2]int
	CurrentTileLine int
	Scanlines       []int
}

func (g *GPU) Snapshot() State {
	state := State{
		Screen:                g.screenData,
		ScreenDots:            g.rawScreenDotData,
		BackgroundPriority:    g.cgbBackgroundPriority,
		VRAM:                  g.vram,
		OAM:                   g.oamRam,
		VBlankInterruptThrown: g.vBlankInterruptThrown,
		LCDInterruptThrown:    g.lcdInterruptThrown,
		Mode:                  g.mode,
		Clock:                 g.clock,
		LY:                    g.ly,
		LCDC:                  g.lcdc,
		LYC:                   g.lyc,
		STAT:                  g.stat,
		ScrollY:               g.scrollY,
		ScrollX:               g.scrollX,
		WindowX:               g.windowX,
		WindowY:               g.windowY,
		BGP:                   g.bgp,
		OBP0:                  g.obp0,
		OBP1:                  g.obp1,
		VRAMBank:              g.cgbVramBankSelectionRegister,
		ColorHardware:         g.RunningColorGBHardware,
		BGPalette:             g.bgPalette,
		ObjectPalettes:        g.objectPalettes,
		CGBBackgroundPalettes: g.cgbBackgroundPalettes,
		CGBObjectPalettes:     g.cgbObjectPalettes,
		CGBBGWriteSpec:        g.cgbBGPWriteSpecReg,
		CGBBGWriteData:        g.cgbBGPWriteDataRegister,
		CGBObjectWriteSpec:    g.cgbOBJPWriteSpecReg,
		CGBObjectWriteData:    g.cgbOBJPWriteDataRegister,
	}
	// Each sprite size keeps its own attributes and pending scanlines.
	for i := range g.sprites8x8 {
		small := g.sprites8x8[i].(*Sprite8x8)
		large := g.sprites8x16[i].(*Sprite8x16)
		state.Sprites8x8[i] = spriteState{
			Attributes:      *small.SpriteAttrs,
			Tiles:           [2]int{small.TileID},
			CurrentTileLine: small.CurrentTileLine,
			Scanlines:       small.ScanlineDrawQueue.scanlines(),
		}
		state.Sprites8x16[i] = spriteState{
			Attributes:      *large.SpriteAttrs,
			Tiles:           large.TileIDs,
			CurrentTileLine: large.CurrentTileLine,
			Scanlines:       large.ScanlineDrawQueue.scanlines(),
		}
	}
	return state
}

func (s *State) Valid() bool {
	if s.Mode > 3 || s.Clock < 0 || s.Clock > 456 || s.LY < 0 || s.LY > 153 {
		return false
	}
	for _, spec := range [...]CGBPaletteSpecRegister{s.CGBBGWriteSpec, s.CGBObjectWriteSpec} {
		if spec.PalleteNo < 0 || spec.PalleteNo >= 8 || spec.PalleteDataNo < 0 || spec.PalleteDataNo >= 4 {
			return false
		}
	}
	for i := range s.Sprites8x8 {
		if !s.Sprites8x8[i].valid(8) || !s.Sprites8x16[i].valid(16) {
			return false
		}
	}
	return true
}

func (s spriteState) valid(height int) bool {
	attrs := s.Attributes
	return len(s.Scanlines) <= height && s.CurrentTileLine >= 0 && s.CurrentTileLine < height &&
		s.Tiles[0] >= 0 && s.Tiles[0] <= 255 && s.Tiles[1] >= 0 && s.Tiles[1] <= 255 &&
		attrs.CGBBankNo >= 0 && attrs.CGBBankNo < 2 && attrs.CGBPaletteNo >= 0 && attrs.CGBPaletteNo < 8 &&
		attrs.NonCGBPaletteSelected >= 0 && attrs.NonCGBPaletteSelected < 2
}

// Restore installs the saved GPU state without emitting transitions.
// Stateful observers must be restored from their corresponding snapshots.
func (g *GPU) Restore(state *State) {
	g.screenData = state.Screen
	g.rawScreenDotData = state.ScreenDots
	g.cgbBackgroundPriority = state.BackgroundPriority
	g.vram = state.VRAM
	g.oamRam = state.OAM
	g.vBlankInterruptThrown = state.VBlankInterruptThrown
	g.lcdInterruptThrown = state.LCDInterruptThrown
	g.mode = state.Mode
	g.clock = state.Clock
	g.ly = state.LY
	g.setLCDControl(state.LCDC)
	g.lyc = state.LYC
	g.stat = state.STAT
	g.scrollY = state.ScrollY
	g.scrollX = state.ScrollX
	g.windowX = state.WindowX
	g.windowY = state.WindowY
	g.bgp = state.BGP
	g.obp0 = state.OBP0
	g.obp1 = state.OBP1
	g.cgbVramBankSelectionRegister = state.VRAMBank
	g.RunningColorGBHardware = state.ColorHardware
	g.bgPalette = state.BGPalette
	g.objectPalettes = state.ObjectPalettes
	g.cgbBackgroundPalettes = state.CGBBackgroundPalettes
	g.cgbObjectPalettes = state.CGBObjectPalettes
	g.cgbBGPWriteSpecReg = state.CGBBGWriteSpec
	g.cgbBGPWriteDataRegister = state.CGBBGWriteData
	g.cgbOBJPWriteSpecReg = state.CGBObjectWriteSpec
	g.cgbOBJPWriteDataRegister = state.CGBObjectWriteData

	for bank := range g.vram {
		for tile := range g.tiledata[bank] {
			offset := tile * len(RawTile{})
			raw := RawTile(g.vram[bank][offset:])
			g.rawTiledata[bank][tile] = raw
			g.tiledata[bank][tile] = decodeTile(raw)
		}
	}

	for i := range g.sprites8x8 {
		small := g.sprites8x8[i].(*Sprite8x8)
		large := g.sprites8x16[i].(*Sprite8x16)
		smallState, largeState := state.Sprites8x8[i], state.Sprites8x16[i]
		*small.SpriteAttrs = smallState.Attributes
		small.TileID = smallState.Tiles[0]
		small.CurrentTileLine = smallState.CurrentTileLine
		small.ScanlineDrawQueue.restoreScanlines(smallState.Scanlines)
		*large.SpriteAttrs = largeState.Attributes
		large.TileIDs = largeState.Tiles
		large.CurrentTileLine = largeState.CurrentTileLine
		large.ScanlineDrawQueue.restoreScanlines(largeState.Scanlines)
	}
}

func (q *Queue) scanlines() []int {
	lines := make([]int, q.len)
	for i := range lines {
		lines[i] = q.content[(q.readHead+i)%q.maxQueueSize]
	}
	return lines
}

func (q *Queue) restoreScanlines(lines []int) {
	q.Reset()
	for _, line := range lines {
		q.Push(line)
	}
}
