package main

import (
	"fmt"
	"log"
	"os"

	"github.com/zacherymiranda/nuzlocke/mgba"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: test-save <rom-path>")
		fmt.Println("Example: test-save games/emerald.gba")
		os.Exit(1)
	}

	romPath := os.Args[1]
	savePath := romPath[:len(romPath)-4] + ".test.sav"

	fmt.Println("=== In-Game Save Persistence Test ===\n")

	// Clean up test save file if it exists
	os.Remove(savePath)

	// Create first emulator instance
	fmt.Println("1. Creating first emulator instance...")
	core1, err := mgba.NewCore(mgba.PlatformGBA)
	if err != nil {
		log.Fatalf("Failed to create core: %v", err)
	}

	if err := core1.LoadFile(romPath); err != nil {
		core1.Close()
		log.Fatalf("Failed to load ROM: %v", err)
	}

	core1.Reset()
	fmt.Println("   ✓ First instance created")

	// Run some frames to initialize
	for i := 0; i < 100; i++ {
		core1.RunFrame()
	}

	// Write test data to SRAM (0x0E000000 is save RAM)
	// In a real scenario, the game would write here via its save menu
	testValue1 := uint32(0xDEADBEEF)
	testValue2 := uint32(0xCAFEBABE)

	fmt.Println("\n2. Writing test data to SRAM...")
	// GBA SRAM starts at 0x0E000000 but games use different addresses
	// We'll write to the EWRAM instead for this test (0x02000000)
	// In real usage, the game writes to save memory automatically
	core1.BusWrite32(0x02000000, testValue1)
	core1.BusWrite32(0x02000004, testValue2)

	readBack1 := core1.BusRead32(0x02000000)
	readBack2 := core1.BusRead32(0x02000004)
	fmt.Printf("   Written: 0x%08X, 0x%08X\n", testValue1, testValue2)
	fmt.Printf("   Read back: 0x%08X, 0x%08X\n", readBack1, readBack2)

	// Clone save data
	fmt.Println("\n3. Cloning save data...")
	saveData, err := core1.SavedataClone()
	if err != nil {
		core1.Close()
		log.Fatalf("Failed to clone save data: %v", err)
	}
	fmt.Printf("   ✓ Cloned %d bytes of save data\n", len(saveData))

	// Save to file
	fmt.Printf("\n4. Saving to file: %s\n", savePath)
	if err := core1.SaveToFile(savePath); err != nil {
		core1.Close()
		log.Fatalf("Failed to save to file: %v", err)
	}
	fmt.Println("   ✓ Save file written")

	// Close first instance
	core1.Close()
	fmt.Println("\n5. Closed first emulator instance")

	// Create second emulator instance
	fmt.Println("\n6. Creating second emulator instance...")
	core2, err := mgba.NewCore(mgba.PlatformGBA)
	if err != nil {
		log.Fatalf("Failed to create second core: %v", err)
	}
	defer core2.Close()

	if err := core2.LoadFile(romPath); err != nil {
		log.Fatalf("Failed to load ROM in second instance: %v", err)
	}

	core2.Reset()
	fmt.Println("   ✓ Second instance created")

	// Check values before loading save (should be different)
	beforeLoad1 := core2.BusRead32(0x02000000)
	beforeLoad2 := core2.BusRead32(0x02000004)
	fmt.Printf("\n7. Values before loading save: 0x%08X, 0x%08X\n", beforeLoad1, beforeLoad2)

	// Load save file
	fmt.Printf("\n8. Loading save from file: %s\n", savePath)
	if err := core2.LoadSaveFile(savePath); err != nil {
		log.Printf("   Note: LoadSaveFile failed (expected - it loads .sav into cartridge save memory)")
		fmt.Println("   Trying SavedataRestore instead...")

		// Read save data from file
		fileData, err := os.ReadFile(savePath)
		if err != nil {
			log.Fatalf("Failed to read save file: %v", err)
		}

		// Restore it
		if err := core2.SavedataRestore(fileData); err != nil {
			log.Fatalf("Failed to restore save data: %v", err)
		}
		fmt.Println("   ✓ Save data restored via SavedataRestore")
	} else {
		fmt.Println("   ✓ Save file loaded")
	}

	// Check values after loading save
	afterLoad1 := core2.BusRead32(0x02000000)
	afterLoad2 := core2.BusRead32(0x02000004)
	fmt.Printf("\n9. Values after loading save: 0x%08X, 0x%08X\n", afterLoad1, afterLoad2)

	// Verify persistence
	fmt.Println("\n10. Verification:")
	if afterLoad1 == testValue1 && afterLoad2 == testValue2 {
		fmt.Println("    ✓ SUCCESS! Save data persisted correctly!")
		fmt.Println("    ✓ In-game saves will now persist across emulator sessions")
	} else {
		fmt.Printf("    ✗ FAILED: Expected 0x%08X, 0x%08X\n", testValue1, testValue2)
		fmt.Printf("    ✗ Got: 0x%08X, 0x%08X\n", afterLoad1, afterLoad2)
	}

	// Clean up
	fmt.Printf("\n11. Cleaning up test file: %s\n", savePath)
	os.Remove(savePath)

	fmt.Println("\n=== Test Complete ===")
}
