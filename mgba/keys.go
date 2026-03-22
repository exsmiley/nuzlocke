package mgba

// GBA button key constants
// These correspond to bit positions for button state
const (
	KeyA      uint32 = 1 << 0 // A button
	KeyB      uint32 = 1 << 1 // B button
	KeySelect uint32 = 1 << 2 // Select button
	KeyStart  uint32 = 1 << 3 // Start button
	KeyRight  uint32 = 1 << 4 // D-Pad Right
	KeyLeft   uint32 = 1 << 5 // D-Pad Left
	KeyUp     uint32 = 1 << 6 // D-Pad Up
	KeyDown   uint32 = 1 << 7 // D-Pad Down
	KeyR      uint32 = 1 << 8 // R trigger
	KeyL      uint32 = 1 << 9 // L trigger
)
