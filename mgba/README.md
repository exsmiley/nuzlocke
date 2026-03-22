# mGBA Go Bindings

Go (CGO) bindings for libmgba, providing low-level access to the mGBA Game Boy Advance emulator.

## Features

- Create and manage GBA emulator instances
- Load and run ROM files
- Run frames of emulation
- Read/write emulator memory
- Handle button inputs
- Access screen pixels

## Requirements

- Go 1.16 or later
- mGBA library installed (via Homebrew on macOS: `brew install mgba`)
- CGO enabled

## Installation

The bindings automatically link against libmgba installed via Homebrew on macOS.

```bash
go get github.com/zacherymiranda/nuzlocke/mgba
```

## Quick Start

```go
package main

import (
    "log"
    "github.com/zacherymiranda/nuzlocke/mgba"
)

func main() {
    // Create a GBA emulator core
    core, err := mgba.NewCore(mgba.PlatformGBA)
    if err != nil {
        log.Fatal(err)
    }
    defer core.Close()

    // Load a ROM
    if err := core.LoadFile("path/to/game.gba"); err != nil {
        log.Fatal(err)
    }

    // Reset and start emulation
    core.Reset()

    // Run a frame
    core.RunFrame()

    // Read memory
    value := core.BusRead8(0x080000A0) // Read from ROM

    // Send button input
    core.SetKeys(mgba.KeyA | mgba.KeyStart)

    // Get screen dimensions
    width, height := core.GetVideoDimensions() // 240x160 for GBA
}
```

## API Reference

### Core Management

#### `NewCore(platform Platform) (*Core, error)`
Creates a new emulator core for the specified platform.

```go
core, err := mgba.NewCore(mgba.PlatformGBA)
```

#### `(*Core) Close()`
Cleans up core resources. Should be called when done with the emulator.

```go
defer core.Close()
```

### ROM Management

#### `(*Core) LoadFile(path string) error`
Loads a ROM file from the specified path.

```go
err := core.LoadFile("games/pokemon_emerald.gba")
```

#### `(*Core) Reset()`
Resets the emulator to its initial state.

```go
core.Reset()
```

### Emulation Control

#### `(*Core) RunFrame()`
Runs one frame of emulation. Call this repeatedly to advance the game.

```go
core.RunFrame()
```

### Video

#### `(*Core) GetVideoDimensions() (width, height uint)`
Returns the native video dimensions (240x160 for GBA).

```go
width, height := core.GetVideoDimensions()
```

#### `(*Core) GetPixels() ([]byte, int, error)`
Returns the current frame buffer as a byte slice. Returns pixel data and stride.

```go
pixels, stride, err := core.GetPixels()
```

### Input

#### `(*Core) SetKeys(keys uint32)`
Sets the button state. Use bitwise OR to combine multiple buttons.

```go
// Press A and Start together
core.SetKeys(mgba.KeyA | mgba.KeyStart)

// Release all buttons
core.SetKeys(0)
```

#### `(*Core) AddKeys(keys uint32)`
Adds buttons to the current input state without clearing others.

```go
core.SetKeys(mgba.KeyA)     // Press A
core.AddKeys(mgba.KeyB)     // Also press B (A still pressed)
```

#### `(*Core) ClearKeys(keys uint32)`
Removes specific buttons from the current input state.

```go
core.SetKeys(mgba.KeyA | mgba.KeyB)  // Press both
core.ClearKeys(mgba.KeyA)            // Release A (B still pressed)
```

#### `(*Core) GetKeys() uint32`
Returns the current input state as a bitmask.

```go
keys := core.GetKeys()
if keys & mgba.KeyA != 0 {
    fmt.Println("A button is pressed")
}
```

Available keys:
- `KeyA` - A button
- `KeyB` - B button
- `KeySelect` - Select button
- `KeyStart` - Start button
- `KeyRight` - D-Pad Right
- `KeyLeft` - D-Pad Left
- `KeyUp` - D-Pad Up
- `KeyDown` - D-Pad Down
- `KeyR` - R trigger
- `KeyL` - L trigger

### Save States

#### `(*Core) StateSize() int`
Returns the size of a save state in bytes.

```go
size := core.StateSize()  // ~388 KB for GBA
```

#### `(*Core) SaveState() ([]byte, error)`
Saves the current emulator state to a byte slice. This captures the entire emulator state including CPU registers, RAM, and all internal state.

```go
state, err := core.SaveState()
if err != nil {
    log.Fatal(err)
}
// Store state for later...
```

#### `(*Core) LoadState(state []byte) error`
Restores the emulator state from a previously saved state. This rewinds the emulator to the exact moment the state was saved.

```go
err := core.LoadState(state)
if err != nil {
    log.Fatal(err)
}
```

**Use case**: Checkpoint before risky battles, A/B test different strategies, rewind on failures.

### Save Data Management

**Important**: Save data refers to the cartridge battery save (SRAM/Flash/EEPROM) that games write to when you use the in-game save menu. This is different from save states.

#### `(*Core) LoadSaveFile(path string) error`
Loads a .sav file for persistent game data (not a save state, but the in-game save).

```go
err := core.LoadSaveFile("games/emerald.sav")
```

#### `(*Core) AutoloadSave() bool`
Automatically loads a save file with the same name as the ROM. Returns true if a save was loaded.

