package main

import (
	"fmt"
	"log"
	"os"

	"github.com/zacherymiranda/nuzlocke/mgba"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: test <rom-path>")
		fmt.Println("Example: test games/pokemon_emerald.gba")
		os.Exit(1)
	}

	romPath := os.Args[1]

	fmt.Println("Creating GBA core...")
	core, err := mgba.NewCore(mgba.PlatformGBA)
	if err != nil {
		log.Fatalf("Failed to create core: %v", err)
	}
	defer core.Close()

	fmt.Printf("Loading ROM: %s\n", romPath)
	if err := core.LoadFile(romPath); err != nil {
		log.Fatalf("Failed to load ROM: %v", err)
	}

	fmt.Println("Resetting core...")
	core.Reset()

	width, height := core.GetVideoDimensions()
	fmt.Printf("Video dimensions: %dx%d\n", width, height)

	fmt.Println("Running 10 frames...")
	for i := 0; i < 10; i++ {
		core.RunFrame()
		fmt.Printf("Frame %d complete\n", i+1)
	}

	fmt.Println("\nTesting memory read...")
	// Read from ROM header (game title is at 0x080000A0)
	fmt.Println("Reading game title from ROM header...")
	for i := uint32(0); i < 12; i++ {
		char := core.BusRead8(0x080000A0 + i)
		if char >= 32 && char < 127 {
			fmt.Printf("%c", char)
		}
	}
	fmt.Println()

	fmt.Println("\nTesting button input...")
	fmt.Println("Pressing A button...")
	core.SetKeys(mgba.KeyA)
	core.RunFrame()
	fmt.Println("Releasing buttons...")
	core.SetKeys(0)
	core.RunFrame()

	fmt.Println("\nTest completed successfully!")
}
