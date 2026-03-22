package mgba

/*
#cgo CFLAGS: -I/opt/homebrew/Cellar/mgba/0.10.5_2/include
#cgo LDFLAGS: -L/opt/homebrew/Cellar/mgba/0.10.5_2/lib -lmgba

#include <mgba/core/core.h>
#include <mgba/core/config.h>
#include <mgba/gba/core.h>
#include <mgba-util/vfs.h>
#include <stdlib.h>

// Helper function to initialize core
int initCore(struct mCore* core) {
    return core->init(core) ? 1 : 0;
}

// Helper function to deinitialize core
void deinitCore(struct mCore* core) {
    core->deinit(core);
}

// Helper function to set video buffer
void setVideoBuffer(struct mCore* core, void* buffer, size_t stride) {
    core->setVideoBuffer(core, (color_t*)buffer, stride);
}

// Helper function to set audio buffer size
void setAudioBufferSize(struct mCore* core, size_t samples) {
    core->setAudioBufferSize(core, samples);
}

// Helper function to get video dimensions
void getVideoDimensions(struct mCore* core, unsigned* width, unsigned* height) {
    core->desiredVideoDimensions(core, width, height);
}

// Helper function to run a frame
void runFrame(struct mCore* core) {
    core->runFrame(core);
}

// Helper function to reset the core
void resetCore(struct mCore* core) {
    core->reset(core);
}

// Helper function to set keys
void setKeys(struct mCore* core, uint32_t keys) {
    core->setKeys(core, keys);
}

// Helper function to read memory (8-bit)
uint8_t busRead8(struct mCore* core, uint32_t address) {
    return core->busRead8(core, address);
}

// Helper function to read memory (16-bit)
uint16_t busRead16(struct mCore* core, uint32_t address) {
    return core->busRead16(core, address);
}

// Helper function to read memory (32-bit)
uint32_t busRead32(struct mCore* core, uint32_t address) {
    return core->busRead32(core, address);
}

// Helper function to write memory (8-bit)
void busWrite8(struct mCore* core, uint32_t address, uint8_t value) {
    core->busWrite8(core, address, value);
}

// Helper function to write memory (16-bit)
void busWrite16(struct mCore* core, uint32_t address, uint16_t value) {
    core->busWrite16(core, address, value);
}

// Helper function to write memory (32-bit)
void busWrite32(struct mCore* core, uint32_t address, uint32_t value) {
    core->busWrite32(core, address, value);
}

// Helper function to get pixels
void getPixels(struct mCore* core, const void** buffer, size_t* stride) {
    core->getPixels(core, buffer, stride);
}

// Save state helpers
size_t stateSize(struct mCore* core) {
    return core->stateSize(core);
}

int saveStateToBuffer(struct mCore* core, void* buffer) {
    return core->saveState(core, buffer) ? 1 : 0;
}

int loadStateFromBuffer(struct mCore* core, const void* buffer) {
    return core->loadState(core, buffer) ? 1 : 0;
}

// Save data helpers
int loadSaveFile(struct mCore* core, const char* path) {
    return mCoreLoadSaveFile(core, path, false) ? 1 : 0;
}

// Clone save data (SRAM/Flash/EEPROM) to a buffer
size_t savedataClone(struct mCore* core, void** buffer) {
    return core->savedataClone(core, buffer);
}

// Restore save data from a buffer
int savedataRestore(struct mCore* core, const void* buffer, size_t size) {
    return core->savedataRestore(core, buffer, size, true) ? 1 : 0;
}

// Game info helpers
void getGameTitle(struct mCore* core, char* title) {
    core->getGameTitle(core, title);
}

void getGameCode(struct mCore* core, char* code) {
    core->getGameCode(core, code);
}

// Frame counting helpers
uint32_t frameCounter(struct mCore* core) {
    return core->frameCounter(core);
}

int32_t frequency(struct mCore* core) {
    return core->frequency(core);
}

// Single step helper
void stepCore(struct mCore* core) {
    core->step(core);
}

// Additional input helpers
void addKeys(struct mCore* core, uint32_t keys) {
    core->addKeys(core, keys);
}

void clearKeys(struct mCore* core, uint32_t keys) {
    core->clearKeys(core, keys);
}

uint32_t getKeys(struct mCore* core) {
    return core->getKeys(core);
}

// ROM info helpers
size_t romSize(struct mCore* core) {
    return core->romSize(core);
}

void getROMChecksum(struct mCore* core, uint32_t* crc32) {
    core->checksum(core, crc32, 0); // 0 = mCHECKSUM_CRC32
}
*/
import "C"
import (
	"fmt"
	"os"
	"unsafe"
)

// Platform represents the emulated platform
type Platform int

const (
	PlatformNone Platform = -1
	PlatformGBA  Platform = 0
	PlatformGB   Platform = 1
)

// Core represents an mGBA emulator core
type Core struct {
	core        *C.struct_mCore
	videoBuffer []byte
}