```go
if core.AutoloadSave() {
    fmt.Println("Save file loaded")
}
```

#### `(*Core) SavedataClone() ([]byte, error)`
Extracts the current in-game save data from cartridge memory. Returns empty slice if game hasn't saved yet.

```go
data, _ := core.SavedataClone()
fmt.Printf("Save data: %d bytes\n", len(data))
```

#### `(*Core) SavedataRestore(data []byte) error`
Restores in-game save data to cartridge memory.

```go
err := core.SavedataRestore(data)
```

#### `(*Core) SaveToFile(path string) error`
Writes current in-game save data to a .sav file.

```go
// After game has saved via in-game menu:
core.SaveToFile("games/emerald.sav")
```

#### `(*Core) SaveToGameFile(romPath string) error`
Saves to .sav file with same name as ROM.

```go
core.SaveToGameFile("games/emerald.gba")  // Creates emerald.sav
```

**⚠️ Important Notes:**
- `SavedataClone()` only returns data if the game has written to save memory
- You must call `SaveToFile()` before closing the emulator to persist in-game saves
- For automatic persistence, call `SaveToFile()` periodically or on exit
- Pokemon games typically use Flash memory (128 KB)

### Game Information

#### `(*Core) GetGameTitle() string`
Returns the game title from the ROM header (max 12 characters).

```go
title := core.GetGameTitle()  // "POKEMON EMER"
```

#### `(*Core) GetGameCode() string`
Returns the 4-character game code from ROM header.

```go
code := core.GetGameCode()  // "BPEE" for Pokemon Emerald (US)
```

#### `(*Core) ROMSize() int`
Returns the size of the loaded ROM in bytes.

```go
size := core.ROMSize()  // 16777216 for 16 MB ROM
```

#### `(*Core) GetChecksum() uint32`
Returns the CRC32 checksum of the loaded ROM.

```go
crc := core.GetChecksum()
fmt.Printf("CRC32: 0x%08X\n", crc)
```

### Frame Counting & Performance

#### `(*Core) FrameCounter() uint32`
Returns the number of frames that have been executed since reset.

```go
frame := core.FrameCounter()
```

#### `(*Core) Frequency() int32`
Returns the CPU frequency in Hz (16777216 Hz for GBA).

```go
freq := core.Frequency()  // 16777216
```

#### `(*Core) Step()`
Runs a single CPU instruction. Useful for debugging or very fine-grained control.

```go
core.Step()  // Execute one instruction
```

### Memory Access

#### `(*Core) BusRead8/16/32(address uint32) uint8/uint16/uint32`
Reads an 8, 16, or 32-bit value from the specified memory address.

```go
value := core.BusRead8(0x02000000)  // Read from EWRAM
value16 := core.BusRead16(0x04000000) // Read from I/O
value32 := core.BusRead32(0x08000000) // Read from ROM
```

#### `(*Core) BusWrite8/16/32(address uint32, value uint8/uint16/uint32)`
Writes an 8, 16, or 32-bit value to the specified memory address.

```go
core.BusWrite8(0x02000000, 0xFF)
core.BusWrite16(0x02000000, 0xFFFF)
core.BusWrite32(0x02000000, 0xFFFFFFFF)
```

## Memory Map (GBA)

Common GBA memory regions:
- `0x00000000` - BIOS
- `0x02000000` - EWRAM (256KB)
- `0x03000000` - IWRAM (32KB)
- `0x04000000` - I/O Registers
- `0x05000000` - Palette RAM
- `0x06000000` - VRAM
- `0x07000000` - OAM
- `0x08000000` - ROM (Game Pak)

## Example: Running a Game Loop

```go
package main

import (
    "log"
    "time"
    "github.com/zacherymiranda/nuzlocke/mgba"
)

func main() {
    core, err := mgba.NewCore(mgba.PlatformGBA)
    if err != nil {
        log.Fatal(err)
    }
    defer core.Close()

    if err := core.LoadFile("games/pokemon_emerald.gba"); err != nil {
        log.Fatal(err)
    }

    core.Reset()

    // Load existing save if available
    core.AutoloadSave()

    // Run at ~60 FPS
    ticker := time.NewTicker(time.Second / 60)
    defer ticker.Stop()

    for range ticker.C {
        core.RunFrame()

        // Your game logic here
        // - Read game state from memory
        // - Make decisions
        // - Send button inputs
    }
}
```

## Example: Save States for Training

```go
// Save state before a risky battle
checkpoint, _ := core.SaveState()

// Try strategy A
for i := 0; i < 100; i++ {
    core.SetKeys(mgba.KeyA)
    core.RunFrame()
}
resultA := evaluateOutcome(core)

// Rewind and try strategy B
core.LoadState(checkpoint)
for i := 0; i < 100; i++ {
    core.SetKeys(mgba.KeyB)
    core.RunFrame()
}
resultB := evaluateOutcome(core)

// Pick the better strategy
if resultA > resultB {
    core.LoadState(checkpoint)
    executeStrategyA(core)
} else {
    executeStrategyB(core)
}
```

## Testing

A test program is included in `cmd/test/`:

```bash
cd cmd/test
go build
./test ../../games/pokemon_emerald.gba
```

## License

These bindings are provided under the same Mozilla Public License 2.0 as mGBA itself.
