package main

import (
	"log"
	"unsafe"

	"github.com/djhworld/gomeboycolor/inputoutput"
	"github.com/djhworld/gomeboycolor/types"

	"github.com/go-gl/gl/v3.2-compatibility/gl"
	"github.com/go-gl/glfw/v3.2/glfw"
)

var DefaultControlScheme inputoutput.ControlScheme = inputoutput.ControlScheme{
	UP:     int(glfw.KeyUp),
	DOWN:   int(glfw.KeyDown),
	LEFT:   int(glfw.KeyLeft),
	RIGHT:  int(glfw.KeyRight),
	A:      int(glfw.KeyZ),
	B:      int(glfw.KeyX),
	START:  int(glfw.KeyA),
	SELECT: int(glfw.KeyS),
}

// GlfwIO is for running the emulator using GLFW.
// libglfw3 will be required on the system
type GlfwIO struct {
	*inputoutput.CoreIO
	glfwDisplay *glfwDisplay
}

func NewGlfwIO(frameRateLock int64, headless bool, displayFps bool) *GlfwIO {
	log.Println("Creating GLFW based IO Handler")
	glfwDisplay := new(glfwDisplay)

	frameRateReporter := func(v float32) {
		if displayFps {
			log.Printf("Average frame rate\t%.2f\tfps", v)
		}
	}

	core := inputoutput.NewCoreIO(frameRateLock, headless, frameRateReporter, glfwDisplay)
	core.EnableFrameReuse()
	return &GlfwIO{core, glfwDisplay}
}

func (i *GlfwIO) Init(title string, screenSize int, onCloseHandler func()) error {
	var err error
	i.OnCloseHandler = onCloseHandler
	i.KeyHandler.Init(DefaultControlScheme)

	if !i.Headless {
		err = i.glfwDisplay.init(title, screenSize)
		if err != nil {
			return err
		}

		i.glfwDisplay.window.SetCloseCallback(func(w *glfw.Window) {
			i.RequestStop()
		})

		i.glfwDisplay.window.SetKeyCallback(func(w *glfw.Window, key glfw.Key, scancode int, action glfw.Action, mods glfw.ModifierKey) {
			if action == glfw.Repeat {
				i.KeyHandler.KeyDown(int(key))
				return
			}

			if action == glfw.Press {
				i.KeyHandler.KeyDown(int(key))
			} else {
				i.KeyHandler.KeyUp(int(key))
			}
		})
	}

	return err
}

type glfwDisplay struct {
	Name                 string
	ScreenSizeMultiplier int
	window               *glfw.Window
	frameTexture         uint32
}

func (s *glfwDisplay) init(title string, screenSizeMultiplier int) error {
	var err error

	if err := glfw.Init(); err != nil {
		log.Fatalln("failed to initialize glfw:", err)
	}

	s.Name = inputoutput.PREFIX + "-SCREEN"

	log.Printf("%s: Initialising display", s.Name)

	s.ScreenSizeMultiplier = screenSizeMultiplier
	log.Printf("%s: Set screen size multiplier to %dx", s.Name, s.ScreenSizeMultiplier)

	glfw.WindowHint(glfw.Resizable, glfw.False)
	window, err := glfw.CreateWindow(inputoutput.SCREEN_WIDTH*s.ScreenSizeMultiplier, inputoutput.SCREEN_HEIGHT*s.ScreenSizeMultiplier, "Testing", nil, nil)
	if err != nil {
		return err
	}

	window.SetTitle(title)

	vidMode := glfw.GetPrimaryMonitor().GetVideoMode()

	window.SetPos(vidMode.Width/3, vidMode.Height/3)

	window.MakeContextCurrent()

	if err := gl.Init(); err != nil {
		return err
	}

	gl.GenTextures(1, &s.frameTexture)
	gl.BindTexture(gl.TEXTURE_2D, s.frameTexture)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.NEAREST)
	gl.TexParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.NEAREST)
	gl.PixelStorei(gl.UNPACK_ALIGNMENT, 1)
	gl.TexImage2D(gl.TEXTURE_2D, 0, gl.RGB8,
		int32(inputoutput.SCREEN_WIDTH), int32(inputoutput.SCREEN_HEIGHT),
		0, gl.RGB, gl.UNSIGNED_BYTE, nil)
	gl.Enable(gl.TEXTURE_2D)

	s.window = window

	return nil

}

func (s *glfwDisplay) Stop() {
	if s.window == nil {
		return
	}
	log.Println("Stopping display")
	gl.DeleteTextures(1, &s.frameTexture)
	s.window.Destroy()
	glfw.Terminate()
}

func (s *glfwDisplay) DrawFrame(screenData *types.Screen) {
	if s.window == nil {
		return
	}
	fw, fh := s.window.GetFramebufferSize()
	gl.Viewport(0, 0, int32(fw), int32(fh))
	gl.BindTexture(gl.TEXTURE_2D, s.frameTexture)
	// Screen stores tightly packed RGB pixels with the top row first.
	gl.TexSubImage2D(gl.TEXTURE_2D, 0, 0, 0,
		int32(inputoutput.SCREEN_WIDTH), int32(inputoutput.SCREEN_HEIGHT),
		gl.RGB, gl.UNSIGNED_BYTE, unsafe.Pointer(screenData))

	gl.Begin(gl.TRIANGLE_STRIP)
	gl.TexCoord2f(0, 1)
	gl.Vertex2f(-1, -1)
	gl.TexCoord2f(1, 1)
	gl.Vertex2f(1, -1)
	gl.TexCoord2f(0, 0)
	gl.Vertex2f(-1, 1)
	gl.TexCoord2f(1, 0)
	gl.Vertex2f(1, 1)
	gl.End()

	glfw.PollEvents()
	s.window.SwapBuffers()
}