// NewCore creates a new emulator core for the specified platform
func NewCore(platform Platform) (*Core, error) {
	var core *C.struct_mCore

	// Use platform-specific creation for GBA
	if platform == PlatformGBA {
		core = C.GBACoreCreate()
	} else {
		core = C.mCoreCreate(C.enum_mPlatform(platform))
	}

	if core == nil {
		return nil, fmt.Errorf("failed to create core for platform %d", platform)
	}

	// Initialize config
	C.mCoreConfigInit(&core.config, nil)

	// Initialize the core
	if C.initCore(core) == 0 {
		C.mCoreConfigDeinit(&core.config)
		return nil, fmt.Errorf("failed to initialize core")
	}

	return &Core{core: core}, nil
}

// LoadFile loads a ROM file into the core
func (c *Core) LoadFile(path string) error {
	cPath := C.CString(path)
	defer C.free(unsafe.Pointer(cPath))

	if !C.mCoreLoadFile(c.core, cPath) {
		return fmt.Errorf("failed to load ROM file: %s", path)
	}

	// Get video dimensions
	width, height := c.GetVideoDimensions()

	// Allocate video buffer (using 32-bit color for simplicity)
	// GBA native is 15-bit, but mGBA can output 32-bit
	bufferSize := width * height * 4 // 4 bytes per pixel (RGBA/XRGB)
	c.videoBuffer = make([]byte, bufferSize)

	// Set video buffer
	C.setVideoBuffer(c.core, unsafe.Pointer(&c.videoBuffer[0]), C.size_t(width))

	// Set audio buffer size (standard: 2048 samples)
	C.setAudioBufferSize(c.core, 2048)

	return nil
}

// Reset resets the emulator
func (c *Core) Reset() {
	C.resetCore(c.core)
}

// RunFrame runs a single frame of emulation
func (c *Core) RunFrame() {
	C.runFrame(c.core)
}

// SetKeys sets the button state
// Keys should be a bitmask of button values
func (c *Core) SetKeys(keys uint32) {
	C.setKeys(c.core, C.uint32_t(keys))
}

// GetVideoDimensions returns the native video dimensions
func (c *Core) GetVideoDimensions() (width, height uint) {
	var w, h C.uint
	C.getVideoDimensions(c.core, &w, &h)
	return uint(w), uint(h)
}

// GetPixels returns the current frame buffer
// Returns a byte slice containing the pixel data
func (c *Core) GetPixels() ([]byte, int, error) {
	var buffer unsafe.Pointer
	var stride C.size_t

	C.getPixels(c.core, &buffer, &stride)

	if buffer == nil {
		return nil, 0, fmt.Errorf("failed to get pixel buffer")
	}

	width, height := c.GetVideoDimensions()

	// GBA uses 16-bit color (RGB565 or similar)
	pixelSize := 2
	bufferSize := int(width) * int(height) * pixelSize

	// Create a Go slice from the C buffer
	pixels := C.GoBytes(buffer, C.int(bufferSize))

	return pixels, int(stride), nil
}

// BusRead8 reads an 8-bit value from memory
func (c *Core) BusRead8(address uint32) uint8 {
	return uint8(C.busRead8(c.core, C.uint32_t(address)))
}

// BusRead16 reads a 16-bit value from memory
func (c *Core) BusRead16(address uint32) uint16 {
	return uint16(C.busRead16(c.core, C.uint32_t(address)))
}

// BusRead32 reads a 32-bit value from memory
func (c *Core) BusRead32(address uint32) uint32 {
	return uint32(C.busRead32(c.core, C.uint32_t(address)))
}

// BusWrite8 writes an 8-bit value to memory
func (c *Core) BusWrite8(address uint32, value uint8) {
	C.busWrite8(c.core, C.uint32_t(address), C.uint8_t(value))
}

// BusWrite16 writes a 16-bit value to memory
func (c *Core) BusWrite16(address uint32, value uint16) {
	C.busWrite16(c.core, C.uint32_t(address), C.uint16_t(value))
}

// BusWrite32 writes a 32-bit value to memory
func (c *Core) BusWrite32(address uint32, value uint32) {
	C.busWrite32(c.core, C.uint32_t(address), C.uint32_t(value))
}

// Close cleans up the core resources
func (c *Core) Close() {
	if c.core != nil {
		C.deinitCore(c.core)
		C.mCoreConfigDeinit(&c.core.config)
		c.core = nil
	}
}

// Save State Management

// StateSize returns the size of a save state in bytes
func (c *Core) StateSize() int {
	return int(C.stateSize(c.core))
}

// SaveState saves the current emulator state to a byte slice
func (c *Core) SaveState() ([]byte, error) {
	size := c.StateSize()
	if size == 0 {
		return nil, fmt.Errorf("state size is 0")
	}

	state := make([]byte, size)
	if C.saveStateToBuffer(c.core, unsafe.Pointer(&state[0])) == 0 {
		return nil, fmt.Errorf("failed to save state")
	}

	return state, nil
}

