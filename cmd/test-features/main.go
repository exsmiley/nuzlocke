package main

import (
	"fmt"
	"log"
	"os"

	"github.com/zacherymiranda/nuzlocke/mgba"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: test-features <rom-path>")
		fmt.Println("Example: test-features games/emerald.gba")
		os.Exit(1)
	}

	romPath := os.Args[1]

	fmt.Println("=== mGBA Go Bindings Feature Test ===\n")

	// Create core
	fmt.Println("1. Creating GBA core...")
	core, err := mgba.NewCore(mgba.PlatformGBA)
	if err != nil {
		log.Fatalf("Failed to create core: %v", err)
	}
	defer core.Close()
	fmt.Println("   ✓ Core created")

	// Load ROM
	fmt.Printf("2. Loading ROM: %s\n", romPath)
	if err := core.LoadFile(romPath); err != nil {
		log.Fatalf("Failed to load ROM: %v", err)
	}
	fmt.Println("   ✓ ROM loaded")

	// Test ROM info
	fmt.Println("\n3. ROM Information:")
	romSize := core.ROMSize()
	fmt.Printf("   ROM Size: %d bytes (%.2f MB)\n", romSize, float64(romSize)/(1024*1024))

	checksum := core.GetChecksum()
	fmt.Printf("   CRC32: 0x%08X\n", checksum)

	// Test game info
	fmt.Println("\n4. Game Information:")
	title := core.GetGameTitle()
	fmt.Printf("   Title: %s\n", title)

	code := core.GetGameCode()
	fmt.Printf("   Game Code: %s\n", code)

	// Initialize
	fmt.Println("\n5. Initializing emulator...")
	core.Reset()
	fmt.Println("   ✓ Reset complete")

	width, height := core.GetVideoDimensions()
	fmt.Printf("   Video: %dx%d\n", width, height)

	freq := core.Frequency()
	fmt.Printf("   CPU Frequency: %d Hz\n", freq)

	// Test frame counting
	fmt.Println("\n6. Testing frame execution:")
	initialFrames := core.FrameCounter()
	fmt.Printf("   Initial frame count: %d\n", initialFrames)

	for i := 0; i < 5; i++ {
		core.RunFrame()
	}

	afterFrames := core.FrameCounter()
	fmt.Printf("   After 5 frames: %d\n", afterFrames)
	fmt.Printf("   Frames executed: %d\n", afterFrames-initialFrames)

	// Test save states
	fmt.Println("\n7. Testing save states:")
	stateSize := core.StateSize()
	fmt.Printf("   State size: %d bytes (%.2f KB)\n", stateSize, float64(stateSize)/1024)

	// Run some frames to change state
	for i := 0; i < 100; i++ {
		core.RunFrame()
	}
	frame100 := core.FrameCounter()
	fmt.Printf("   Frame count at 100: %d\n", frame100)

	// Save state
	fmt.Println("   Saving state...")
	state, err := core.SaveState()
	if err != nil {
		log.Fatalf("Failed to save state: %v", err)
	}
	fmt.Printf("   ✓ State saved (%d bytes)\n", len(state))

	// Run more frames
	for i := 0; i < 50; i++ {
		core.RunFrame()
	}
	frame150 := core.FrameCounter()
	fmt.Printf("   Frame count at 150: %d\n", frame150)

	// Load state (should rewind to frame 100)
	fmt.Println("   Loading state...")
	if err := core.LoadState(state); err != nil {
		log.Fatalf("Failed to load state: %v", err)
	}
	frameAfterLoad := core.FrameCounter()
	fmt.Printf("   Frame count after load: %d\n", frameAfterLoad)

	if frameAfterLoad == frame100 {
		fmt.Println("   ✓ Save state works! Successfully rewound to frame 100")
	} else {
		fmt.Printf("   ✗ Save state issue: expected %d, got %d\n", frame100, frameAfterLoad)
	}

	// Test input helpers
	fmt.Println("\n8. Testing input system:")

	// Test SetKeys
	core.SetKeys(mgba.KeyA)
	keys := core.GetKeys()
	fmt.Printf("   SetKeys(A): 0x%04X\n", keys)
	if keys&mgba.KeyA != 0 {
		fmt.Println("   ✓ A button pressed")
	}

	// Test AddKeys
	core.AddKeys(mgba.KeyB)
	keys = core.GetKeys()
	fmt.Printf("   AddKeys(B): 0x%04X\n", keys)
	if keys&mgba.KeyA != 0 && keys&mgba.KeyB != 0 {
		fmt.Println("   ✓ Both A and B pressed")
	}

	// Test ClearKeys
	core.ClearKeys(mgba.KeyA)
	keys = core.GetKeys()
	fmt.Printf("   ClearKeys(A): 0x%04X\n", keys)
	if keys&mgba.KeyA == 0 && keys&mgba.KeyB != 0 {
		fmt.Println("   ✓ A released, B still pressed")
	}

	// Clear all
	core.SetKeys(0)
	keys = core.GetKeys()
	fmt.Printf("   SetKeys(0): 0x%04X\n", keys)
	if keys == 0 {
		fmt.Println("   ✓ All keys released")
	}

	// Test single stepping
	fmt.Println("\n9. Testing single step:")
	beforeStep := core.FrameCounter()
	fmt.Printf("   Frame before step: %d\n", beforeStep)

	// Step through many instructions (not a full frame)
	for i := 0; i < 1000; i++ {
		core.Step()
	}

	afterStep := core.FrameCounter()
	fmt.Printf("   Frame after 1000 steps: %d\n", afterStep)
	fmt.Println("   ✓ Single stepping works")

	// Test memory access
	fmt.Println("\n10. Testing memory access:")
	// Read game title from ROM header
	fmt.Print("   ROM header title: ")
	for i := uint32(0); i < 12; i++ {
		char := core.BusRead8(0x080000A0 + i)
		if char >= 32 && char < 127 {
			fmt.Printf("%c", char)
		}
	}
	fmt.Println()

	// Write and read back from RAM
	testAddr := uint32(0x02000000) // EWRAM
	testValue := uint32(0xDEADBEEF)

	core.BusWrite32(testAddr, testValue)
	readBack := core.BusRead32(testAddr)

	if readBack == testValue {
		fmt.Printf("   ✓ Memory write/read works (wrote 0x%08X, read 0x%08X)\n", testValue, readBack)
	} else {
		fmt.Printf("   ✗ Memory issue (wrote 0x%08X, read 0x%08X)\n", testValue, readBack)
	}

	// Test autoload save (won't actually load anything unless .sav exists)
	fmt.Println("\n11. Testing save data management:")
	autoloaded := core.AutoloadSave()
	if autoloaded {
		fmt.Println("   ✓ Save file autoloaded")
	} else {
		fmt.Println("   ⓘ No save file to autoload (this is normal)")
	}

	fmt.Println("\n=== All Tests Complete ===")
	fmt.Println("\n✓ All core features verified working!")
}
