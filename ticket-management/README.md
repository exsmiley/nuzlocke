# Nuzlocke Agent - Ticket Management

This directory contains tickets for the Pokemon Nuzlocke Agent project. Each ticket represents a distinct piece of work required to build an AI agent capable of beating Pokemon Nuzlocke challenges.

## Directory Structure

```
ticket-management/
├── todo/         # Tickets that haven't been started yet
├── in-progress/  # Tickets currently being worked on
├── done/         # Completed tickets
└── README.md     # This file
```

Tickets are organized by status to provide clear visibility into project progress.

## Project Goal

Build an AI agent capable of beating Pokemon Nuzlocke challenges, with the ultimate goal of conquering Pokemon Emerald Kaizo.

## Roadmap

1. **Foundation (Tickets 00000-00003)**: Core infrastructure - emulator integration, screen capture, input system, memory reading
2. **Perception (Tickets 00004-00005)**: Understanding the game - text recognition, menu navigation
3. **Movement & Exploration (Ticket 00006)**: Overworld navigation and pathfinding
4. **Core Gameplay (Tickets 00007-00008)**: Battle system and Pokemon catching
5. **Autonomy (Tickets 00009-00010)**: Game progression tracking and agent architecture
6. **Nuzlocke Mode (Ticket 00011)**: Implement Nuzlocke rules (after vanilla completion)
7. **Advanced Features (Tickets 00012-00013)**: Training optimization and advanced battle AI for Kaizo

## Ticket Naming Convention

Tickets are numbered sequentially starting from 00000.md. Each ticket includes:
- **Priority**: Critical, High, Medium, or Low
- **Description**: What needs to be built
- **Requirements**: Specific features to implement
- **Success Criteria**: Checklist of completion requirements
- **Dependencies**: Other tickets that must be completed first
- **Notes**: Additional context and considerations

## Current Status

Project initialized. All tickets are in the `todo/` directory. Begin with Ticket 00000 (Emulator Integration).

## Working on Tickets

### Workflow

1. **Starting a ticket**: Move the ticket from `todo/` to `in-progress/`
2. **While working**:
   - Check off success criteria as you complete them
   - Update ticket with any discoveries or changes
   - Add notes about implementation decisions
3. **Completing a ticket**: Move the ticket from `in-progress/` to `done/`
4. **Choosing next ticket**: Select the lowest-numbered ticket in `todo/` that has no pending dependencies

### Best Practices

- Only work on one ticket at a time (keep `in-progress/` focused)
- Always check dependencies before starting a ticket
- Update success criteria checkboxes as you go
- Document any deviations or important decisions in the ticket
- If blocked, note the blocker in the ticket and consider moving it back to `todo/`

## Notes

- Foundation tickets (00000-00003) are critical and should be completed first
- The agent should be able to beat vanilla Pokemon Emerald before attempting Nuzlocke mode
- Kaizo-level play requires all systems working perfectly - save this for last
