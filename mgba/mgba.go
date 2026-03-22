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
*/
import "C"
import (
	"fmt"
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
