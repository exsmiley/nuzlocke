# Pokemon Nuzlocke AI Agent

An AI agent designed to autonomously play Pokemon games and conquer the hardest Nuzlocke challenges, with the ultimate goal of beating Pokemon Emerald Kaizo.

## Project Vision

This project aims to build a sophisticated AI agent capable of:
- Understanding and interacting with Pokemon games through emulation
- Making strategic decisions in battles and gameplay
- Following Nuzlocke challenge rules
- Ultimately conquering Pokemon Emerald Kaizo, one of the hardest Pokemon challenges in existence

## What is a Nuzlocke?

A Nuzlocke is a set of self-imposed rules that make Pokemon games significantly harder:
1. **Permadeath**: If a Pokemon faints, it's considered "dead" and must be permanently boxed/released
2. **First Encounter Only**: You may only catch the first Pokemon encountered in each area
3. **Nicknames Required**: All Pokemon must be nicknamed to create emotional attachment

These rules transform Pokemon from a casual RPG into a brutal challenge requiring perfect strategy and risk management.

## Roadmap

### Phase 1: Foundation (Vanilla Pokemon Emerald)
Our initial goal is to build an agent that can successfully complete a vanilla (normal difficulty) playthrough of Pokemon Emerald. This requires:

1. **Emulator Integration** - Interface with mGBA emulator for game control
2. **Perception Systems** - Screen reading, memory reading, text recognition
3. **Control Systems** - Button inputs, menu navigation, movement
4. **Battle AI** - Understanding type matchups, moves, and making strategic decisions
5. **Game Understanding** - Dialogue processing, objective tracking, progression
6. **Autonomy** - Integrating all systems for unsupervised gameplay

### Phase 2: Nuzlocke Mode
Once vanilla completion is reliable, we'll implement strict Nuzlocke rules:
- Permadeath enforcement
- Route encounter tracking
- Advanced risk assessment and battle strategy
- Team composition optimization under constraints

### Phase 3: Emerald Kaizo
The final challenge - Pokemon Emerald Kaizo features:
- Opponents with perfect IVs/EVs
- Increased difficulty trainers and gym leaders
- Limited resources and grinding opportunities
- Requires near-perfect play and advanced strategy

## Technical Stack

- **Emulator**: mGBA (Game Boy Advance emulator via libmgba C library)
- **Language**: Go (for performance, concurrency, and compiled efficiency)
- **Game**: Pokemon Emerald (ROM stored in `/games` directory)
- **Graphics**: ebiten (for live window rendering)
- **Bindings**: Custom Go/CGO bindings to libmgba

## Project Structure

```
nuzlocke/
├── cmd/
│   ├── test/           # Basic emulator test
│   ├── test-features/  # Comprehensive API test
│   ├── test-save/      # Save data test
│   └── visualize/      # Full-featured visualization demo
├── mgba/               # mGBA Go bindings
│   ├── mgba.go         # Core bindings (29+ API functions)
│   ├── keys.go         # GBA button constants
│   ├── README.md       # API documentation
│   ├── API_REFERENCE.md
│   └── SAVE_DATA_GUIDE.md
├── video/              # Visualization toolkit
│   ├── converter.go    # RGB565 conversion, Scale2x
│   ├── screenshot.go   # PNG screenshot capture
│   ├── recorder.go     # GIF video recording
│   ├── window.go       # Live window rendering
│   ├── stream.go       # Web streaming (MJPEG)
│   └── README.md       # Full documentation
├── games/              # Pokemon ROMs (gitignored)
├── ticket-management/  # Project tickets and task tracking
│   ├── done/           # Completed tickets
│   └── ...             # Active tickets
├── go.mod
├── go.sum
└── README.md
```

## Getting Started

### Prerequisites

1. **Install mGBA**:
   ```bash
   brew install mgba  # macOS
   ```

2. **Place ROM files** in the `games/` directory (gitignored)

### Quick Start

```bash
# Build visualization demo
go build -o visualize cmd/visualize/main.go

# Run with live window
./visualize -rom games/emerald.gba -window

# Run with web streaming
./visualize -rom games/emerald.gba -stream
# Then visit: http://localhost:8080/

# Record 30 second GIF
./visualize -rom games/emerald.gba -record -duration 30

# All modes enabled
./visualize -rom games/emerald.gba -window -stream -record -screenshots
```

### Documentation

- `/mgba/README.md` - Complete mGBA bindings API documentation
- `/mgba/SAVE_DATA_GUIDE.md` - Save state and save data management
- `/video/README.md` - Visualization toolkit documentation
- `/ticket-management` - Project tickets and task tracking

## Development Approach

This is a complex, multi-faceted project. We're using a ticket-based approach to break down work into manageable chunks. Each ticket represents a distinct system or capability that needs to be built.

Tickets are numbered sequentially (00000.md, 00001.md, etc.) and include:
- Requirements and success criteria
- Dependencies on other tickets
- Implementation notes and considerations

Work through tickets sequentially based on dependencies, checking off success criteria as you go.

## Why This Project?

Pokemon Emerald Kaizo is widely considered one of the most difficult Pokemon challenges ever created. Building an AI that can beat it requires solving numerous hard problems:
- Computer vision and state recognition
- Strategic planning and decision-making under uncertainty
- Long-term planning and resource management
- Risk assessment and mitigation (critical for Nuzlocke rules)
- Adaptation to unexpected situations

Success would represent a significant achievement in game-playing AI and strategic decision-making.

## Current Status

**Phase 1 - Foundation: IN PROGRESS**

✅ **Completed:**
- Ticket 00000: Emulator Integration
  - Full Go bindings to libmgba (29+ API functions)
  - ROM loading and execution
  - Save states (emulator checkpoints)
  - Save data management (battery saves)
  - Memory access (read/write game RAM)
  - Input control (all GBA buttons)
  - Game identification and frame counting
  - Comprehensive test suite
- Visualization Toolkit
  - Live window rendering (ebiten)
  - Web streaming over HTTP (MJPEG)
  - GIF video recording
  - PNG screenshot capture
  - Multiple scaling algorithms (Scale2x, nearest neighbor)

🚧 **Next Steps:**
- Ticket 00001: Screen Reading (OCR, sprite detection)
- Ticket 00002: Memory Reading (game state extraction)
- Ticket 00003: Basic Navigation (menu systems, movement)

See `/ticket-management` for full roadmap and detailed tickets.

## License

This is a personal research/educational project. Pokemon is owned by Nintendo/Game Freak/The Pokemon Company.
