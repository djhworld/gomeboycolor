gomeboycolor
============================

**This project is a work in progress and is no way near complete!**

![Super Mario Bros. Deluxe gameplay on the WASM handheld with Save and Stop buttons below the screen](frontends/wasm/images/super-mario-bros-deluxe.png)

Nintendo Gameboy Color emulator

This is a backend library that provides the core emulator runtime, it is designed to be used in conjuction with a frontend. 

Available frontends: 

* [GLFW frontend](frontends/glfw/) - Uses `libglfw` to provide you a native, windowed version of the emulator.
* [WebAssembly frontend](frontends/wasm/) - Runs the emulator in your browser.
* [Terminal frontend](frontends/terminal/) - Uses [tcell](https://github.com/gdamore/tcell) to render the emulator in your terminal.


You are welcome to visit the github page for this project by [clicking here](http://djhworld.github.io/gomeboycolor)

FAQ
============================


### Backend?

This module will emulate the hardware of the Gameboy Color.

You can write a 'frontend' to receive the screen data and render it to a medium of your choosing, along with handling keyboard inputs, and something to handle saving battery saves.

See the [terminal frontend source](frontends/terminal/) for an example of how to write a frontend.


### Features?

* ✅ **Full emulator save states.** The terminal's [`-resume` mode](frontends/terminal/README.md#resume-on-startup) loads a gzip-compressed JSON snapshot on startup. Press `Esc` to save and quit or `Q` to quit without writing a snapshot.
* ✅ **Battery-backed saves.** Preserve in-game saves for cartridges with battery-backed RAM. The terminal loads and writes these saves by default.
* ✅ **Stereo audio.** Emulates both pulse channels, the wave channel, and the noise channel. Terminal audio is enabled by default via `ffplay` and can be disabled with `-nosound`.
* ✅ **Terminal graphics and input.** Displays the native 160×144 framebuffer in Rex, Kitty, and Ghostty. The terminal handles simultaneous button holds and releases when it receives key-release events. See the [terminal frontend guide](frontends/terminal/README.md).
* ✅ **CPU and memory timing.** Passes blargg's CPU instruction and memory timing tests.
* ⚠️ **Compatibility limits.** Some games may still have issues. MBC3 real-time clock support is pending.


### How do I build it?

Run `make` from the repository root to build all three frontends against the
emulator in your checkout. To build just one, use `make terminal`, `make glfw`,
or `make wasm`.

Run the resulting programs from the repository root.

```sh
./dist/gomeboycolor-terminal path/to/game.gb
./dist/gomeboycolor-glfw path/to/game.gb
./dist/gomeboycolor-wasm-server
```

For the browser frontend, open `http://localhost:8080` and choose a ROM.
The server embeds the browser bundle, which is also available in `dist/web/`
for static hosting. Git ignores the entire `dist/` directory.

Use the Go version specified by the frontend modules. GLFW also needs a C
toolchain and the platform dependencies in the [GLFW guide](frontends/glfw/).
Terminal audio needs `ffplay` on your PATH. Pass `-nosound` to play silently.


License
-----------------------------

MIT License

Copyright (c) 2013-2018 Daniel James Harper

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
