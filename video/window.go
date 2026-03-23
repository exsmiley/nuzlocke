package video

import (
	"fmt"
	"image"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
)

// Window provides live rendering of emulator frames
type Window struct {
	width      int
	height     int
	scale      int
	title      string
	currentImg *image.RGBA
	mu         sync.RWMutex
	fps        int
}

// NewWindow creates a new display window
func NewWindow(width, height int, title string) *Window {
	return &Window{
		width:  width,
		height: height,
		scale:  2,
		title:  title,
		fps:    60,
	}
}

// SetScale changes the window scale factor
func (w *Window) SetScale(scale int) {
	w.scale = scale
}

// Update is called every frame by ebiten
func (w *Window) Update() error {
	// No update logic needed - frames are pushed from outside
	return nil
}

// Draw renders the current frame
func (w *Window) Draw(screen *ebiten.Image) {
	w.mu.RLock()
	defer w.mu.RUnlock()

	if w.currentImg != nil {
		img := ebiten.NewImageFromImage(w.currentImg)
		screen.DrawImage(img, nil)
	}
}

// Layout sets the window size
func (w *Window) Layout(outsideWidth, outsideHeight int) (int, int) {
	return w.width * w.scale, w.height * w.scale
}

// UpdateFrame updates the displayed frame (thread-safe)
func (w *Window) UpdateFrame(pixels []byte) error {
	img := RGB565ToRGBA(pixels, w.width, w.height)

	// Scale if needed
	if w.scale > 1 {
		if w.scale == 2 {
			img = Scale2x(img)
		} else {
			img = ScaleNearest(img, w.scale)
		}
	}

	w.mu.Lock()
	w.currentImg = img
	w.mu.Unlock()

	return nil
}

// Run starts the window (blocking call - run in goroutine if needed)
func (w *Window) Run() error {
	ebiten.SetWindowSize(w.width*w.scale, w.height*w.scale)
	ebiten.SetWindowTitle(w.title)
	ebiten.SetTPS(w.fps) // Ticks per second

	return ebiten.RunGame(w)
}

// WindowController manages a window in a goroutine
type WindowController struct {
	window    *Window
	errChan   chan error
	isRunning bool
	mu        sync.Mutex
}

// NewWindowController creates a controller for managing the window
func NewWindowController(width, height int, title string) *WindowController {
	return &WindowController{
		window:  NewWindow(width, height, title),
		errChan: make(chan error, 1),
	}
}

// Start runs the window in a background goroutine
func (wc *WindowController) Start() error {
	wc.mu.Lock()
	if wc.isRunning {
		wc.mu.Unlock()
		return fmt.Errorf("window already running")
	}
	wc.isRunning = true
	wc.mu.Unlock()

	go func() {
		err := wc.window.Run()
		if err != nil {
			wc.errChan <- err
		}
	}()

	return nil
}

// UpdateFrame updates the window display
func (wc *WindowController) UpdateFrame(pixels []byte) error {
	return wc.window.UpdateFrame(pixels)
}

// SetScale changes the window scale
func (wc *WindowController) SetScale(scale int) {
	wc.window.SetScale(scale)
}

// Error returns any error from the window goroutine (non-blocking)
func (wc *WindowController) Error() error {
	select {
	case err := <-wc.errChan:
		return err
	default:
		return nil
	}
}

// IsRunning returns whether the window is currently active
func (wc *WindowController) IsRunning() bool {
	wc.mu.Lock()
	defer wc.mu.Unlock()
	return wc.isRunning
}
