# Terminal frontend

The terminal frontend uses [tcell](https://github.com/gdamore/tcell) to render the screen and handle keyboard input. The text renderer requires 256-colour support.

Rex, Kitty, and Ghostty display the full 160×144 bitmap using the Kitty graphics protocol and fit it to the pane. Other terminals draw one pixel per character cell and need 160 columns by 144 rows to show the whole screen.


![Pokémon Gold running in Ghostty with Kitty graphics](terminal.png)


## How to run

Sound is enabled by default and requires `ffplay` from FFmpeg on your `PATH`.
From the repository root, enter `frontends/terminal` to run the frontend against the emulator in your checkout.

```
cd frontends/terminal
go run . <path-to-rom-file>
```

Press `Esc` or `Q` to quit. To run without audio, pass `-nosound`.

```
go run . -nosound <path-to-rom-file>
```

## Controls

Use the arrow keys for the D-pad, `Z` for A, `X` for B, `A` for Start, and
`S` for Select. When the terminal sends key-release events, buttons stay down
until you release them, including when you hold multiple keys. Terminals that
send only key presses rely on auto-repeat, so you may feel a gap before repeat
starts.

## Battery saves

Without `-resume`, battery-backed cartridge RAM is loaded when you open a ROM
and written on clean exit. Saves use the cartridge ID as the
`.sav` filename.

- macOS uses `~/Library/Application Support/gomeboycolor/saves/`.
- Linux uses `$XDG_DATA_HOME/gomeboycolor/saves/`, with
  `~/.local/share/gomeboycolor/saves/` as the default.
- Windows uses `%AppData%\gomeboycolor\saves\`.

## Resume on startup

```
go run . -resume <path-to-rom-file>
```

With `-resume`, the emulator loads the ROM's last full state on startup. Press
`Esc` to quit and save the current state, or `Q` to quit without writing a
snapshot. If no state exists, the ROM boots normally. This mode skips battery
save loading and writing because the snapshot already includes cartridge RAM.

Each ROM has one gzip-compressed JSON snapshot in the save directory. The
filename is the ROM's SHA-256 hash followed by `.state.json.gz`.

## Overview of files

### terminal\_io.go

Sets up the IO related stuff to handle screen drawing and keyboard updates. 

In this particular case we are rendering to the terminal. 

### terminal\_audio.go

Streams the emulator's stereo PCM to `ffplay` for local playback.

### file\_store.go

Opens and replaces battery saves and save-state files in the platform's per-user data directory.

### main.go

Glues everything together and runs the application

