package video

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"time"
)

// Screenshot captures the current frame and saves it as a PNG file
func Screenshot(pixels []byte, width, height int, filename string) error {
	img := RGB565ToRGBA(pixels, width, height)

	f, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer f.Close()

	if err := png.Encode(f, img); err != nil {
		return fmt.Errorf("failed to encode PNG: %w", err)
	}

	return nil
}

// ScreenshotScaled captures and scales the frame before saving
func ScreenshotScaled(pixels []byte, width, height int, filename string, scale int) error {
	img := RGB565ToRGBA(pixels, width, height)

	if scale > 1 {
		if scale == 2 {
			// Use Scale2x for better quality at 2x
			img = Scale2x(img)
		} else {
			// Use nearest neighbor for other scales
			img = ScaleNearest(img, scale)
		}
	}

	f, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer f.Close()

	if err := png.Encode(f, img); err != nil {
		return fmt.Errorf("failed to encode PNG: %w", err)
	}

	return nil
}

// ScreenshotManager handles automatic screenshot capture
type ScreenshotManager struct {
	Directory     string
	Prefix        string
	Scale         int
	AutoIncrement bool
	counter       int
}

// NewScreenshotManager creates a new screenshot manager
func NewScreenshotManager(directory, prefix string) *ScreenshotManager {
	return &ScreenshotManager{
		Directory:     directory,
		Prefix:        prefix,
		Scale:         2,
		AutoIncrement: true,
		counter:       0,
	}
}

// Capture saves a screenshot with automatic naming
func (sm *ScreenshotManager) Capture(pixels []byte, width, height int) (string, error) {
	// Ensure directory exists
	if err := os.MkdirAll(sm.Directory, 0755); err != nil {
		return "", fmt.Errorf("failed to create directory: %w", err)
	}

	var filename string
	if sm.AutoIncrement {
		filename = filepath.Join(sm.Directory, fmt.Sprintf("%s_%04d.png", sm.Prefix, sm.counter))
		sm.counter++
	} else {
		timestamp := time.Now().Format("20060102_150405")
		filename = filepath.Join(sm.Directory, fmt.Sprintf("%s_%s.png", sm.Prefix, timestamp))
	}

	if err := ScreenshotScaled(pixels, width, height, filename, sm.Scale); err != nil {
		return "", err
	}

	return filename, nil
}

// CaptureEveryNFrames is a helper for periodic screenshots
type PeriodicScreenshotter struct {
	manager  *ScreenshotManager
	interval int
	counter  int
}

// NewPeriodicScreenshotter creates a periodic screenshot taker
func NewPeriodicScreenshotter(directory, prefix string, everyNFrames int) *PeriodicScreenshotter {
	return &PeriodicScreenshotter{
		manager:  NewScreenshotManager(directory, prefix),
		interval: everyNFrames,
		counter:  0,
	}
}

// OnFrame should be called every frame
// Returns filename if screenshot was taken, empty string otherwise
func (ps *PeriodicScreenshotter) OnFrame(pixels []byte, width, height int) (string, error) {
	ps.counter++
	if ps.counter >= ps.interval {
		ps.counter = 0
		return ps.manager.Capture(pixels, width, height)
	}
	return "", nil
}
