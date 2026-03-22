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

## Testing

A test program is included in `cmd/test/`:

```bash
cd cmd/test
go build
./test ../../games/pokemon_emerald.gba
```

## License

These bindings are provided under the same Mozilla Public License 2.0 as mGBA itself.