// LoadState restores the emulator state from a byte slice
func (c *Core) LoadState(state []byte) error {
	if len(state) == 0 {
		return fmt.Errorf("state buffer is empty")
	}

	if C.loadStateFromBuffer(c.core, unsafe.Pointer(&state[0])) == 0 {
		return fmt.Errorf("failed to load state")
	}

	return nil
}

// Save Data Management

// LoadSaveFile loads a .sav file for persistent game data
func (c *Core) LoadSaveFile(path string) error {
	cPath := C.CString(path)
	defer C.free(unsafe.Pointer(cPath))

	if C.loadSaveFile(c.core, cPath) == 0 {
		return fmt.Errorf("failed to load save file: %s", path)
	}

	return nil
}

// AutoloadSave automatically loads a save file with the same name as the ROM
// For example, if ROM is "game.gba", it will try to load "game.sav"
func (c *Core) AutoloadSave() bool {
	return bool(C.mCoreAutoloadSave(c.core))
}

// SavedataClone extracts the current in-game save data (SRAM/Flash/EEPROM)
// This is what gets written when the game saves (not a save state)
// Returns the save data as a byte slice
// Note: Returns empty slice if no save data is allocated (fresh ROM)
func (c *Core) SavedataClone() ([]byte, error) {
	var buffer unsafe.Pointer
	size := C.savedataClone(c.core, &buffer)

	if size == 0 || buffer == nil {
		// No save data allocated - this is normal for fresh ROMs
		return []byte{}, nil
	}

	// Copy from C memory to Go memory
	saveData := C.GoBytes(buffer, C.int(size))

	// Free the C-allocated buffer
	C.free(buffer)

	return saveData, nil
}

// SavedataRestore loads in-game save data from a byte slice
// This is the complement to SavedataClone
func (c *Core) SavedataRestore(data []byte) error {
	if len(data) == 0 {
		return fmt.Errorf("save data buffer is empty")
	}

	if C.savedataRestore(c.core, unsafe.Pointer(&data[0]), C.size_t(len(data))) == 0 {
		return fmt.Errorf("failed to restore save data")
	}

	return nil
}

// SaveToFile writes the current in-game save data to a file
// This persists what the game saved (via the in-game save menu)
// Returns nil if no save data exists (nothing to save)
func (c *Core) SaveToFile(path string) error {
	data, err := c.SavedataClone()
	if err != nil {
		return err
	}

	if len(data) == 0 {
		return fmt.Errorf("no save data to write")
	}

	return os.WriteFile(path, data, 0644)
}

// SaveToGameFile saves to a .sav file with the same name as the loaded ROM
// For example, if ROM is "game.gba", saves to "game.sav"
func (c *Core) SaveToGameFile(romPath string) error {
	// Replace .gba extension with .sav
	savePath := romPath[:len(romPath)-4] + ".sav"
	return c.SaveToFile(savePath)
}

// Game Information

// GetGameTitle returns the game title from the ROM header
func (c *Core) GetGameTitle() string {
	// GBA game titles are 12 characters max
	title := make([]byte, 13)
	C.getGameTitle(c.core, (*C.char)(unsafe.Pointer(&title[0])))

	// Find null terminator
	for i, b := range title {
		if b == 0 {
			return string(title[:i])
		}
	}
	return string(title[:12])
}

// GetGameCode returns the 4-character game code from ROM header
// For example, Pokemon Emerald is "BPEE"
func (c *Core) GetGameCode() string {
	code := make([]byte, 5)
	C.getGameCode(c.core, (*C.char)(unsafe.Pointer(&code[0])))

	// Find null terminator
	for i, b := range code {
		if b == 0 {
			return string(code[:i])
		}
	}
	return string(code[:4])
}

// Frame Counting & Performance

// FrameCounter returns the number of frames that have been executed
func (c *Core) FrameCounter() uint32 {
	return uint32(C.frameCounter(c.core))
}

// Frequency returns the CPU frequency in Hz
func (c *Core) Frequency() int32 {
	return int32(C.frequency(c.core))
}

// Single Stepping

// Step runs a single CPU instruction
// Useful for debugging or very fine-grained control
func (c *Core) Step() {
	C.stepCore(c.core)
}

// Input Helpers

// AddKeys adds buttons to the current input state without clearing others
// Useful for adding a button press while keeping others held
func (c *Core) AddKeys(keys uint32) {
	C.addKeys(c.core, C.uint32_t(keys))
}

// ClearKeys removes specific buttons from the current input state
// Useful for releasing specific buttons while keeping others held
func (c *Core) ClearKeys(keys uint32) {
	C.clearKeys(c.core, C.uint32_t(keys))
}

// GetKeys returns the current input state
func (c *Core) GetKeys() uint32 {
	return uint32(C.getKeys(c.core))
}

// ROM Information

// ROMSize returns the size of the loaded ROM in bytes
func (c *Core) ROMSize() int {
	return int(C.romSize(c.core))
}

// GetChecksum returns the CRC32 checksum of the loaded ROM
func (c *Core) GetChecksum() uint32 {
	var crc32 C.uint32_t
	C.getROMChecksum(c.core, &crc32)
	return uint32(crc32)
}
