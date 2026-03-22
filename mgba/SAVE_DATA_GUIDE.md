# Save Data Management Guide

## Understanding Save Types

mGBA bindings support two types of saves:

### 1. Save States (Emulator Checkpoints)
- **What**: Complete snapshot of emulator state (~388 KB)
- **When**: Any time, even mid-frame
- **Use**: Quick save/load, A/B testing, rewinding
- **Functions**: `SaveState()`, `LoadState()`, `StateSize()`
- **Persists**: Only if you store the byte slice

### 2. Save Data (In-Game Battery Saves)
- **What**: Cartridge save memory (SRAM/Flash/EEPROM)
- **When**: Only after game uses save menu
- **Use**: Continue progress between sessions
- **Functions**: `SavedataClone()`, `SavedataRestore()`, `SaveToFile()`
- **Persists**: Only if you call `SaveToFile()`

## How In-Game Saves Work

### GBA Save Types

| Type | Size | Used By | Access |
|------|------|---------|--------|
| SRAM | 32-64 KB | Older games | Direct memory |
| Flash | 64-128 KB | Pokemon, etc | Flash commands |
| EEPROM | 512 B - 8 KB | Some games | Serial interface |

Pokemon Emerald uses **128 KB Flash**.

### The Save Process

1. **Game writes to save memory**
   - Player uses in-game save menu
   - Game writes data to 0x0E000000 (SRAM) or via Flash commands
   - Data stays in emulator memory

2. **Extract save data** (Your responsibility!)
   ```go
   saveData, _ := core.SavedataClone()
   ```

3. **Write to disk** (Your responsibility!)
   ```go
   core.SaveToFile("game.sav")
   ```

4. **On next session**, load it back:
   ```go
   core.LoadSaveFile("game.sav")
   // or
   core.AutoloadSave()
   ```

## ⚠️ Critical: Manual Persistence Required

**Unlike real GBA hardware** (battery-backed), emulated save data **does not automatically persist**. You must:

```go
// Option 1: Save on exit
defer func() {
    data, _ := core.SavedataClone()
    if len(data) > 0 {
        core.SaveToFile("game.sav")
    }
}()

// Option 2: Periodic saves (every N frames)
if core.FrameCounter() % 3600 == 0 {  // Every 60 seconds
    core.SaveToFile("game.sav")
}

// Option 3: Detect game save
// Monitor memory writes to save region
// When detected, call SaveToFile()
```

## Complete Example

```go
package main

import (
    "log"
    "github.com/zacherymiranda/nuzlocke/mgba"
)

func main() {
    core, _ := mgba.NewCore(mgba.PlatformGBA)
    defer core.Close()

    romPath := "games/emerald.gba"
    savePath := "games/emerald.sav"

    // Load ROM
    core.LoadFile(romPath)

    // Load existing save if available
    core.LoadSaveFile(savePath)  // or core.AutoloadSave()

    core.Reset()

    // Game loop
    for {
        core.RunFrame()

        // Your game logic...

        // Periodically save (every 60 seconds at 60 FPS)
        if core.FrameCounter() % 3600 == 0 {
            data, err := core.SavedataClone()
            if err == nil && len(data) > 0 {
                if err := core.SaveToFile(savePath); err != nil {
                    log.Printf("Failed to save: %v", err)
                }
            }
        }
    }

    // Save on exit
    core.SaveToFile(savePath)
}
```

## Detecting Game Saves

To detect when the game saves, monitor writes to save memory:

```go
// For SRAM games (0x0E000000)
prevValue := core.BusRead32(0x0E000000)
core.RunFrame()
newValue := core.BusRead32(0x0E000000)

if newValue != prevValue {
    // Game wrote to save memory!
    core.SaveToFile("game.sav")
}
```

For Flash-based games (like Pokemon), this is more complex as they use Flash commands. Consider:
- Periodic saves every N frames
- Save on emulator exit
- Save when user manually triggers it

## Testing Save Persistence

```go
// 1. Load and run game to save menu
core.LoadFile("game.gba")
core.AutoloadSave()
core.Reset()

// 2. Play until game saves
for i := 0; i < 100000; i++ {
    core.RunFrame()
    // ... your input logic to reach save menu ...
}

// 3. Extract and save
core.SaveToFile("game.sav")

// 4. Close emulator
core.Close()

// 5. Create new instance
core2, _ := mgba.NewCore(mgba.PlatformGBA)
core2.LoadFile("game.gba")
core2.AutoloadSave()  // Should load the save!
core2.Reset()

// Save data should now be loaded
```

## Troubleshooting

### `SavedataClone()` returns empty
- Game hasn't saved yet (normal for fresh ROM)
- Save memory type not initialized
- Solution: Only call after game uses save menu

### Saves not persisting
- Forgot to call `SaveToFile()` before closing
- Saving to wrong path
- No write permissions

### Save file size
- Pokemon Emerald: 128 KB (Flash)
- Other games: 32-512 KB typically
- Empty until game first saves

## Best Practices

1. **Always call `SaveToFile()` before `Close()`**
2. **Periodic saves** prevent data loss on crashes
3. **Check `len(data) > 0`** before writing
4. **Match .sav filename to ROM** for AutoloadSave to work
5. **Handle errors** - disk full, permissions, etc.

## For AI Agents

For reinforcement learning:
- **Use save states** for training (rewind failures)
- **Use save data** to test different game states
- **Periodic saves** prevent losing progress after long runs
- **Pre-created saves** let you start from specific points in game
