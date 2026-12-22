gomeboycolor
============================
**This project is a work in progress and is no way near complete!**

Nintendo Gameboy Color emulator, this is my first emulator so I'm learning as I go along...

This repository is the frontend for running the emulator in a browser, by compiling it to WebAssembly. The backend that implements the emulator can be found in: [djhworld/gomeboycolor](https://github.com/djhworld/gomeboycolor)

A blog post about this version can be found here https://djhworld.github.io/post/2018/09/21/i-ported-my-gameboy-color-emulator-to-webassembly/

![Super Mario Bros. Deluxe gameplay on the WASM handheld with Save and Stop buttons below the screen](images/super-mario-bros-deluxe.png)

You are welcome to visit the github page for this project by [clicking here](http://djhworld.github.io/gomeboycolor)

FAQ
============================

### How do I build it?

#### Pre-requisites 

You will need 

* an installation of [Go](https://go.dev/) at the version specified in `go.mod` or newer

#### Run

From the repository root, run `make wasm`. This builds the browser bundle in
`dist/web/` and the standalone server in `dist/`. The build copies the Go
runtime script from the toolchain that compiled the WebAssembly module.


### How do I run it?

Either:

* Host the contents of `dist/web/` on a web server and navigate to `index.html` in a browser.
* Run the server from the repository root and visit http://localhost:8080.

```sh
./dist/gomeboycolor-wasm-server
```

The server embeds the complete browser bundle in its executable. Use `-p` to
choose a different port.

### Features

See [here](https://github.com/djhworld/gomeboycolor#features)

Click **Save** during play or choose **Yes** when **Stop** asks whether to save.
The browser keeps the five most recent saves per ROM in this site's IndexedDB.
Each save can show a preview of the last frame displayed during the session.

Click **Reload** during play to return to your current checkpoint and discard
unsaved progress. The save you resumed from is your checkpoint until you save
again. If you start a new game and haven’t saved yet, the first reload uses
the newest existing save for that ROM.

Choose the same ROM again to see its saved sessions, with the latest selected.
You can continue from an older save, start a new game, or delete an individual
save. Starting a new game keeps your existing saves. A ROM without saved
sessions starts immediately and can load a legacy battery save from
localStorage if one exists.

[See the save picker](images/save-picker.png).

Sound is enabled by default when you click **Choose ROM**. Clear **Sound** before
loading a ROM to play silently. Headless mode also runs without audio.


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

Progress
---------------------------

![mario tennis](https://github.com/djhworld/gomeboycolor-wasm/raw/master/images/mariotennis.png)
![pokemon](https://github.com/djhworld/gomeboycolor-wasm/raw/master/images/pokemon.png)
![tetrisdx](https://github.com/djhworld/gomeboycolor-wasm/raw/master/images/tetrisdx.png)
![zelda](https://github.com/djhworld/gomeboycolor-wasm/raw/master/images/zelda.png)
