# mGBA Go Bindings - Complete API Reference

## Overview

Complete Go bindings for libmgba providing full emulator control for AI agent development.

## Core Management

| Function | Description | Returns |
|----------|-------------|---------|
| `NewCore(platform)` | Create emulator core | `*Core, error` |
| `(*Core) Close()` | Clean up resources | - |

## ROM Management

| Function | Description | Returns |
|----------|-------------|---------|
| `(*Core) LoadFile(path)` | Load ROM file | `error` |
| `(*Core) Reset()` | Reset emulator | - |
| `(*Core) ROMSize()` | Get ROM size in bytes | `int` |
| `(*Core) GetChecksum()` | Get ROM CRC32 | `uint32` |

## Emulation Control

| Function | Description | Returns |
|----------|-------------|---------|
| `(*Core) RunFrame()` | Execute one frame (~16.67ms) | - |
| `(*Core) Step()` | Execute one CPU instruction | - |
| `(*Core) FrameCounter()` | Get frames executed | `uint32` |
| `(*Core) Frequency()` | Get CPU frequency (Hz) | `int32` |

## Save States ⭐ Critical for Training

| Function | Description | Returns |
|----------|-------------|---------|
| `(*Core) StateSize()` | Get state buffer size | `int` |
| `(*Core) SaveState()` | Save current state (~388KB) | `[]byte, error` |
| `(*Core) LoadState(state)` | Restore from state | `error` |

**Use Cases:**
- Checkpoint before risky battles
- Rewind on failure
- A/B test different strategies
- Fast-forward training by skipping failed attempts

## Save Data Management

| Function | Description | Returns |
|----------|-------------|---------|
| `(*Core) LoadSaveFile(path)` | Load .sav file | `error` |
| `(*Core) AutoloadSave()` | Auto-load save near ROM | `bool` |

**Use Cases:**
- Continue from saved progress
- Test late-game scenarios
- Skip early game grinding

## Game Information

| Function | Description | Returns |
|----------|-------------|---------|
| `(*Core) GetGameTitle()` | Get game title (12 chars max) | `string` |
| `(*Core) GetGameCode()` | Get 4-char game code | `string` |

## Input Control

| Function | Description | Returns |
|----------|-------------|---------|
| `(*Core) SetKeys(keys)` | Set button state (replaces) | - |
| `(*Core) AddKeys(keys)` | Add buttons (bitwise OR) | - |
| `(*Core) ClearKeys(keys)` | Remove buttons (bitwise AND NOT) | - |
| `(*Core) GetKeys()` | Get current button state | `uint32` |

**Button Constants:**
- `KeyA`, `KeyB` - Face buttons
- `KeySelect`, `KeyStart` - Utility buttons
- `KeyUp`, `KeyDown`, `KeyLeft`, `KeyRight` - D-Pad
- `KeyL`, `KeyR` - Shoulder buttons

## Memory Access

| Function | Description | Returns |
|----------|-------------|---------|
| `(*Core) BusRead8(addr)` | Read 8-bit from memory | `uint8` |
| `(*Core) BusRead16(addr)` | Read 16-bit from memory | `uint16` |
| `(*Core) BusRead32(addr)` | Read 32-bit from memory | `uint32` |
| `(*Core) BusWrite8(addr, val)` | Write 8-bit to memory | - |
| `(*Core) BusWrite16(addr, val)` | Write 16-bit to memory | - |
| `(*Core) BusWrite32(addr, val)` | Write 32-bit to memory | - |

## Video

| Function | Description | Returns |
|----------|-------------|---------|
| `(*Core) GetVideoDimensions()` | Get video size (240x160) | `uint, uint` |
| `(*Core) GetPixels()` | Get frame buffer | `[]byte, int, error` |

## GBA Memory Map

| Address Range | Region | Size | Description |
|--------------|--------|------|-------------|
| 0x00000000 | BIOS | 16 KB | System BIOS |
| 0x02000000 | EWRAM | 256 KB | External Work RAM |
| 0x03000000 | IWRAM | 32 KB | Internal Work RAM |
| 0x04000000 | I/O | 1 KB | Hardware I/O Registers |
| 0x05000000 | PAL RAM | 1 KB | Palette RAM |
| 0x06000000 | VRAM | 96 KB | Video RAM |
| 0x07000000 | OAM | 1 KB | Object Attribute Memory |
| 0x08000000 | ROM | 32 MB max | Game Pak ROM |
| 0x0E000000 | SRAM | 64 KB max | Save RAM |

## Verification Status

All features tested and verified with Pokemon Emerald:

✅ Core creation (GBA platform)
✅ ROM loading (16 MB)
✅ Frame execution (accurate counting)
✅ **Save states (388 KB, rewind confirmed)**
✅ Save data loading
✅ Game info extraction
✅ Input system (all button combinations)
✅ Memory read/write (ROM and RAM)
✅ Single stepping
✅ Checksums (CRC32)

## Example: Complete Training Loop

```go
core, _ := mgba.NewCore(mgba.PlatformGBA)
defer core.Close()

core.LoadFile("games/emerald.gba")
core.AutoloadSave()
core.Reset()

// Training loop
for episode := 0; episode < 1000; episode++ {
    // Save checkpoint
    checkpoint, _ := core.SaveState()

    // Run episode
    for step := 0; step < 1000; step++ {
        // Observe state
        hp := core.BusRead16(PLAYER_HP_ADDR)

        // Make decision
        action := agent.SelectAction(hp)

        // Execute action
        core.SetKeys(action)
        core.RunFrame()

        // Check if failed
        if hp == 0 {
            // Rewind and try again
            core.LoadState(checkpoint)
            break
        }
    }
}
```

## Performance

- Frame execution: ~60 FPS (native GBA speed)
- Save state size: ~388 KB (GBA)
- State save/load: < 1ms
- Memory access: Direct (no overhead)

## Thread Safety

The bindings are **not thread-safe**. Use a single goroutine per core instance, or add your own synchronization.

## License

Mozilla Public License 2.0 (same as mGBA)
