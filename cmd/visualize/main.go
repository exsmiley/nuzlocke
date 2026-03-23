package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/zacherymiranda/nuzlocke/mgba"
	"github.com/zacherymiranda/nuzlocke/video"
)

func main() {
	// Command line flags
	romPath := flag.String("rom", "games/emerald.gba", "Path to ROM file")
	savePath := flag.String("save", "", "Path to save file (auto-detected if empty)")

	// Visualization modes
	enableWindow := flag.Bool("window", false, "Enable live window display")
	enableStream := flag.Bool("stream", false, "Enable web streaming")
	enableRecord := flag.Bool("record", false, "Enable GIF recording")
	enableScreenshots := flag.Bool("screenshots", false, "Enable periodic screenshots")

	// Configuration
	streamAddr := flag.String("stream-addr", "localhost:8080", "Stream server address")
	recordFile := flag.String("record-file", "gameplay.gif", "Output GIF file")
	screenshotDir := flag.String("screenshot-dir", "screenshots", "Screenshot directory")
	screenshotInterval := flag.Int("screenshot-interval", 300, "Frames between screenshots")
	fps := flag.Int("fps", 60, "Target FPS")
	duration := flag.Int("duration", 60, "Run duration in seconds (0 = infinite)")

	flag.Parse()

	// Validate ROM path
	if _, err := os.Stat(*romPath); os.IsNotExist(err) {
		log.Fatalf("ROM file not found: %s", *romPath)
	}

	// Auto-detect save path
	if *savePath == "" {
		romPathStr := *romPath
		*savePath = romPathStr[:len(romPathStr)-4] + ".sav"
	}

	log.Println("=== GBA Visualization Demo ===")
	log.Printf("ROM: %s", *romPath)
	log.Printf("Save: %s", *savePath)
	log.Printf("FPS: %d", *fps)

	// Initialize emulator
	core, err := mgba.NewCore(mgba.PlatformGBA)
	if err != nil {
		log.Fatalf("Failed to create core: %v", err)
	}
	defer core.Close()

	if err := core.LoadFile(*romPath); err != nil {
		log.Fatalf("Failed to load ROM: %v", err)
	}

	// Load save if exists
	if _, err := os.Stat(*savePath); err == nil {
		log.Printf("Loading save file: %s", *savePath)
		core.LoadSaveFile(*savePath)
	}

	core.Reset()

	// Get video dimensions
	widthU, heightU := core.GetVideoDimensions()
	width := int(widthU)
	height := int(heightU)
	log.Printf("Resolution: %dx%d", width, height)

	// Game info
	title := core.GetGameTitle()
	code := core.GetGameCode()
	log.Printf("Game: %s (%s)", title, code)

	// Initialize visualization modes
	var windowCtrl *video.WindowController
	var streamServer *video.StreamServer
	var recorder *video.Recorder
	var screenshotter *video.PeriodicScreenshotter

	if *enableWindow {
		log.Println("Starting live window...")
		windowCtrl = video.NewWindowController(width, height, fmt.Sprintf("GBA - %s", title))
		windowCtrl.SetScale(2)
		if err := windowCtrl.Start(); err != nil {
			log.Fatalf("Failed to start window: %v", err)
		}
	}

	if *enableStream {
		log.Printf("Starting stream server at http://%s", *streamAddr)
		streamServer = video.NewStreamServer(*streamAddr, width, height)
		streamServer.SetScale(2)
		streamServer.SetQuality(85)

		go func() {
			if err := streamServer.Start(); err != nil {
				log.Printf("Stream server error: %v", err)
			}
		}()

		// Give server time to start
		time.Sleep(100 * time.Millisecond)
		log.Printf("View stream at: http://%s/", *streamAddr)
	}

	if *enableRecord {
		log.Printf("Starting GIF recording to: %s", *recordFile)
		recorder = video.NewRecorder(*recordFile, width, height, *fps)
		recorder.Start()
		defer func() {
			log.Println("Saving GIF...")
			if err := recorder.Stop(); err != nil {
				log.Printf("Failed to save GIF: %v", err)
			} else {
				duration := recorder.Duration()
				log.Printf("GIF saved: %d frames, %v duration", recorder.FrameCount(), duration)
			}
		}()
	}

	if *enableScreenshots {
		log.Printf("Enabling periodic screenshots (every %d frames) to: %s", *screenshotInterval, *screenshotDir)
		screenshotter = video.NewPeriodicScreenshotter(*screenshotDir, "gameplay", *screenshotInterval)
	}

	// Setup graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Frame timing
	frameDuration := time.Second / time.Duration(*fps)
	frameCount := 0
	startTime := time.Now()
	lastFPSLog := time.Now()

	// Calculate total frames if duration is set
	totalFrames := 0
	if *duration > 0 {
		totalFrames = *duration * *fps
		log.Printf("Will run for %d seconds (%d frames)", *duration, totalFrames)
	}

	log.Println("\n=== Running ===")
	log.Println("Press Ctrl+C to stop")
	if !*enableWindow && !*enableStream && !*enableRecord && !*enableScreenshots {
		log.Println("\nWARNING: No visualization modes enabled!")
		log.Println("Use -window, -stream, -record, or -screenshots")
		log.Println("Run with -help for usage")
	}

	// Main loop
	running := true
	for running {
		frameStart := time.Now()

		// Run emulator frame
		core.RunFrame()
		frameCount++

		// Get frame pixels
		pixels, _, _ := core.GetPixels()

		// Update all enabled visualizations
		if windowCtrl != nil {
			if err := windowCtrl.UpdateFrame(pixels); err != nil {
				log.Printf("Window update error: %v", err)
			}
			// Check for window errors
			if err := windowCtrl.Error(); err != nil {
				log.Printf("Window error: %v", err)
				running = false
			}
		}

		if streamServer != nil {
			if err := streamServer.UpdateFrame(pixels); err != nil {
				log.Printf("Stream update error: %v", err)
			}
		}

		if recorder != nil && recorder.IsRecording() {
			if err := recorder.AddFrame(pixels); err != nil {
				log.Printf("Record error: %v", err)
			}
		}

		if screenshotter != nil {
			if filename, err := screenshotter.OnFrame(pixels, width, height); err != nil {
				log.Printf("Screenshot error: %v", err)
			} else if filename != "" {
				log.Printf("Screenshot saved: %s", filename)
			}
		}

		// FPS logging
		if time.Since(lastFPSLog) >= time.Second {
			elapsed := time.Since(startTime)
			avgFPS := float64(frameCount) / elapsed.Seconds()
			log.Printf("Frame: %d | FPS: %.1f | Elapsed: %v", frameCount, avgFPS, elapsed.Round(time.Second))
			lastFPSLog = time.Now()

			if streamServer != nil {
				clients := streamServer.ClientCount()
				if clients > 0 {
					log.Printf("Stream clients: %d", clients)
				}
			}
		}

		// Check duration limit
		if totalFrames > 0 && frameCount >= totalFrames {
			log.Printf("Reached target duration (%d frames)", totalFrames)
			running = false
		}

		// Check for shutdown signal
		select {
		case <-sigChan:
			log.Println("\nShutdown signal received")
			running = false
		default:
		}

		// Frame rate limiting
		frameTime := time.Since(frameStart)
		if frameTime < frameDuration {
			time.Sleep(frameDuration - frameTime)
		}
	}

	// Cleanup
	log.Println("\n=== Shutting down ===")

	if streamServer != nil {
		log.Println("Stopping stream server...")
		streamServer.Stop()
	}

	// Save game data
	saveData, err := core.SavedataClone()
	if err == nil && len(saveData) > 0 {
		log.Printf("Saving game data to: %s", *savePath)
		if err := core.SaveToFile(*savePath); err != nil {
			log.Printf("Failed to save: %v", err)
		}
	}

	// Final stats
	elapsed := time.Since(startTime)
	avgFPS := float64(frameCount) / elapsed.Seconds()
	log.Printf("\nFinal stats:")
	log.Printf("  Total frames: %d", frameCount)
	log.Printf("  Duration: %v", elapsed.Round(time.Millisecond))
	log.Printf("  Average FPS: %.2f", avgFPS)

	log.Println("\nDone!")
}
