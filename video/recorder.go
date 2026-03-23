package video

import (
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"os"
	"time"
)

// Recorder handles video/GIF recording
type Recorder struct {
	filename   string
	width      int
	height     int
	fps        int
	scale      int
	format     string
	frames     []*image.RGBA
	paletted   []*image.Paletted
	delays     []int
	isRecording bool
	frameCount int
}

// NewRecorder creates a new video recorder
func NewRecorder(filename string, width, height, fps int) *Recorder {
	return &Recorder{
		filename: filename,
		width:    width,
		height:   height,
		fps:      fps,
		scale:    2,
		format:   "gif", // Currently only GIF supported, can add MP4 later
		frames:   make([]*image.RGBA, 0),
		delays:   make([]int, 0),
	}
}

// Start begins recording
func (r *Recorder) Start() {
	r.isRecording = true
	r.frames = make([]*image.RGBA, 0, r.fps*60) // Pre-allocate for 60 seconds
	r.paletted = make([]*image.Paletted, 0, r.fps*60)
	r.delays = make([]int, 0, r.fps*60)
	r.frameCount = 0
}

// AddFrame adds a frame to the recording
func (r *Recorder) AddFrame(pixels []byte) error {
	if !r.isRecording {
		return fmt.Errorf("recorder not started")
	}

	img := RGB565ToRGBA(pixels, r.width, r.height)

	// Scale if needed
	if r.scale > 1 {
		if r.scale == 2 {
			img = Scale2x(img)
		} else {
			img = ScaleNearest(img, r.scale)
		}
	}

	r.frames = append(r.frames, img)
	r.frameCount++

	return nil
}

// Stop stops recording and saves the video
func (r *Recorder) Stop() error {
	if !r.isRecording {
		return fmt.Errorf("recorder not started")
	}

	r.isRecording = false

	if len(r.frames) == 0 {
		return fmt.Errorf("no frames recorded")
	}

	switch r.format {
	case "gif":
		return r.saveGIF()
	default:
		return fmt.Errorf("unsupported format: %s", r.format)
	}
}

// saveGIF saves the recording as an animated GIF
func (r *Recorder) saveGIF() error {
	f, err := os.Create(r.filename)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer f.Close()

	// Convert RGBA frames to paletted images for GIF
	bounds := r.frames[0].Bounds()
	palette := generateOptimalPalette(r.frames[0])

	anim := &gif.GIF{
		Image: make([]*image.Paletted, len(r.frames)),
		Delay: make([]int, len(r.frames)),
	}

	delay := 100 / r.fps // GIF delay is in 100ths of a second

	for i, frame := range r.frames {
		paletted := image.NewPaletted(bounds, palette)

		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				paletted.Set(x, y, frame.At(x, y))
			}
		}

		anim.Image[i] = paletted
		anim.Delay[i] = delay
	}

	if err := gif.EncodeAll(f, anim); err != nil {
		return fmt.Errorf("failed to encode GIF: %w", err)
	}

	return nil
}

// generateOptimalPalette creates a palette from the first frame
// For better quality, could implement median cut or similar algorithm
func generateOptimalPalette(img *image.RGBA) []color.Color {
	// Use a simple 256-color palette with focus on common GBA colors
	palette := make([]color.Color, 256)

	// Add grayscale ramp
	for i := 0; i < 32; i++ {
		v := uint8(i * 8)
		palette[i] = color.RGBA{R: v, G: v, B: v, A: 255}
	}

	// Add color ramp (red, green, blue variations)
	idx := 32
	for r := 0; r < 8; r++ {
		for g := 0; g < 8; g++ {
			for b := 0; b < 4; b++ {
				if idx >= 256 {
					break
				}
				palette[idx] = color.RGBA{
					R: uint8(r * 32),
					G: uint8(g * 32),
					B: uint8(b * 64),
					A: 255,
				}
				idx++
			}
		}
	}

	return palette
}

// FrameCount returns the number of recorded frames
func (r *Recorder) FrameCount() int {
	return r.frameCount
}

// Duration returns the recording duration
func (r *Recorder) Duration() time.Duration {
	if r.fps == 0 {
		return 0
	}
	return time.Duration(r.frameCount) * time.Second / time.Duration(r.fps)
}

// IsRecording returns whether the recorder is currently recording
func (r *Recorder) IsRecording() bool {
	return r.isRecording
}
